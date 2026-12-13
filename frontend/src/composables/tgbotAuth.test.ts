// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

// Telegram Bot 鉴权模式：选「仅白名单」后名单为空等于关掉机器人，选「允许所有人」前要知道后果。
import { describe, expect, it } from 'vitest'
import {
  TG_MODE_ALLOWLIST,
  TG_MODE_LEGACY,
  TG_MODE_OPEN,
  readTgAuthMode,
  tgAuthFromConfig,
  tgAuthToPayload,
  tgModeIsOpen,
  tgShowInvalidNotice,
  tgShowLegacyNotice,
} from './tgbotAuth'

const LEGACY = { auth_mode: 'legacy_open', allowed_user_ids: [42] }
const LIST = { auth_mode: 'allowlist', allowed_user_ids: [1, 2] }

describe('readTgAuthMode', () => {
  it('三种合法值原样返回；认不出的一律按白名单处理', () => {
    expect(readTgAuthMode('allowlist')).toBe(TG_MODE_ALLOWLIST)
    expect(readTgAuthMode('open')).toBe(TG_MODE_OPEN)
    expect(readTgAuthMode('legacy_open')).toBe(TG_MODE_LEGACY)
    expect(readTgAuthMode(undefined)).toBe(TG_MODE_ALLOWLIST)
    expect(readTgAuthMode('garbage')).toBe(TG_MODE_ALLOWLIST)
  })
})

describe('tgAuthToPayload', () => {
  it('仅白名单：解析名单，忽略脏值与重复分隔符', () => {
    const draft = { mode: TG_MODE_ALLOWLIST, allowIds: '42, 100，7  x' }
    const out = tgAuthToPayload(draft)
    const ids = [42, 100, 7]
    expect(out).toEqual({ auth_mode: 'allowlist', allowed_user_ids: ids })
  })

  it('仅白名单且名单为空：照样提交 allowlist（有意的「先关掉」，不会退化成开放）', () => {
    const out = tgAuthToPayload({ mode: TG_MODE_ALLOWLIST, allowIds: '   ' })
    expect(out.auth_mode).toBe('allowlist')
    expect(out.allowed_user_ids).toEqual([])
  })

  it('允许所有人：提交 open，名单照常带上', () => {
    const out = tgAuthToPayload({ mode: TG_MODE_OPEN, allowIds: '42' })
    expect(out).toEqual({ auth_mode: 'open', allowed_user_ids: [42] })
  })

  it('保存永远不再带着 legacy_open 上去', () => {
    const out = tgAuthToPayload({ mode: TG_MODE_LEGACY, allowIds: '' })
    expect(out.auth_mode).not.toBe('legacy_open')
    expect(out.auth_mode).toBe('allowlist')
  })
})

describe('tgAuthFromConfig', () => {
  it('旧配置在表单里呈现为「允许所有人」+ 已填的名单', () => {
    const d = tgAuthFromConfig(LEGACY)
    expect(d).toEqual({ mode: TG_MODE_OPEN, allowIds: '42' })
  })

  it('白名单模式原样呈现', () => {
    const d = tgAuthFromConfig(LIST)
    expect(d).toEqual({ mode: TG_MODE_ALLOWLIST, allowIds: '1,2' })
  })
})

describe('tgShowLegacyNotice', () => {
  it('旧配置且用户还没动过表单时才提示；一动就不挡路', () => {
    expect(tgShowLegacyNotice('legacy_open', false)).toBe(true)
    expect(tgShowLegacyNotice('legacy_open', true)).toBe(false)
    expect(tgShowLegacyNotice('open', false)).toBe(false)
    expect(tgShowLegacyNotice('allowlist', false)).toBe(false)
  })
})

describe('tgModeIsOpen', () => {
  it('open 与 legacy_open 开放，allowlist 不开放', () => {
    expect(tgModeIsOpen(TG_MODE_OPEN)).toBe(true)
    expect(tgModeIsOpen(TG_MODE_LEGACY)).toBe(true)
    expect(tgModeIsOpen(TG_MODE_ALLOWLIST)).toBe(false)
  })
})

describe('tgShowInvalidNotice', () => {
  it('存储值无法识别且用户还没动过表单时提示', () => {
    expect(tgShowInvalidNotice(true, false)).toBe(true)
  })
  it('合法值不提示；用户改过表单就不再挡路（保存一次即落成合法值）', () => {
    expect(tgShowInvalidNotice(false, false)).toBe(false)
    expect(tgShowInvalidNotice(undefined, false)).toBe(false)
    expect(tgShowInvalidNotice(true, true)).toBe(false)
  })
})
