// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

// 内置站点定义的提交前门禁。
//
// 背景：定义加载器已有 6 类诊断（子目录跳过 / 未知键 / 重复 id / 坏正则 / 加载失败 /
// 需升级），但它们**都只在启动期跑**，且只诊断不否决——内置 definitions/*.yaml 里
// 哪一份坏了，要等用户装上启动后才在界面上看到。此前没有任何测试加载过这批内置文件
// （site 包的测试全用自造 fixture），所以这是内置定义唯一的提交前检查点。
//
// 为什么放在外部测试包 site_test：要同时 import definitions 与 site，包内测试做不到。
package site_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/hxpt/ptpatronus/definitions"
	"github.com/hxpt/ptpatronus/internal/site"
)

// loadBuiltin 载入全部内置定义（embed 在 FS 根目录，故 dir 传 "."）。
func loadBuiltin(t *testing.T) *site.Registry {
	t.Helper()
	r := site.NewRegistry()
	if err := r.LoadDefinitionsFS(definitions.FS, "."); err != nil {
		t.Fatalf("内置定义加载失败: %v", err)
	}
	return r
}

// TestBuiltinDefinitionsLoadClean 内置定义必须零诊断。
//
// 这条红了说明有一份 YAML 的某块配置不会生效：键名打错（整块蒸发）、两个文件同 id
// （前一份被顶掉）、读不出来。这些在运行期都只表现为「这个站抓不到东西」，
// 从提交前的这里拦住，比等用户报「某站一直空」便宜得多。
func TestBuiltinDefinitionsLoadClean(t *testing.T) {
	r := loadBuiltin(t)

	// 先确认真的加载到了东西——否则「零诊断」只是因为一个文件都没读进来。
	if n := len(r.Definitions()); n < 100 {
		t.Fatalf("内置定义只载入 %d 个，embed 或加载器坏了（诊断为零是假绿）", n)
	}

	diags := r.Diagnostics()
	if len(diags) == 0 {
		return
	}
	var lines []string
	for _, d := range diags {
		lines = append(lines, fmt.Sprintf("  [%s] %s: %s", d.Kind, d.File, d.Detail))
	}
	t.Fatalf("内置定义有 %d 条诊断，这些配置不会生效：\n%s",
		len(diags), strings.Join(lines, "\n"))
}

// TestBuiltinDefinitionsRegexpCompile 内置定义里的 regexp 族 pattern 必须都能编译。
//
// 与上一条分开：坏正则走的是另一套账本（启动体检，不进 Diagnostics）。
// 一条编不过的规则会「永远提不出值」，而界面上只显示该字段为空。
func TestBuiltinDefinitionsRegexpCompile(t *testing.T) {
	r := loadBuiltin(t)
	bad := r.RecordFilterPatternDiagnostics()
	if len(bad) == 0 {
		return
	}
	var lines []string
	for _, b := range bad {
		lines = append(lines, fmt.Sprintf("  %s %s [%s] %q → %s",
			b.Site, b.Path, b.Name, b.Pattern, b.Err))
	}
	t.Fatalf("内置定义有 %d 条正则编不出来，这些规则永远提不出值：\n%s",
		len(bad), strings.Join(lines, "\n"))
}

// TestBuiltinDefinitionsMinAppVersionWellFormed 写了 min_app_version 的定义，值必须是
// 合法版本串（如 1.03.28）。
//
// 版本比较器对字母「宽松处理、按 0 计」，所以 "v1.3" / "latest" / "1.03.x" 这类写法
// 不会报错，只会被算成一个错误的版本——门控于是静默判错（该拦的放行、该放的拦下）。
// 内置定义按约定不写此字段（与程序同版本发布天然满足），所以这条主要是给将来
// 谁往内置定义里加这个字段时兜底。
func TestBuiltinDefinitionsMinAppVersionWellFormed(t *testing.T) {
	r := loadBuiltin(t)
	for _, def := range r.Definitions() {
		v := strings.TrimSpace(def.MinAppVersion)
		if v == "" || site.WellFormedVersion(v) {
			continue
		}
		t.Errorf("定义 %s 的 min_app_version %q 不是合法版本串（形如 1.03.28）", def.ID, v)
	}
}
