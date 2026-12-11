// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

package v1

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"time"

	"github.com/hxpt/ptpatronus/internal/httpclient"
)

// mediaClient 反代媒体图片用的 HTTP 客户端：用 uTLS 伪装 Chrome 的 ClientHello，
// 绕过豆瓣图片 CDN（*.doubanio.com）按 TLS 指纹（JA3）的反爬——标准 net/http 会被
// 返回一段反爬 JS 挑战页（HTTP 200 + text/html），拿不到真图。
//
// ALPN 仅 http/1.1：net/http 不能在自管 TLS 连接上说 h2，故强制 H1（豆瓣图走 H1 正常）。
// SSRF 防护：拨号前解析 host → IP，校验公网后直连该 IP（复用 httpclient.IsPublicIP），
// 消除「Image 的 hostname 白名单校验」与「实际拨号」之间的 DNS 重绑定窗口。
//
// DialTLSContext 只覆盖 https；Image handler 也放行 http（少数 CDN 不支持 TLS），
// 必须另配 DialContext 做同一套公网校验——否则 http 上游绕过 IP 校验直拨内网
// （回归：media.go 允许 http 后 ssrf 校验在 http 路径失效）。
var mediaClient = newMediaClient(false, false)

func newMediaClient(allowPrivate, insecureTLS bool) *http.Client {
	return &http.Client{
		Timeout: 20 * time.Second,
		Transport: &http.Transport{
			ForceAttemptHTTP2: false,
			DialTLSContext:    httpclient.UTLSDialContext(allowPrivate, insecureTLS),
			DialContext:       publicIPDialContext(allowPrivate),
		},
	}
}

// publicIPDialContext http 明文拨号守卫：解析 host → 只拨公网 IP（复用
// httpclient.IsPublicIP，与 UTLSDialContext 同策略，防内网探测/DNS 重绑定）。
// allowPrivate=true 时普通直连（本地 httptest 测试用）。
func publicIPDialContext(allowPrivate bool) func(
	ctx context.Context, network, addr string,
) (net.Conn, error) {
	dialer := &net.Dialer{Timeout: 10 * time.Second}
	return func(ctx context.Context, network, addr string) (net.Conn, error) {
		host, port, err := net.SplitHostPort(addr)
		if err != nil {
			return nil, err
		}
		if allowPrivate {
			return dialer.DialContext(ctx, network, addr)
		}
		ips, err := net.DefaultResolver.LookupIPAddr(ctx, host)
		if err != nil {
			return nil, err
		}
		var lastErr error
		for _, ipa := range ips {
			if !httpclient.IsPublicIP(ipa.IP) {
				lastErr = fmt.Errorf("%w: %s", httpclient.ErrBlocked, ipa.IP)
				continue
			}
			dialAddr := net.JoinHostPort(ipa.IP.String(), port)
			conn, err := dialer.DialContext(ctx, network, dialAddr)
			if err == nil {
				return conn, nil
			}
			lastErr = err
		}
		if lastErr == nil {
			lastErr = fmt.Errorf("ssrf: no dialable public address for %s", host)
		}
		return nil, lastErr
	}
}
