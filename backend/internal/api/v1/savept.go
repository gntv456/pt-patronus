// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

package v1

import (
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/hxpt/ptpatronus/internal/api/errcode"
	"github.com/hxpt/ptpatronus/internal/savept"
)

// SaveptHandler 「PT监护室」站点健康聚合。
type SaveptHandler struct {
	svc *savept.Service
}

// NewSaveptHandler 构造。
func NewSaveptHandler(svc *savept.Service) *SaveptHandler {
	return &SaveptHandler{svc: svc}
}

// Get 返回监护室数据（卡片+公告+汇总+本地匹配）；?refresh=1 强制重抓 savept.icu。
func (h *SaveptHandler) Get(c *gin.Context) {
	force := c.Query("refresh") == "1"
	res, err := h.svc.Fetch(c.Request.Context(), force)
	if err != nil {
		// 仅在调用者能识别离线状态时返回目录，旧版客户端仍收到明确的上游错误。
		if c.Query("fallback") == "catalog" && c.Request.Context().Err() == nil {
			if catalog := h.svc.Catalog(); len(catalog.Cards) > 0 {
				slog.Warn("savept unavailable, showing offline catalog", "err", err)
				c.JSON(http.StatusOK, catalog)
				return
			}
		}
		errcode.Respond(c, errcode.UpstreamFailed.WithErr(err))
		return
	}
	c.JSON(http.StatusOK, res)
}
