// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

package v1

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/hxpt/ptpatronus/internal/api/errcode"
	"github.com/hxpt/ptpatronus/internal/tgbot"
)

// TgBotHandler Telegram 入站 bot 配置（管理员）。bot 本身是后台 goroutine（app.go 接线）。
type TgBotHandler struct {
	kv     tgbot.KVStore
	crypto tgbot.Crypto
	reload func() // 保存成功后热重载 bot goroutine（app_runtime 注入；可空）
}

// NewTgBotHandler 构造。kv/crypto 由 app.go 绑 oper.SystemConfigOper + security.Crypto。
// reload：保存成功后回调（停旧 bot、按新配置再起）；nil 则维持旧行为（需重启生效）。
func NewTgBotHandler(kv tgbot.KVStore, crypto tgbot.Crypto, reload func()) *TgBotHandler {
	return &TgBotHandler{kv: kv, crypto: crypto, reload: reload}
}

// tgBotConfigReq 配置更新请求体（bot_token 留空=不改）。
type tgBotConfigReq struct {
	Enabled        bool    `json:"enabled"`
	BotToken       string  `json:"bot_token"`
	AllowedUserIDs []int64 `json:"allowed_user_ids"`
	// AuthMode 可选（兼容不带该字段的旧客户端）：见 tgbot.AuthMode。
	AuthMode       string `json:"auth_mode"`
	AllowGroupChat bool   `json:"allow_group_chat"`
	APIURL         string `json:"api_url"`
}

// GetConfig 读 bot 配置（脱敏，token 仅留 _configured）。
func (h *TgBotHandler) GetConfig(c *gin.Context) {
	c.JSON(http.StatusOK, tgbot.Redacted(tgbot.Load(h.kv)))
}

// SetConfig 写 bot 配置。bot_token 非空才加密覆盖。保存成功后热重载 bot（停旧按新配置再起）。
func (h *TgBotHandler) SetConfig(c *gin.Context) {
	var in tgBotConfigReq
	if err := c.ShouldBindJSON(&in); err != nil {
		respondBindError(c, err)
		return
	}
	cfg := tgbot.Load(h.kv)
	cfg.Enabled = in.Enabled
	cfg.AllowedUserIDs = in.AllowedUserIDs
	// 保存 = 用户做过一次明确选择，不再处于「旧配置待确认」状态。
	switch tgbot.AuthMode(in.AuthMode) {
	case tgbot.AuthAllowlist, tgbot.AuthOpen:
		cfg.AuthMode = tgbot.AuthMode(in.AuthMode)
	case "": // 不带 auth_mode（旧客户端，界面上没有这个选项）：不替用户改模式。
		if len(in.AllowedUserIDs) > 0 {
			cfg.AuthMode = tgbot.AuthAllowlist
		} else {
			// 没白名单也没选：落成显式的 open（旧行为），下次加载会被启动告警与
			// 界面提示覆盖到。
			cfg.AuthMode = tgbot.AuthOpen
		}
	default:
		// 带了值但认不出：这不是兼容场景，是错误输入（客户端 bug 或被篡改）。
		// 拒绝本次保存——不能替用户挑一个模式，更不能挑「对所有人开放」再固化下来。
		errcode.Respond(c, errcode.InvalidInput.WithDetail(
			fmt.Errorf("auth_mode 无法识别：%q", in.AuthMode)))
		return
	}
	cfg.AllowGroupChat = in.AllowGroupChat
	cfg.APIURL = strings.TrimSpace(in.APIURL)
	// 本次保存已把 auth_mode 落成合法值，清掉 Load 带出来的「存储值无法识别」标记：
	// 否则保存成功后返回给界面的仍是 invalid=true，提示赖着不走。
	cfg.AuthModeInvalid = false
	if strings.TrimSpace(in.BotToken) != "" {
		enc, err := h.crypto.Encrypt(strings.TrimSpace(in.BotToken))
		if err != nil {
			errcode.Respond(c, errcode.Internal.WithErr(err))
			return
		}
		cfg.BotTokenEnc = enc
	}
	if err := tgbot.Save(h.kv, cfg); err != nil {
		errcode.Respond(c, errcode.Internal.WithErr(err))
		return
	}
	if h.reload != nil {
		h.reload()
	}
	c.JSON(http.StatusOK, tgbot.Redacted(cfg))
}
