// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

package middleware

import (
	"errors"
	"testing"
	"time"
)

func newTestConfirmor(t *testing.T) (*RiskConfirmor, *fakeClock) {
	t.Helper()
	clock := &fakeClock{t: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)}
	return newRiskConfirmor([]byte("test-secret"), time.Minute, clock.Now), clock
}

// TestRiskFingerprint 指纹只取决于「操作 + 对象集合」：顺序、重复都不影响；集合变了就变。
func TestRiskFingerprint(t *testing.T) {
	r, _ := newTestConfirmor(t)
	base := r.Fingerprint("site.batch_delete", []uint{3, 1, 2})
	if base != r.Fingerprint("site.batch_delete", []uint{2, 3, 1}) {
		t.Error("顺序不应影响指纹")
	}
	if base != r.Fingerprint("site.batch_delete", []uint{1, 1, 2, 3, 3}) {
		t.Error("重复不应影响指纹")
	}
	if base == r.Fingerprint("site.batch_delete", []uint{1, 2}) {
		t.Error("集合少了对象，指纹应不同")
	}
	if base == r.Fingerprint("site.batch_delete", []uint{1, 2, 3, 4}) {
		t.Error("集合多了对象，指纹应不同")
	}
	if base == r.Fingerprint("site.delete", []uint{1, 2, 3}) {
		t.Error("不同操作的指纹应不同")
	}
	// 跨实例：不同密钥的指纹不同（令牌只在签发实例上有效，指纹同理不通用）。
	other := newRiskConfirmor([]byte("another"), time.Minute, time.Now)
	if base == other.Fingerprint("site.batch_delete", []uint{1, 2, 3}) {
		t.Error("不同密钥的指纹应不同")
	}
}

// TestRiskConfirm_HappyPath 预览签发 → 同指纹校验通过。
func TestRiskConfirm_HappyPath(t *testing.T) {
	r, _ := newTestConfirmor(t)
	fp := r.Fingerprint("site.batch_delete", []uint{1, 2})
	token := r.Issue("site.batch_delete", fp)
	if err := r.Verify("site.batch_delete", fp, token); err != nil {
		t.Fatalf("应通过: %v", err)
	}
}

// TestRiskConfirm_NoReplay 同一令牌只能用一次。
func TestRiskConfirm_NoReplay(t *testing.T) {
	r, _ := newTestConfirmor(t)
	fp := r.Fingerprint("op", []uint{1})
	token := r.Issue("op", fp)
	if err := r.Verify("op", fp, token); err != nil {
		t.Fatal(err)
	}
	if err := r.Verify("op", fp, token); !errors.Is(err, ErrRiskTokenUsed) {
		t.Errorf("重放应报 ErrRiskTokenUsed, got %v", err)
	}
}

// TestRiskConfirm_ContentChanged 预览后集合变了：指纹对不上，拒绝执行。
// 这是「删了用户没看过的东西」的那道闸。
func TestRiskConfirm_ContentChanged(t *testing.T) {
	r, _ := newTestConfirmor(t)
	previewed := r.Fingerprint("op", []uint{1, 2})
	token := r.Issue("op", previewed)
	now := r.Fingerprint("op", []uint{1, 2, 3}) // 确认的几秒里多了一个对象
	if err := r.Verify("op", now, token); !errors.Is(err, ErrRiskFingerprint) {
		t.Errorf("内容变化应报 ErrRiskFingerprint, got %v", err)
	}
}

// TestRiskConfirm_RejectConsumesToken 被拒的尝试（指纹不符）也作废令牌：
// 不能拿同一个令牌反复试探不同内容。
func TestRiskConfirm_RejectConsumesToken(t *testing.T) {
	r, _ := newTestConfirmor(t)
	previewed := r.Fingerprint("op", []uint{1, 2})
	token := r.Issue("op", previewed)
	changed := r.Fingerprint("op", []uint{1, 2, 3})
	if err := r.Verify("op", changed, token); !errors.Is(err, ErrRiskFingerprint) {
		t.Fatalf("应报指纹不符, got %v", err)
	}
	// 内容恢复成预览时的样子：令牌也已作废。
	if err := r.Verify("op", previewed, token); !errors.Is(err, ErrRiskTokenUsed) {
		t.Errorf("被拒过的令牌不应再用, got %v", err)
	}
}

