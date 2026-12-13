// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

package middleware

import (
	"testing"
	"time"
)

// fakeClock 给限流器一个可控的「现在」。
type fakeClock struct{ t time.Time }

func (f *fakeClock) Now() time.Time          { return f.t }
func (f *fakeClock) Advance(d time.Duration) { f.t = f.t.Add(d) }

// newTestFailLimiter 构造 pair=3 / IP=5 的限流器（两个阈值拉开，才测得出各自的作用）。
func newTestFailLimiter(window time.Duration) (*LoginFailLimiter, *fakeClock) {
	clock := &fakeClock{t: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)}
	return newLoginFailLimiter(3, 5, window, clock.Now), clock
}

// TestLoginFail_PerPair 同一 IP+用户名失败达上限后被拒；别的组合不受影响。
func TestLoginFail_PerPair(t *testing.T) {
	l, _ := newTestFailLimiter(time.Minute)
	for i := 0; i < 3; i++ {
		l.Fail("1.1.1.1", "alice")
	}
	if l.Allow("1.1.1.1", "alice") {
		t.Error("pair over limit should be blocked")
	}
	if !l.Allow("1.1.1.1", "bob") {
		t.Error("other username on same IP should pass (IP dimension not over)")
	}
	if !l.Allow("9.9.9.9", "alice") {
		t.Error("other IP with same username should pass")
	}
}

// TestLoginFail_PerIP 同一 IP 换着账号试（每个账号都没到 pair 上限），
// 累计到 IP 上限后整个 IP 被拒；别的 IP 不受影响。
func TestLoginFail_PerIP(t *testing.T) {
	l, _ := newTestFailLimiter(time.Minute)
	for _, name := range []string{"u1", "u2", "u3", "u4"} {
		l.Fail("2.2.2.2", name)
	}
	if !l.Allow("2.2.2.2", "u5") {
		t.Error("below IP limit, a new username should pass")
	}
	l.Fail("2.2.2.2", "u5") // IP 维度第 5 次
	if l.Allow("2.2.2.2", "u6") {
		t.Error("IP over limit, a new username should be blocked")
	}
	if !l.Allow("3.3.3.3", "u6") {
		t.Error("other IP should pass independently")
	}
}

// TestLoginFail_WindowExpires 窗口期满后计数整体清零。
func TestLoginFail_WindowExpires(t *testing.T) {
	l, clock := newTestFailLimiter(time.Minute)
	for i := 0; i < 3; i++ {
		l.Fail("1.1.1.1", "alice")
	}
	if l.Allow("1.1.1.1", "alice") {
		t.Error("should be blocked inside window")
	}
	clock.Advance(time.Minute)
	if !l.Allow("1.1.1.1", "alice") {
		t.Error("window expired, should be allowed again")
	}
}

// TestLoginFail_ResetClearsPairOnly 成功登录只清「IP+用户名」计数，不清 IP 维度：
// 否则用自己的合法账号登录一次就能洗白 IP，接着撞别人的账号。
func TestLoginFail_ResetClearsPairOnly(t *testing.T) {
	l, _ := newTestFailLimiter(time.Minute)
	// 同 IP 下别的账号已经错了 2 次（IP 维度=2，未封；都没触发 pair 上限）。
	for _, name := range []string{"u1", "u2"} {
		l.Fail("1.1.1.1", name)
	}
	// alice 自己错了 2 次（pair=2、IP=4，都未封）后登录成功。
	l.Fail("1.1.1.1", "alice")
	l.Fail("1.1.1.1", "alice")
	l.Reset("1.1.1.1", "alice")
	if !l.Allow("1.1.1.1", "alice") {
		t.Error("pair counter was reset, should be allowed")
	}
	// Reset 没动 IP 维度（仍是 4）：再错一次即到 IP 上限 5 → 被拒。
	// 说明 Reset 清不掉 IP 计数：攻击者不能靠「登录自己的账号」洗白本 IP。
	l.Fail("1.1.1.1", "alice")
	if l.Allow("1.1.1.1", "alice") {
		t.Error("IP counter survived Reset, should be blocked at IP limit")
	}
}

// TestLoginFail_SweepsIdleEntries 空闲超过 TTL 的条目被回收，内存不随伪造 IP 增长。
func TestLoginFail_SweepsIdleEntries(t *testing.T) {
	l, clock := newTestFailLimiter(time.Hour)
	for i := 0; i < 500; i++ {
		l.Fail("10.0.0."+string(rune('a'+i%26))+string(rune('a'+i/26)), "u")
	}
	l.mu.Lock()
	before := len(l.byIP)
	l.mu.Unlock()
	if before == 0 {
		t.Fatal("expected entries to be recorded")
	}
	clock.Advance(failEntryTTL + failSweepInterval)
	l.Allow("10.9.9.9", "u")
	l.mu.Lock()
	after := len(l.byIP)
	l.mu.Unlock()
	if after >= before {
		t.Errorf("idle entries not swept: before=%d after=%d", before, after)
	}
}

// TestLoginFail_PairKeyNoCollision 维度拼接不会让不同的 (ip, username) 撞键。
func TestLoginFail_PairKeyNoCollision(t *testing.T) {
	if pairKey("a", "bc") == pairKey("ab", "c") {
		t.Error("pairKey must not collide across different (ip, username) pairs")
	}
}
