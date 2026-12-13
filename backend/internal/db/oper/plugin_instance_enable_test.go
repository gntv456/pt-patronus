// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

package oper

import (
	"strings"
	"testing"

	"github.com/hxpt/ptpatronus/internal/db/models"
)

// TestSetInstanceEnabledKeepsConfig 只切启用态：config_json 一个字节都不动。
//
// 回归：切换启用态此前只能走 SaveInstanceConfig(…, "{}", enabled)，空配置被
// 无条件落库——点一下开关，分身配置就没了。
func TestSetInstanceEnabledKeepsConfig(t *testing.T) {
	_, o := newPluginMarketDB(t)
	if _, err := o.CreateInstance("p", "k", `{"url":"https://a","n":3}`); err != nil {
		t.Fatal(err)
	}
	if err := o.SetInstanceEnabled("p", "k", false); err != nil {
		t.Fatal(err)
	}
	got, err := o.GetInstance("p", "k")
	if err != nil {
		t.Fatal(err)
	}
	if got.Enabled || got.ConfigJSON != `{"url":"https://a","n":3}` {
		t.Fatalf("只该改启用态，got enabled=%v config=%q", got.Enabled, got.ConfigJSON)
	}
}

// TestSetInstanceEnabledRejectsMissing 分身不存在时报错：条件 UPDATE 未命中
// 不算成功（#274 那一族）。
func TestSetInstanceEnabledRejectsMissing(t *testing.T) {
	_, o := newPluginMarketDB(t)
	err := o.SetInstanceEnabled("nope", "main", true)
	if err == nil {
		t.Fatal("分身不存在却返回成功——界面会显示已切换")
	}
	if !strings.Contains(err.Error(), "plugin instance missing") {
		t.Fatalf("应报实例不存在，got %v", err)
	}
}

// TestInstanceUniqueIndexRejectsDuplicate 同名分身绕过应用层查重直接落库时，
// 被唯一索引 uk_plugin_inst 挡住。
//
// CreateInstance 是先查后建：两个并发请求都能通过查重。库里若没有唯一索引，
// 同名分身就会落下来，之后按 (plugin_id, instance_key) 取配置随机命中其一
// ——用户改的是 A、生效的是 B。唯一可靠的兜底只能在数据库这一层。
func TestInstanceUniqueIndexRejectsDuplicate(t *testing.T) {
	db, o := newPluginMarketDB(t)
	if _, err := o.CreateInstance("p", "k", "{}"); err != nil {
		t.Fatal(err)
	}
	// 绕过 CreateInstance，直接落库。
	err := db.Create(&models.PluginInstance{PluginID: "p", InstanceKey: "k"}).Error
	if err == nil {
		t.Fatal("同名分身直接落库竟然成功——唯一索引没生效")
	}
	if !strings.Contains(err.Error(), "UNIQUE constraint failed") {
		t.Fatalf("应被唯一索引挡住，got %v", err)
	}
	// 不同插件的同名分身不受影响（唯一键含 plugin_id）。
	if err := db.Create(&models.PluginInstance{PluginID: "q", InstanceKey: "k"}).Error; err != nil {
		t.Fatalf("不同插件的同名分身不该被挡: %v", err)
	}
	// 同插件不同名的分身照常能建。
	if _, err := o.CreateInstance("p", "k2", "{}"); err != nil {
		t.Fatalf("同插件不同名的分身不该被挡: %v", err)
	}
}
