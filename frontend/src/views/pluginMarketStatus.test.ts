// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

// @vitest-environment jsdom
// 市场卡片状态：一个点一种语义色，一次只说最要紧的那件事。
import { describe, expect, it } from 'vitest'
import { marketCardStatus, trustKey, trustTone } from './pluginMarketStatus'
import type { PluginMarketItem } from '@/api/plugin'

const t = (k: string) => k

function item(over: Partial<PluginMarketItem> = {}): PluginMarketItem {
  return {
    id: 'p',
    name: 'P',
    version: '1.0.0',
    runtime: 'external-http',
    archive: '',
    sha256: '',
    installable: true,
    dependencies_satisfied: true,
    update_available: false,
    compatible: true,
    installed: false,
    install_count: 0,
    favorited: false,
    ...over,
  }
}

describe('marketCardStatus', () => {
  it('没装、能装 → 中性色「可安装」', () => {
    const s = marketCardStatus(item(), t)
    expect(s).toEqual({ tone: 'off', label: 'plu.mk.available' })
  })

  it('已安装且是最新 → 「已安装」', () => {
    const s = marketCardStatus(item({ installed: true }), t)
    expect(s).toEqual({ tone: 'ok', label: 'plu.mk.installed' })
  })

  it('已安装且有新版 → 「可升级」', () => {
    const upd = item({ installed: true, update_available: true })
    expect(marketCardStatus(upd, t).label).toBe('plu.mk.updatable')
  })

  it('不兼容优先于一切 → 红点，并带原因', () => {
    const bad = item({
      compatible: false,
      compatibility_reason: '需要 App 1.04.0',
    })
    const s = marketCardStatus(bad, t)
    expect(s.tone).toBe('bad')
    expect(s.note).toBe('需要 App 1.04.0')
    expect(s.label).toBe('plu.mk.incompatible')
  })

  it('兼容但缺前置 → 黄点，带缺什么', () => {
    const pre = item({ installable: false, install_reason: '先装 x' })
    const s = marketCardStatus(pre, t)
    expect(s.tone).toBe('warn')
    expect(s.note).toBe('先装 x')
    expect(s.label).toBe('plu.mk.prereq')
  })
})

describe('信任等级', () => {
  it('签名有效 → 绿；只验证发布者 → 黄；未签名/未知 → 红', () => {
    expect(trustTone('verified-signed')).toBe('ok')
    expect(trustTone('signed')).toBe('ok')
    expect(trustTone('publisher-verified')).toBe('warn')
    expect(trustTone('unsigned')).toBe('bad')
    expect(trustTone(undefined)).toBe('bad')
    expect(trustTone('something-new')).toBe('bad')
  })

  it('每种等级有自己的文案键，未知等级按未签名处理', () => {
    const keys = ['verified-signed', 'signed', 'publisher-verified', 'unsigned']
    expect(keys.map(trustKey)).toEqual([
      'plu.mk.trustVerified',
      'plu.mk.trustSigned',
      'plu.mk.trustPublisher',
      'plu.mk.trustUnsigned',
    ])
    expect(trustKey(undefined)).toBe('plu.mk.trustUnsigned')
  })
})
