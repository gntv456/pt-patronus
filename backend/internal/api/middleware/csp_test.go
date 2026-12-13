// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

package middleware

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/hxpt/ptpatronus/internal/auth"
	"github.com/hxpt/ptpatronus/internal/core/security"
)

func newCSPServer(t *testing.T) *gin.Engine {
	t.Helper()
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(CSPReportOnly())
	r.GET("/", func(c *gin.Context) { c.String(200, "<html>ok</html>") })
	r.GET("/api/v1/ping", func(c *gin.Context) { c.String(200, "pong") })
	r.POST("/api/v1/csp-report", CSPReport)
	resetCSPState()
	return r
}

// postReport 以浏览器身份发一份报告（无凭据），返回响应。
func postReport(r *gin.Engine, body string) *httptest.ResponseRecorder {
	req, _ := http.NewRequest(http.MethodPost, "/api/v1/csp-report",
		strings.NewReader(body))
	req.Header.Set("Content-Type", "application/csp-report")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func resetCSPState() {
	cspReportLimiter = NewRateLimiter(1000, 1000)
	cspSeen.mu.Lock()
	cspSeen.m = map[string]time.Time{}
	cspSeen.mu.Unlock()
}

// TestCSPReportOnly_OnlyOnHTML 只对期望 HTML 的请求下发，接口与静态资源不带。
func TestCSPReportOnly_OnlyOnHTML(t *testing.T) {
	r := newCSPServer(t)
	get := func(path, accept string) string {
		req, _ := http.NewRequest(http.MethodGet, path, nil)
		if accept != "" {
			req.Header.Set("Accept", accept)
		}
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		return w.Header().Get("Content-Security-Policy-Report-Only")
	}
	pol := get("/", "text/html,application/xhtml+xml")
	if !strings.Contains(pol, "report-uri /api/v1/csp-report") {
		t.Fatalf("HTML 响应应带 Report-Only 策略，got %q", pol)
	}
	if get("/api/v1/ping", "application/json") != "" {
		t.Error("JSON 接口不应带 CSP 头")
	}
	if get("/api/v1/ping", "") != "" {
		t.Error("无 Accept 头的请求不应带 CSP 头")
	}
}

// TestCSPReportOnly_Policy 关键指令必须收紧：外链脚本/样式、外部连接、嵌套与外提。
// WebSocket 源不在常量里——按请求的 Host 现拼，见 TestCSPWSOrigins。
func TestCSPReportOnly_Policy(t *testing.T) {
	for _, want := range []string{
		"default-src 'self'",
		"script-src 'self' 'unsafe-inline'",
		"style-src 'self' 'unsafe-inline'",
		"connect-src 'self'; font-src",
		"frame-ancestors 'self'",
		"base-uri 'self'",
		"form-action 'self'",
	} {
		if !strings.Contains(cspReportOnlyPolicy, want) {
			t.Errorf("策略缺少 %q", want)
		}
	}
	if strings.Contains(cspReportOnlyPolicy, "unsafe-eval") {
		t.Error("不应放行 unsafe-eval")
	}
	if !strings.HasPrefix(cspReportOnlyPolicy, "default-src 'self'; ") {
		t.Fatal("应以 default-src 'self' 兜底")
	}
}

// TestCSPWSOrigins WebSocket 源只放行同源主机。
//
// 回归：此前写的是裸 ws: / wss:，等于允许连任意主机的 WebSocket——外传数据的脚本
// 不会被这份策略告发，与「connect-src 只留同源」的承诺不符。
func TestCSPWSOrigins(t *testing.T) {
	// 正常主机：ws 与 wss 各一个同源地址。
	for _, host := range []string{
		"pt.example.com", "pt.example.com:8080", "192.168.1.10", "[::1]:9000",
		"nas", "my_nas.local", "xn--fsq70a.example",
	} {
		want := []string{"ws://" + host, "wss://" + host}
		if got := cspWSOrigins(host); !reflect.DeepEqual(got, want) {
			t.Errorf("cspWSOrigins(%q) = %v, want %v", host, got, want)
		}
	}
	// 形状古怪但字符安全的主机名照样接受：这里防的是注入，不做 DNS 合法性校验。
	// 按合法主机名去收紧，只会把真实部署里的地址误拒成降级策略。
	for _, odd := range []string{"trailing-.example", "example.com.", "a..b"} {
		if got := cspWSOrigins(odd); got == nil {
			t.Errorf("字符安全的主机 %q 不应被拒", odd)
		}
	}
	// Host 由客户端发送，会原样进响应头：任何能截断 CSP 指令、折断响应头，
	// 或被当成 CSP 语法的字符都不能被接受——否则客户端就能往策略里塞指令。
	for _, bad := range []string{
		"", " ", "evil.example; script-src *", "evil.example\r\nX-Injected: 1",
		`evil.example"`, "evil.example<script>", "a b", "pt.example.com;report-uri",
		"pt.example.com/", "user@evil.example", "evil.example?x=1", "exa mple.com",
		"evil.example#f", "evil.example,x", `evil.example\x`, "evil.example'y",
		"[fe80::1%eth0]", "evil.example=x", "evil.example+x", "evil.example&x",
		"evil.example*", "evil.example{x}", "evil.example(x)", "evil.example|y",
	} {
		if got := cspWSOrigins(bad); got != nil {
			t.Errorf("cspWSOrigins(%q) 应返回 nil, got %v", bad, got)
		}
	}
}

// TestCSPPolicyFor_ConnectSrc 组装结果：正常 Host 带同源 ws 源且不带裸 ws:；
// 不可信 Host 降级为没有 WebSocket 源，其余指令不变。
func TestCSPPolicyFor_ConnectSrc(t *testing.T) {
	good := cspPolicyFor("pt.example.com:8080")
	wantSrc := "connect-src 'self' ws://pt.example.com:8080 " +
		"wss://pt.example.com:8080; "
	if !strings.Contains(good, wantSrc) {
		t.Errorf("应带同源 WebSocket 源, got %q", good)
	}
	if strings.Contains(good, " ws: ") || strings.Contains(good, " wss: ") {
		t.Errorf("不应放行任意主机的 WebSocket, got %q", good)
	}
	for _, bad := range []string{
		"", "evil.example; script-src *", "evil.example\r\nX-Injected: 1",
	} {
		pol := cspPolicyFor(bad)
		if pol != cspReportOnlyPolicy {
			t.Errorf("不可信 Host %q 应降级为无 ws 源的策略, got %q", bad, pol)
		}
	}
	if strings.Contains(cspReportOnlyPolicy, "ws://") ||
		strings.Contains(cspReportOnlyPolicy, "wss://") {
		t.Error("降级策略不应含任何 WebSocket 源")
	}
	// 降级策略里不含不可信输入的任何片段。
	for _, frag := range []string{"evil.example", "script-src *", "X-Injected"} {
		if strings.Contains(cspReportOnlyPolicy, frag) {
			t.Errorf("降级策略不应含 %q", frag)
		}
	}
	// 两种形态只差 WebSocket 源：其余指令逐条一致。
	both := []string{
		"default-src 'self'", "frame-ancestors 'self'", "base-uri 'self'",
	}
	for _, want := range both {
		if !strings.Contains(cspReportOnlyPolicy, want) ||
			!strings.Contains(good, want) {
			t.Errorf("两种形态都应含 %q", want)
		}
	}
}

// TestCSPReportOnly_UsesRequestHost 中间件按请求的 Host 拼同源 WebSocket 源，
// 且恶意 Host 不会进入响应头。
func TestCSPReportOnly_UsesRequestHost(t *testing.T) {
	r := newCSPServer(t)
	get := func(host string) string {
		req, _ := http.NewRequest(http.MethodGet, "/", nil)
		req.Host = host
		req.Header.Set("Accept", "text/html")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		return w.Header().Get("Content-Security-Policy-Report-Only")
	}
	wantSrc := "connect-src 'self' ws://pt.example.com wss://pt.example.com;"
	if pol := get("pt.example.com"); !strings.Contains(pol, wantSrc) {
		t.Errorf("应按请求 Host 给同源 ws 源, got %q", pol)
	}
	const evil = "evil.example; script-src *"
	if pol := get(evil); strings.Contains(pol, "evil.example") ||
		strings.Contains(pol, "ws://") {
		t.Errorf("恶意 Host 不应进入 CSP 头, got %q", pol)
	}
	// 响应头本身没被折断/注入。
	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/", nil)
	req.Host = "evil.example\r\nX-Injected: 1"
	req.Header.Set("Accept", "text/html")
	r.ServeHTTP(w, req)
	if w.Header().Get("X-Injected") != "" {
		t.Error("恶意 Host 折断了响应头")
	}
}

// TestCSPReport_LogsAndNoContent 合法报告落日志并返回 204。
func TestCSPReport_LogsAndNoContent(t *testing.T) {
	r := newCSPServer(t)
	buf := captureLogs(t)
	// 带查询串的地址：日志里必须去掉查询串（可能含凭据）。
	body := cspReport("script-src", "https://evil.example/a.js?k=1")
	w := postReport(r, body)
	if w.Code != http.StatusNoContent {
		t.Fatalf("应 204，got %d body=%s", w.Code, w.Body.String())
	}
	out := buf.String()
	if !strings.Contains(out, "CSP violation") {
		t.Fatalf("应落 SECURITY 日志，got %q", out)
	}
	if strings.Contains(out, "k=1") {
		t.Errorf("日志不应回显查询串（可能带凭据），got %q", out)
	}
	if !strings.Contains(out, "https://evil.example/a.js") {
		t.Errorf("日志应包含被拦地址（去掉查询串），got %q", out)
	}
}

// TestCSPReport_Dedupes 同一 IP + 同一违规在窗口内只记一条。
func TestCSPReport_Dedupes(t *testing.T) {
	r := newCSPServer(t)
	buf := captureLogs(t)
	body := cspReport("img-src", "https://a.example/x.png")
	for i := 0; i < 3; i++ {
		if w := postReport(r, body); w.Code != http.StatusNoContent {
			t.Fatalf("第 %d 次应 204，got %d", i+1, w.Code)
		}
	}
	if n := strings.Count(buf.String(), "CSP violation"); n != 1 {
		t.Errorf("重复报告应只记 1 条，got %d", n)
	}
	// 不同违规内容照常记录。
	postReport(r, cspReport("img-src", "https://b.example/y.png"))
	if n := strings.Count(buf.String(), "CSP violation"); n != 2 {
		t.Errorf("不同违规应各记一条，got %d", n)
	}
}

// TestCSPReport_RejectsBadInput 非 JSON 与超限报告被拒。
func TestCSPReport_RejectsBadInput(t *testing.T) {
	r := newCSPServer(t)
	send := func(body string) int { return postReport(r, body).Code }
	if code := send("not json"); code != http.StatusBadRequest {
		t.Errorf("非 JSON 应 400，got %d", code)
	}
	huge := `{"x":"` + strings.Repeat("a", MaxCSPReportBytes+10) + `"}`
	if code := send(huge); code != http.StatusBadRequest {
		t.Errorf("超限应 400，got %d", code)
	}
	// 合法 JSON 对象：204。
	if code := send(cspReport("img-src", "")); code != http.StatusNoContent {
		t.Errorf("合法报告应 204，got %d", code)
	}
}

// captureLogs 把全局日志接到缓冲区，测试结束后还原。
func captureLogs(t *testing.T) *strings.Builder {
	t.Helper()
	var buf strings.Builder
	prev := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&buf, nil)))
	t.Cleanup(func() { slog.SetDefault(prev) })
	return &buf
}

