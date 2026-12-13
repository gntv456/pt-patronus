// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

// @vitest-environment jsdom
// 市场卡片：状态点 + 结论 + 一行元信息；主按钮的可点状态与事件交给父级。
import { describe, expect, it } from 'vitest'
import { createApp, h, nextTick } from 'vue'
import { createI18n } from 'vue-i18n'
import ElementPlus from 'element-plus'
import PluginMarketCard from './PluginMarketCard.vue'
import type { PluginMarketItem } from '@/api/plugin'
import zhCN from '@/i18n/locales/zh-CN'
import pluginUi from '@/i18n/locales/pluginUi'

function item(over: Partial<PluginMarketItem> = {}): PluginMarketItem {
  return {
    id: 'p',
    name: '自动刷流',
    version: '1.2.0',
    author: 'someone',
    description: '帮你刷',
    runtime: 'external-http',
    archive: '',
    sha256: '',
    installable: true,
    dependencies_satisfied: true,
    update_available: false,
    compatible: true,
    installed: false,
    install_count: 42,
    favorited: false,
    ...over,
  }
}

/** 挂一张卡，顺带记下它发出来的事件。 */
async function mount(it: PluginMarketItem) {
  const el = document.createElement('div')
  document.body.appendChild(el)
  const events: Array<[string, unknown]> = []
  const i18n = createI18n({
    legacy: false,
    locale: 'zh-CN',
    messages: { 'zh-CN': { ...zhCN, plu: pluginUi.zh.plu } },
  })
  const app = createApp({
    render: () =>
      h(PluginMarketCard, {
        item: it,
        installing: '',
        onInstall: (id: string) => events.push(['install', id]),
        onToggleFavorite: (x: PluginMarketItem) => events.push(['fav', x]),
        onOpenInstances: (id: string) => events.push(['instances', id]),
      }),
  })
  app.use(i18n)
  app.use(ElementPlus)
  app.mount(el)
  await nextTick()
  return { el, events, unmount: () => app.unmount() }
}

function text(el: HTMLElement, sel: string) {
  return el.querySelector(sel)?.textContent?.trim()
}

const FOOT = '.mcard-foot .el-button'

/** 底部第 n 个按钮（0 是分身/主按钮，视卡片而定）。 */
function footBtn(el: HTMLElement, n: number) {
  return el.querySelectorAll(FOOT)[n] as HTMLElement
}

/** 主操作按钮（安装/升级/已安装）。 */
function primary(el: HTMLElement) {
  return el.querySelector(FOOT + '.el-button--primary') as HTMLElement
}

describe('PluginMarketCard', () => {
  it('没装、能装 → 中性点 + 「可安装」+「安装」按钮', async () => {
    const { el, unmount } = await mount(item())
    expect(el.querySelector('.mcard')?.className).toContain('mcard--off')
    expect(text(el, '.mcard-state')).toBe('可安装')
    expect(text(el, '.mcard-foot')).toContain('安装')
    unmount()
  })

  it('元信息是一行灰字：版本 · 信任 · 分类 · 安装数（不再是一堆标签）', async () => {
    const meta = { trust_level: 'signed', category: '刷流' }
    const { el, unmount } = await mount(item(meta))
    expect(text(el, '.mcard-meta')).toBe('v1.2.0 · 已签名 · 刷流 · 42 次安装')
    expect(el.querySelector('.el-tag')).toBeNull()
    unmount()
  })

  it('不兼容 → 红点、写出原因、按钮不可点且写着「不兼容」', async () => {
    const bad = item({
      compatible: false,
      installable: false,
      compatibility_reason: '需要 App 1.04.0',
    })
    const { el, unmount } = await mount(bad)
    expect(el.querySelector('.mcard')?.className).toContain('mcard--bad')
    expect(text(el, '.mcard-note')).toBe('需要 App 1.04.0')
    const btn = primary(el)
    expect(btn.classList.contains('is-disabled')).toBe(true)
    expect(btn.textContent?.trim()).toBe('不兼容')
    unmount()
  })

  it('已安装 → 绿点，并露出「分身」入口', async () => {
    const { el, unmount } = await mount(item({ installed: true }))
    const cls = el.querySelector('.mcard')?.className || ''
    expect(cls).toContain('mcard--ok')
    expect(text(el, '.mcard-state')).toBe('已安装')
    expect(text(el, '.mcard-foot')).toContain('分身')
    // 已是最新：主按钮写着「已安装」且不可点，不给用户一个点不动的按钮
    expect(primary(el).classList.contains('is-disabled')).toBe(true)
    unmount()
  })

  it('安装 / 收藏 / 分身的点击都原样抛给父级', async () => {
    const it = item({ installed: true, update_available: true })
    const { el, events, unmount } = await mount(it)
    const click = async (n: number) => {
      footBtn(el, n).dispatchEvent(new MouseEvent('click', { bubbles: true }))
      await nextTick()
      await Promise.resolve()
      await nextTick()
    }
    await click(0)
    await click(1)
    expect(events[0]).toEqual(['instances', 'p'])
    ;(el.querySelector('.mcard-fav') as HTMLElement).click()
    await nextTick()
    expect(events.map((e) => e[0])).toEqual(['instances', 'install', 'fav'])
    expect(events[2][1]).toBe(it)
    unmount()
  })
})
