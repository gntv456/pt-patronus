// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

// 本文件实现 per-host 熔断与失败分类：连续失败超阈值的 host 在冷却期内不再
// 发起请求，避免对已经不可用/正在拦我们的站点持续撞墙（既浪费任务时间，
// 也可能让站点把我们永久拉黑）。

package httpclient

import (
	"errors"
	"fmt"
	"net/url"
	"sync"
	"time"
)

// ErrCircuitOpen 表示该 host 已被熔断，冷却期内不再发起请求。
var ErrCircuitOpen = errors.New("httpclient: circuit open")

// Kind 是请求结果分类。分类决定熔断是否计数：
// 只有「站点侧真的不可用/在拦我们」才计失败。
type Kind int

const (
	// KindOK 请求成功。
	KindOK Kind = iota
	// KindThrottled 被本地限流拒发（自己的策略，不计熔断）。
	KindThrottled
	// KindCredential 登录态失效：需要用户重新登录，熔断无意义。
	KindCredential
	// KindChallenged 被反爬/验证码/Cloudflare 拦截（计熔断）。
	KindChallenged
	// KindTransient 网络抖动/5xx/超时（计熔断）。
	KindTransient
	// KindBlocked 被本地 SSRF 策略拦截（配置问题，不计熔断）。
	KindBlocked
)

// String 便于日志与界面展示。
func (k Kind) String() string {
	switch k {
	case KindOK:
		return "ok"
	case KindThrottled:
		return "throttled"
	case KindCredential:
		return "credential"
	case KindChallenged:
		return "challenged"
	case KindTransient:
		return "transient"
	case KindBlocked:
		return "blocked"
	default:
		return "unknown"
	}
}

// CountsAsFailure 判定该分类是否计入熔断失败次数。
func (k Kind) CountsAsFailure() bool {
	return k == KindChallenged || k == KindTransient
}

// BreakerConfig 熔断参数。FailThreshold<=0 表示关闭熔断。
type BreakerConfig struct {
	// FailThreshold 连续失败多少次开路。
	FailThreshold int
	// OpenDuration 开路冷却时长；到期后放行一次试探（half-open）。
	OpenDuration time.Duration
}

// HostState 是某 host 的熔断状态快照（可观测用）。
type HostState struct {
	Host      string    `json:"host"`
	Failures  int       `json:"failures"`
	Open      bool      `json:"open"`
	OpenedAt  time.Time `json:"opened_at"`
	LastKind  string    `json:"last_kind"`
	LastAt    time.Time `json:"last_at"`
	RetryWait string    `json:"retry_wait"` // 开路时距离冷却结束的剩余时长
}

type hostBreaker struct {
	failures int
	openedAt time.Time
	halfOpen bool
	lastKind Kind
	lastAt   time.Time
}

// Breaker 是 per-host 熔断器，零值不可用，用 NewBreaker 构造。
type Breaker struct {
	mu    sync.Mutex
	cfg   BreakerConfig
	hosts map[string]*hostBreaker
}

// NewBreaker 构造熔断器；cfg.FailThreshold<=0 时所有方法均为空操作。
func NewBreaker(cfg BreakerConfig) *Breaker {
	return &Breaker{cfg: cfg, hosts: map[string]*hostBreaker{}}
}

func (b *Breaker) enabled() bool {
	return b != nil && b.cfg.FailThreshold > 0
}

// Allow 判断是否允许向 host 发起请求。
// 冷却期内的 host 返回包装了 ErrCircuitOpen 的错误（含剩余时长）。
func (b *Breaker) Allow(host string) error {
	if !b.enabled() || host == "" {
		return nil
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	st := b.hosts[host]
	if st == nil || st.openedAt.IsZero() {
		return nil
	}
	elapsed := time.Since(st.openedAt)
	if elapsed < b.cfg.OpenDuration {
		wait := b.cfg.OpenDuration - elapsed
		return fmt.Errorf("%w: host=%s retry_after=%s",
			ErrCircuitOpen, host, wait.Round(time.Second))
	}
	// 冷却结束：放行一次试探，失败立即重新开路。
	st.halfOpen = true
	return nil
}

// Record 记录一次请求结果并推进状态。
func (b *Breaker) Record(host string, kind Kind) {
	if !b.enabled() || host == "" {
		return
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	st := b.hosts[host]
	if st == nil {
		st = &hostBreaker{}
		b.hosts[host] = st
	}
	st.lastKind = kind
	st.lastAt = time.Now()
	if !kind.CountsAsFailure() {
		// 成功/凭证失效/本地策略：不计失败，闭合并清零。
		st.failures = 0
		st.openedAt = time.Time{}
		st.halfOpen = false
		return
	}
	st.failures++
	if st.halfOpen || st.failures >= b.cfg.FailThreshold {
		st.openedAt = time.Now()
		st.halfOpen = false
	}
}

// State 返回某 host 的状态快照。
func (b *Breaker) State(host string) HostState {
	if b == nil {
		return HostState{Host: host}
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.stateLocked(host)
}

func (b *Breaker) stateLocked(host string) HostState {
	out := HostState{Host: host, LastKind: KindOK.String()}
	st := b.hosts[host]
	if st == nil {
		return out
	}
	out.Failures = st.failures
	out.LastKind = st.lastKind.String()
	out.LastAt = st.lastAt
	if !st.openedAt.IsZero() {
		remain := b.cfg.OpenDuration - time.Since(st.openedAt)
		out.Open = remain > 0
		out.OpenedAt = st.openedAt
		if remain > 0 {
			out.RetryWait = remain.Round(time.Second).String()
		}
	}
	return out
}

// Snapshot 返回全部 host 的状态快照（按 host 名排序由调用方处理）。
func (b *Breaker) Snapshot() []HostState {
	if b == nil {
		return nil
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	out := make([]HostState, 0, len(b.hosts))
	for host := range b.hosts {
		out = append(out, b.stateLocked(host))
	}
	return out
}

// classifyOutcome 把一次请求的最终结果映射为分类。
func classifyOutcome(resp *Response, err error) Kind {
	switch {
	case err == nil:
		return classifyResponse(resp)
	case errors.Is(err, ErrThrottled):
		return KindThrottled
	case errors.Is(err, ErrBlocked):
		return KindBlocked
	default:
		return KindTransient
	}
}

// classifyResponse 按状态码与 Cloudflare 特征分类。
func classifyResponse(r *Response) Kind {
	if r == nil {
		return KindTransient
	}
	switch {
	case r.IsCloudflare():
		return KindChallenged
	case r.StatusCode == 401:
		return KindCredential
	case r.StatusCode == 403, r.StatusCode == 429:
		return KindChallenged
	case r.StatusCode >= 500:
		return KindTransient
	default:
		return KindOK
	}
}

// hostOf 取 URL 的 host（解析失败或无 host 返回空串）。
func hostOf(rawURL string) string {
	u, err := url.Parse(rawURL)
	if err != nil {
		return ""
	}
	return u.Host
}

// SetBreaker 配置 per-host 熔断（FailThreshold<=0 关闭）。
// 只应给站点抓取客户端开启：下载器/媒体服务器等本地服务的连接失败不该触发冷却。
func (c *Client) SetBreaker(cfg BreakerConfig) {
	c.breaker = NewBreaker(cfg)
}

// Breaker 返回熔断器（可观测用：State/Snapshot），可能为 nil。
func (c *Client) Breaker() *Breaker { return c.breaker }
