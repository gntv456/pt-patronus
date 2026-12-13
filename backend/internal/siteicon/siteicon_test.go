// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

package siteicon

import (
	"context"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/hxpt/ptpatronus/internal/httpclient"
)

// fakeFetcher 按路径返回预设响应，并统计代取次数。
type fakeFetcher struct {
	mu    sync.Mutex
	hits  map[string]int
	total int32
	route map[string]func() *httpclient.Response
}

func (f *fakeFetcher) Get(
	_ context.Context, rawURL, _ string, _ bool,
) (*httpclient.Response, error) {
	atomic.AddInt32(&f.total, 1)
	f.mu.Lock()
	f.hits[rawURL]++
	fn := f.route[rawURL]
	f.mu.Unlock()
	if fn == nil {
		return nil, errors.New("connection refused")
	}
	return fn(), nil
}

func okResp(ctype string, body []byte) func() *httpclient.Response {
	return func() *httpclient.Response {
		return &httpclient.Response{StatusCode: 200,
			Header: http.Header{"Content-Type": []string{ctype}}, Body: body}
	}
}

func statusResp(code int) func() *httpclient.Response {
	return func() *httpclient.Response {
		return &httpclient.Response{StatusCode: code,
			Header: http.Header{"Content-Type": {"text/html"}}, Body: []byte("x")}
	}
}

// serve 给一个 URL 登记一个成功的响应（测试字面量太长，抽成短调用）。
func serve(f *fakeFetcher, rawURL, ctype string, body ...byte) {
	f.route[rawURL] = okResp(ctype, body)
}

func newTestService(t *testing.T) (*Service, *fakeFetcher, string) {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "icons")
	f := &fakeFetcher{
		hits:  map[string]int{},
		route: map[string]func() *httpclient.Response{},
	}
	s, err := New(dir, f)
	if err != nil {
		t.Fatal(err)
	}
	return s, f, dir
}

// 第一个候选可用就直接返回，不再试后面的。
func TestGet_FirstCandidateWins(t *testing.T) {
	s, f, _ := newTestService(t)
	serve(f, "https://a.example/favicon.ico", "image/x-icon", 1, 2, 3)
	f.route["https://a.example/favicon.png"] = okResp("image/png", []byte{9})

	r, err := s.Get(context.Background(), 1, []string{
		"https://a.example/favicon.ico", "https://a.example/favicon.png"})
	if err != nil {
		t.Fatal(err)
	}
	if r.Ctype != "image/x-icon" || len(r.Data) != 3 {
		t.Errorf("got %+v", r)
	}
	if f.hits["https://a.example/favicon.png"] != 0 {
		t.Error("第一个可用后不应再试后面的候选")
	}
}

// 前面的候选不可用（连接失败 / 404 / 软 404 回 HTML）时依次回退。
func TestGet_FallsBackThroughCandidates(t *testing.T) {
	s, f, _ := newTestService(t)
	f.route["https://a.example/favicon.png"] = statusResp(404)
	// 软 404：状态 200 但回的是网页，不是图标。
	serve(f, "https://a.example/favicon.png", "text/html", 60)
	serve(f, "https://a.example/favicon.ico", "image/png", 7)

	r, err := s.Get(context.Background(), 1, []string{
		"https://a.example/missing.ico", // 没有路由 = 连接失败
		"https://a.example/favicon.png", // 软 404
		"https://a.example/favicon.ico",
	})
	if err != nil || len(r.Data) != 1 || r.Data[0] != 7 {
		t.Fatalf("应回退到第三个候选, got %+v err=%v", r, err)
	}
}

// 所有候选都不可用 → ErrNotFound，并写入负缓存：过期前不再发请求。
func TestGet_NegativeCache(t *testing.T) {
	s, f, _ := newTestService(t)
	cands := []string{"https://a.example/favicon.ico"}
	for i := 0; i < 3; i++ {
		_, err := s.Get(context.Background(), 2, cands)
		if !errors.Is(err, ErrNotFound) {
			t.Fatalf("应报 ErrNotFound, got %v", err)
		}
	}
	if n := atomic.LoadInt32(&f.total); n != 1 {
		t.Errorf("负缓存生效时应只代取 1 次, got %d", n)
	}
	s.mu.Lock()
	s.now = func() time.Time { return time.Now().Add(NegativeTTL + time.Minute) }
	s.mu.Unlock()
	_, _ = s.Get(context.Background(), 2, cands)
	if n := atomic.LoadInt32(&f.total); n != 2 {
		t.Errorf("负缓存过期后应重试, got %d", n)
	}
}

