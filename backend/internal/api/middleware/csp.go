// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

package middleware

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/hxpt/ptpatronus/internal/api/errcode"
)

// CSPReportOnlyPolicy 是以 Report-Only 模式下发的 Content-Security-Policy。
//
// 只上报、不拦截：浏览器把违规报告发到 /api/v1/csp-report，页面照常工作。
// 这样既能拿到「线上到底有哪些行为越界」的真实数据，又不会因为策略写错把
// UI 打坏——后者是此前一直没上 CSP 的原因（SPA + element-plus 大量内联样式）。
//
// 各指令的取舍：
//   - script-src / style-src 带 'unsafe-inline'：index.html 的 SW 注册脚本与
//     组件的 :style 绑定都是内联的，Report-Only 阶段放行，否则每次加载都报，
//     真正的信号会被淹没。这两条指令的价值在于**禁止任意外链脚本与样式表**。
//   - img-src 放开 http/https：站点图标与海报来自任意外站，无法枚举。
//   - connect-src 只留同源：前端不直连任何外部接口（外部服务都经后端代理），
//     一旦有代码想把数据发往外站，这里就会报出来。WebSocket 源按请求的 Host 现拼
//     （见 cspWSOrigins）——不能写死 ws: / wss:，那等于放行任意主机的 WebSocket，
//     外传数据的脚本不会被告发；也不能只留 'self'，部分浏览器不把它解析到 ws 协议。
//   - frame-ancestors / base-uri / form-action 收到 'self'：防嵌套点击劫持、
//     防 <base> 改写相对地址、防表单外提。
//
// 注意：Report-Only 下 frame-ancestors 不生效（浏览器只认强制模式的那份），
// 嵌套防护仍由同中间件下发的 X-Frame-Options: SAMEORIGIN 承担。
const cspBasePolicy = "default-src 'self'; " +
	"script-src 'self' 'unsafe-inline'; " +
	"style-src 'self' 'unsafe-inline'; " +
	"img-src 'self' data: blob: http: https:; " +
	"connect-src 'self'"

// cspRestPolicy connect-src 之后的其余指令。
const cspRestPolicy = "; " +
	"font-src 'self' data:; " +
	"media-src 'self' blob:; " +
	"worker-src 'self' blob:; " +
	"frame-ancestors 'self'; " +
	"base-uri 'self'; " +
	"form-action 'self'"

// cspReportOnlyPolicy 不带 WebSocket 源的策略：拿不到可信 Host 时的降级形态。
const cspReportOnlyPolicy = cspBasePolicy + cspRestPolicy

// cspHostRe 可以原样放进 CSP 头的 Host：纯字符白名单。
//
// 这里守的性质只有一个——Host 的字符不会截断 CSP 指令（分号、空白）、不会折断
// 响应头（换行）、不会被当成 CSP 语法（引号、尖括号、通配符等）。字母数字、点、
// 连字符、下划线、冒号与方括号够覆盖域名、IPv4、IPv6 与端口。
//
// 刻意不校验「是不是合法主机名」：形状古怪但字符安全的地址（trailing-.example、
// 带尾点的 FQDN）放进去无害；按 DNS 规则收紧反而会把真实部署里的地址误拒成降级策略。
var cspHostRe = regexp.MustCompile(`^[A-Za-z0-9._:\[\]-]+$`)

// cspWSOrigins 按请求的 Host 给出同源的 WebSocket 源（ws 与 wss 各一）。
//
// Host 头由客户端发送，会原样进入响应头，所以字符不在白名单里的一律返回 nil——
// 此时策略里没有任何 WebSocket 源，宁可在部分浏览器上多报几条同源 WS 的违规，
// 也不能让客户端控制 CSP 头的内容。
func cspWSOrigins(host string) []string {
	if !cspHostRe.MatchString(host) {
		return nil
	}
	return []string{"ws://" + host, "wss://" + host}
}

// cspPolicyFor 组装下发给本次请求的策略：可信 Host 则带同源 WebSocket 源，否则降级。
func cspPolicyFor(host string) string {
	ws := cspWSOrigins(host)
	if len(ws) == 0 {
		return cspReportOnlyPolicy
	}
	return cspBasePolicy + " " + strings.Join(ws, " ") + cspRestPolicy
}

// MaxCSPReportBytes 单份报告的体积上限。浏览器生成的报告通常几百字节，
// 超出的一律丢弃——上报端点公开可达，不能让它变成放大入口。
const MaxCSPReportBytes = 4 << 10

// cspReportLimiter 限制单个 IP 的上报频率：策略写错时每个请求都会触发一条报告，
// 不限速的话日志会被刷满，还会把真正的异常挤掉。
var cspReportLimiter = NewRateLimiter(2, 10)

