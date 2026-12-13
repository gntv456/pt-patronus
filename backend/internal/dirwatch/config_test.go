// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

package dirwatch

import (
	"errors"
	"reflect"
	"testing"
)

// memKV 是内存里的 KVStore：val/err 控制 Get 的返回，sets 记录每次写入。
type memKV struct {
	val  string
	err  error
	sets []string
	fail bool // Get 不受影响，Set 报错
}

func (m *memKV) Get(string) (string, error) { return m.val, m.err }
func (m *memKV) Set(_, v string) error {
	if m.fail {
		return errors.New("只读")
	}
	m.sets = append(m.sets, v)
	return nil
}

// TestLoadDefaults 键不存在、读失败、内容损坏，三种情况都回退默认配置：
// 监视器拿着一份损坏的配置启动，比不启动更糟（按空目录列表静默「什么都没发生」）。
func TestLoadDefaults(t *testing.T) {
	// kv 用接口类型而不是 *memKV：*memKV 的 nil 指针装进接口后接口本身非 nil，
	// Load 里的 kv == nil 判断会落空（Go 的经典陷阱）。「没有存储」要传无类型 nil。
	cases := []struct {
		name string
		kv   KVStore
	}{
		{"nil store", nil},
		{"键不存在", &memKV{}},
		{"读失败", &memKV{err: errors.New("库锁了")}},
		{"内容损坏", &memKV{val: "{not json"}},
		{"类型不对", &memKV{val: `{"dirs":"not-an-array"}`}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := Load(tc.kv); !reflect.DeepEqual(got, DefaultConfig()) {
				t.Fatalf("Load() = %+v, want 默认 %+v", got, DefaultConfig())
			}
		})
	}
}

// TestLoadAppliesStored 读到合法配置时原样采用，不被默认值覆盖。
func TestLoadAppliesStored(t *testing.T) {
	raw := `{"enabled":true,"monitor_mode":"compatibility","debounce_ms":500,` +
		`"poll_interval_sec":11,"dirs":[{"path":"/in","library_path":"/lib"}]}`
	got := Load(&memKV{val: raw})
	want := Config{
		Enabled: true, MonitorMode: "compatibility", DebounceMs: 500, PollIntervalSec: 11,
		Dirs: []WatchedDir{{Path: "/in", LibraryPath: "/lib"}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Load() = %+v, want %+v", got, want)
	}
}

// TestLoadHealsPartial 缺字段与非法值逐项修复，而不是整份丢弃：
// 用户只配了一个目录、没碰过 debounce，不该因此丢掉那个目录。
func TestLoadHealsPartial(t *testing.T) {
	got := Load(&memKV{val: `{"enabled":true,"debounce_ms":-1,"dirs":null}`})
	if !got.Enabled {
		t.Error("已存的 enabled=true 被丢弃")
	}
	if got.DebounceMs != DefaultConfig().DebounceMs {
		t.Errorf("DebounceMs = %d, want 回退为 %d", got.DebounceMs, DefaultConfig().DebounceMs)
	}
	if got.MonitorMode != "auto" {
		t.Errorf("MonitorMode = %q, want auto", got.MonitorMode)
	}
	if got.Dirs == nil {
		t.Error("Dirs 为 nil，前端拿到的是 null 而不是 []")
	}
}

// TestSaveRoundTrip 存进去再读出来不变。
func TestSaveRoundTrip(t *testing.T) {
	kv := &memKV{}
	want := Config{Enabled: true, MonitorMode: "auto", DebounceMs: 3000,
		Dirs: []WatchedDir{{Path: "/a", LibraryPath: "/b"}}}
	if err := Save(kv, want); err != nil {
		t.Fatal(err)
	}
	if len(kv.sets) != 1 {
		t.Fatalf("写入次数 = %d, want 1", len(kv.sets))
	}
	if got := Load(&memKV{val: kv.sets[0]}); !reflect.DeepEqual(got, want) {
		t.Fatalf("往返后 = %+v, want %+v", got, want)
	}
}

// TestSaveNilStoreIsNoop nil store 时静默成功：Save 的契约是不管存储是否接上
// 都不 panic，调用方不必逐处判空。
func TestSaveNilStoreIsNoop(t *testing.T) {
	if err := Save(nil, DefaultConfig()); err != nil {
		t.Fatalf("Save(nil) = %v, want nil", err)
	}
}

// TestSavePropagatesError 写失败必须报出来：静默丢弃会让用户以为配置已保存。
func TestSavePropagatesError(t *testing.T) {
	if err := Save(&memKV{fail: true}, DefaultConfig()); err == nil {
		t.Fatal("写失败却返回 nil")
	}
}

// TestRedacted 键名是 API 对外的形状，前端按这些名字取值。
func TestRedacted(t *testing.T) {
	got := Redacted(Config{Enabled: true, MonitorMode: "compatibility", DebounceMs: 7,
		PollIntervalSec: 9, Dirs: []WatchedDir{{Path: "/in"}}})
	want := map[string]any{
		"enabled": true, "monitor_mode": "compatibility", "debounce_ms": 7,
		"poll_interval_sec": 9,
		"dirs":              []WatchedDir{{Path: "/in"}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Redacted() = %#v, want %#v", got, want)
	}
}