// 命中缓存后不再发请求；缓存过期后重新代取。
func TestGet_CacheHitAndExpiry(t *testing.T) {
	s, f, _ := newTestService(t)
	cands := []string{"https://a.example/favicon.ico"}
	f.route[cands[0]] = okResp("image/x-icon", []byte{1})
	for i := 0; i < 5; i++ {
		if _, err := s.Get(context.Background(), 3, cands); err != nil {
			t.Fatal(err)
		}
	}
	if n := atomic.LoadInt32(&f.total); n != 1 {
		t.Errorf("命中缓存应只代取 1 次, got %d", n)
	}
	s.mu.Lock()
	base := s.now()
	s.now = func() time.Time { return base.Add(CacheTTL + time.Minute) }
	s.mu.Unlock()
	if _, err := s.Get(context.Background(), 3, cands); err != nil {
		t.Fatal(err)
	}
	if n := atomic.LoadInt32(&f.total); n != 2 {
		t.Errorf("缓存过期后应重新代取, got %d", n)
	}
}

// 磁盘缓存跨「重启」有效：新建的 Service（内存为空）直接读盘，不发请求。
func TestGet_DiskCacheSurvivesRestart(t *testing.T) {
	s, f, dir := newTestService(t)
	cands := []string{"https://a.example/favicon.ico"}
	f.route[cands[0]] = okResp("image/png", []byte{3, 4, 5})
	if _, err := s.Get(context.Background(), 4, cands); err != nil {
		t.Fatal(err)
	}
	s2, err := New(dir, f) // 模拟重启：内存缓存为空
	if err != nil {
		t.Fatal(err)
	}
	r, err := s2.Get(context.Background(), 4, cands)
	if err != nil || r.Ctype != "image/png" || len(r.Data) != 3 {
		t.Fatalf("应从磁盘缓存读到, got %+v err=%v", r, err)
	}
	if n := atomic.LoadInt32(&f.total); n != 1 {
		t.Errorf("读盘命中不应发请求, got %d", n)
	}
}

// 超过体积上限的图标被拒绝，并继续尝试后面的候选。
func TestGet_TooLargeRejected(t *testing.T) {
	s, f, _ := newTestService(t)
	serve(f, "https://a.example/big.ico", "image/x-icon",
		make([]byte, MaxBytes+1)...)
	serve(f, "https://a.example/small.ico", "image/x-icon", 1)
	r, err := s.Get(context.Background(), 5, []string{
		"https://a.example/big.ico", "https://a.example/small.ico"})
	if err != nil || len(r.Data) != 1 {
		t.Fatalf("应跳过超限的、用后面的候选, got %+v err=%v", r, err)
	}
}

// 非 http(s) 候选直接跳过，不交给 fetcher。
func TestGet_SkipsNonHTTP(t *testing.T) {
	s, f, _ := newTestService(t)
	bad := []string{"javascript:alert(1)", "file:///etc/passwd", ""}
	_, err := s.Get(context.Background(), 6, bad)
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("应报 ErrNotFound, got %v", err)
	}
	if n := atomic.LoadInt32(&f.total); n != 0 {
		t.Errorf("不应发起任何请求, got %d", n)
	}
}