// TestCSPReport_RateLimited 单个 IP 超出上报频率后不再处理（仍返回 204，
// 不向探测者泄露限流细节）。
func TestCSPReport_RateLimited(t *testing.T) {
	r := newCSPServer(t)
	buf := captureLogs(t)
	cspReportLimiter = NewRateLimiter(0.001, 2) // 突发 2，之后几乎不恢复
	codes := map[int]int{}
	for i := 0; i < 5; i++ {
		uri := "https://c.example/" + string(rune('a'+i)) + ".png"
		codes[postReport(r, cspReport("img-src", uri)).Code]++
	}
	if codes[http.StatusNoContent] != 5 {
		t.Errorf("被限流的请求也应 204，got %v", codes)
	}
	// 突发 2 次各记一条；其余 3 次被限流，不应再有日志。
	if n := strings.Count(buf.String(), "CSP violation"); n != 2 {
		t.Errorf("超出突发的报告不应落日志，记了 %d 条", n)
	}
}

func TestCSPReportHelper_Truncate(t *testing.T) {
	cases := map[string]string{
		"https://a.example/p?token=x": "https://a.example/p",
		"":                            "",
	}
	for in, want := range cases {
		if got := truncateCSP(in); got != want {
			t.Errorf("truncateCSP(%q)=%q want %q", in, got, want)
		}
	}
	long := "https://a.example/" + strings.Repeat("p", 200)
	if got := truncateCSP(long); len(got) != 120 {
		t.Errorf("应限长 120，got %d", len(got))
	}
}

