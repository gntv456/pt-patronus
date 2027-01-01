// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors
// @vitest-environment jsdom
import { describe, it, expect } from 'vitest'
import { createApp, nextTick } from 'vue'
import VirtualList from './VirtualList.vue'

async function mount(items: number[]) {
  const el = document.createElement('div')
  document.body.appendChild(el)
  const app = createApp(VirtualList, {
    items,
    itemHeight: 40,
    overscan: 1,
    height: 200,
  })
  app.mount(el)
  await nextTick()
  return el
}

describe('VirtualList 键盘可达（组件层 C1）', () => {
  it('视口可聚焦且带 region / list / listitem 语义', async () => {
    const el = await mount(Array.from({ length: 100 }, (_, i) => i))
    const vp = el.querySelector<HTMLElement>('.virtual-list')
    if (!vp) throw new Error('Missing test element: vp')
    expect(vp.getAttribute('tabindex')).toBe('0')
    expect(vp.getAttribute('role')).toBe('region')
    expect(vp.getAttribute('aria-label')).toBe('可滚动列表，使用方向键浏览条目')
    expect(el.querySelector('[role="list"]')).not.toBeNull()
    const rows = el.querySelectorAll('[role="listitem"]')
    expect(rows.length).toBeGreaterThan(0)
    expect(rows[0].getAttribute('aria-setsize')).toBe('100')
    expect(rows[0].getAttribute('aria-posinset')).toBe('1')
  })

  it('End 键把视口外条目带进 DOM', async () => {
    const el = await mount(Array.from({ length: 100 }, (_, i) => i))
    const vp = el.querySelector<HTMLElement>('.virtual-list')
    if (!vp) throw new Error('Missing test element: vp')
    vp.dispatchEvent(
      new KeyboardEvent('keydown', { key: 'End', bubbles: true }),
    )
    await nextTick()
    expect(vp.scrollTop).toBeGreaterThan(0)
    const rows = el.querySelectorAll('[role="listitem"]')
    expect(rows.length).toBeGreaterThan(0)
    expect(Number(rows[rows.length - 1].getAttribute('aria-posinset'))).toBe(
      100,
    )
  })

  it('Home 键回到开头', async () => {
    const el = await mount(Array.from({ length: 100 }, (_, i) => i))
    const vp = el.querySelector<HTMLElement>('.virtual-list')
    if (!vp) throw new Error('Missing test element: vp')
    vp.scrollTop = 2000
    vp.dispatchEvent(
      new KeyboardEvent('keydown', { key: 'Home', bubbles: true }),
    )
    await nextTick()
    expect(vp.scrollTop).toBe(0)
  })
})
