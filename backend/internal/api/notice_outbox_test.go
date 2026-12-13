// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

package api

import (
	"net/http/httptest"
	"testing"
	"time"

	"github.com/hxpt/ptpatronus/internal/core/security"
	"github.com/hxpt/ptpatronus/internal/db/models"
	"github.com/hxpt/ptpatronus/internal/db/oper"
	"github.com/hxpt/ptpatronus/internal/notice"
	"github.com/hxpt/ptpatronus/internal/notification"
)

// newNoticeDeps 在公共夹具上补齐通知中心与外发队列表（不动 newTestDeps，
// 避免影响只关心站点/下载器的既有用例）。
func newNoticeDeps(t *testing.T) *Deps {
	t.Helper()
	deps := newTestDeps(t)
	if err := deps.DB.AutoMigrate(&models.Notice{}, &models.NoticeOutbox{},
		&models.NoticeSilence{}); err != nil {
		t.Fatal(err)
	}
	svc := notice.NewService(oper.NewNoticeOper(deps.DB), nil, notification.NewManager())
	svc.SetQueue(oper.NewNoticeOutboxOper(deps.DB))
	deps.Notice = svc
	return deps
}

// TestNoticeSilenceRoutesNotShadowed 路由优先级：/notices/silence、/notices/outbox
// 是静态段，不能被同方法的 /notices/:id 吞掉——否则「解除静默」会被当成
// 「删除 id=silence 的通知」，回一句「ID 无效」。
func TestNoticeSilenceRoutesNotShadowed(t *testing.T) {
	srv := httptest.NewServer(Build(newNoticeDeps(t)))
	defer srv.Close()
	token := loginAsAdmin(t, srv)

	code, body := do(t, srv, "POST", "/api/v1/notices/silence",
		map[string]any{"minutes": 60, "reason": "夜间免打扰"}, token)
	if code != 200 || body["silenced"] != true {
		t.Fatalf("POST /notices/silence = %d %v（被 /:id 抢了？）", code, body)
	}
	code, body = do(t, srv, "DELETE", "/api/v1/notices/silence", nil, token)
	if code != 200 || body["unsilenced"] != "*" {
		t.Fatalf("DELETE /notices/silence = %d %v（被 /:id 抢了？）", code, body)
	}
	// 再删一次：规则已不在，应 404 而不是假装成功。
	if code, body = do(t, srv, "DELETE", "/api/v1/notices/silence", nil, token); code != 404 {
		t.Fatalf("重复解除应 404，got %d %v", code, body)
	}
}

// TestNoticeOutboxStatusReportsSilence 队列账面：静默生效后要能在状态里看到，
// 且带来源与到期时间——用户得知道自己何时把推送关了、关到几点。
func TestNoticeOutboxStatusReportsSilence(t *testing.T) {
	srv := httptest.NewServer(Build(newNoticeDeps(t)))
	defer srv.Close()
	token := loginAsAdmin(t, srv)

	if code, _ := do(t, srv, "POST", "/api/v1/notices/silence",
		map[string]any{"source": "contract", "minutes": 120, "reason": "太吵"}, token); code != 200 {
		t.Fatalf("silence source = %d", code)
	}
	code, body := do(t, srv, "GET", "/api/v1/notices/outbox", nil, token)
	if code != 200 {
		t.Fatalf("outbox status = %d %v", code, body)
	}
	list, _ := body["silenced"].([]any)
	if len(list) != 1 {
		t.Fatalf("应看到 1 条静默，got %v", body["silenced"])
	}
	row, _ := list[0].(map[string]any)
	if row["source"] != "contract" || row["reason"] != "太吵" {
		t.Errorf("静默条目应带来源与原因，got %v", row)
	}
	if until, ok := row["until"].(string); !ok || until == "" {
		t.Errorf("静默条目应带到期时间，got %v", row["until"])
	}
}

// TestNoticeSilenceAdminOnly 静默/立即投递是管理操作：非管理员不得调用。
func TestNoticeSilenceAdminOnly(t *testing.T) {
	deps := newNoticeDeps(t)
	hash, err := security.HashPassword("password123")
	if err != nil {
		t.Fatal(err)
	}
	u := models.User{Username: "plain", PasswordHash: hash, HxptUID: "local:plain", VipLevel: 1}
	if err := deps.DB.Create(&u).Error; err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(Build(deps))
	defer srv.Close()

	code, body := do(t, srv, "POST", "/api/v1/auth/local/login",
		map[string]string{"username": "plain", "password": "password123"}, "")
	if code != 200 {
		t.Fatalf("plain login = %d %v", code, body)
	}
	token, _ := body["token"].(string)

	for _, path := range []string{"/api/v1/notices/silence", "/api/v1/notices/outbox/flush"} {
		if code, _ := do(t, srv, "POST", path, map[string]any{"minutes": 60}, token); code != 403 {
			t.Errorf("非管理员 POST %s = %d，want 403", path, code)
		}
	}
	if code, _ := do(t, srv, "DELETE", "/api/v1/notices/silence", nil, token); code != 403 {
		t.Errorf("非管理员 DELETE silence = %d，want 403", code)
	}
	if code, _ := do(t, srv, "GET", "/api/v1/notices/outbox", nil, token); code != 403 {
		t.Errorf("非管理员 GET outbox = %d，want 403", code)
	}
}

// TestNoticeSilenceRejectsBadDuration 时长越界必须拒绝：静默是「让告警别响」的操作，
// 把「1 小时」误存成「到明年」等于悄悄关掉告警渠道。
func TestNoticeSilenceRejectsBadDuration(t *testing.T) {
	srv := httptest.NewServer(Build(newNoticeDeps(t)))
	defer srv.Close()
	token := loginAsAdmin(t, srv)

	for _, minutes := range []int{0, -5, 30*24*60 + 1} {
		code, body := do(t, srv, "POST", "/api/v1/notices/silence",
			map[string]any{"minutes": minutes}, token)
		if code != 400 {
			t.Errorf("minutes=%d 应 400，got %d %v", minutes, code, body)
		}
	}
	// 边界值合法。
	if code, _ := do(t, srv, "POST", "/api/v1/notices/silence",
		map[string]any{"minutes": 1}, token); code != 200 {
		t.Fatalf("minutes=1 应合法，got %d", code)
	}
}

// TestNoticeOutboxFlushEndpoint 立即投递入口：静默解除后可手动把积压带走。
func TestNoticeOutboxFlushEndpoint(t *testing.T) {
	deps := newNoticeDeps(t)
	srv := httptest.NewServer(Build(deps))
	defer srv.Close()
	token := loginAsAdmin(t, srv)

	// 直接往队列塞一条到期条目（绕开 Notice，聚焦 flush 入口本身）。
	if err := oper.NewNoticeOutboxOper(deps.DB).Enqueue(&models.NoticeOutbox{
		Source: "site_offline", Title: "站点掉线：X", Level: "danger",
		Status: models.OutboxPending, NextAt: time.Now().Add(-time.Second),
	}); err != nil {
		t.Fatal(err)
	}
	code, body := do(t, srv, "POST", "/api/v1/notices/outbox/flush", nil, token)
	if code != 200 {
		t.Fatalf("flush = %d %v", code, body)
	}
	if sent, _ := body["sent"].(float64); sent != 1 {
		t.Errorf("应投递 1 条，got %v", body["sent"])
	}
	code, body = do(t, srv, "GET", "/api/v1/notices/outbox", nil, token)
	if code != 200 || body["pending"].(float64) != 0 {
		t.Errorf("投递后不应有积压，got %v", body)
	}
}