// TestRiskConfirm_ReplayReportedBeforeContent 重放时对象已被删光（集合为空）：
// 报的必须是「已使用」而不是「内容已变化」——后者会把重放掩盖成内容问题。
func TestRiskConfirm_ReplayReportedBeforeContent(t *testing.T) {
	r, _ := newTestConfirmor(t)
	previewed := r.Fingerprint("op", []uint{1, 2})
	token := r.Issue("op", previewed)
	if err := r.Verify("op", previewed, token); err != nil {
		t.Fatal(err)
	}
	empty := r.Fingerprint("op", nil) // 第一次执行已把对象删光
	if err := r.Verify("op", empty, token); !errors.Is(err, ErrRiskTokenUsed) {
		t.Errorf("重放应报 ErrRiskTokenUsed, got %v", err)
	}
}

// TestRiskConfirm_WrongOp A 操作的令牌不能拿去执行 B 操作。
func TestRiskConfirm_WrongOp(t *testing.T) {
	r, _ := newTestConfirmor(t)
	fp := r.Fingerprint("op.a", []uint{1})
	token := r.Issue("op.a", fp)
	err := r.Verify("op.b", r.Fingerprint("op.b", []uint{1}), token)
	if !errors.Is(err, ErrRiskTokenInvalid) {
		t.Errorf("跨操作应报 ErrRiskTokenInvalid, got %v", err)
	}
}

// TestRiskConfirm_Expired 令牌过期后失效。
func TestRiskConfirm_Expired(t *testing.T) {
	r, clock := newTestConfirmor(t)
	fp := r.Fingerprint("op", []uint{1})
	token := r.Issue("op", fp)
	clock.Advance(2 * time.Minute)
	if err := r.Verify("op", fp, token); !errors.Is(err, ErrRiskTokenInvalid) {
		t.Errorf("过期应报 ErrRiskTokenInvalid, got %v", err)
	}
}

// TestRiskConfirm_ReadsClockOnce 整个校验只读一次时钟。
//
// 过期判断与已用记录登记若各自读时钟，两次之间时间会前进，记录的登记时刻就晚于
// 「令牌还有效」的判断时刻——保留期的保证随之出现缺口。这里直接数读取次数。
func TestRiskConfirm_ReadsClockOnce(t *testing.T) {
	reads := 0
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	r := newRiskConfirmor([]byte("test-secret"), time.Minute, func() time.Time {
		reads++
		return now
	})
	fp := r.Fingerprint("op", []uint{1})
	if reads != 0 {
		t.Fatalf("Fingerprint 不应读时钟,读了 %d 次", reads)
	}
	token := r.Issue("op", fp)
	if reads != 1 {
		t.Fatalf("Issue 应读 1 次时钟,读了 %d 次", reads)
	}
	reads = 0
	if err := r.Verify("op", fp, token); err != nil {
		t.Fatalf("首次使用应通过: %v", err)
	}
	if reads != 1 {
		t.Errorf("Verify 读了 %d 次时钟, want 1（过期判断与已用登记须基于同一时刻）", reads)
	}
	reads = 0
	if err := r.Verify("op", fp, token); !errors.Is(err, ErrRiskTokenUsed) {
		t.Errorf("重放应报已用, got %v", err)
	}
	if reads != 1 {
		t.Errorf("重放校验读了 %d 次时钟, want 1", reads)
	}
}

