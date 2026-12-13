// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

package v1

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"github.com/hxpt/ptpatronus/internal/core/event"
	"github.com/hxpt/ptpatronus/internal/db/models"
	"github.com/hxpt/ptpatronus/internal/db/oper"
	"github.com/hxpt/ptpatronus/internal/plugins"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// newInstanceSaveRouter 起一个只挂分身路由的真实栈：handler → Manager → oper → SQLite。
// 要测的是「请求体长什么样 → 库里落成什么」，中间任何一层换成桩都会漏掉契约。
func newInstanceSaveRouter(t *testing.T) (*gin.Engine, *gorm.DB) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	db, err := gorm.Open(sqlite.Open(t.TempDir()+"/inst.db"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if sqlDB, e := db.DB(); e == nil {
			_ = sqlDB.Close()
		}
	})
	if err := db.AutoMigrate(&models.PluginInstance{}, &models.PluginState{},
		&models.PluginLog{}, &models.PluginKV{}, &models.PluginRelease{},
		&models.SystemConfig{}); err != nil {
		t.Fatal(err)
	}
	m := plugins.NewManager(db, event.New(), nil, nil, nil)
	m.SetMarketOper(oper.NewPluginMarketOper(db))
	r := gin.New()
	h := NewPluginHandler(m, nil)
	r.PUT("/plugins/:id/instances/:key", h.SavePluginInstanceConfig)
	return r, db
}

// putInstance 发请求并返回状态码。
func putInstance(t *testing.T, r *gin.Engine, body string) int {
	t.Helper()
	req := httptest.NewRequest(http.MethodPut, "/plugins/webhook/instances/main",
		strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	return rec.Code
}

func storedConfig(t *testing.T, db *gorm.DB) string {
	t.Helper()
	var it models.PluginInstance
	if err := db.Where("plugin_id = ? AND instance_key = ?", "webhook", "main").
		First(&it).Error; err != nil {
		t.Fatal(err)
	}
	return it.ConfigJSON
}

// TestSaveInstanceWithoutConfigKeepsStored 请求体不带 config = 只切换启用态。
//
// 回归：从前 config 缺省被编成 "{}" 无条件覆盖——任何只发 {"enable": true} 的
// 客户端都会抹掉分身配置。界面的启用开关正是这么调的。
func TestSaveInstanceWithoutConfigKeepsStored(t *testing.T) {
	r, db := newInstanceSaveRouter(t)
	const want = `{"url":"https://hook.example/x","retries":3}`
	if err := db.Create(&models.PluginInstance{PluginID: "webhook",
		InstanceKey: "main", ConfigJSON: want, Enabled: true}).Error; err != nil {
		t.Fatal(err)
	}

	if code := putInstance(t, r, `{"enable":false}`); code != http.StatusOK {
		t.Fatalf("状态码 = %d, want 200", code)
	}
	if got := storedConfig(t, db); got != want {
		t.Errorf("不带 config 的请求把配置改掉了：\n got %s\nwant %s", got, want)
	}
	var it models.PluginInstance
	db.Where("plugin_id = ?", "webhook").First(&it)
	if it.Enabled {
		t.Error("启用态没有切换")
	}
}

// TestSaveInstanceWithEmptyConfigObjectKeepsStored 显式传 "config": {} 同样不改配置。
//
// {} 与缺省在 JSON 里是两个值，但对这个端点含义相同：调用方没有配置可写。
// 界面从前就是显式传 {} 的，只修「缺省」这一半保护不到它。
func TestSaveInstanceWithEmptyConfigObjectKeepsStored(t *testing.T) {
	r, db := newInstanceSaveRouter(t)
	const want = `{"url":"https://hook.example/x"}`
	db.Create(&models.PluginInstance{PluginID: "webhook", InstanceKey: "main",
		ConfigJSON: want, Enabled: false})

	if code := putInstance(t, r, `{"enable":true,"config":{}}`); code != http.StatusOK {
		t.Fatalf("状态码 = %d, want 200", code)
	}
	if got := storedConfig(t, db); got != want {
		t.Errorf(`显式传 "config": {} 把配置抹掉了：got %s`, got)
	}
}

// TestSaveInstanceWithConfigWrites 对照：带了真实配置时照常写入。
// 没有这条，上面两条可能只是因为「配置永远写不进去」而通过。
func TestSaveInstanceWithConfigWrites(t *testing.T) {
	r, db := newInstanceSaveRouter(t)
	db.Create(&models.PluginInstance{PluginID: "webhook", InstanceKey: "main",
		ConfigJSON: `{"old":true}`, Enabled: false})

	body, _ := json.Marshal(map[string]any{
		"enable": true,
		"config": map[string]any{"url": "https://new.example"},
	})
	if code := putInstance(t, r, string(body)); code != http.StatusOK {
		t.Fatalf("状态码 = %d, want 200", code)
	}
	if got := storedConfig(t, db); !strings.Contains(got, "https://new.example") ||
		strings.Contains(got, "old") {
		t.Errorf("带配置的保存没生效：%s", got)
	}
}

// TestSaveInstanceRequiresEnable 缺 enable 仍是参数错误（契约的必填部分没放松）。
func TestSaveInstanceRequiresEnable(t *testing.T) {
	r, _ := newInstanceSaveRouter(t)
	if code := putInstance(t, r, `{}`); code != http.StatusBadRequest {
		t.Errorf("缺 enable 的状态码 = %d, want 400", code)
	}
}
