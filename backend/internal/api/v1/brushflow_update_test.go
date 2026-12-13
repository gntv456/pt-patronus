// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

package v1

import (
	"net/http"
	"strings"
	"testing"

	"github.com/hxpt/ptpatronus/internal/db/models"
	"gorm.io/gorm"
)

// TestBrush_UpdateKeepsStats 编辑任务不得重置服务端统计字段（total_added/last_error 等）。
func TestBrush_UpdateKeepsStats(t *testing.T) {
	r, db := setupBrushServer(t)
	// 建任务前置校验：下载器须真实存在且支持标签。
	if err := db.Create(&models.Downloader{Name: "qb", Type: "qb", URL: "http://qb:8080"}).Error; err != nil {
		t.Fatal(err)
	}
	doBrush(t, r, http.MethodPost, "/brush/tasks", `{"name":"t1","site_id":1,"downloader_id":1,"max_seeds":3}`)
	if err := db.Exec("UPDATE brush_flow_tasks SET total_added = 42, last_error = 'boom' WHERE id = 1").Error; err != nil {
		t.Fatal(err)
	}
	rec := doBrush(t, r, http.MethodPut, "/brush/tasks/1", `{"name":"t2","site_id":1,"downloader_id":1,"enabled":false,"total_added":0}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("update failed: %d %s", rec.Code, rec.Body.String())
	}
	if strings.Contains(rec.Body.String(), `"total_added":0`) || !strings.Contains(rec.Body.String(), `"total_added":42`) {
		t.Fatalf("total_added 应保留统计值 42: %s", rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), `"last_error":"boom"`) {
		t.Fatalf("last_error 应保留: %s", rec.Body.String())
	}
	var got int64
	db.Raw("SELECT total_added FROM brush_flow_tasks WHERE id = 1").Scan(&got)
	if got != 42 {
		t.Fatalf("DB total_added 被重置: %d", got)
	}
}

// seedBrushTask 直接落一条「用户已配好」的任务，带上两个默认关的保护开关（都打开）。
func seedBrushTask(t *testing.T, db *gorm.DB) uint {
	t.Helper()
	task := models.BrushFlowTask{
		Name: "t1", SiteID: 1, DownloaderID: 1, MaxSeeds: 5, Keyword: "kw",
		FreeOnly: true, DeleteRatio: 2.5, DeleteSeedHours: 72,
		ProtectHR: true, PreferPromo: true,
	}
	if err := db.Create(&task).Error; err != nil {
		t.Fatal(err)
	}
	return task.ID
}

func loadBrushTask(t *testing.T, db *gorm.DB, id uint) models.BrushFlowTask {
	t.Helper()
	var m models.BrushFlowTask
	if err := db.First(&m, id).Error; err != nil {
		t.Fatal(err)
	}
	return m
}

// TestBrush_UpdatePartialKeepsOtherFields 编辑是「改哪些发哪些」：请求里没带的字段保持原值。
//
// 回归：此前是全量替换。手机端的启用开关只发 {enabled}，一次就把任务的名字/站点/
// 下载器/全部阈值清空——点一下暂停，任务就废了。
func TestBrush_UpdatePartialKeepsOtherFields(t *testing.T) {
	r, db := setupBrushServer(t)
	id := seedBrushTask(t, db)

	rec := doBrush(t, r, http.MethodPut, "/brush/tasks/1", `{"enabled":false}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("update: %d %s", rec.Code, rec.Body.String())
	}
	m := loadBrushTask(t, db, id)
	if m.Enabled {
		t.Error("enabled 应已关闭")
	}
	if m.Name != "t1" || m.Keyword != "kw" || !m.FreeOnly || m.MaxSeeds != 5 ||
		m.SiteID != 1 || m.DownloaderID != 1 || m.DeleteRatio != 2.5 || m.DeleteSeedHours != 72 {
		t.Errorf("未发送的字段被改动: %+v", m)
	}
	if !m.ProtectHR || !m.PreferPromo {
		t.Error("未发送的保护开关被关闭")
	}
}

// TestBrush_UpdateOlderClientKeepsSwitches 不认识新字段的客户端保存一次，
// 用户打开的 H&R 保护不能被静默关掉——那会让下次扫删删掉考核中的种子。
func TestBrush_UpdateOlderClientKeepsSwitches(t *testing.T) {
	r, db := setupBrushServer(t)
	id := seedBrushTask(t, db)

	body := `{"name":"renamed","site_id":1,"downloader_id":1,"max_seeds":8,` +
		`"keyword":"kw2","free_only":true,"delete_ratio":3}`
	if rec := doBrush(t, r, http.MethodPut, "/brush/tasks/1", body); rec.Code != http.StatusOK {
		t.Fatalf("update: %d %s", rec.Code, rec.Body.String())
	}
	m := loadBrushTask(t, db, id)
	if m.Name != "renamed" || m.MaxSeeds != 8 || m.Keyword != "kw2" || m.DeleteRatio != 3 {
		t.Errorf("发送的字段应已更新: %+v", m)
	}
	if !m.ProtectHR || !m.PreferPromo {
		t.Error("旧客户端保存后保护开关被关闭")
	}
	if m.DeleteSeedHours != 72 {
		t.Errorf("未发送的阈值被改动: %v", m.DeleteSeedHours)
	}
}

