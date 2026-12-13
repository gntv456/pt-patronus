// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

// agentrpc 与 internal/agent 各有一份 Command / Response / Entry / Chunk：agent 端
// 刻意不 import agentrpc（见 protocol.go 包注释，为打破 import 环）。两份定义靠
// 人工保持 JSON 对齐——任何一边改了键名或漏了 omitempty，编译照样通过，运行时
// 是服务端发的字段 agent 读不到（或反之），且只表现为「操作静默无效」。
// 所以这里断言的不是 Go 类型，而是两边反射出的线格式：每个字段的 JSON 键、
// 类型、omitempty、切片元素名，四样都得一致。
package agentrpc_test

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/hxpt/ptpatronus/internal/agent"
	"github.com/hxpt/ptpatronus/internal/agentrpc"
)

// fieldShape 是一个结构体字段在线上的样子。
type fieldShape struct {
	key  string // JSON 键名
	kind reflect.Kind
	elem string // 切片元素类型的名字（非切片为空）
	omit bool   // 是否带 omitempty
}

// shapeOf 反射出结构体每个字段的线格式，按 Go 字段名索引。
func shapeOf(t reflect.Type) map[string]fieldShape {
	out := map[string]fieldShape{}
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		tag := f.Tag.Get("json")
		key, rest, _ := strings.Cut(tag, ",")
		sh := fieldShape{key: key, kind: f.Type.Kind(), omit: rest != ""}
		if f.Type.Kind() == reflect.Slice {
			sh.elem = f.Type.Elem().Name()
		}
		out[f.Name] = sh
	}
	return out
}

// assertAligned 断言 server 侧与 agent 侧两个同形结构的线格式完全一致。
func assertAligned(tb testing.TB, server, agentSide any) {
	tb.Helper()
	s := shapeOf(reflect.TypeOf(server))
	a := shapeOf(reflect.TypeOf(agentSide))
	for name, want := range s {
		got, ok := a[name]
		if !ok {
			tb.Errorf("%T.%s 在 agent 侧没有同名字段（agent 读不到 `%s`）",
				server, name, want.key)
			continue
		}
		if got != want {
			tb.Errorf("%T.%s 线格式不一致：server=%+v agent=%+v", server, name, want, got)
		}
	}
	for name := range a {
		if _, ok := s[name]; !ok {
			tb.Errorf("agent 侧多出字段 %s（server 侧没有，永远收不到值）", name)
		}
	}
}

func TestCommandAlignedWithAgent(t *testing.T) {
	assertAligned(t, agentrpc.Command{}, agent.Command{})
}

func TestResponseAlignedWithAgent(t *testing.T) {
	assertAligned(t, agentrpc.Response{}, agent.Response{})
}

func TestEntryAlignedWithAgent(t *testing.T) {
	assertAligned(t, agentrpc.Entry{}, agent.Entry{})
}

func TestChunkAlignedWithAgent(t *testing.T) {
	assertAligned(t, agentrpc.Chunk{}, agent.Chunk{})
}

// TestShapeCheckDetectsDrift 判据正控：手写一个键名漂移的结构，必须被认出。
// 没有这条，上面四条可能只是因为 assertAligned 恒通过而「绿」。
func TestShapeCheckDetectsDrift(t *testing.T) {
	type aligned struct {
		Op string `json:"op"`
	}
	type renamed struct {
		Op string `json:"operation"` // 键名漂移
	}
	// 直接比 shapeOf 的输出，不经过 testing.TB 的失败路径。
	good := shapeOf(reflect.TypeOf(aligned{}))
	bad := shapeOf(reflect.TypeOf(renamed{}))
	if good["Op"] == bad["Op"] {
		t.Fatal("键名漂移没被认出：shapeOf 对两个不同的 tag 给出了相同结果")
	}
	if bad["Op"].key != "operation" {
		t.Fatalf("key = %q, want operation", bad["Op"].key)
	}
}

// TestOmitEmptySemantics 钉住两个容易被「顺手加上 omitempty」改坏的语义：
//   - Command 的零值序列化后必须带 "op" 和 "path"——agent 靠它们分发；
//   - Response.Entries 没有 omitempty，空列表输出 null，agent 端按 null 处理。
func TestOmitEmptySemantics(t *testing.T) {
	b, err := json.Marshal(agentrpc.Command{})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"op":""`, `"path":""`} {
		if !strings.Contains(string(b), want) {
			t.Errorf("零值 Command 序列化缺 %s：%s", want, b)
		}
	}
	if strings.Contains(string(b), `"new_name"`) {
		t.Errorf("零值 Command 不该带 omitempty 字段 new_name：%s", b)
	}

	rb, err := json.Marshal(agentrpc.Response{})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(rb), `"entries":null`) {
		t.Errorf("零值 Response.Entries 应为 null（无 omitempty）：%s", rb)
	}
}

// TestRoundTrip 一条真实的 move 命令在两份定义之间往返：server 侧序列化、
// agent 侧反序列化，字段值不丢。这是上面静态比对的运行时对照。
func TestRoundTrip(t *testing.T) {
	src := agentrpc.Command{
		Op: "move", Path: "/movies/a.mkv", DstDir: "/movies/2026/", Base: "/data",
	}
	b, err := json.Marshal(src)
	if err != nil {
		t.Fatal(err)
	}
	var got agent.Command
	if err := json.Unmarshal(b, &got); err != nil {
		t.Fatal(err)
	}
	if got.Op != src.Op || got.Path != src.Path || got.DstDir != src.DstDir || got.Base != src.Base {
		t.Fatalf("往返后字段丢失：sent %+v got %+v", src, got)
	}

	now := time.Date(2026, 12, 12, 1, 2, 3, 0, time.UTC)
	list := agent.Response{OK: true, Entries: []agent.Entry{
		{Name: "a.mkv", Path: "/movies/a.mkv", Size: 7, ModTime: now},
	}}
	lb, err := json.Marshal(list)
	if err != nil {
		t.Fatal(err)
	}
	var back agentrpc.Response
	if err := json.Unmarshal(lb, &back); err != nil {
		t.Fatal(err)
	}
	if !back.OK || len(back.Entries) != 1 || back.Entries[0].Name != "a.mkv" ||
		!back.Entries[0].ModTime.Equal(now) {
		t.Fatalf("list 响应往返后不一致：%+v", back)
	}
}