// TestCSPReport_PassesGlobalAuth 端到端：按生产的中间件顺序（全局 JWTAuth → 全局
// 限流 → 端点）装配。浏览器发报告不带任何凭据，必须能穿过全局中间件到达端点。
func TestCSPReport_PassesGlobalAuth(t *testing.T) {
	gin.SetMode(gin.TestMode)
	tv := auth.NewTokenVersionCache(nil, time.Minute)
	j := security.NewJWT("csp-test-secret", 60)
	r := gin.New()
	r.Use(JWTAuth(j, "", tv))
	r.Use(NewRateLimiter(1000, 1000).Middleware())
	r.Use(SecurityHeaders())
	r.Use(CSPReportOnly())
	api := r.Group("/api/v1")
	api.POST("/csp-report", CSPReport)
	resetCSPState()
	captureLogs(t)

	// 浏览器发出的报告：Content-Type 为 csp-report，无 cookie、无 Authorization。
	const body = `{"violated-directive":"connect-src",` +
		`"blocked-uri":"https://evil.example"}`
	if w := postReport(r, body); w.Code != http.StatusNoContent {
		t.Fatalf("不带凭据的报告应 204，got %d body=%s", w.Code, w.Body.String())
	}
}

// cspReport 拼一份最小报告。
func cspReport(directive, uri string) string {
	b, _ := json.Marshal(map[string]string{
		"violated-directive": directive, "blocked-uri": uri,
	})
	return string(b)
}