// TestRiskConfirm_UsedOutlivesToken 令牌用掉之后，在它自己过期之前必须一直是「已用」。
//
// 两处比较的精度不同：过期判断用整秒（Unix()），已用回收用 Duration。若两者的
// 回收点对不齐，就会出现「已用记录被回收、令牌却还没过期」的窗口，同一令牌可重放。
// 起始时间故意带亚秒：exp 向下取整，让两个判断的过期点错开，才能测到这条边界。
func TestRiskConfirm_UsedOutlivesToken(t *testing.T) {
	const ttl = time.Minute
	// 0.9 秒起步：exp = floor(t0 + 60) = t0 + 59.1s，比 TTL 短 0.9 秒。
	clock := &fakeClock{t: time.Date(2026, 1, 1, 0, 0, 0, 900*int(time.Millisecond),
		time.UTC)}
	r := newRiskConfirmor([]byte("test-secret"), ttl, clock.Now)
	fp := r.Fingerprint("op", []uint{1})
	token := r.Issue("op", fp)
	if err := r.Verify("op", fp, token); err != nil {
		t.Fatalf("首次使用应通过: %v", err)
	}
	clock.Advance(ttl - time.Millisecond) // 整 TTL 减 1 毫秒：令牌仍有效，记录必然还在
	if err := r.Verify("op", fp, token); !errors.Is(err, ErrRiskTokenUsed) {
		t.Errorf("TTL 内重放应报已用, got %v", err)
	}
	// 整 TTL 这一刻：令牌按整秒判断仍有 0.9 秒才过期（exp 向下取整）。修复前记录
	// 在此刻已被回收，重放会成功；现在记录保留到 ttl+1s，必须仍报已用。
	clock.Advance(time.Millisecond)
	if err := r.Verify("op", fp, token); !errors.Is(err, ErrRiskTokenUsed) {
		t.Errorf("令牌未过期时重放必须报已用（记录不得先于令牌回收）, got %v", err)
	}
	// 走过保留期（ttl+1s）：此时令牌必然已过期。
	clock.Advance(time.Second + time.Millisecond)
	if err := r.Verify("op", fp, token); !errors.Is(err, ErrRiskTokenInvalid) {
		t.Errorf("过期后重放应报无效, got %v", err)
	}
}

// TestRiskConfirm_Tampered 篡改令牌（换了指纹或伪造签名）一律拒绝。
func TestRiskConfirm_Tampered(t *testing.T) {
	r, _ := newTestConfirmor(t)
	fp1 := r.Fingerprint("op", []uint{1})
	fp2 := r.Fingerprint("op", []uint{2})
	token := r.Issue("op", fp1)

	// 拿 op/fp1 的令牌，但声称当前内容是 fp2：签名仍然有效，但载荷里的指纹是 fp1。
	if err := r.Verify("op", fp2, token); !errors.Is(err, ErrRiskFingerprint) {
		t.Errorf("应报指纹不符, got %v", err)
	}
	for _, bad := range []string{"", "garbage", token[:len(token)-2] + "xx"} {
		err := r.Verify("op", fp1, bad)
		if err == nil || errors.Is(err, ErrRiskTokenUsed) {
			t.Errorf("篡改/空令牌 %q 应被拒绝, got %v", bad, err)
		}
	}
	// 另一个实例签发的令牌在本实例无效。
	other := newRiskConfirmor([]byte("another"), time.Minute, time.Now)
	foreign := other.Issue("op", fp1)
	if err := r.Verify("op", fp1, foreign); !errors.Is(err, ErrRiskTokenInvalid) {
		t.Errorf("外实例令牌应无效, got %v", err)
	}
}

// TestRiskConfirm_UsedTableSweeps 已用记录过期后回收，长期运行不增长。
func TestRiskConfirm_UsedTableSweeps(t *testing.T) {
	r, clock := newTestConfirmor(t)
	for i := 0; i < 200; i++ {
		fp := r.Fingerprint("op", []uint{uint(i)})
		if err := r.Verify("op", fp, r.Issue("op", fp)); err != nil {
			t.Fatal(err)
		}
	}
	r.mu.Lock()
	before := len(r.used)
	r.mu.Unlock()
	clock.Advance(3 * time.Minute)
	fp := r.Fingerprint("op", []uint{9999})
	if err := r.Verify("op", fp, r.Issue("op", fp)); err != nil {
		t.Fatal(err)
	}
	r.mu.Lock()
	after := len(r.used)
	r.mu.Unlock()
	if before != 200 || after != 1 {
		t.Errorf("已用表应被回收: before=%d after=%d", before, after)
	}
}
