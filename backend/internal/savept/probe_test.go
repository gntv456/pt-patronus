// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

package savept

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strconv"
	"sync/atomic"
	"testing"
	"time"

	"github.com/hxpt/ptpatronus/internal/httpclient"
)

// 等待一轮后台探测跑完（ProbeStart fire-and-forget，测试里轮询 probeOkMap）。
func waitProbeDone(t *testing.T, domains []string, timeout time.Duration) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		probeMu.Lock()
		done := true
		for _, d := range domains {
			if _, ok := probeOkMap[d]; !ok {
				done = false
				break
			}
		}
		probeMu.Unlock()
		if done {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatalf("探测未在 %v 内完成", timeout)
}

func resetProbeState() {
	probeMu.Lock()
	probeOkMap = map[string]bool{}
	probeAttempts = 0
	probeMu.Unlock()
}

// ProbeStart 行为：403（CF 盾）与 404（路径不存在≠死站）都算活、连接拒绝算死 →
// unknown（「未确认」，下一轮重试），不误标 closed（前端渲染为死亡）。
// 异步语义：ProbeStart 立即返回，结果落 probeOkMap；本轮卡片是否回填取决于
// 回填时机（首抓不回填、下轮缓存复用路径回填），这里直接验 probeOkMap。
// httptest 是 127.0.0.1 环回，需 AllowPrivate 放行（生产 SSRF 防护不变）。
func TestProbeStart(t *testing.T) {
	alive := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(403)
	}))
	defer alive.Close()
	notFound := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(404)
	}))
	defer notFound.Close()

	hc, _ := httpclient.New(httpclient.Options{AllowPrivate: true})
	resetProbeState()

	cards := []SaveptSiteCard{
		{Name: "活站", URL: alive.URL, Domain: "alive.test"},
		{Name: "404站", URL: notFound.URL, Domain: "notfound.test"},
		{Name: "死站", URL: "http://127.0.0.1:1/", Domain: "dead.test"},
	}
	ProbeStart(context.Background(), hc, cards)
	waitProbeDone(t, []string{"alive.test", "notfound.test", "dead.test"}, 15*time.Second)

	probeMu.Lock()
	defer probeMu.Unlock()
	if !probeOkMap["alive.test"] {
		t.Error("alive(403 CF 盾) 应判存活")
	}
	if !probeOkMap["notfound.test"] {
		t.Error("404 路径不存在≠死站，应判存活")
	}
	if probeOkMap["dead.test"] {
		t.Error("连接拒绝应判未确认（不写 true）")
	}
}

// TestProbeBatchCap 单轮最多探 probeBatch 站：140 个独有站全探完最坏要
// 140/12×8s≈93s，一把梭会顶穿预算；截断后剩下的留给下一轮轮转补齐。
func TestProbeBatchCap(t *testing.T) {
	var hits int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt64(&hits, 1)
		w.WriteHeader(200)
	}))
	defer srv.Close()

	hc, _ := httpclient.New(httpclient.Options{AllowPrivate: true})
	resetProbeState()

	n := probeBatch + 25
	cards := make([]SaveptSiteCard, n)
	domains := make([]string, probeBatch)
	for i := range cards {
		cards[i] = SaveptSiteCard{Name: "s" + strconv.Itoa(i),
			URL: srv.URL, Domain: "cap" + strconv.Itoa(i) + ".test"}
		if i < probeBatch {
			domains[i] = cards[i].Domain
		}
	}

	ProbeStart(context.Background(), hc, cards)
	waitProbeDone(t, domains, 20*time.Second)

	if got := atomic.LoadInt64(&hits); got != int64(probeBatch) {
		t.Fatalf("应只探 probeBatch=%d 站，实际 %d", probeBatch, got)
	}
}

// TestProbeRecheckAliveSkip 已确认存活的站每 probeRecheckEvery 轮才复探一次：
// 第 2 轮（attempt%10 != 1）存活站直接标 healthy 不占额度，只重试未确认的站。
func TestProbeRecheckAliveSkip(t *testing.T) {
	var hits int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt64(&hits, 1)
		w.WriteHeader(200)
	}))
	defer srv.Close()

	hc, _ := httpclient.New(httpclient.Options{AllowPrivate: true})
	resetProbeState()

	// 死站（连接拒绝）+ 活站各一
	cards := []SaveptSiteCard{
		{Name: "活站", URL: srv.URL, Domain: "recheck-alive.test"},
		{Name: "死站", URL: "http://127.0.0.1:1/", Domain: "recheck-dead.test"},
	}
	ProbeStart(context.Background(), hc, cards)
	waitProbeDone(t, []string{"recheck-alive.test", "recheck-dead.test"}, 15*time.Second)

	// 第 2 轮：活站应命中复探跳过（直接标 healthy），只有死站重试
	// （死站第 1 轮结果 false，仍会重探 → 活站本轮 0 次新请求）
	ProbeStart(context.Background(), hc, cards)
	// 死站会被重新探测（结果还是 false）；等它完成
	waitProbeDone2(t, "recheck-dead.test", 2, 15*time.Second)

	probeMu.Lock()
	attempt := probeAttempts
	probeMu.Unlock()
	if attempt != 2 {
		t.Fatalf("attempt = %d want 2", attempt)
	}
	first := atomic.LoadInt64(&hits)
	// 第 2 轮活站跳过复探不再发请求：hits 保持第 1 轮的 1 次
	if first != 1 {
		t.Fatalf("第 2 轮活站应跳过复探：hits = %d want 1", first)
	}
	// 活站卡片状态在第 2 轮被直接回填 healthy（用上次结论，不占批次额度）
	if cards[0].Status != HealthHealthy {
		t.Fatalf("活站第 2 轮应回填 healthy，got %q", cards[0].Status)
	}
}

// waitProbeDone2 等待指定域名出现指定轮次的探测结果。
func waitProbeDone2(t *testing.T, dom string, wantAttempts int, timeout time.Duration) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		probeMu.Lock()
		_, probed := probeOkMap[dom]
		attempt := probeAttempts
		probeMu.Unlock()
		if attempt >= wantAttempts && probed {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatalf("第 %d 轮探测未在 %v 内完成", wantAttempts, timeout)
}
