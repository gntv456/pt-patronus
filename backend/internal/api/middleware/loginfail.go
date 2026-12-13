// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

package middleware

import (
	"strconv"
	"sync"
	"time"
)

// LoginFailLimiter 是登录端点的「失败计数」限流，补 IP 令牌桶的不足：
//
//   - 令牌桶（ratelimit.go）按 IP 限速、成败都扣，换 IP 即可绕过，且正常用户
//     输错两次密码再输对也会被扣额度；
//   - 这里只数**密码错误**，按「IP+用户名」与 IP 两个维度分别计数，阈值不同：
//     前者紧（同账号连错即锁，针对单账号爆破），后者松（同 IP 换着账号试才触发，
//     不会误伤 NAT 出口后各自输错密码的多人）。
//
// 命中任一维度即拒绝；密码正确的请求不计数，成功登录还会清掉该账号的计数。
// 计数在内存里，进程重启清零——登录限流是防线上爆破，不是审计，可接受。
type LoginFailLimiter struct {
	mu        sync.Mutex
	byIP      map[string]*failEntry
	byPair    map[string]*failEntry
	limitIP   int
	limitPair int
	window    time.Duration
	lastSweep time.Time
	now       func() time.Time
}

type failEntry struct {
	count       int
	firstFailed time.Time // 窗口内第一次失败的时刻，满一个窗口整体清零
	lastSeen    time.Time // 最近一次失败，回收空闲条目用
}

const (
	// loginFailPairLimit 同一 IP+用户名 在窗口内允许的失败次数（紧：单账号爆破）。
	loginFailPairLimit = 5
	// loginFailIPLimit 同一 IP 在窗口内允许的失败次数（松：同 IP 轮换账号）。
	loginFailIPLimit = 30
	// loginFailWindow 失败计数的窗口长度。
	loginFailWindow = 10 * time.Minute
	// failEntryTTL 条目空闲超过此时长即回收，防伪造 IP/用户名撑爆内存。
	failEntryTTL = 15 * time.Minute
	// failSweepInterval 每隔此时长顺手回收一次（在请求路径上做，不另起 goroutine）。
	failSweepInterval = time.Minute
)

// NewLoginFailLimiter 构造（默认：10 分钟内同账号失败 5 次 / 同 IP 失败 30 次即拒绝）。
func NewLoginFailLimiter() *LoginFailLimiter {
	return newLoginFailLimiter(
		loginFailPairLimit, loginFailIPLimit, loginFailWindow, time.Now,
	)
}

func newLoginFailLimiter(
	limitPair, limitIP int, window time.Duration, now func() time.Time,
) *LoginFailLimiter {
	return &LoginFailLimiter{
		byIP:      map[string]*failEntry{},
		byPair:    map[string]*failEntry{},
		limitPair: limitPair,
		limitIP:   limitIP,
		window:    window,
		lastSweep: now(),
		now:       now,
	}
}

// locked 取锁并顺手回收空闲条目。调用方 defer l.mu.Unlock()。
func (l *LoginFailLimiter) locked() {
	l.mu.Lock()
	now := l.now()
	if now.Sub(l.lastSweep) >= failSweepInterval {
		sweepLocked(l.byIP, now)
		sweepLocked(l.byPair, now)
		l.lastSweep = now
	}
}

// sweepLocked 删除空闲超时的条目。调用方需持锁。
func sweepLocked(m map[string]*failEntry, now time.Time) {
	cutoff := now.Add(-failEntryTTL)
	for k, e := range m {
		if e.lastSeen.Before(cutoff) {
			delete(m, k)
		}
	}
}

// Allow 报告该 IP + 用户名当前是否允许尝试登录（不改变计数）。
func (l *LoginFailLimiter) Allow(ip, username string) bool {
	l.locked()
	defer l.mu.Unlock()
	now := l.now()
	return !l.blockedLocked(l.byIP, ip, l.limitIP, now) &&
		!l.blockedLocked(l.byPair, pairKey(ip, username), l.limitPair, now)
}

// Fail 记一次密码错误。
func (l *LoginFailLimiter) Fail(ip, username string) {
	l.locked()
	defer l.mu.Unlock()
	now := l.now()
	l.bumpLocked(l.byIP, ip, now)
	l.bumpLocked(l.byPair, pairKey(ip, username), now)
}

// Reset 登录成功后清掉该 IP+用户名的失败计数：正确密码就是最好的身份证明，
// 没必要让用户再等窗口过期。刻意不清 IP 维度——否则用自己的合法账号登录一次
// 就能把自己 IP 的失败计数洗白，接着撞别人的账号。
func (l *LoginFailLimiter) Reset(ip, username string) {
	l.locked()
	defer l.mu.Unlock()
	delete(l.byPair, pairKey(ip, username))
}

func (l *LoginFailLimiter) blockedLocked(
	m map[string]*failEntry, key string, limit int, now time.Time,
) bool {
	e := m[key]
	if e == nil {
		return false
	}
	if now.Sub(e.firstFailed) >= l.window {
		delete(m, key) // 窗口已过，整体清零
		return false
	}
	return e.count >= limit
}

func (l *LoginFailLimiter) bumpLocked(
	m map[string]*failEntry, key string, now time.Time,
) {
	e := m[key]
	if e == nil || now.Sub(e.firstFailed) >= l.window {
		m[key] = &failEntry{count: 1, firstFailed: now, lastSeen: now}
		return
	}
	e.count++
	e.lastSeen = now
}

// pairKey 把两个维度拼成一个 map key；长度前缀避免 "a"+"bc" 与 "ab"+"c" 撞键。
func pairKey(ip, username string) string {
	return strconv.Itoa(len(ip)) + ":" + ip + username
}
