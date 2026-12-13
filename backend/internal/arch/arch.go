// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

// Package arch 是后端包依赖方向的契约门禁：底层不得 import 上层。
//
// 为什么需要：这个仓库的分层是事实存在的（73 个包、289 条内部依赖里方向错误的
// 只有个位数），但此前从未写成规则——靠「大家心照不宣」。心照不宣的东西在包数
// 增长、新人加入、赶工期时必然松动：底座悄悄 import 一个上层包，依赖图从菱形
// 长成网，直到某天出现 import 环、编译器才报错，那时要拆的已经是一团。
//
// 规则刻意最小：只管「方向」，不管「同层谁依赖谁」——同层协作是正常的，
// 真正会失控的只有低层反依赖高层这一种。
//
// 已知的历史越界登记在 allowlist.txt，只许删不许加（棘轮，与行数门禁同一哲学）。
// 这样门禁可以立刻上线而不必先做一轮重构。
package arch

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

// importPath 是本模块根。
const importPath = "github.com/hxpt/ptpatronus/"

// 层号：越小越底层。低层不得 import 高层。
const (
	LayerBase    = 0 // 底座：被所有人依赖
	LayerDomain  = 1 // 领域：业务对象与存储
	LayerService = 2 // 服务：编排领域对象做事
	LayerWiring  = 3 // 编排：HTTP 路由与进程装配
)

// 分层清单。匹配方式：包名等于前缀，或以前缀 + "/" 开头。
var (
	layer0 = []string{
		"core", "httpclient", "httpgate", "errtext", "scheduler", "event", "module",
		"api/errcode", // 只依赖 errtext，本质是错误码定义而非 HTTP 层
		"db/models",
		"arch", // 只依赖标准库的纯工具包，不约束谁能用它
	}
	layer2 = []string{
		"chain", "automation", "plugins", "aiagent", "auth", "monitor",
		// 工作流节点是「调 chain 干活」的实现，与 automation 同性质（10 个文件 import chain）。
		"workflow/nodes",
	}
	layer3 = []string{"app", "api"} // api/errcode 已在 layer0 先行匹配
)

// under 报告包 rel 是否就是 prefix 或其子包。
func under(rel, prefix string) bool {
	return rel == prefix || strings.HasPrefix(rel, prefix+"/")
}

// in 返回 rel 命中的清单里第一个前缀，未命中返回空串。
func in(rel string, prefixes []string) string {
	for _, p := range prefixes {
		if under(rel, p) {
			return p
		}
	}
	return ""
}

// Rule 把一个内部包归到某一层。返回层号与是否受管。
//
// 归层依据是「它被谁依赖」而不是目录名：
//   - 层 0 底座：被所有人依赖、自己几乎不依赖别人。
//   - 层 1 领域：业务对象与存储（site、db/oper、downloader、notice、workflow/nodes…）。
//   - 层 2 服务：编排领域对象做事；auth/monitor 带网络监听但仍是服务。
//   - 层 3 编排：HTTP 路由与进程装配，最外层。
//
// 判定顺序即优先级：api/errcode 必须先于 api 匹配到层 0。
func Rule(pkg string) (layer int, managed bool) {
	if !strings.HasPrefix(pkg, importPath+"internal/") {
		return 0, false // cmd/* 等入口不受管
	}
	rel := strings.TrimPrefix(pkg, importPath+"internal/")
	switch {
	case in(rel, layer0) != "":
		return LayerBase, true
	case in(rel, layer3) != "":
		return LayerWiring, true
	case in(rel, layer2) != "":
		return LayerService, true
	default:
		return LayerDomain, true
	}
}

// Edge 是一条内部依赖：From import To。
type Edge struct {
	From, To string
	// File 是出现该 import 的源文件（相对扫描根），用于报错定位。
	File string
}

// Violation 是一条越界依赖。
type Violation struct {
	Edge
	FromLayer, ToLayer int
}

// Key 是越界的去重键，与 allowlist.txt 一行同形。
//
// 去掉模块路径与 internal/ 前缀（如 `errtext -> downloader`）：白名单是给人读、
// 给人删的，越短越好；模块路径改名也不必跟着改。
func (v Violation) Key() string {
	return trimInternal(short(v.From)) + " -> " + trimInternal(short(v.To))
}

// short 去掉模块前缀，便于阅读。
func short(pkg string) string { return strings.TrimPrefix(pkg, importPath) }

// trimInternal 去掉 internal/ 前缀。
func trimInternal(pkg string) string {
	return strings.TrimPrefix(pkg, "internal/")
}

// skipDirs 扫描时不进入的目录名。
var skipDirs = map[string]bool{"vendor": true, "node_modules": true}

// ScanImports 扫描 root 下的 Go 源文件，返回全部内部依赖边。
//
// 用 go/parser 读 import 段而不是调 `go list`：门禁要在任何有 Go 工具链的
// 环境里都能跑（含测试内），不依赖工作目录与 exec。
// 跳过 _test.go（测试可以 import 任何层来做集成验证）与 vendor。
func ScanImports(root string) ([]Edge, error) {
	var edges []Edge
	walk := func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			name := info.Name()
			if skipDirs[name] || strings.HasPrefix(name, ".") {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		from := pkgOf(root, path)
		if from == "" {
			return nil
		}
		fset := token.NewFileSet()
		f, perr := parser.ParseFile(fset, path, nil, parser.ImportsOnly)
		if perr != nil {
			return nil // 语法错误交给编译器报，门禁不重复出声
		}
		rel, _ := filepath.Rel(root, path)
		for _, imp := range f.Imports {
			s, _ := strconv.Unquote(imp.Path.Value)
			if !strings.HasPrefix(s, importPath+"internal/") {
				continue
			}
			edges = append(edges, Edge{From: from, To: s, File: filepath.ToSlash(rel)})
		}
		return nil
	}
	return edges, filepath.Walk(root, walk)
}

// pkgOf 由文件路径推出 import path（目录名即包路径）。
// 不在 internal/ 下的文件返回空串（入口与顶层散包不受管）。
func pkgOf(root, path string) string {
	rel, err := filepath.Rel(root, filepath.Dir(path))
	if err != nil || rel == "." || strings.HasPrefix(rel, "..") {
		return ""
	}
	rel = filepath.ToSlash(rel)
	if !strings.HasPrefix(rel, "internal/") {
		return ""
	}
	return importPath + rel
}

// Check 对依赖边应用分层规则，返回全部越界（按 From、To 排序，输出稳定）。
func Check(edges []Edge) []Violation {
	var out []Violation
	seen := map[Edge]bool{}
	for _, e := range edges {
		fl, fm := Rule(e.From)
		tl, tm := Rule(e.To)
		if !fm || !tm || tl <= fl {
			continue
		}
		if seen[e] {
			continue
		}
		seen[e] = true
		out = append(out, Violation{Edge: e, FromLayer: fl, ToLayer: tl})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].From != out[j].From {
			return out[i].From < out[j].From
		}
		return out[i].To < out[j].To
	})
	return out
}
