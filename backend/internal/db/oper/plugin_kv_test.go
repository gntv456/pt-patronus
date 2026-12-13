// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

package oper

import (
	"errors"
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/hxpt/ptpatronus/internal/db/models"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func newKVDB(t *testing.T) (*gorm.DB, *PluginKVOper) {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(t.TempDir()+"/kv.db"), &gorm.Config{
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
	if err := db.AutoMigrate(&models.PluginKV{}); err != nil {
		t.Fatal(err)
	}
	return db, NewPluginKVOper(db)
}

// TestKVIsolation 插件之间读写互不可见。
//
// 隔离靠的是「plugin_id 来自连接身份、不来自请求内容」：插件在自己的 Host API 上
// 只能给 key，给不了 plugin_id。这条不变量一旦破（比如有人为了「共享状态」加个
// 可选的 plugin 参数），一个插件就能读到另一个插件的 token / cookie 缓存。
// 这条用例是那个方向的护栏。
func TestKVIsolation(t *testing.T) {
	_, o := newKVDB(t)
	if err := o.KVSet("plugin-a", "token", map[string]any{"v": "secret-of-a"}); err != nil {
		t.Fatal(err)
	}

	// B 读不到 A 的同名 key：语义是「不存在」，不是「空值」也不是报错。
	var got map[string]any
	if err := o.KVGet("plugin-b", "token", &got); !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Fatalf("插件 B 读到了插件 A 的 key：err=%v value=%v", err, got)
	}

	// B 写同名 key 不覆盖 A。
	if err := o.KVSet("plugin-b", "token", "secret-of-b"); err != nil {
		t.Fatal(err)
	}
	var a map[string]any
	if err := o.KVGet("plugin-a", "token", &a); err != nil || a["v"] != "secret-of-a" {
		t.Fatalf("插件 B 的写入覆盖了插件 A 的值：err=%v value=%v", err, a)
	}

	// B 删同名 key 不影响 A。
	if err := o.KVDelete("plugin-b", "token"); err != nil {
		t.Fatal(err)
	}
	if err := o.KVGet("plugin-a", "token", &a); err != nil {
		t.Fatalf("插件 B 的删除删掉了插件 A 的 key：%v", err)
	}
}

// TestKVRoundTrip 同一插件内读写删的基本语义。
func TestKVRoundTrip(t *testing.T) {
	db, o := newKVDB(t)
	// 不存在 → ErrRecordNotFound（Host API 据此回 {"found": false}）。
	var s string
	if err := o.KVGet("p", "missing", &s); !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Fatalf("不存在的 key 应报 ErrRecordNotFound，got %v", err)
	}

	want := map[string]any{"n": 3.0, "list": []any{"x"}, "ok": true}
	if err := o.KVSet("p", "state", want); err != nil {
		t.Fatal(err)
	}
	var got map[string]any
	if err := o.KVGet("p", "state", &got); err != nil {
		t.Fatal(err)
	}
	if got["n"] != 3.0 || got["ok"] != true || len(got["list"].([]any)) != 1 {
		t.Fatalf("往返后不一致：%+v", got)
	}

	// upsert：同 key 再写是覆盖，不是报错也不是多一行。
	if err := o.KVSet("p", "state", "replaced"); err != nil {
		t.Fatalf("同 key 再写应覆盖，got %v", err)
	}
	var n int64
	if err := db.Model(&models.PluginKV{}).Count(&n).Error; err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Fatalf("upsert 后应只有 1 行，got %d", n)
	}
	var s2 string
	if err := o.KVGet("p", "state", &s2); err != nil || s2 != "replaced" {
		t.Fatalf("覆盖后读到 %q（err=%v）", s2, err)
	}

	// 删除幂等：删不存在的 key 不报错。
	if err := o.KVDelete("p", "state"); err != nil {
		t.Fatal(err)
	}
	if err := o.KVDelete("p", "state"); err != nil {
		t.Fatalf("重复删除应幂等，got %v", err)
	}
}

// TestKVGetWithNilOut out 为 nil 时只判断存在性，不 panic。
func TestKVGetWithNilOut(t *testing.T) {
	_, o := newKVDB(t)
	if err := o.KVSet("p", "k", 1); err != nil {
		t.Fatal(err)
	}
	if err := o.KVGet("p", "k", nil); err != nil {
		t.Fatalf("out=nil 应只判断存在性，got %v", err)
	}
}
