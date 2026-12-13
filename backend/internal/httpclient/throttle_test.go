// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

package httpclient

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"
)

// TestSetHostIntervalThrottle 验证 per-host 最小间隔限流：同 host 第二次请求被推迟，
// 不同 host 不受影响；interval=0 清除限流。
func TestSetHostIntervalThrottle(t *testing.T) {
	var hits int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		w.WriteHeader(200)
	}))
	defer srv.Close()

	c, err := New(Options{Timeout: 5 * time.Second, AllowPrivate: true})
	if err != nil {
		t.Fatal(err)
	}
	host := srv.URL // http://127.0.0.1:port
	c.SetHostInterval(host, 300*time.Millisecond)

	start := time.Now()
	for i := 0; i < 3; i++ {
		if _, err := c.Get(context.Background(), host, "", false); err != nil {
			t.Fatalf("req %d: %v", i, err)
		}
	}
	el := time.Since(start)
	// 3 次请求至少等待 2×300ms。
	if el < 600*time.Millisecond {
		t.Fatalf("3 次请求耗时 %v，限流未生效（应 ≥600ms）", el)
	}

	// 清除限流后应立即完成。
	c.SetHostInterval(host, 0)
	start = time.Now()
	for i := 0; i < 3; i++ {
		if _, err := c.Get(context.Background(), host, "", false); err != nil {
			t.Fatalf("unthrottled req %d: %v", i, err)
		}
	}
	if el2 := time.Since(start); el2 > 100*time.Millisecond {
		t.Fatalf("清除限流后仍慢：%v", el2)
	}
}

// spyGate 记录预约与归还，用于验证拒发/取消路径是否把槽位还回去。
type spyGate struct {
	mu       sync.Mutex
	reserved []time.Time
	released []time.Time
}

func (g *spyGate) Reserve(_ context.Context, _ string, interval time.Duration,
) (time.Time, error) {
	if interval <= 0 {
		return time.Time{}, nil
	}
	slot := time.Now().Add(interval) // 永远排在队尾，模拟站点持续被占
	g.mu.Lock()
	defer g.mu.Unlock()
	g.reserved = append(g.reserved, slot)
	return slot, nil
}

func (g *spyGate) Release(_ context.Context, _ string, slot time.Time) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.released = append(g.released, slot)
}

func (g *spyGate) releaseCount() int {
	g.mu.Lock()
	defer g.mu.Unlock()
	return len(g.released)
}

// TestThrottleRejectsWhenQueueTooLong 验证排队超过上限时拒发：
// 不发出任何网络请求，且把预约到的槽位归还（否则后续请求白排一轮）。
func TestThrottleRejectsWhenQueueTooLong(t *testing.T) {
	var hits int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		w.WriteHeader(200)
	}))
	defer srv.Close()

	c, err := New(Options{Timeout: 5 * time.Second, AllowPrivate: true})
	if err != nil {
		t.Fatal(err)
	}
	g := &spyGate{}
	c.SetHostGate(g)
	c.SetHostInterval(srv.URL, time.Minute)
	c.SetMaxThrottleWait(10 * time.Millisecond)

	_, err = c.Get(context.Background(), srv.URL, "", false)
	if !errors.Is(err, ErrThrottled) {
		t.Fatalf("排队超限应拒发 ErrThrottled，got %v", err)
	}
	if hits != 0 {
		t.Fatalf("拒发时不应发出任何请求，hits=%d", hits)
	}
	if n := g.releaseCount(); n != 1 {
		t.Fatalf("拒发应归还槽位，released=%d", n)
	}
}

// TestThrottleReleasesSlotOnCancel 验证排队期间 ctx 取消时归还槽位并返回 ctx 错误。
func TestThrottleReleasesSlotOnCancel(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(200)
	}))
	defer srv.Close()

	c, err := New(Options{Timeout: 5 * time.Second, AllowPrivate: true})
	if err != nil {
		t.Fatal(err)
	}
	g := &spyGate{}
	c.SetHostGate(g)
	c.SetHostInterval(srv.URL, time.Minute) // 不设上限：只能靠 ctx 结束排队

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	if _, err := c.Get(ctx, srv.URL, "", false); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("排队被取消应返回 ctx 错误，got %v", err)
	}
	if n := g.releaseCount(); n != 1 {
		t.Fatalf("取消应归还槽位，released=%d", n)
	}
}

// TestSetHostGateNilRestoresMemory 验证注入 nil 后退回内存实现，限流仍生效。
func TestSetHostGateNilRestoresMemory(t *testing.T) {
	c, err := New(Options{Timeout: time.Second, AllowPrivate: true})
	if err != nil {
		t.Fatal(err)
	}
	c.SetHostGate(&spyGate{})
	c.SetHostGate(nil)
	host := "example.invalid"
	c.SetHostInterval(host, 50*time.Millisecond)

	start := time.Now()
	slot1, err := c.gate.Reserve(context.Background(), host, 50*time.Millisecond)
	if err != nil || slot1.IsZero() {
		t.Fatalf("内存 gate 应正常预约：slot=%v err=%v", slot1, err)
	}
	slot2, _ := c.gate.Reserve(context.Background(), host, 50*time.Millisecond)
	if !slot2.After(slot1) {
		t.Fatalf("内存 gate 应排队：s1=%v s2=%v", slot1, slot2)
	}
	if el := time.Since(start); el > 50*time.Millisecond {
		t.Fatalf("预约本身不应阻塞：%v", el)
	}
}
