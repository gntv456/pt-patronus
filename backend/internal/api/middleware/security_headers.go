// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

package middleware

import "github.com/gin-gonic/gin"

// SecurityHeaders 下发基础安全响应头，缓解点击劫持、MIME 嗅探与 Referrer 泄露。
// 不设强制 CSP：SPA + element-plus 含大量内联样式/脚本，错误的 CSP 会打断 UI。
// 现由 CSPReportOnly 以只上报不拦截的模式下发（见 csp.go），拿到真实违规数据后再收紧。
func SecurityHeaders() gin.HandlerFunc {
	release := gin.Mode() == gin.ReleaseMode
	return func(c *gin.Context) {
		c.Header("X-Content-Type-Options", "nosniff")
		c.Header("X-Frame-Options", "SAMEORIGIN")
		c.Header("Referrer-Policy", "no-referrer")
		c.Header("X-XSS-Protection", "0") // 关闭已废弃、自身有缺陷的浏览器 XSS Auditor
		if release {
			c.Header("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
		}
		c.Next()
	}
}
