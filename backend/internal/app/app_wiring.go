// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

package app

import (
	"time"

	"github.com/hxpt/ptpatronus/internal/db/oper"
	"github.com/hxpt/ptpatronus/internal/httpclient"
	"github.com/hxpt/ptpatronus/internal/httpgate"
	"github.com/hxpt/ptpatronus/internal/notice"
	"gorm.io/gorm"
)

// newSiteHTTPClient 构造站点抓取客户端并装上限流窗口。
// 拆出 app.go 是为守住单文件 400 行门禁（app.go 已登记在 baseline）。
func newSiteHTTPClient(db *gorm.DB, allowPrivate bool) (
	*httpclient.Client, error,
) {
	// 开重试容忍 Cloudflare/网络偶发 reset；AllowPrivate 默认关（SSRF 守卫），
	// 由 ALLOW_PRIVATE_SITES 放宽内网/环回自建 tracker。
	hc, err := httpclient.New(httpclient.Options{
		FollowRedirect: true,
		MaxRetries:     2,
		AllowPrivate:   allowPrivate,
	})
	if err != nil {
		return nil, err
	}
	// 限流窗口落库：重启后仍记得各 host 的下一个放行时刻，不会在重启瞬间
	// 对同一站点连续突发；排队超 2 分钟直接拒发（ErrThrottled）而不是硬等。
	hc.SetHostGate(httpgate.New(db))
	hc.SetMaxThrottleWait(2 * time.Minute)
	// 熔断：连续 5 次站点侧失败（5xx/反爬/429）后冷却 10 分钟，不再撞墙。
	// 登录态失效不计入——那是用户动作问题，冷却帮不上忙，反而会掩盖告警。
	hc.SetBreaker(httpclient.BreakerConfig{
		FailThreshold: 5,
		OpenDuration:  10 * time.Minute,
	})
	return hc, nil
}

// wireNoticeOutbox 给通知中心接上持久化外发队列，并开启「入队即投」：
// danger 级保持秒级到达（与旧的直接外发一致），失败交给 cron 按退避重试；
// 可合并级别（warning/success）延后一个摘要窗口，由 cron 合并投递。
func wireNoticeOutbox(svc *notice.Service, db *gorm.DB) {
	svc.SetQueue(oper.NewNoticeOutboxOper(db))
	svc.SetImmediateFlush(true)
}
