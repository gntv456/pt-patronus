// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

// Telegram Bot 鉴权模式的前端逻辑（与后端 tgbot.AuthMode 对应）。
//
//   allowlist    仅白名单用户；名单为空时机器人不响应任何人
//   open         显式允许所有人
//   legacy_open  旧配置，尚未确认：行为同 open，但界面要提示用户去选择
export type TgAuthMode = 'allowlist' | 'open' | 'legacy_open'
/** 提交给后端的鉴权部分。 */
export interface TgAuthPayload {
  auth_mode: TgAuthMode
  allowed_user_ids: number[]
}
type Served = { auth_mode?: unknown; allowed_user_ids?: number[] }

export const TG_MODE_ALLOWLIST: TgAuthMode = 'allowlist'
export const TG_MODE_OPEN: TgAuthMode = 'open'
export const TG_MODE_LEGACY: TgAuthMode = 'legacy_open'

/** 把后端返回的任意值归一成三种模式；认不出的一律按最保守的「白名单」处理。 */
export function readTgAuthMode(raw: unknown): TgAuthMode {
  const known: readonly unknown[] = [TG_MODE_OPEN, TG_MODE_LEGACY]
  return known.includes(raw) ? (raw as TgAuthMode) : TG_MODE_ALLOWLIST
}

/** 当前是否对白名单之外的人开放。 */
export function tgModeIsOpen(mode: TgAuthMode): boolean {
  return mode === TG_MODE_OPEN || mode === TG_MODE_LEGACY
}

export interface TgAuthDraft {
  mode: TgAuthMode
  allowIds: string
}

/**
 * 表单 → 提交。保存意味着用户做过一次选择，所以不会再带着 legacy_open 上去：
 * 选了「仅白名单」就是 allowlist（哪怕名单是空的——那是有意的「先关掉」）；
 * 选了「允许所有人」就是 open。
 */
export function tgAuthToPayload(d: TgAuthDraft): TgAuthPayload {
  const ids = d.allowIds
    .split(/[,，\s]+/)
    .map((s) => Number(s.trim()))
    .filter((n) => Number.isInteger(n) && n > 0)
  const mode = d.mode === TG_MODE_OPEN ? TG_MODE_OPEN : TG_MODE_ALLOWLIST
  return { auth_mode: mode, allowed_user_ids: ids }
}

/** 后端配置 → 表单。旧配置（legacy_open）在界面上按「允许所有人」呈现，另带提示。 */
export function tgAuthFromConfig(cfg: Served): TgAuthDraft {
  const mode = readTgAuthMode(cfg.auth_mode)
  return {
    mode: tgModeIsOpen(mode) ? TG_MODE_OPEN : TG_MODE_ALLOWLIST,
    allowIds: (cfg.allowed_user_ids ?? []).join(','),
  }
}

/** 是否显示「请确认权限」的旧配置提示。 */
export function tgShowLegacyNotice(mode: unknown, dirty: boolean): boolean {
  return readTgAuthMode(mode) === TG_MODE_LEGACY && !dirty
}

/**
 * 是否显示「存储的鉴权模式无法识别」提示。
 *
 * 后端把认不出的值按白名单模式处理（fail-closed）；名单为空时机器人不响应任何人。
 * 不提示的话用户只看到「bot 不理人」，而无从知道是自己存的值坏了。
 * 用户改过表单就不再提示——保存一次就会落成合法值。
 */
export function tgShowInvalidNotice(invalid: unknown, dirty: boolean): boolean {
  return invalid === true && !dirty
}
