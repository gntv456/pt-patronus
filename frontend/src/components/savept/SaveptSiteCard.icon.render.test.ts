// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors
// @vitest-environment jsdom

import { afterEach, expect, it, vi } from 'vitest'
import { createApp, h, nextTick, ref } from 'vue'
import { createI18n } from 'vue-i18n'
import zhCN from '@/i18n/locales/zh-CN'
import type { SaveptSiteCard } from '@/api/savept'
import Card from './SaveptSiteCard.vue'

let app: ReturnType<typeof createApp> | undefined
const makeCard = (i: number): SaveptSiteCard => ({
  name: `Demo${i}`,
  url: 'https://demo.example',
  domain: 'demo.example',
  year: '2020',
  status: 'healthy',
  site_type: 'internal',
  match_type: 'domain_exact',
  icon: `https://demo.example/${i}.png`,
})

async function mount(count: number) {
  const host = document.createElement('div')
  const cards = ref(Array.from({ length: count }, (_, i) => makeCard(i)))
  app = createApp({
    render: () => h('div', cards.value.map((card) =>
      h(Card, { key: card.name, card, year: card.year }),
    )),
  })
  app.use(createI18n({
    legacy: false, locale: 'zh-CN', messages: { 'zh-CN': zhCN },
  }))
  app.mount(host)
  await nextTick()
  return { host, cards }
}

afterEach(() => {
  app?.unmount()
  app = undefined
  vi.unstubAllGlobals()
})

it('共用观察器；屏外不发请求，替换和卸载后不响应旧通知', async () => {
  const watching = new Set<Element>()
  const disconnect = vi.fn()
  let notify!: (entries: { isIntersecting: boolean; target: Element }[]) => void
  let instances = 0
  vi.stubGlobal('IntersectionObserver', class {
    constructor(cb: typeof notify) {
      notify = cb
      instances++
    }
    observe(node: Element) { watching.add(node) }
    unobserve(node: Element) { watching.delete(node) }
    disconnect = disconnect
  })
  const { host, cards } = await mount(48)
  expect(instances).toBe(1)
  expect(watching.size).toBe(48)
  expect(host.querySelectorAll('img')).toHaveLength(0)
  const slots = host.querySelectorAll('.spt-card__icon')
  expect(slots[0].textContent).toBe('')
  notify([
    { target: slots[0], isIntersecting: true },
    { target: slots[1], isIntersecting: false },
  ])
  await nextTick()
  expect(host.querySelectorAll('img')).toHaveLength(1)
  expect(watching.has(slots[0])).toBe(false)
  expect(watching.has(slots[1])).toBe(true)
  cards.value[1].icon = 'https://demo.example/new.png'
  await nextTick()
  expect(watching.has(slots[1])).toBe(false)
  notify([{ target: slots[1], isIntersecting: true }])
  await nextTick()
  expect(host.querySelectorAll('img')).toHaveLength(1)
  const replacement = host.querySelectorAll('.spt-card__icon')[1]
  notify([{ target: replacement, isIntersecting: true }])
  await nextTick()
  expect(replacement.querySelector('img')?.src).toBe(cards.value[1].icon)
  replacement.querySelector('img')?.dispatchEvent(new Event('error'))
  await nextTick()
  expect(replacement.textContent).toBe('D')
  cards.value[1].icon = 'https://demo.example/retry.png'
  cards.value[2].icon = ''
  await nextTick()
  await nextTick()
  const updated = host.querySelectorAll('.spt-card__icon')
  expect(updated[1].textContent).toBe('')
  expect(updated[2].textContent).toBe('D')
  cards.value = []
  await nextTick()
  expect(watching.size).toBe(0)
  expect(disconnect).toHaveBeenCalledOnce()
})

it('无观察器时仍支持原生懒加载，损坏图标原位回退到站名首字母', async () => {
  vi.stubGlobal('IntersectionObserver', undefined)
  const { host } = await mount(1)
  const img = host.querySelector('img')
  expect(img?.getAttribute('loading')).toBe('lazy')
  img?.dispatchEvent(new Event('error'))
  await nextTick()
  expect(host.querySelector('img')).toBeNull()
  expect(host.querySelector('.spt-card__icon')?.textContent).toBe('D')
})