// cspSeen 对重复报告去重：同一 IP + 同一违规内容在窗口内只记一条。
//
// 表的键含 IP 与被拦地址，总量 = IP 数 × 单 IP 窗口内条数。它不会无限增长的前提是
// 客户端 IP 不可伪造（router 的 SetTrustedProxies）；若放开可信代理，这里与
// cspReportLimiter 的桶表都要重新评估上限。
var cspSeen = struct {
	mu sync.Mutex
	m  map[string]time.Time
}{m: map[string]time.Time{}}

// CSPReportOnly 下发 Content-Security-Policy-Report-Only。只对 HTML 文档下发：
// 给 JS/图片/JSON 响应带 CSP 头没有意义，还会让每次报告的 document-uri 变得难读。
func CSPReportOnly() gin.HandlerFunc {
	return func(c *gin.Context) {
		if wantsHTML(c) {
			policy := cspPolicyFor(c.Request.Host) + "; report-uri /api/v1/csp-report"
			c.Header("Content-Security-Policy-Report-Only", policy)
		}
		c.Next()
	}
}

// wantsHTML 报告本次请求是否期望拿到 HTML 文档。
func wantsHTML(c *gin.Context) bool {
	if c.Request.Method != http.MethodGet && c.Request.Method != http.MethodHead {
		return false
	}
	return strings.Contains(c.GetHeader("Accept"), "text/html")
}

// CSPReport 接收浏览器发来的违规报告，落 SECURITY 日志。
//
// 只记元信息、不回显内容：报告里带 blocked-uri / source-file 等字段，可能含
// 用户数据（例如带 token 的图片地址），写进日志就成了泄露通道。
func CSPReport(c *gin.Context) {
	ip := c.ClientIP()
	if !cspReportLimiter.Allow(ip) {
		c.Status(http.StatusNoContent)
		return
	}
	body, err := readCSPBody(c)
	if err != nil {
		errcode.Respond(c, errcode.InvalidInput)
		return
	}
	fields := summarizeCSP(body)
	if key := cspDedupeKey(ip, body); !cspFirstSeen(key) {
		c.Status(http.StatusNoContent)
		return
	}
	slog.Warn("SECURITY: CSP violation (report-only)", fields...)
	c.Status(http.StatusNoContent)
}

func readCSPBody(c *gin.Context) (map[string]any, error) {
	raw, err := io.ReadAll(io.LimitReader(c.Request.Body, MaxCSPReportBytes+1))
	if err != nil {
		return nil, err
	}
	if len(raw) > MaxCSPReportBytes {
		return nil, errCSPTooLarge
	}
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		return nil, err
	}
	return m, nil
}

var errCSPTooLarge = errors.New("csp report too large")

// summarizeCSP 把报告压成几条定长的日志字段。
func summarizeCSP(body map[string]any) []any {
	str := func(k string) string {
		s, _ := body[k].(string)
		if len(s) > 200 {
			s = s[:200]
		}
		return s
	}
	return []any{
		slog.String("directive", str("violated-directive")),
		slog.String("uri", truncateCSP(str("blocked-uri"))),
		slog.String("document", truncateCSP(str("document-uri"))),
	}
}

// truncateCSP 去掉可能带凭据的查询串并限长。
func truncateCSP(s string) string {
	if i := strings.IndexByte(s, '?'); i >= 0 {
		s = s[:i]
	}
	if len(s) > 120 {
		s = s[:120]
	}
	return s
}

// cspDedupeKey 用「IP + 违规指令 + 被拦地址」做去重键；不依赖时间戳类的易变字段。
func cspDedupeKey(ip string, body map[string]any) string {
	str := func(k string) string {
		s, _ := body[k].(string)
		return s
	}
	return ip + "|" + str("violated-directive") + "|" + str("blocked-uri")
}

// cspFirstSeen 报告该键是否首次出现（或距上次出现已超过窗口）。
func cspFirstSeen(key string) bool {
	cspSeen.mu.Lock()
	defer cspSeen.mu.Unlock()
	now := time.Now()
	last, ok := cspSeen.m[key]
	if ok && now.Sub(last) < cspDedupeWindow {
		return false
	}
	cspSeen.m[key] = now
	// 顺手回收过期键，避免长期运行后无限增长。
	for k, t := range cspSeen.m {
		if now.Sub(t) >= cspDedupeWindow {
			delete(cspSeen.m, k)
		}
	}
	return true
}

// cspDedupeWindow 重复报告的去重窗口。
const cspDedupeWindow = 10 * time.Minute
