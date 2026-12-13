// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

package v1

import (
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/hxpt/ptpatronus/internal/api/errcode"
	"github.com/hxpt/ptpatronus/internal/notice"
)

// 静默时长边界。上限 30 天：静默期间告警只落收件箱不外发，设成「永久」
// 等于亲手把告警渠道关掉，还以为它在工作。
const (
	silenceMinMinutes = 1
	silenceMaxMinutes = 30 * 24 * 60
)

// OutboxStatus 返回外发队列账面：积压数、终态失败数、最老积压时间、生效中的静默。
// GET /notices/outbox
func (h *NoticeHandler) OutboxStatus(c *gin.Context) {
	st, err := h.svc.OutboxStatus()
	if err != nil {
		errcode.Respond(c, errcode.Internal.WithErr(err))
		return
	}
	c.JSON(http.StatusOK, st)
}

// Silence 新建静默：source 为空或 "*" 表示全部来源。
// POST /notices/silence  {"source":"","minutes":480,"reason":"夜间免打扰"}
func (h *NoticeHandler) Silence(c *gin.Context) {
	var in struct {
		Source  string `json:"source"`
		Minutes int    `json:"minutes"`
		Reason  string `json:"reason"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		respondBindError(c, err)
		return
	}
	if in.Minutes < silenceMinMinutes || in.Minutes > silenceMaxMinutes {
		errcode.Respond(c, errcode.NoticeSilenceInvalid)
		return
	}
	until := time.Now().Add(time.Duration(in.Minutes) * time.Minute)
	var err error
	if in.Source == "" || in.Source == "*" {
		err = h.svc.SilenceAll(until, in.Reason)
	} else {
		err = h.svc.SilenceSource(in.Source, until, in.Reason)
	}
	if respondSilenceErr(c, err) {
		return
	}
	c.JSON(http.StatusOK, gin.H{"silenced": true, "until": until})
}

// Unsilence 解除静默：source 为空或 "*" 表示解除全局静默。
// DELETE /notices/silence?source=xxx
func (h *NoticeHandler) Unsilence(c *gin.Context) {
	source := c.Query("source")
	if source == "" {
		source = "*"
	}
	if respondSilenceErr(c, h.svc.Unsilence(source)) {
		return
	}
	c.JSON(http.StatusOK, gin.H{"unsilenced": source})
}

// FlushNow 立即投递一轮到期条目（不必等下一分钟 cron）。
// POST /notices/outbox/flush
func (h *NoticeHandler) FlushNow(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"sent": h.svc.Flush(c.Request.Context())})
}

// respondSilenceErr 把静默操作的领域错误写成响应；返回是否已响应。
// 静默规则不存在要说清楚——用户点「解除」却被告知成功，会以为推送已恢复。
func respondSilenceErr(c *gin.Context, err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, notice.ErrSilenceNotFound) {
		errcode.Respond(c, errcode.NoticeSilenceNotFound)
	} else {
		errcode.Respond(c, errcode.Internal.WithErr(err))
	}
	return true
}
