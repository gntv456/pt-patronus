// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

package plugins

import (
	"testing"

	"github.com/hxpt/ptpatronus/internal/core/event"
	"github.com/hxpt/ptpatronus/internal/db/models"
	"github.com/hxpt/ptpatronus/internal/db/oper"
)

// newInstanceManager 造一个装配了市场运营层的 Manager。
func newInstanceManager(t *testing.T) (*Manager, *oper.PluginMarketOper) {
	t.Helper()
	db := newPluginTestDB(t)
	if err := db.AutoMigrate(&models.PluginInstance{}); err != nil {
		t.Fatalf("migrate plugin_instances: %v", err)
	}
	mop := oper.NewPluginMarketOper(db)
	m := NewManager(db, event.New(), nil, nil, nil)
	m.SetMarketOper(mop)
	return m, mop
}

// TestToggleInstanceKeepsConfig 切换分身启用态不得动配置。
//
// 回归：从前这条路径无条件把 config_json 落库，而界面切换启用态时传的是空配置
// ——点一下开关，用户配好的分身内容就被抹成 {}，且没有任何报错。
func TestToggleInstanceKeepsConfig(t *testing.T) {
	m, _ := newInstanceManager(t)
	if _, err := m.CreatePluginInstance("webhook", "分身-2", `{"url":"https://a"}`); err != nil {
		t.Fatal(err)
	}

	// configJSON 为空 = 只切换启用态。
	if err := m.SavePluginInstanceConfig("webhook", "分身-2", "", false); err != nil {
		t.Fatal(err)
	}
	insts, err := m.PluginInstances("webhook")
	if err != nil || len(insts) != 1 {
		t.Fatalf("instances: %+v %v", insts, err)
	}
	if insts[0].Enabled {
		t.Error("启用态没有切换")
	}
	if insts[0].ConfigJSON != `{"url":"https://a"}` {
		t.Errorf("切换启用态把配置抹掉了：%q", insts[0].ConfigJSON)
	}

	// 对照：真的带了配置时照常写入（别把「不改」做成「永远不写」）。
	if err := m.SavePluginInstanceConfig("webhook", "分身-2", `{"url":"https://b"}`, true); err != nil {
		t.Fatal(err)
	}
	insts, _ = m.PluginInstances("webhook")
	if insts[0].ConfigJSON != `{"url":"https://b"}` || !insts[0].Enabled {
		t.Errorf("带配置的保存没生效：%+v", insts[0])
	}
}

// TestSetInstanceEnabledOper oper 层：只改 enabled 与 updated_at。
func TestSetInstanceEnabledOper(t *testing.T) {
	_, o := newInstanceManager(t)
	if _, err := o.CreateInstance("p", "k", `{"a":1,"b":"两个值"}`); err != nil {
		t.Fatal(err)
	}
	if err := o.SetInstanceEnabled("p", "k", false); err != nil {
		t.Fatal(err)
	}
	got, err := o.GetInstance("p", "k")
	if err != nil {
		t.Fatal(err)
	}
	if got.Enabled || got.ConfigJSON != `{"a":1,"b":"两个值"}` {
		t.Fatalf("只该改启用态，got enabled=%v config=%q", got.Enabled, got.ConfigJSON)
	}
	// 分身不存在时必须报错（与 SaveInstanceConfig 同一口径），不能静默成功。
	if err := o.SetInstanceEnabled("p", "nope", true); err == nil {
		t.Fatal("分身不存在却返回成功——界面会显示已切换")
	}
}