// 同一站点的并发请求只代取一次。
func TestGet_ConcurrentSingleFlight(t *testing.T) {
	s, f, _ := newTestService(t)
	release := make(chan struct{})
	f.route["https://a.example/favicon.ico"] = func() *httpclient.Response {
		<-release
		return &httpclient.Response{StatusCode: 200,
			Header: http.Header{"Content-Type": {"image/x-icon"}}, Body: []byte{1}}
	}
	const n = 20
	var wg sync.WaitGroup
	errs := make([]error, n)
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			_, errs[i] = s.Get(context.Background(), 7,
				[]string{"https://a.example/favicon.ico"})
		}(i)
	}
	time.Sleep(50 * time.Millisecond) // 让并发请求都堆在 inflight 上
	close(release)
	wg.Wait()
	for i, e := range errs {
		if e != nil {
			t.Errorf("第 %d 个请求失败: %v", i, e)
		}
	}
	if got := atomic.LoadInt32(&f.total); got != 1 {
		t.Errorf("并发请求应只代取 1 次, got %d", got)
	}
}

// fetcher 未配置时报错而不是 panic。
func TestGet_NoFetcher(t *testing.T) {
	s, _ := New("", nil)
	cands := []string{"https://a.example/favicon.ico"}
	if _, err := s.Get(context.Background(), 1, cands); err == nil {
		t.Error("未配置 fetcher 应报错")
	}
}

// 目录不可写时不崩：降级为只用内存缓存。
func TestNew_UnwritableDir(t *testing.T) {
	blocker := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(blocker, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := New(filepath.Join(blocker, "icons"), nil); err == nil {
		t.Error("不可写的目录应报错")
	}
}

// 候选推导：只用站点自己的地址，不带第三方；base 与 origin 相同时去重。
func TestCandidates(t *testing.T) {
	c := Candidates("https://pt.example.com/torrents")
	want := []string{
		"https://pt.example.com/torrents/favicon.ico",
		"https://pt.example.com/favicon.ico",
		"https://pt.example.com/torrents/favicon.png",
		"https://pt.example.com/favicon.png",
		"https://pt.example.com/torrents/apple-touch-icon.png",
		"https://pt.example.com/apple-touch-icon.png",
	}
	if len(c) != len(want) {
		t.Fatalf("候选数: got %d want %d\n%v", len(c), len(want), c)
	}
	for i := range want {
		if c[i] != want[i] {
			t.Errorf("候选[%d]: got %s want %s", i, c[i], want[i])
		}
	}
	for _, x := range c {
		if strings.Contains(x, "duckduckgo") || strings.Contains(x, "google") {
			t.Errorf("不应包含第三方解析服务: %s", x)
		}
	}

	root := Candidates("https://pt.example.com")
	if len(root) != 3 { // base == origin，去重后每个位置只留一个
		t.Errorf("根路径应去重为 3 个候选, got %d: %v", len(root), root)
	}
	for _, bad := range []string{"", "not a url", "ftp://x", "javascript:x"} {
		if got := Candidates(bad); got != nil {
			t.Errorf("非法地址 %q 应返回 nil, got %v", bad, got)
		}
	}
}

// TestCandidates_StripsUnusableParts 回归：地址里的查询串、片段、内嵌凭据不进候选。
//
// 拼在路径后面会造出永远取不到的地址（/x?y=a + /favicon.ico），结果是静默 404
// 加 30 分钟负缓存；凭据则不该随图标请求外发。
func TestCandidates_StripsUnusableParts(t *testing.T) {
	cases := []struct{ name, base, wantFirst string }{
		{"查询串", "https://pt.example.com/x?y=http://169.254.169.254/",
			"https://pt.example.com/x/favicon.ico"},
		{"片段", "https://pt.example.com/x#frag",
			"https://pt.example.com/x/favicon.ico"},
		{"内嵌凭据", "https://user:pass@pt.example.com/x",
			"https://pt.example.com/x/favicon.ico"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := Candidates(c.base)
			if len(got) == 0 || got[0] != c.wantFirst {
				t.Fatalf("首选候选: got %v, want 首个为 %s", got, c.wantFirst)
			}
			for _, x := range got {
				// 每个候选都必须仍落在该站点自己的 origin 下。
				if !strings.HasPrefix(x, "https://pt.example.com/") {
					t.Errorf("候选越出站点 origin: %s", x)
				}
				if strings.Contains(x, "?") || strings.Contains(x, "#") ||
					strings.Contains(x, "user:pass") {
					t.Errorf("候选残留查询串/片段/凭据: %s", x)
				}
			}
		})
	}
}
