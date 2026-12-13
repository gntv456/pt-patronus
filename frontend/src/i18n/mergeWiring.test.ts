// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

import { describe, expect, it } from 'vitest'
import { i18n, loadLocale } from './index'
import cameraBridge from './locales/cameraBridge'

// 端到端验证「指引真的进了 messages」——这正是之前 bridge.default[l] 取 undefined
// 时静默失效的地方：类型报错只出现在 typecheck，运行时无人察觉。
describe('i18n 合并指引模块', () => {
  it('loadLocale 后 cambridge.* 可被 t() 取到中文文案', async () => {
    await loadLocale('zh-CN')
    const t = i18n.global.t as (k: string) => string
    expect(t('cambridge.rtspTitle')).toBe(
      (cameraBridge.zh as unknown as { cambridge: Record<string, string> }).cambridge.rtspTitle,
    )
    // 不能是 key 原文（漏合并的典型症状）
    expect(t('cambridge.rtspTitle')).not.toBe('cambridge.rtspTitle')
    expect(t('cambridge.xiaomiStep3')).toContain('8554')
  })

  it('主表 key 未受影响（合并是叠加不是替换）', async () => {
    await loadLocale('zh-CN')
    const t = i18n.global.t as (k: string) => string
    expect(t('common.name')).toBeTruthy()
    expect(t('rp.noRtsp')).toBeTruthy()
  })
})

// opsStatus 模块复用了主表已有的命名空间（往 notices 下加 outbox、往 schp 下加 jobs）。
// 这与 cameraBridge（全新顶级键）不同：浅合并会让模块的 notices 整个替换主表的 notices，
// 通知中心其余二十多个键瞬间丢失——而 t() 不报错，只回落 key 原文，肉眼才发现。
describe('i18n 附加模块深合并', () => {
  it('模块往已有命名空间加的键可被取到', async () => {
    await loadLocale('zh-CN')
    const t = i18n.global.t as (k: string) => string
    expect(t('notices.outbox.silenceAll')).toBe('全部静默')
    expect(t('schp.jobs.title')).toBe('定时任务运行状态')
  })

  it('同命名空间的主表键没被模块替换掉（深合并而非浅合并）', async () => {
    await loadLocale('zh-CN')
    const t = i18n.global.t as (k: string) => string
    // 模块往 notices / schp 加了键；主表里同级的键（含嵌套两层的）必须还在。
    // 按命名空间分两组：数组字面量一长，prettier(120) 会合成一行、越过 80 列门禁。
    const noticesKeys = ['notices.title', 'notices.relTime.justNow']
    const schpKeys = ['schp.title', 'schp.nextRun']
    for (const key of [...noticesKeys, ...schpKeys]) {
      expect(t(key), key).not.toBe(key)
    }
    expect(t('notices.title')).toBe('通知中心')
  })

  it('英文取到的是 en 段（不是 zh，也不是 undefined）', async () => {
    // 直接读 en-US 的 message：loadLocale 只负责「装表」，当前语言仍是 zh-CN
    // （切换是 setLocale 的职责）。用 t() 读会被当前语言干扰，测不到映射本身。
    await loadLocale('en-US')
    const en = i18n.global.getLocaleMessage('en-US') as {
      common: Record<string, string>
      notices: { title: string; outbox: Record<string, string> }
      schp: { title: string; jobs: Record<string, string> }
    }
    expect(en.notices.outbox.silenceAll).toBe('Silence all')
    expect(en.schp.jobs.title).toBe('Scheduled jobs')
    // 主表英文仍在（深合并没有把它替换掉）
    expect(en.common.name).toBeTruthy()
    expect(en.notices.title).toBeTruthy()
    expect(en.schp.title).toBeTruthy()
  })

  it('messages 不与模块默认导出共享同一份对象（改 messages 不污染模块）', async () => {
    await loadLocale('zh-CN')
    const msgs = i18n.global.getLocaleMessage('zh-CN') as {
      notices: { outbox: Record<string, unknown> }
    }
    const ops = (await import('./locales/opsStatus')).default as unknown as {
      zh: { notices: { outbox: Record<string, unknown> } }
    }
    expect(msgs.notices.outbox).toEqual(ops.zh.notices.outbox) // 内容一致
    expect(msgs.notices.outbox).not.toBe(ops.zh.notices.outbox) // 但不是同一引用
  })
})
