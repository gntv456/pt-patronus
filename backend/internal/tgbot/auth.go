// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

package tgbot

import "log/slog"

// AuthMode 是入站消息的鉴权模式。
//
//   - AuthAllowlist：白名单模式。仅放行名单内用户；名单为空时**不响应任何人**
//     （fail-closed）。白名单本就是「限制谁能用」，空名单却等于全开，与字段语义相反。
//   - AuthOpen：显式开放。任何人都能用——这是用户明知后果后的选择。
//   - AuthLegacyOpen：旧配置（没有 auth_mode 字段）迁移而来。行为同 AuthOpen，
//     但只是「还没人做过选择」：启动时告警，界面提示去确认。用户在设置页保存一次
//     就会落到前两者之一，不再回来。
type AuthMode string

const (
	AuthAllowlist   AuthMode = "allowlist"
	AuthOpen        AuthMode = "open"
	AuthLegacyOpen  AuthMode = "legacy_open"
	authModeMissing AuthMode = ""
)

// normalizeAuthMode 把存储里的值归一成三种模式之一。
//
//   - 空串（旧配置没有这个字段）：迁移为 AuthLegacyOpen，保持升级前「留空=谁都能用」
//     的行为不变——不能因为一次升级让现有用户的 bot 突然不响应。
//   - 无法识别的非空值：按 AuthAllowlist 处理（fail-closed）。拼错的 "alowlist"、
//     手改配置写坏的值，都不是用户「选择开放」的证据；而 bot 能搜种、订阅、整理，
//     按开放处理的代价是把下载器交给任何知道 bot 的人。宁可暂时不响应（设置页
//     保存一次即恢复），也不能默默全开。
func normalizeAuthMode(raw string, hasAllowlist bool) AuthMode {
	mode, _ := normalizeAuthModeChecked(raw, hasAllowlist)
	return mode
}

// normalizeAuthModeChecked 同 normalizeAuthMode，并报告存储值是否为无法识别的非空值。
// 调用方据此在界面上提示——脏值被按白名单模式处理后，若白名单为空机器人不响应任何人，
// 不提示的话用户只看到「bot 不理人」，无从排查。
func normalizeAuthModeChecked(raw string, hasAllowlist bool) (AuthMode, bool) {
	switch AuthMode(raw) {
	case AuthAllowlist, AuthOpen, AuthLegacyOpen:
		return AuthMode(raw), false
	case authModeMissing:
		if hasAllowlist {
			return AuthAllowlist, false
		}
		return AuthLegacyOpen, false
	default:
		// 走到这里 raw 必然非空（空串已在上面按旧配置处理）。
		slog.Warn("SECURITY: Telegram bot 的 auth_mode 无法识别，已按白名单模式处理",
			"auth_mode", raw, "has_allowlist", hasAllowlist)
		return AuthAllowlist, true
	}
}

// IsOpen 报告当前模式是否对白名单之外的用户开放。
func (m AuthMode) IsOpen() bool { return m == AuthOpen || m == AuthLegacyOpen }

// userAllowed 判断一条入站消息的发信人是否放行。
// allowlist 模式下空名单 = 谁都不放行；open 系模式下白名单不再是限制（填了也只是记录）。
func userAllowed(mode AuthMode, allowed map[int64]bool, uid int64) bool {
	if mode.IsOpen() {
		return true
	}
	return allowed[uid]
}

// WarnIfInsecure 在 bot 启动时对「对所有人开放」的配置留一条安全日志。
// 机器人能搜种、订阅、整理——等于把下载器交给任何知道 bot 用户名的人。
func WarnIfInsecure(mode AuthMode, enabled bool) {
	if !enabled || !mode.IsOpen() {
		return
	}
	if mode == AuthLegacyOpen {
		slog.Warn("SECURITY: Telegram bot 对所有人开放（旧配置尚未设置鉴权模式）：" +
			"任何知道此 bot 的用户都能搜种/订阅/整理。请到「设置 → Telegram Bot」确认：填写用户 ID 白名单，" +
			"或显式选择「允许所有人」")
		return
	}
	slog.Warn("SECURITY: Telegram bot 已设为「允许所有人」：任何知道此 bot 的用户都能搜种/订阅/整理")
}
