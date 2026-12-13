// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

package tgbot

import "testing"

// 入站鉴权：谁能使唤这个 bot。bot 能搜种/订阅/整理，等于把下载器交给对话另一头的人，
// 所以「白名单为空」在白名单模式下必须是谁都不放行，而不是谁都能放行。
func TestNormalizeAuthMode(t *testing.T) {
	cases := []struct {
		name     string
		raw      string
		hasList  bool
		want     AuthMode
		wantOpen bool
	}{
		{"显式 allowlist", "allowlist", false, AuthAllowlist, false},
		{"显式 open", "open", false, AuthOpen, true},
		{"显式 legacy_open", "legacy_open", false, AuthLegacyOpen, true},
		{"旧配置无字段且无白名单 → 迁移为 legacy_open", "", false, AuthLegacyOpen, true},
		{"旧配置无字段但有白名单 → allowlist", "", true, AuthAllowlist, false},
		{"脏值且有白名单 → allowlist", "garbage", true, AuthAllowlist, false},
		// 回归：脏值且无白名单曾落到「对所有人开放」。拼错 alowlist 的用户以为自己开了
		// 白名单保护，实际是全开——bot 能搜种/订阅/整理。失败方向必须是 fail-closed。
		{"脏值且无白名单 → allowlist（fail-closed）", "garbage", false, AuthAllowlist, false},
		{"拼错的 allowlist → fail-closed", "alowlist", false, AuthAllowlist, false},
		{"大小写不符 → fail-closed（不做大小写归一）", "Allowlist", false, AuthAllowlist, false},
		{"带空格 → fail-closed", " open ", false, AuthAllowlist, false},
		{"旧值 open 的变体不算显式开放", "OPEN", false, AuthAllowlist, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := normalizeAuthMode(c.raw, c.hasList)
			if got != c.want {
				t.Fatalf("mode = %q, want %q", got, c.want)
			}
			if got.IsOpen() != c.wantOpen {
				t.Fatalf("IsOpen = %v, want %v", got.IsOpen(), c.wantOpen)
			}
			// fail-closed 的保证要落到放行判定上：非开放模式下无人被放行（无白名单时）。
			if !c.wantOpen && userAllowed(got, map[int64]bool{}, 42) {
				t.Fatalf("模式 %q 不开放，却放行了白名单外的用户", got)
			}
		})
	}
}

func TestUserAllowed(t *testing.T) {
	list := map[int64]bool{42: true}
	cases := []struct {
		name    string
		mode    AuthMode
		uid     int64
		allowed map[int64]bool
		want    bool
	}{
		{"allowlist：名单内放行", AuthAllowlist, 42, list, true},
		{"allowlist：名单外拒绝", AuthAllowlist, 7, list, false},
		{"allowlist：空名单 → 谁都不放行（fail-closed）", AuthAllowlist, 42, map[int64]bool{}, false},
		{"open：任何人放行", AuthOpen, 7, list, true},
		{"legacy_open：任何人放行（保持旧行为）", AuthLegacyOpen, 7, nil, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := userAllowed(c.mode, c.allowed, c.uid); got != c.want {
				t.Fatalf("userAllowed = %v, want %v", got, c.want)
			}
		})
	}
}
