// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

package v1

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/hxpt/ptpatronus/internal/core/security"
	"github.com/hxpt/ptpatronus/internal/tgbot"
)

// callTgBot 直接打 bot 配置 handler。KV 用同包既有的 memKV（也满足 tgbot.KVStore）。
func callTgBot(t *testing.T, kv tgbot.KVStore, method string, body any) (int, map[string]any) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	r := gin.New()
	h := NewTgBotHandler(kv, security.NewCrypto("tgbot-test-seed"), nil)
	r.GET("/cfg", h.GetConfig)
	r.PUT("/cfg", h.SetConfig)
	var rd *bytes.Reader
	if body == nil {
		rd = bytes.NewReader(nil)
	} else {
		b, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		rd = bytes.NewReader(b)
	}
	req := httptest.NewRequest(method, "/cfg", rd)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	out := map[string]any{}
	if w.Body.Len() > 0 {
		_ = json.Unmarshal(w.Body.Bytes(), &out)
	}
	return w.Code, out
}

func newTgKV(raw string) *memKV {
	return &memKV{m: map[string]string{tgbot.ConfigKey: raw}}
}

// 保存 = 用户做过一次明确选择：之后不再处于「旧配置待确认」状态。
func TestTgBotSetConfigAuthMode(t *testing.T) {
	cases := []struct {
		name string
		body map[string]any
		want tgbot.AuthMode
	}{
		{"显式 allowlist", map[string]any{"enabled": true, "auth_mode": "allowlist"}, tgbot.AuthAllowlist},
		{"显式 open", map[string]any{"enabled": true, "auth_mode": "open"}, tgbot.AuthOpen},
		{
			"不带字段 + 有白名单 → allowlist（不把填了名单的实例改成开放）",
			map[string]any{"enabled": true, "allowed_user_ids": []int64{42}},
			tgbot.AuthAllowlist,
		},
		{
			"不带字段 + 空名单 → 落成显式 open（旧行为，但不再是待确认态）",
			map[string]any{"enabled": true},
			tgbot.AuthOpen,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			kv := &memKV{m: map[string]string{}}
			code, _ := callTgBot(t, kv, http.MethodPut, c.body)
			if code != http.StatusOK {
				t.Fatalf("status = %d", code)
			}
			if got := tgbot.Load(kv).AuthMode; got != c.want {
				t.Fatalf("stored mode = %q, want %q", got, c.want)
			}
		})
	}
}

// 带 auth_mode 但认不出：拒绝整次保存，库里不留任何改动。
//
// 回归：这里曾把脏值和「没带字段」混在一起，脏值 + 空名单会被固化成显式的 open——
// 客户端发个拼错的 "alowlist"，库里就存下「用户明确选择对所有人开放」，且不再有
// 任何待确认提示。拒绝并说明原因，不替用户挑模式。
func TestTgBotSetConfigRejectsUnknownAuthMode(t *testing.T) {
	kv := &memKV{m: map[string]string{}}
	before := tgbot.Load(kv)
	for _, dirty := range []string{"alowlist", "OPEN", "legacy_open", " open "} {
		code, out := callTgBot(t, kv, http.MethodPut, map[string]any{
			"enabled": true, "auth_mode": dirty, "allowed_user_ids": []int64{},
		})
		if code != http.StatusBadRequest {
			t.Errorf("auth_mode=%q: status = %d, want 400", dirty, code)
		}
		if code == http.StatusBadRequest && out["code"] != "invalid_input" {
			t.Errorf("auth_mode=%q: code = %v, want invalid_input", dirty, out["code"])
		}
		after := tgbot.Load(kv)
		if after.AuthMode != before.AuthMode || after.Enabled != before.Enabled {
			t.Errorf("auth_mode=%q: 被拒的请求不应写库: mode %q→%q enabled %v→%v",
				dirty, before.AuthMode, after.AuthMode, before.Enabled, after.Enabled)
		}
	}
}

