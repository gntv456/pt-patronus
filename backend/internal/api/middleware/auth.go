// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

// Package middleware holds shared Gin middlewares.
package middleware

import (
	"crypto/subtle"
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"github.com/hxpt/ptpatronus/internal/api/errcode"

	"github.com/gin-gonic/gin"
	"github.com/hxpt/ptpatronus/internal/auth"
	"github.com/hxpt/ptpatronus/internal/core/security"
)

// bearerOwnAuth 该路径的 Authorization: Bearer 由路由自己校验，JWT 中间件不得消费。
func bearerOwnAuth(path string) bool {
	return strings.TrimSuffix(path, "/") == "/api/v1/mcp"
}

// 登录页需要这两个接口返回公开的登录方式。仅浏览器自动带上的失效 cookie
// 按匿名处理，不注入身份；显式 Bearer、续期、私有路由及数据库故障均保留原错误。
func rejectInvalidSession(
	c *gin.Context, fromCookie bool, reason *errcode.Error,
) {
	if fromCookie && c.Request.Method == http.MethodGet {
		switch c.FullPath() {
		case "/api/v1/auth/status", "/api/v1/system/info":
			c.Next()
			return
		}
	}
	errcode.Respond(c, reason)
}

// JWTAuth 校验凭证（优先级：X-API-Key > Authorization Bearer > ptp_token httpOnly cookie）
// 并写入身份；无凭证的请求放行（公开路由），用 RequireAuth 强制鉴权。
// cookie 通道是 Web 端收权路径：登录响应同时种 httpOnly cookie（XSS 读不到），
// 浏览器同源请求自动携带；扩展/移动端继续走 Bearer（跨源 cookie 不发送，互不干扰）。
// tvCache 非 nil 时做 TokenVersion 失效校验（登出/改绑后旧 token 拒绝）；为 nil 则跳过（兼容旧测试）。
//
// skipCookiePaths：这些路径上浏览器无法控制 cookie 头（WebSocket 升级请求由浏览器
// 自动附带 ptp_token，且应用无法添加 Authorization 头），鉴权由路由自身的 ticket/参数
// 完成。此时残留的过期 cookie 不能抢先判 401 —— 否则用户会话一过期，WS 会在
// JWTAuth 层被脏 cookie 永久拒绝（前端表现为实时推送静默停摆 + 每 3s 401 循环），
// 连换新 ticket 都无法恢复。空切片保持原行为。
func JWTAuth(j *security.JWT, apiKey string, tvCache *auth.TokenVersionCache, skipCookiePaths ...string) gin.HandlerFunc {
	shouldSkipCookie := func(path string) bool {
		for _, p := range skipCookiePaths {
			if path == p {
				return true
			}
		}
		return false
	}
	return func(c *gin.Context) {
		// API Key 程序化访问（命中配置密钥即授予管理员身份）
		if apiKey != "" {
			// 恒定时间比较，避免逐字节短路比较的计时侧信道（API-Key 命中即授 admin 身份）。
			if k := c.GetHeader("X-API-Key"); k != "" && subtle.ConstantTimeCompare([]byte(k), []byte(apiKey)) == 1 {
				c.Set("uid", uint(0))
				c.Set("username", "apikey")
				c.Set("is_admin", true)
				c.Set("auth_via", "apikey")
				c.Next()
				return
			}
		}
		token := ""
		fromCookie := false
		if h := c.GetHeader("Authorization"); strings.HasPrefix(h, "Bearer ") {
			// MCP 的 Bearer 是插件配置里那枚配对 token，不是本服务的 JWT：
			// 交给 mcp.Server 自己校验（常量时间比较）。这里若按 JWT 解析必然
			// invalid_token，MCP 客户端按文档配好也永远连不上。
			if !bearerOwnAuth(c.Request.URL.Path) {
				token = strings.TrimPrefix(h, "Bearer ")
			}
		} else if !shouldSkipCookie(c.Request.URL.Path) {
			if ck, err := c.Cookie("ptp_token"); err == nil && ck != "" {
				token = ck
				fromCookie = true
			}
		}
		if token == "" {
			c.Next()
			return
		}
		claims, err := j.Parse(token)
		if err != nil {
			rejectInvalidSession(c, fromCookie, errcode.InvalidToken)
			return
		}
		// TokenVersion 失效校验：与 User.TokenVersion 不符（登出/改绑后）即拒绝。
		// 三种结局必须分开——过去把「读不出来」也判成「会话已更新」，用户白登一次
		// 还要怀疑账号坏了，且服务端零留痕（拒绝的理由只存在于这句错话里）。
		if tvCache != nil {
			cur, err := tvCache.Get(claims.UserID)
			switch {
			case err == nil:
				if cur != claims.TokenVersion {
					rejectInvalidSession(c, fromCookie, errcode.TokenMismatch)
					return
				}
			case errors.Is(err, auth.ErrUserMissing):
				slog.Warn("auth rejected: token points at a missing user",
					"uid", claims.UserID, "path", c.Request.URL.Path)
				rejectInvalidSession(c, fromCookie, errcode.TokenMismatch)
				return
			default:
				// 不把拒绝理由甩锅给会话：日志留真因，界面只说「稍后重试」。
				slog.Warn("auth rejected: token version unreadable",
					"uid", claims.UserID, "path", c.Request.URL.Path, "err", err)
				errcode.Respond(c, errcode.Unavailable.WithErr(err))
				return
			}
		}
		c.Set("uid", claims.UserID)
		c.Set("username", claims.Username)
		c.Set("is_admin", claims.IsAdmin)
		c.Set("auth_via", "jwt")
		c.Set("vip_verified_at", claims.VipVerifiedAt) // int64 unix；历史 claims 兼容，VIP 闸门已退役
		c.Set("vip_level", claims.VipLevel)
		c.Set("claims", claims) // 完整 claims（Refresh 滑动续期需要 FirstIssuedAt）
		c.Next()
	}
}

// RequireAuth aborts with 401 if no authenticated user is present.
func RequireAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		if _, ok := c.Get("uid"); !ok {
			errcode.Respond(c, errcode.UnauthorizedOp)
			return
		}
		c.Next()
	}
}

// RequireAdmin aborts with 403 if the authenticated user is not an admin.
// 身份由 JWTAuth 注入：API-Key 旁路与首个本地登录用户为 admin。用于收敛高破坏操作
// （删除资源 / 备份导入覆盖配置 / agent 密钥管理 / webhook 触发工作流）——
// 非 admin 用户可读可用，但不能拆系统。
func RequireAdmin() gin.HandlerFunc {
	return func(c *gin.Context) {
		v, ok := c.Get("is_admin")
		isAdmin, _ := v.(bool)
		if !ok || !isAdmin {
			errcode.Respond(c, errcode.AdminRequired)
			return
		}
		c.Next()
	}
}
