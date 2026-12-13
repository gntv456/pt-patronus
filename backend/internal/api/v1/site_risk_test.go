// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

package v1

// 站点批量删除的两步确认（预览指纹 + 一次性令牌）的接口层用例。
//
// 守的是两件事：确认的几秒里站点集合变了就不执行；同一次确认不能执行两次。
// 以及一条兼容性：不带令牌的旧客户端照旧走 confirm_risk。

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"github.com/hxpt/ptpatronus/internal/api/middleware"
	"github.com/hxpt/ptpatronus/internal/core/security"
	"github.com/hxpt/ptpatronus/internal/db/models"
	"github.com/hxpt/ptpatronus/internal/db/oper"
	"gorm.io/gorm"
)

type siteRiskEnv struct {
	t   *testing.T
	r   *gin.Engine
	op  *oper.SiteOper
	ids []uint
}

func newSiteRiskEnv(t *testing.T, n int) *siteRiskEnv {
	t.Helper()
	gin.SetMode(gin.TestMode)
	db, err := gorm.Open(sqlite.Open(t.TempDir()+"/site-risk.db"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if sqlDB, e := db.DB(); e == nil {
			_ = sqlDB.Close()
		}
	})
	if err := db.AutoMigrate(&models.Site{}); err != nil {
		t.Fatal(err)
	}
	siteOp := oper.NewSiteOper(db, security.NewCrypto("site-risk-seed"))
	env := &siteRiskEnv{t: t, op: siteOp}
	for i := 0; i < n; i++ {
		s, err := siteOp.Create(oper.SiteInput{
			// 站点按域名去重，每个用不同的域名。
			Name: "s" + strconv.Itoa(i+1), BaseURL: "https://s" + strconv.Itoa(i+1) + ".example",
			IsActive: true,
		})
		if err != nil {
			t.Fatal(err)
		}
		env.ids = append(env.ids, s.ID)
	}
	h := NewSiteHandler(siteOp, nil, nil, nil)
	h.SetRiskConfirmor(middleware.NewRiskConfirmor())
	env.r = gin.New()
	env.r.POST("/sites/batch-delete", h.BatchDelete)
	env.r.POST("/sites/batch-delete/preview", h.BatchDeletePreview)
	return env
}

type previewResp struct {
	Count       int    `json:"count"`
	Fingerprint string `json:"fingerprint"`
	Token       string `json:"token"`
}

// execBody 是执行请求体。riskToken 非空走两步确认；为空时按 confirmRisk 决定是否
// 带旧的 confirm_risk。
type execBody struct {
	IDs         []uint `json:"ids"`
	RiskToken   string `json:"risk_token,omitempty"`
	ConfirmRisk bool   `json:"confirm_risk"`
}

func toJSON(v any) string {
	b, _ := json.Marshal(v)
	return string(b)
}

func (e *siteRiskEnv) post(path, body string) (int, previewResp, string) {
	e.t.Helper()
	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	e.r.ServeHTTP(w, req)
	var p previewResp
	_ = json.Unmarshal(w.Body.Bytes(), &p)
	return w.Code, p, w.Body.String()
}

// preview 走一遍预览，返回令牌。
func (e *siteRiskEnv) preview(ids []uint) string {
	e.t.Helper()
	code, p, body := e.post("/sites/batch-delete/preview", toJSON(execBody{IDs: ids}))
	if code != http.StatusOK || p.Token == "" {
		e.t.Fatalf("preview: code=%d count=%d body=%s", code, p.Count, body)
	}
	return p.Token
}

func (e *siteRiskEnv) remaining() int {
	e.t.Helper()
	all, err := e.op.List()
	if err != nil {
		e.t.Fatal(err)
	}
	return len(all)
}

// 预览 → 执行：正常删掉。
func TestSiteBatchRisk_HappyPath(t *testing.T) {
	env := newSiteRiskEnv(t, 3)
	token := env.preview(env.ids[:2])
	body := toJSON(execBody{IDs: env.ids[:2], RiskToken: token})
	code, _, resp := env.post("/sites/batch-delete", body)
	if code != http.StatusOK {
		t.Fatalf("execute: code=%d body=%s", code, resp)
	}
	if n := env.remaining(); n != 1 {
		t.Errorf("应剩 1 个站点, got %d", n)
	}
}

// 同一次确认不能执行两次。
func TestSiteBatchRisk_NoReplay(t *testing.T) {
	env := newSiteRiskEnv(t, 2)
	token := env.preview(env.ids)
	body := toJSON(execBody{IDs: env.ids, RiskToken: token})
	if code, _, _ := env.post("/sites/batch-delete", body); code != http.StatusOK {
		t.Fatalf("首次执行应成功, code=%d", code)
	}
	code, _, resp := env.post("/sites/batch-delete", body)
	if code != http.StatusConflict {
		t.Errorf("重放应 409, code=%d body=%s", code, resp)
	}
}

// 预览后集合变了（其中一个已被别的会话删掉）：拒绝执行。
func TestSiteBatchRisk_ContentChanged(t *testing.T) {
	env := newSiteRiskEnv(t, 3)
	token := env.preview(env.ids)
	if err := env.op.Delete(env.ids[0]); err != nil { // 别的会话先删了一个
		t.Fatal(err)
	}
	body := toJSON(execBody{IDs: env.ids, RiskToken: token})
	code, _, resp := env.post("/sites/batch-delete", body)
	if code != http.StatusPreconditionFailed {
		t.Errorf("内容变化应 412, code=%d body=%s", code, resp)
	}
	if n := env.remaining(); n != 2 {
		t.Errorf("不应删任何站点, 剩 %d", n)
	}
}

// 兼容：不带令牌的旧客户端照旧走 confirm_risk（缺它被拒、带它成功）。
func TestSiteBatchRisk_LegacyPathUnchanged(t *testing.T) {
	env := newSiteRiskEnv(t, 2)
	code, _, _ := env.post("/sites/batch-delete", toJSON(execBody{IDs: env.ids}))
	// 400 是既有行为：RiskConfirmationRequired 一直定义为 400，十几个端点在用。
	if code != http.StatusBadRequest {
		t.Fatalf("不带 confirm_risk 应被拒（400），code=%d", code)
	}
	legacy := toJSON(execBody{IDs: env.ids, ConfirmRisk: true})
	if code, _, _ := env.post("/sites/batch-delete", legacy); code != http.StatusOK {
		t.Fatalf("confirm_risk:true 应照旧成功, code=%d", code)
	}
	if n := env.remaining(); n != 0 {
		t.Errorf("应全部删除, 剩 %d", n)
	}
}

// 带了令牌但令牌是垃圾：拒绝（不会回落到旧路径）。
func TestSiteBatchRisk_GarbageTokenRejected(t *testing.T) {
	env := newSiteRiskEnv(t, 2)
	body := toJSON(execBody{IDs: env.ids, RiskToken: "garbage"})
	if code, _, _ := env.post("/sites/batch-delete", body); code != http.StatusPreconditionRequired {
		t.Errorf("垃圾令牌应被拒, code=%d", code)
	}
	if n := env.remaining(); n != 2 {
		t.Errorf("不应删任何站点, 剩 %d", n)
	}
}
