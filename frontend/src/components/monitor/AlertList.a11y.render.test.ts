// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors
// @vitest-environment jsdom
import { describe, it, expect } from 'vitest'
import { createApp, nextTick } from 'vue'
import { createI18n } from 'vue-i18n'
import ElementPlus from 'element-plus'
import zhCN from '@/i18n/locales/zh-CN'
import AlertList from './AlertList.vue'

const alerts = [
  {
    id: 1,
    level: 'danger',
    message: 'CPU 高',
    metric: 'cpu',
    value: '95',
    created_at: '2026-12-18T10:00:00Z',
    read: false,
  },
  {
    id: 2,
    level: 'warning',
    message: '磁盘高',
    metric: 'disk',
    value: '88',
    created_at: '2026-12-18T10:01:00Z',
    read: true,
  },
  {
    id: 3,
    level: 'info',
    message: '已恢复',
    metric: 'cpu',
    value: '20',
    created_at: '2026-12-18T10:02:00Z',
    read: true,
    resolved_at: '2026-12-18T10:03:00Z',
  },
]

async function mount() {
  const el = document.createElement('div')
  document.body.appendChild(el)
  const i18n = createI18n({
    legacy: false,
    locale: 'zh-CN',
    messages: { 'zh-CN': zhCN },
  })
  const app = createApp(AlertList, { alerts })
  app.use(i18n)
  app.use(ElementPlus)
  app.mount(el)
  await nextTick()
  return el
}

describe('AlertList 级别不只靠颜色（组件层 H2）', () => {
  it('容器有 list 语义，每条是 listitem', async () => {
    const el = await mount()
    expect(el.querySelector('.alert-list')?.getAttribute('role')).toBe('list')
    expect(el.querySelectorAll('[role="listitem"]').length).toBe(3)
  })

  it('三级告警都有可见中文级别文字，圆点仍 aria-hidden', async () => {
    const el = await mount()
    const labels = Array.from(el.querySelectorAll('.al-level')).map((n) =>
      n.textContent?.trim(),
    )
    expect(labels).toEqual(['严重', '警告', '提示'])
    expect(el.querySelector('.dot')?.getAttribute('aria-hidden')).toBe('true')
  })

  it('空态带 role=status', async () => {
    const el = document.createElement('div')
    document.body.appendChild(el)
    const i18n = createI18n({
      legacy: false,
      locale: 'zh-CN',
      messages: { 'zh-CN': zhCN },
    })
    const app = createApp(AlertList, { alerts: [] })
    app.use(i18n)
    app.use(ElementPlus)
    app.mount(el)
    await nextTick()
    expect(el.querySelector('.empty')?.getAttribute('role')).toBe('status')
  })
})
