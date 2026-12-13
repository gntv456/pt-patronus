// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

package version

import (
	"testing"

	"github.com/hxpt/ptpatronus/internal/site"
)

// TestVersionWellFormed 应用自身版本号必须是站点版本门认得的形状。
//
// 为什么重要：站点定义的 min_app_version 用 site.WellFormedVersion 判断「这个
// 版本串本身对不对」。Version 是 var（ldflags 构建期注入）——注入一个带空格
// 或 "v" 前缀的脏值时，带版本门的定义会被整体判为不适用，用户看到的是
// 「部分站点突然没了」而不是「版本号写错了」。
//
// 判据直接用 site 的函数而不是这里另写一套：版本形状只能有一个真源。
func TestVersionWellFormed(t *testing.T) {
	if !site.WellFormedVersion(Version) {
		t.Fatalf("Version = %q 不是合法版本号（应为纯数字段，形如 1.03.32）", Version)
	}
}

// TestVersionNotEmpty 空串在比较器里被当成 0，会让所有带版本门的定义都生效——
// 包括那些明确要求更高版本的。ldflags 注入失败（变量名写错）时的典型症状就是空串。
func TestVersionNotEmpty(t *testing.T) {
	if Version == "" {
		t.Fatal("Version 为空：ldflags 注入了空值，或本文件被改坏")
	}
}
