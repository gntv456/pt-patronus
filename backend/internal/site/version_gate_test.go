// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

package site

import "testing"

// TestCompareVersions 版本比较：逐段数值比较，不是字符串序。
// 1.03.9 < 1.03.10 是这条比较器存在的全部理由——字符串序会把 "9" 排在 "10" 后面，
// 于是「需要 ≥ 1.03.10」的门控对着 1.03.9 误判为已满足。
func TestCompareVersions(t *testing.T) {
	cases := []struct {
		a, b string
		want int // -1 / 0 / 1
	}{
		{"1.03.9", "1.03.10", -1},
		{"1.03.10", "1.03.9", 1},
		{"1.03.27", "1.03.27", 0},
		{"1.3", "1.03", 0},       // 前导零不计
		{"1.03", "1.03.1", -1},   // 段数不齐，短侧补 0
		{"1.04.0", "1.03.99", 1}, // 高段优先
		{"2.0", "1.99.99", 1},
		{"1.03.28-beta", "1.03.28", 0}, // 尾巴容忍：取前导数字
		{"", "1.0", -1},                // 空串按 0
	}
	for _, tc := range cases {
		if got := CompareVersions(tc.a, tc.b); got != tc.want {
			t.Errorf("CompareVersions(%q, %q) = %d, want %d", tc.a, tc.b, got, tc.want)
		}
	}
}

// TestVersionSatisfiesMin 门控语义：appVersion >= min 即满足；min 为空恒满足；
// 无版本上下文（appVersion 为空）不门控。
func TestVersionSatisfiesMin(t *testing.T) {
	cases := []struct {
		name            string
		appVersion, min string
		want            bool
	}{
		{"刚好等于", "1.03.28", "1.03.28", true},
		{"高于", "1.03.30", "1.03.28", true},
		{"低于", "1.03.27", "1.03.28", false},
		{"数值比较非字符串序", "1.03.10", "1.03.9", true},
		{"min 为空恒满足", "0.0.1", "", true},
		{"无版本上下文不门控", "", "99.0.0", true},
		{"两侧空白容忍", " 1.03.28 ", " 1.03.27 ", true},
	}
	for _, tc := range cases {
		if got := VersionSatisfiesMin(tc.appVersion, tc.min); got != tc.want {
			t.Errorf("%s: VersionSatisfiesMin(%q, %q) = %v, want %v",
				tc.name, tc.appVersion, tc.min, got, tc.want)
		}
	}
}

// TestWellFormedVersion 严格版本串：纯数字段、点分隔、无空段。
// 比较器对脏输入「按 0 计」是加载期的容错；本函数是提交前的把关，两者不能混用——
// 否则 "v1.3" 会被算成版本 0，门控静默判错。
func TestWellFormedVersion(t *testing.T) {
	good := []string{"1", "1.03", "1.03.28", "0", "10.20.30.40"}
	for _, v := range good {
		if !WellFormedVersion(v) {
			t.Errorf("WellFormedVersion(%q) = false, want true", v)
		}
	}
	bad := []string{
		"",             // 空
		"v1.3",         // 前缀字母
		"latest",       // 非版本
		"1.03.x",       // 段内字母
		"1..3",         // 空段
		"1.",           // 尾点
		".1",           // 首点
		"1.03.28-beta", // 带尾巴（比较器容忍，但不是合法的声明值）
		" 1.03",        // 前导空白（调用方应先 TrimSpace，这里不替它擦）
		"1,03",         // 非点分隔符
	}
	for _, v := range bad {
		if WellFormedVersion(v) {
			t.Errorf("WellFormedVersion(%q) = true, want false", v)
		}
	}
}