// TestBrush_UpdateExplicitZeroIsWritten 显式传零值/false 必须写进去：
// 否则阈值清不掉、开关关不掉（struct 形式的 Updates 会跳过零值，map 形式不会）。
func TestBrush_UpdateExplicitZeroIsWritten(t *testing.T) {
	r, db := setupBrushServer(t)
	id := seedBrushTask(t, db)

	body := `{"delete_ratio":0,"delete_seed_hours":0,"protect_hr":false,` +
		`"free_only":false,"keyword":""}`
	if rec := doBrush(t, r, http.MethodPut, "/brush/tasks/1", body); rec.Code != http.StatusOK {
		t.Fatalf("update: %d %s", rec.Code, rec.Body.String())
	}
	m := loadBrushTask(t, db, id)
	if m.DeleteRatio != 0 || m.DeleteSeedHours != 0 || m.ProtectHR || m.FreeOnly || m.Keyword != "" {
		t.Errorf("显式传的零值未写入: %+v", m)
	}
	if !m.PreferPromo || m.Name != "t1" {
		t.Errorf("未发送的字段被改动: %+v", m)
	}
}

// TestBrush_UpdateIgnoresServerOwnedFields 统计/时间戳是服务端管控字段：
// 客户端即使带了也不写（按列更新的名单里没有它们）。
func TestBrush_UpdateIgnoresServerOwnedFields(t *testing.T) {
	r, db := setupBrushServer(t)
	id := seedBrushTask(t, db)
	if err := db.Exec("UPDATE brush_flow_tasks SET total_added = 42, last_error = 'boom' WHERE id = ?",
		id).Error; err != nil {
		t.Fatal(err)
	}

	body := `{"name":"n2","total_added":0,"total_deleted":99,"last_error":"",` +
		`"created_at":"2020-01-01T00:00:00Z"}`
	if rec := doBrush(t, r, http.MethodPut, "/brush/tasks/1", body); rec.Code != http.StatusOK {
		t.Fatalf("update: %d %s", rec.Code, rec.Body.String())
	}
	m := loadBrushTask(t, db, id)
	if m.TotalAdded != 42 || m.TotalDeleted != 0 || m.LastError != "boom" {
		t.Errorf("服务端管控字段被客户端改写: added=%d deleted=%d err=%q",
			m.TotalAdded, m.TotalDeleted, m.LastError)
	}
	if m.Name != "n2" {
		t.Errorf("可编辑字段未更新: %q", m.Name)
	}
}

// TestBrush_UpdateRejectsEmptyRequired 显式把名字/站点/下载器传空要拒绝；
// 没传则不校验（那表示不改）。
func TestBrush_UpdateRejectsEmptyRequired(t *testing.T) {
	r, db := setupBrushServer(t)
	id := seedBrushTask(t, db)
	for _, body := range []string{`{"name":""}`, `{"site_id":0}`, `{"downloader_id":0}`} {
		rec := doBrush(t, r, http.MethodPut, "/brush/tasks/1", body)
		if rec.Code != http.StatusBadRequest {
			t.Errorf("%s: status = %d, want 400", body, rec.Code)
		}
	}
	if m := loadBrushTask(t, db, id); m.Name != "t1" || m.SiteID != 1 || m.DownloaderID != 1 {
		t.Errorf("被拒的请求不应写库: %+v", m)
	}
}

// TestBrush_UpdateMissingTaskStill404 按列更新不丢「任务不存在」的判定。
func TestBrush_UpdateMissingTaskStill404(t *testing.T) {
	r, _ := setupBrushServer(t)
	for _, body := range []string{`{"enabled":true}`, `{"total_added":5}`, `{}`} {
		rec := doBrush(t, r, http.MethodPut, "/brush/tasks/9999", body)
		if rec.Code != http.StatusNotFound {
			t.Errorf("%s: status = %d, want 404", body, rec.Code)
		}
	}
}

// TestBrush_UpdateNoEditableFieldIsNoop 只带不可编辑的键（或空对象）：合法、不动库。
func TestBrush_UpdateNoEditableFieldIsNoop(t *testing.T) {
	r, db := setupBrushServer(t)
	id := seedBrushTask(t, db)
	for _, body := range []string{`{}`, `{"total_added":100,"unknown_field":"x"}`} {
		rec := doBrush(t, r, http.MethodPut, "/brush/tasks/1", body)
		if rec.Code != http.StatusOK {
			t.Errorf("%s: status = %d, want 200", body, rec.Code)
		}
	}
	if m := loadBrushTask(t, db, id); m.Name != "t1" || !m.ProtectHR || m.TotalAdded != 0 {
		t.Errorf("无可编辑字段时不应改动任务: %+v", m)
	}
}

// TestPresentJSONKeys 键名解析：只认顶层、有序、非对象不 panic。
func TestPresentJSONKeys(t *testing.T) {
	if got := presentJSONKeys([]byte(`{"b":1,"a":{"x":[1,2]},"c":null}`)); len(got) != 3 ||
		got[0] != "a" || got[1] != "b" || got[2] != "c" {
		t.Errorf("顶层键名: got %v", got)
	}
	for _, raw := range []string{"", "not json", "[1,2]", `"s"`, "null", "42"} {
		if got := presentJSONKeys([]byte(raw)); got != nil {
			t.Errorf("%q 应返回 nil, got %v", raw, got)
		}
	}
}