// 存储里的 auth_mode 无法识别：按白名单模式处理（fail-closed），并且必须让界面知道。
//
// 只做 fail-closed 是修了一半——白名单为空时机器人不响应任何人，界面若只显示
// 「仅白名单用户」而不提存储值是坏的，用户只看到 bot 不理人，无从排查。
func TestTgBotUnknownAuthModeIsFlaggedForUI(t *testing.T) {
	kv := &memKV{m: map[string]string{tgbot.ConfigKey: `{"enabled":true,"allowed_user_ids":[],"auth_mode":"alowlist"}`}}
	code, out := callTgBot(t, kv, http.MethodGet, nil)
	if code != http.StatusOK {
		t.Fatalf("status = %d", code)
	}
	if out["auth_mode"] != string(tgbot.AuthAllowlist) {
		t.Errorf("脏值应归一为 allowlist, got %v", out["auth_mode"])
	}
	if out["auth_mode_invalid"] != true {
		t.Errorf("脏值必须带 auth_mode_invalid=true, got %v", out["auth_mode_invalid"])
	}
	// 标记不进存储：保存一次后落成合法值，标记清除。
	code, out = callTgBot(t, kv, http.MethodPut, map[string]any{
		"enabled": true, "auth_mode": "allowlist", "allowed_user_ids": []int64{42},
	})
	if code != http.StatusOK {
		t.Fatalf("save status = %d", code)
	}
	if out["auth_mode_invalid"] == true {
		t.Errorf("保存后标记应清除, got %v", out["auth_mode_invalid"])
	}
	_, out = callTgBot(t, kv, http.MethodGet, nil)
	if out["auth_mode_invalid"] == true {
		t.Errorf("重新读取不应再带标记: %v", out)
	}
	if raw, _ := kv.Get(tgbot.ConfigKey); strings.Contains(raw, "invalid") {
		t.Errorf("标记不应写进存储: %s", raw)
	}
}

// 正常值与旧配置（空串）都不带「无法识别」标记。
func TestTgBotValidAuthModeNotFlagged(t *testing.T) {
	for _, c := range []struct{ name, raw string }{
		{"显式 open", `{"enabled":true,"auth_mode":"open"}`},
		{"显式 allowlist", `{"enabled":true,"auth_mode":"allowlist"}`},
		{"旧配置无字段", `{"enabled":true,"allowed_user_ids":[]}`},
		{"旧配置有白名单", `{"enabled":true,"allowed_user_ids":[42]}`},
	} {
		t.Run(c.name, func(t *testing.T) {
			_, out := callTgBot(t, newTgKV(c.raw), http.MethodGet, nil)
			if out["auth_mode_invalid"] == true {
				t.Errorf("合法/旧配置不应带标记: %v", out)
			}
		})
	}
}

// 升级兼容：旧配置没有 auth_mode。加载后保持旧的开放行为，但带上「待确认」标记
// （脱敏输出里的 auth_mode），界面据此提示用户去确认鉴权方式。
func TestTgBotLegacyConfigKeepsOldBehaviourWithFlag(t *testing.T) {
	legacy := newTgKV(`{"enabled":true,"allowed_user_ids":[],"allow_group_chat":false,"api_url":""}`)
	code, out := callTgBot(t, legacy, http.MethodGet, nil)
	if code != http.StatusOK {
		t.Fatalf("status = %d", code)
	}
	if out["auth_mode"] != string(tgbot.AuthLegacyOpen) {
		t.Fatalf("auth_mode = %v, want %q", out["auth_mode"], tgbot.AuthLegacyOpen)
	}
	// 旧配置带白名单：名单在，就是白名单模式
	withList := newTgKV(`{"enabled":true,"allowed_user_ids":[42]}`)
	_, out = callTgBot(t, withList, http.MethodGet, nil)
	if out["auth_mode"] != string(tgbot.AuthAllowlist) {
		t.Fatalf("auth_mode = %v, want %q", out["auth_mode"], tgbot.AuthAllowlist)
	}
}
