// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

package v1

import (
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/hxpt/ptpatronus/internal/httpclient"
)

// TestPublicIPDialContextBlocksPrivate 回归：Image handler 允许 http 上游，但
// Transport 之前只配了 DialTLSContext（https 路径）——http 明文路径绕过公网 IP
// 校验直拨内网（SSRF 缺口）。现在 http 路径走 publicIPDialContext 同一套校验：
// allowPrivate=false 时内网地址必须被拒（ErrBlocked），公网 httptest 环回（显式
// allowPrivate）正常连通。
func TestPublicIPDialContextBlocksPrivate(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(200)
	}))
	defer srv.Close()

	host := srv.Listener.Addr().String() // 127.0.0.1:<port>

	// allowPrivate=false：环回地址必须拒绝
	blocked := publicIPDialContext(false)
	conn, err := blocked(t.Context(), "tcp", host)
	if err == nil {
		_ = conn.Close()
		t.Fatal("内网地址应被拒绝（http 明文路径 SSRF 守卫）")
	}
	if !errors.Is(err, httpclient.ErrBlocked) {
		t.Fatalf("应包裹 ErrBlocked（确定的拒绝不重试），got %v", err)
	}

	// allowPrivate=true：httptest 环回直连放行（测试口径）
	allowed := publicIPDialContext(true)
	conn, err = allowed(t.Context(), "tcp", host)
	if err != nil {
		t.Fatalf("allowPrivate 直连应成功: %v", err)
	}
	_ = conn.Close()
}

// TestMediaClientHTTPPathSSRFGuard 端到端：newMediaClient(false, false) 的 http GET
// 到内网地址必须失败（守卫挂在 Transport.DialContext 上，http 请求必经）。
func TestMediaClientHTTPPathSSRFGuard(t *testing.T) {
	// 起一个内网 http 服务：守卫生效时应连不上
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("请求不应到达内网服务")
		w.WriteHeader(200)
	}))
	defer srv.Close()

	client := newMediaClient(false, false)
	client.Timeout = 5 * time.Second
	_, err := client.Get(srv.URL)
	if err == nil {
		t.Fatal("http 明文路径内网请求应被 SSRF 守卫拦截")
	}
	var dnsErr *net.DNSError
	// 环回 IP 没有反解域名、LookupIPAddr 直接给 127.0.0.1 → IsPublicIP 拒绝；
	// 错误要么是 ErrBlocked，要么是拨号失败，但绝不应该是 200。
	if errors.Is(err, httpclient.ErrBlocked) {
		return // 预期路径
	}
	if dnsErr != nil {
		t.Fatalf("非预期 DNS 错误: %v", err)
	}
}
