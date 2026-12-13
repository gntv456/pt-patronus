// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

package v1

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/hxpt/ptpatronus/internal/api/errcode"
	"github.com/hxpt/ptpatronus/internal/db/models"
	"github.com/hxpt/ptpatronus/internal/siteicon"
)

// 站点图标由服务端代取（见 internal/siteicon 的说明）。
//
// 两个入口都只代取**库里已配置的站点**，所以不是开放代理：
//
//	GET /sites/:id/icon          按站点 id
//	GET /sites/icon-by-url?url=  按站点地址查库——地址只用来查库，代取的目标
//	                             永远是库里记录的 base_url，不是客户端传的那个
//
// 浏览器不再直连站点本体与第三方图标解析服务。

// SetIconService 注入图标服务（未装配时端点返 503）。
func (h *SiteHandler) SetIconService(svc *siteicon.Service) { h.icons = svc }

// Icon GET /sites/:id/icon：返回该站点的图标。
func (h *SiteHandler) Icon(c *gin.Context) {
	if !h.iconReady(c) {
		return
	}
	id, ok := parseID(c)
	if !ok {
		return
	}
	st, err := h.oper.Get(id)
	if err != nil || st == nil {
		errcode.Respond(c, errcode.SiteNotFound)
		return
	}
	h.serveIcon(c, st)
}

// IconByURL GET /sites/icon-by-url?url=：按站点地址返回图标。
//
// 调用方（搜索结果卡片、仪表盘）手上只有站点地址、没有 id。地址在这里只用于
// 查库：按注册域匹配到已配置的站点后，代取的是库里记录的 base_url。
// 传一个没配置过的地址 → 404，不对外发任何请求。
func (h *SiteHandler) IconByURL(c *gin.Context) {
	if !h.iconReady(c) {
		return
	}
	raw := c.Query("url")
	st, err := h.oper.FindByDownloadURL(raw)
	if err != nil || st == nil {
		c.Status(http.StatusNotFound)
		return
	}
	h.serveIcon(c, st)
}

// iconReady 报告图标服务是否已装配；未装配时写出 503。
// 放在两个入口的最前面：服务没装配与站点存不存在无关，不该先报 404。
func (h *SiteHandler) iconReady(c *gin.Context) bool {
	if h.icons == nil {
		errcode.Respond(c, errcode.Unavailable)
		return false
	}
	return true
}

// serveIcon 取图标并写出响应。命中缓存时没有任何外部请求；
// 代取失败返 404，由前端回落到首字母色块。
func (h *SiteHandler) serveIcon(c *gin.Context, st *models.Site) {
	cands := siteicon.Candidates(st.BaseURL)
	res, err := h.icons.Get(c.Request.Context(), st.ID, cands)
	if err != nil {
		// 取不到图标是常态（站点没放图标、暂时不可达），不是需要排障的故障：
		// 回 404 让前端走回落，不写错误日志刷屏。
		c.Status(http.StatusNotFound)
		return
	}
	// private：只让浏览器自己缓存。图标本身不敏感，但「哪个地址取到了图标」
	// 等于「这个实例配置了哪些站点」——不该进共享缓存（企业代理、CDN）。
	c.Header("Cache-Control", "private, max-age=86400")
	c.Data(http.StatusOK, res.Ctype, res.Data)
}
