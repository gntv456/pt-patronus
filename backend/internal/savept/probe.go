// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

package savept

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"github.com/hxpt/ptpatronus/internal/httpclient"
)

// 占位站连通性探测（ptseek 独有站）：设计要点——
//   - 探测不阻塞首屏：后台异步跑，卡片先以 unknown（待探测）渲染，结果写入
//     probeOkMap，下一轮 6h 抓取时回填卡片状态。请求断连不污染探测（探测用
//     context.WithoutCancel 脱钩请求生命周期）。
//   - 分批轮转：单轮最多 probeBatch 站（140 站全探最坏 140/12×8s≈93s，一把梭
//     超过上游抓取 30s 预算）；已确认存活的站每 probeRecheckEvery 轮才复探一次，
//     死亡/未知的站每轮都排在前面重试，保证批次额度花在没结论的站上。
//   - 三态判定：任何完整 HTTP 响应（含 403 CF 盾/404 路径不存在）都算活；
//     网络层错误（DNS/超时/TLS/连接拒绝）算「未确认」而非死亡——历史上把 404
//     的活站标成 closed（前端渲染为死亡）误导过用户，故本模块永不产生 closed。
const (
	probeConcurrency = 12
	probeTimeout     = 8 * time.Second
	// probeBatch 单轮请求最多探测的站点数，剩下的留给下一轮轮转。
	probeBatch = 60
	// probeRecheckEvery 已确认存活站的复探间隔（轮）：省额度，死亡站不受此限。
	probeRecheckEvery = 10
)

var (
	probeMu       sync.Mutex
	probeOkMap    = map[string]bool{} // domain → 最近一次探测是否存活
	probeAttempts = 0
)

// ProbeStart 触发一轮后台探测（fire-and-forget）：立即返回，探测在独立
// goroutine 里跑完写入 probeOkMap，供下一轮抓取回填。dup 判重由调用方负责。
func ProbeStart(ctx context.Context, hc probeClient, cards []SaveptSiteCard) {
	if hc == nil || len(cards) == 0 {
		return
	}
	// 脱钩请求生命周期：客户端断开/超时不取消在途探测（结果要进全局缓存，
	// 不能因为这次 HTTP 请求没了就全废掉——回归：ctx 传导曾致断连污染 6h 缓存）。
	pctx := context.WithoutCancel(ctx)
	probeMu.Lock()
	probeAttempts++
	attempt := probeAttempts
	jobs := make([]probeJob, 0, len(cards))
	for i := range cards {
		d := cards[i].Domain
		if d == "" {
			continue
		}
		// 存活且未到复探轮次：直接标健康（用上次结论），不占本批额度。
		if ok := probeOkMap[d]; ok && attempt%probeRecheckEvery != 1 {
			cards[i].Status = HealthHealthy
			continue
		}
		jobs = append(jobs, probeJob{idx: i, dom: d, url: cards[i].URL})
	}
	probeMu.Unlock()
	if len(jobs) == 0 {
		return
	}
	// 轮转批次：超额部分留给下一轮（每次 attempt 只探前 probeBatch 个）。
	if len(jobs) > probeBatch {
		jobs = jobs[:probeBatch]
	}
	slog.Info("savept probing extra sites (async)", "count", len(jobs),
		"attempt", attempt)
	go runProbe(pctx, hc, jobs)
}

// probeJob 是一个待探测站点。
type probeJob struct {
	idx int
	dom string
	url string
}

type probeClient interface {
	Get(ctx context.Context, url, referer string, allowRedirect bool) (
		*httpclient.Response, error)
}

// runProbe 并发执行探测并把结果写入 probeOkMap（不回写 cards——cards 属于
// 本次抓取的缓存构建，异步写会与缓存读取竞争；状态在下一轮抓取时回填）。
func runProbe(ctx context.Context, hc probeClient, jobs []probeJob) {
	sem := make(chan struct{}, probeConcurrency)
	var wg sync.WaitGroup
	for _, j := range jobs {
		wg.Add(1)
		go func(j probeJob) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			pctx, cancel := context.WithTimeout(ctx, probeTimeout)
			defer cancel()
			alive := probeOne(pctx, hc, j.url)
			probeMu.Lock()
			probeOkMap[j.dom] = alive
			probeMu.Unlock()
		}(j)
	}
	wg.Wait()
}

// probeOne 探测单站：true=存活。判定口径见包注释——任何完整 HTTP 响应
// （403/5xx 是 CF 盾/限流，404 是路径不存在）都算站活着；只有网络层失败
// （DNS 解析不出/连接超时/TLS 握手失败）算「未确认」。
func probeOne(ctx context.Context, hc probeClient, rawURL string) bool {
	_, err := hc.Get(ctx, rawURL, "", true)
	return err == nil
}
