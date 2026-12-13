// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

// 本文件是 Client 的 per-host 限流实现：槽位预约（HostGate）、排队等待、
// 超时拒发与槽位归还。拆出 client.go 以守住单文件 400 行门禁。

package httpclient

import (
	"context"
	"errors"
	"net/url"
	"sync"
	"time"
)

// ErrThrottled 表示限流排队超过上限，本次请求被拒发（未发出任何网络请求）。
// 调用方应把它当作「本轮跳过」而非可重试失败——立刻重试只会继续排在队尾。
var ErrThrottled = errors.New("httpclient: host throttle queue timeout")

// HostGate 是 per-host 限流窗口的存储后端。
// 默认实现 memGate 只活在本进程内（重启后窗口清零，对同一站点瞬间突发）；
// 宿主可注入落库实现，使限速窗口跨重启保留。
type HostGate interface {
	// Reserve 为 host 预约一个发送槽位，返回该槽位的放行时刻。
	// interval<=0 表示该 host 不限流，返回零值时间且不占槽。
	Reserve(ctx context.Context, host string, interval time.Duration,
	) (time.Time, error)
	// Release 归还一个未被使用的槽位（排队被 ctx 取消或被拒发时调用）。
	// 实现只在「该槽位仍处队列尾部」时回滚：前面已有别的预约时回退会打乱排队。
	Release(ctx context.Context, host string, slot time.Time)
}

// memGate 是进程内限流窗口。
type memGate struct {
	mu   sync.Mutex
	next map[string]time.Time // host → 下一个可放行时刻
	last map[string]time.Time // host → 最近一次预约的槽位（回滚判定用）
}

func newMemGate() *memGate {
	return &memGate{
		next: map[string]time.Time{},
		last: map[string]time.Time{},
	}
}

func (g *memGate) Reserve(_ context.Context, host string,
	interval time.Duration,
) (time.Time, error) {
	if interval <= 0 {
		return time.Time{}, nil
	}
	now := time.Now()
	g.mu.Lock()
	defer g.mu.Unlock()
	slot := g.next[host]
	if !slot.After(now) {
		slot = now // 队列已排空：本次立即放行
	}
	g.next[host] = slot.Add(interval)
	g.last[host] = slot
	return slot, nil
}

func (g *memGate) Release(_ context.Context, host string, slot time.Time) {
	if slot.IsZero() {
		return
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.last[host].Equal(slot) {
		g.next[host] = slot // 队尾预约被放弃：把窗口退回该槽位
		g.last[host] = time.Time{}
	}
}

// SetHostInterval 设置某 host 的最小请求间隔（站点抓取限流，LimitInterval 秒 → 此处）。
// host 传 URL 或纯域名均可（内部经 url.Parse 归一到 u.Host）。interval<=0 清除限流。
// 线程安全；未知 host 不受影响（默认不限）。
func (c *Client) SetHostInterval(host string, interval time.Duration) {
	if u, err := url.Parse(host); err == nil && u.Host != "" {
		host = u.Host
	}
	if host == "" {
		return
	}
	c.limMu.Lock()
	defer c.limMu.Unlock()
	if interval <= 0 {
		delete(c.lims, host)
		return
	}
	c.lims[host] = interval
}

// SetHostGate 注入限流窗口后端（落库实现使窗口跨重启保留）；nil 恢复内存实现。
func (c *Client) SetHostGate(g HostGate) {
	c.limMu.Lock()
	defer c.limMu.Unlock()
	if g == nil {
		g = newMemGate()
	}
	c.gate = g
}

// SetMaxThrottleWait 设置限流排队等待上限：排队超过该时长则拒发（ErrThrottled），
// 而不是无限期硬等——站点积压时硬等会让 cron 任务整体拖长并挤占并发槽。
// 0 表示不拒发（沿用旧行为，排队时长只受 ctx 约束）。
func (c *Client) SetMaxThrottleWait(d time.Duration) {
	c.limMu.Lock()
	defer c.limMu.Unlock()
	c.maxThrottleWait = d
}

// throttle 为 rawURL 所在 host 预约槽位并等待到放行时刻。
// 返回 ErrThrottled 表示排队超限被拒发；ctx 取消时归还槽位并返回 ctx 错误。
func (c *Client) throttle(ctx context.Context, rawURL string) error {
	u, err := url.Parse(rawURL)
	if err != nil || u.Host == "" {
		return nil
	}
	c.limMu.Lock()
	interval := c.lims[u.Host]
	gate := c.gate
	maxWait := c.maxThrottleWait
	c.limMu.Unlock()
	if interval <= 0 {
		return nil
	}
	slot, err := gate.Reserve(ctx, u.Host, interval)
	if err != nil || slot.IsZero() {
		// 后端故障时放行：限流是礼貌策略，不该让存储抖动把站点抓取整体卡死。
		// 落库实现内部另有内存兜底，正常不会走到这里。
		return nil
	}
	wait := time.Until(slot)
	if wait <= 0 {
		return nil
	}
	if maxWait > 0 && wait > maxWait {
		gate.Release(ctx, u.Host, slot)
		return ErrThrottled
	}
	timer := time.NewTimer(wait)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		gate.Release(ctx, u.Host, slot)
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
