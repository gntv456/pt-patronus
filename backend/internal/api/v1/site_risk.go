// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

package v1

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/hxpt/ptpatronus/internal/api/errcode"
	"github.com/hxpt/ptpatronus/internal/api/middleware"
)

// 站点批量删除的两步确认（破坏性操作安全协议的第一个使用方）。
//
// 站点硬删不可恢复：Cookie / APIKey / Passkey 随之失效。既有的 confirm_risk 只是个
// 布尔值，防不了「确认的几秒里列表变了」与「同一次确认被重放」。这里接入
// middleware.RiskConfirmor：
//
//	POST /sites/batch-delete/preview {ids}      → {count, fingerprint, token}
//	POST /sites/batch-delete        {ids, risk_token}
//
// 兼容：不带 risk_token 的请求仍走旧的 confirm_risk 路径（行为不变），已有客户端不受影响。

// opSiteBatchDelete 风险确认的操作类型（令牌与指纹都绑定它）。
const opSiteBatchDelete = "site.batch_delete"

// SetRiskConfirmor 注入风险确认器。未注入时预览端点返回 503、执行端点只认旧路径。
func (h *SiteHandler) SetRiskConfirmor(rc *middleware.RiskConfirmor) {
	h.risk = rc
}

// existingIDs 返回 ids 中当前确实存在的站点 id（已按 id 升序）。
//
// 指纹只对「现在真的会被删的那些」算：预览时有 3 个、确认时其中 1 个已被别的会话
// 删掉，集合就变了——这时拒绝执行，让用户重新看一眼再决定，而不是静默少删一个。
func (h *SiteHandler) existingIDs(ids []uint) ([]uint, error) {
	all, err := h.oper.List()
	if err != nil {
		return nil, err
	}
	alive := make(map[uint]bool, len(all))
	for i := range all {
		alive[all[i].ID] = true
	}
	out := make([]uint, 0, len(ids))
	for _, id := range ids {
		if alive[id] {
			out = append(out, id)
		}
	}
	return out, nil
}

// BatchDeletePreview 预览批量删除：返回将影响的站点数与确认令牌。
func (h *SiteHandler) BatchDeletePreview(c *gin.Context) {
	if h.risk == nil {
		errcode.Respond(c, errcode.Unavailable)
		return
	}
	var body struct {
		IDs []uint `json:"ids" binding:"required,min=1,max=200,dive"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		respondBindError(c, err)
		return
	}
	ids, err := h.existingIDs(body.IDs)
	if err != nil {
		dbFail(c, "site_batch_preview", err)
		return
	}
	fp := h.risk.Fingerprint(opSiteBatchDelete, ids)
	c.JSON(http.StatusOK, gin.H{
		"count":       len(ids),
		"fingerprint": fp,
		"token":       h.risk.Issue(opSiteBatchDelete, fp),
	})
}

// verifyBatchRisk 校验批量删除的两步确认令牌。返回 false 表示已写出错误响应、调用方应中止。
//
// 没带令牌（riskToken 为空）时直接放行，由调用方按旧的 confirm_risk 处理。
// 确认器未装配却带了令牌：按令牌无效处理——不能因为没装配就静默跳过校验。
func (h *SiteHandler) verifyBatchRisk(
	c *gin.Context, ids []uint, riskToken string,
) bool {
	if riskToken == "" {
		return true
	}
	if h.risk == nil {
		riskErr(c, middleware.ErrRiskTokenInvalid)
		return false
	}
	alive, err := h.existingIDs(ids)
	if err != nil {
		dbFail(c, "site_batch_risk", err)
		return false
	}
	fp := h.risk.Fingerprint(opSiteBatchDelete, alive)
	if err := h.risk.Verify(opSiteBatchDelete, fp, riskToken); err != nil {
		riskErr(c, err)
		return false
	}
	return true
}

// riskErr 把风险确认失败翻译成对用户可读的错误码。
func riskErr(c *gin.Context, err error) {
	switch err {
	case nil:
	case middleware.ErrRiskFingerprint:
		errcode.Respond(c, errcode.RiskContentChanged)
	case middleware.ErrRiskTokenUsed:
		errcode.Respond(c, errcode.RiskTokenReused)
	default:
		errcode.Respond(c, errcode.RiskTokenInvalid)
	}
}
