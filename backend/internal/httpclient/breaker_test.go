// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

package httpclient

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// TestBreakerOpensAfterThreshold 验证连续失败达到阈值后开路，
// 冷却期内不再放行；成功会清零计数。
func TestBreakerOpensAfterThreshold(t *testing.T) {
	b := NewBreaker(BreakerConfig{FailThreshold: 3, OpenDuration: time.Minute})
	const host = "site.example"

	for i := 0; i < 2; i++ {
		b.Record(host, KindTransient)
		if err := b.Allow(host); err != nil {
			t.Fatalf("未达阈值不应开路（第 %d 次）：%v", i+1, err)
		}
	}
	b.Record(host, KindTransient)
	if err := b.Allow(host); !errors.Is(err, ErrCircuitOpen) {
		t.Fatalf("达到阈值应开路，got %v", err)
	}
	if st := b.State(host); !st.Open || st.Failures != 3 {
		t.Fatalf("状态应记录开路与失败次数：%+v", st)
	}

	// 成功结果清零并闭合。
	b.Record(host, KindOK)
	if err := b.Allow(host); err != nil {
		t.Fatalf("成功后应闭合，got %v", err)
	}
	if st := b.State(host); st.Open || st.Failures != 0 {
		t.Fatalf("成功后状态应清零：%+v", st)
	}
}

// TestBreakerHalfOpenProbe 验证冷却结束后放行一次试探：
// 试探失败立即重新开路，试探成功则完全闭合。
func TestBreakerHalfOpenProbe(t *testing.T) {
	b := NewBreaker(BreakerConfig{FailThreshold: 2, OpenDuration: 20 * time.Millisecond})
	const host = "h"

	b.Record(host, KindTransient)
	b.Record(host, KindTransient)
	if err := b.Allow(host); !errors.Is(err, ErrCircuitOpen) {
		t.Fatalf("应已开路，got %v", err)
	}
	time.Sleep(30 * time.Millisecond)

	// 冷却结束：放行一次试探。
	if err := b.Allow(host); err != nil {
		t.Fatalf("冷却结束应放行试探，got %v", err)
	}
	// 试探失败：立即重新开路（不必再攒满阈值）。
	b.Record(host, KindChallenged)
	if err := b.Allow(host); !errors.Is(err, ErrCircuitOpen) {
		t.Fatalf("试探失败应立即重新开路，got %v", err)
	}
}

// TestBreakerIgnoresNonSiteFailures 验证本地策略与凭证失效不计入熔断：
// 限流拒发、SSRF 拦截、登录态失效都不该让站点被冷却。
func TestBreakerIgnoresNonSiteFailures(t *testing.T) {
	b := NewBreaker(BreakerConfig{FailThreshold: 1, OpenDuration: time.Minute})
	const host = "h"

	for _, k := range []Kind{KindThrottled, KindBlocked, KindCredential} {
		b.Record(host, k)
		if err := b.Allow(host); err != nil {
			t.Fatalf("%s 不应触发熔断，got %v", k, err)
		}
		if st := b.State(host); st.Failures != 0 {
			t.Fatalf("%s 不应计入失败：%+v", k, st)
		}
	}
	// challenged / transient 才计入。
	b.Record(host, KindChallenged)
	if err := b.Allow(host); !errors.Is(err, ErrCircuitOpen) {
		t.Fatalf("被反爬拦截应计入熔断，got %v", err)
	}
}

// TestBreakerDisabledByDefault 验证零配置不熔断。
func TestBreakerDisabledByDefault(t *testing.T) {
	b := NewBreaker(BreakerConfig{})
	for i := 0; i < 10; i++ {
		b.Record("h", KindTransient)
	}
	if err := b.Allow("h"); err != nil {
		t.Fatalf("未启用熔断时应放行，got %v", err)
	}
}

// TestClassifyResponse 验证状态码到分类的映射。
func TestClassifyResponse(t *testing.T) {
	cf := &Response{StatusCode: 503, Header: http.Header{"Server": []string{"cloudflare"}}}
	cases := []struct {
		name string
		resp *Response
		want Kind
	}{
		{"ok", &Response{StatusCode: 200}, KindOK},
		{"unauthorized", &Response{StatusCode: 401}, KindCredential},
		{"forbidden", &Response{StatusCode: 403}, KindChallenged},
		{"rate-limited", &Response{StatusCode: 429}, KindChallenged},
		{"server-error", &Response{StatusCode: 502}, KindTransient},
		{"cloudflare", cf, KindChallenged},
		{"nil-response", nil, KindTransient},
	}
	for _, tc := range cases {
		if got := classifyResponse(tc.resp); got != tc.want {
			t.Errorf("%s: got %v want %v", tc.name, got, tc.want)
		}
	}
}

// TestClassifyOutcome 验证错误到分类的映射。
func TestClassifyOutcome(t *testing.T) {
	if got := classifyOutcome(nil, ErrThrottled); got != KindThrottled {
		t.Errorf("限流拒发应归为 throttled，got %v", got)
	}
	if got := classifyOutcome(nil, ErrBlocked); got != KindBlocked {
		t.Errorf("SSRF 拦截应归为 blocked，got %v", got)
	}
	if got := classifyOutcome(nil, errors.New("connection reset")); got != KindTransient {
		t.Errorf("网络错误应归为 transient，got %v", got)
	}
}

// TestDoRespectsBreaker 验证熔断生效时 Do 不发出任何网络请求。
func TestDoRespectsBreaker(t *testing.T) {
	var hits int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		w.WriteHeader(http.StatusBadGateway)
	}))
	defer srv.Close()

	c, err := New(Options{Timeout: 5 * time.Second, AllowPrivate: true})
	if err != nil {
		t.Fatal(err)
	}
	c.SetBreaker(BreakerConfig{FailThreshold: 2, OpenDuration: time.Minute})

	// 两次 5xx 触发熔断。
	for i := 0; i < 2; i++ {
		if _, err := c.Get(context.Background(), srv.URL, "", false); err != nil {
			t.Fatalf("req %d: %v", i, err)
		}
	}
	if hits != 2 {
		t.Fatalf("应有 2 次真实请求，hits=%d", hits)
	}
	if _, err := c.Get(context.Background(), srv.URL, "", false); !errors.Is(err, ErrCircuitOpen) {
		t.Fatalf("熔断期应返回 ErrCircuitOpen，got %v", err)
	}
	if hits != 2 {
		t.Fatalf("熔断期不应发出请求，hits=%d", hits)
	}
}
