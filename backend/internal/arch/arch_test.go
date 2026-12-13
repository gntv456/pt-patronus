// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

package arch

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// moduleRoot 从测试文件所在目录向上找 go.mod。
func moduleRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("找不到 go.mod：不在模块内运行？")
		}
		dir = parent
	}
}

// loadAllowlist 解析 allowlist.txt，返回键集合。
func loadAllowlist(t *testing.T) map[string]bool {
	t.Helper()
	file := filepath.Join(moduleRoot(t), "internal", "arch", "allowlist.txt")
	raw, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]bool{}
	for _, line := range strings.Split(string(raw), "\n") {
		line = strings.TrimSpace(strings.TrimSuffix(line, "\r"))
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		out[line] = true
	}
	return out
}

// TestNoNewLayeringViolations 门禁主体：真实仓库里不得出现白名单之外的越界依赖。
//
// 这条红了 = 有底层包 import 了上层包。请改设计而不是往 allowlist.txt 加行：
//   - 底座需要上层的信息 → 让上层把数据/回调注入进来（依赖倒置）；
//   - 只是为了一个哨兵错误 → 用 errtext.Register 之类的注册表；
//   - 确实是同层协作却被归错层 → 改 Rule 的分层清单，并在提交说明里讲清依据。
func TestNoNewLayeringViolations(t *testing.T) {
	root := moduleRoot(t)
	edges, err := ScanImports(root)
	if err != nil {
		t.Fatal(err)
	}
	// 先确认真的扫到了依赖——否则「零越界」只是因为一个文件都没读到。
	var internal int
	for _, e := range edges {
		if _, ok := Rule(e.From); ok {
			internal++
		}
	}
	if internal < 100 {
		t.Fatalf("只扫到 %d 条内部依赖，扫描器坏了（零越界是假绿）", internal)
	}

	allow := loadAllowlist(t)
	// 两条都按 Key 归并：同一条越界在多个源文件里 import 仍是同一件事。
	// 计数按条、文件名并排列出——白名单是按行登记的，报「3 条」而文件里
	// 只有 2 行，会让人去找不存在的第三行；修的时候又要知道每个文件在哪。
	keyedFresh := map[string][]string{}
	allowedSet := map[string]bool{}
	var freshOrder []string
	for _, v := range Check(edges) {
		key := v.Key()
		if allow[key] {
			allowedSet[key] = true
			continue
		}
		if _, ok := keyedFresh[key]; !ok {
			freshOrder = append(freshOrder, key)
		}
		keyedFresh[key] = append(keyedFresh[key], v.File)
	}
	if len(freshOrder) > 0 {
		var lines []string
		for _, key := range freshOrder {
			lines = append(lines, key+"  ("+strings.Join(keyedFresh[key], ", ")+")")
		}
		t.Fatalf("发现 %d 条新的分层越界（低层 import 了高层）：\n  %s\n\n"+
			"请改设计而不是往 internal/arch/allowlist.txt 加行。",
			len(freshOrder), strings.Join(lines, "\n  "))
	}
	t.Logf("已登记的历史越界 %d 条，新增越界 0 条", len(allowedSet))
}

// TestAllowlistNoStale 白名单里不许留「僵尸条目」。
//
// 一条越界被修掉后如果忘了从白名单删，它就变成永久豁免：将来有人重新引入
// 同样的越界，门禁不会响。所以白名单里的每一行都必须仍然对应一条真实存在的越界。
func TestAllowlistNoStale(t *testing.T) {
	edges, err := ScanImports(moduleRoot(t))
	if err != nil {
		t.Fatal(err)
	}
	live := map[string]bool{}
	for _, v := range Check(edges) {
		live[v.Key()] = true
	}
	var stale []string
	for key := range loadAllowlist(t) {
		if !live[key] {
			stale = append(stale, key)
		}
	}
	if len(stale) > 0 {
		t.Fatalf("allowlist.txt 里有 %d 条已经不再越界，请删掉（否则会变成永久豁免）：\n  %s",
			len(stale), strings.Join(stale, "\n  "))
	}
}

// TestRule 分层归属。重点钉住容易归错的：
//   - api/errcode 是底座（只依赖 errtext），不是 HTTP 层——必须先于 api 被匹配；
//   - workflow/nodes 是服务层：它是「调 chain 干活」的实现，与 automation 同性质。
//     归层服从事实（10 个文件 import chain），不服从「节点听起来像领域」的直觉。
func TestRule(t *testing.T) {
	cases := []struct {
		pkg   string
		layer int
	}{
		{"core/config", LayerBase},
		{"core", LayerBase},
		{"httpclient", LayerBase},
		{"httpgate", LayerBase},
		{"arch", LayerBase}, // 纯工具包，不约束谁能用
		{"api/errcode", LayerBase},
		{"db/models", LayerBase},
		{"db/oper", LayerDomain},
		{"site", LayerDomain},
		{"site/schemas", LayerDomain},
		{"notice", LayerDomain},
		{"chain", LayerService},
		{"automation", LayerService},
		{"monitor", LayerService},
		{"workflow/nodes", LayerService},
		{"api", LayerWiring},
		{"api/v1", LayerWiring},
		{"api/middleware", LayerWiring},
		{"app", LayerWiring},
	}
	for _, tc := range cases {
		l, m := Rule(importPath + "internal/" + tc.pkg)
		if l != tc.layer || !m {
			t.Errorf("Rule(internal/%s) = (%d, managed=%v), want (%d, true)",
				tc.pkg, l, m, tc.layer)
		}
	}
}

// TestRuleUnmanaged 不在 internal/ 下的包不受管：入口（cmd/*）、模块根的散包
// （definitions）、第三方。
func TestRuleUnmanaged(t *testing.T) {
	unmanaged := []string{
		importPath + "cmd/ptpatronus",
		importPath + "definitions",
		"github.com/other/x",
	}
	for _, pkg := range unmanaged {
		if _, m := Rule(pkg); m {
			t.Errorf("Rule(%q) 应不受管", pkg)
		}
	}
}

// TestCheckDetectsViolations 判据正控：手写的越界必须被认出，合法方向必须放过。
// 没有这条，上面两条门禁测试可能只是因为 Check 恒返回空而「通过」。
func TestCheckDetectsViolations(t *testing.T) {
	p := func(s string) string { return importPath + s }
	edges := []Edge{
		// 越界：低层 import 高层
		{From: p("internal/core/config"), To: p("internal/chain")}, // 0→2
		{From: p("internal/notice"), To: p("internal/api/v1")},     // 1→3
		{From: p("internal/db/oper"), To: p("internal/monitor")},   // 1→2 存储层依赖服务层
		// 合法：高层依赖低层
		{From: p("internal/app"), To: p("internal/chain")},         // 3→2
		{From: p("internal/chain"), To: p("internal/core/config")}, // 2→0
		// 合法：同层协作
		{From: p("internal/chain"), To: p("internal/automation")},
		{From: p("internal/workflow/nodes"), To: p("internal/chain")},
		// 合法：errcode 是底座，服务层可以依赖它
		{From: p("internal/auth"), To: p("internal/api/errcode")},
		// 不受管：入口
		{From: p("cmd/ptpatronus"), To: p("internal/app")},
	}
	got := Check(edges)
	if len(got) != 3 {
		t.Fatalf("应识别出 3 条越界，got %d: %+v", len(got), got)
	}
	want := []string{
		"core/config -> chain",
		"db/oper -> monitor",
		"notice -> api/v1",
	}
	for i, w := range want {
		if got[i].Key() != w {
			t.Errorf("越界[%d] = %q, want %q", i, got[i].Key(), w)
		}
	}
}
