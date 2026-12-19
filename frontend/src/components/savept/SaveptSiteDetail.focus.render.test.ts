// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors
// @vitest-environment jsdom
import { describe, it, expect } from 'vitest'
import { createApp, defineComponent, h, nextTick, ref } from 'vue'
import { createI18n } from 'vue-i18n'
import zhCN from '@/i18n/locales/zh-CN'
import type { SaveptSiteCard } from '@/api/savept'
import SaveptSiteDetail from './SaveptSiteDetail.vue'

const card: SaveptSiteCard = {
  name: 'DemoPT',
  url: 'https://demo.example',
  domain: 'demo.example',
  year: '2020',
  status: 'healthy',
  site_type: 'internal',
  match_type: 'domain_exact',
  detail: { description: 'demo', users: 100, torrents: 50 },
}

async function mount() {
  const host = document.createElement('div')
  document.body.appendChild(host)
  const trigger = document.createElement('button')
  trigger.textContent = 'open'
  document.body.appendChild(trigger)
  trigger.focus()

  const current = ref<typeof card | null>(card)
  const closed = ref(0)
  const Wrapper = defineComponent({
    setup() {
      return () =>
        h(SaveptSiteDetail, {
          card: current.value,
          onClose: () => {
            closed.value++
            current.value = null
          },
        })
    },
  })
  const i18n = createI18n({
    legacy: false,
    locale: 'zh-CN',
    messages: { 'zh-CN': zhCN },
  })
  const app = createApp(Wrapper)
  app.use(i18n)
  app.mount(host)
  await nextTick()
  return { host, trigger, closed }
}

describe('SaveptSiteDetail 焦点生命周期（组件层 C3）', () => {
  it('打开时焦点进入 dialog 的关闭按钮', async () => {
    await mount()
    // Teleport to body：dialog 被挂到 document.body 而非挂载宿主。
    const dialog = document.body.querySelector('[role="dialog"]')
    expect(dialog).not.toBeNull()
    expect(dialog?.getAttribute('aria-modal')).toBe('true')
    const closeBtn = document.body.querySelector<HTMLElement>('.spt-sd__close')
    expect(document.activeElement).toBe(closeBtn)
  })

  it('Escape 关闭后把焦点归还触发者', async () => {
    const { trigger, closed } = await mount()
    expect(closed.value).toBe(0)
    expect(document.body.querySelector('[role="dialog"]')).not.toBeNull()
    window.dispatchEvent(
      new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }),
    )
    await nextTick()
    expect(closed.value).toBe(1)
    // Transition 离场在下一帧移除节点，等一拍再断言 DOM。
    await new Promise((r) => setTimeout(r, 100))
    expect(document.body.querySelector('[role="dialog"]')).toBeNull()
    expect(document.activeElement).toBe(trigger)
  })
})
