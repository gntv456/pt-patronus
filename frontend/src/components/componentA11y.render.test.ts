// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors
// @vitest-environment jsdom
import { describe, it, expect, vi } from 'vitest'
import {
  createApp,
  defineComponent,
  h,
  nextTick,
  ref,
  withDirectives,
} from 'vue'
import { createI18n } from 'vue-i18n'
import zhCN from '@/i18n/locales/zh-CN'
import { a11yButton } from '@/directives/a11yButton'
import EmptyState from '@/components/EmptyState.vue'

vi.mock('@/composables/useWs', () => ({
  useWs: () => ({
    taskProgress: {
      value: {
        'site-sync': {
          kind: 'site-sync',
          done: 3,
          total: 10,
          finished: false,
          site: 'A',
        },
      },
    },
  }),
}))

function i18n() {
  return createI18n({
    legacy: false,
    locale: 'zh-CN',
    messages: { 'zh-CN': zhCN },
  })
}

describe('a11yButton 指令：交互式 span 键盘可达（组件层 C2）', () => {
  it('注入 role/tabindex，Enter 触发原 click', async () => {
    const hits = ref(0)
    const Comp = defineComponent({
      setup() {
        return () =>
          withDirectives(
            h(
              'span',
              { class: 'quick-chip', onClick: () => hits.value++ },
              'CPU',
            ),
            [[a11yButton]],
          )
      },
    })
    const el = document.createElement('div')
    document.body.appendChild(el)
    createApp(Comp).mount(el)
    const chip = el.querySelector<HTMLElement>('.quick-chip')
    if (!chip) throw new Error('Missing test element: chip')
    expect(chip.getAttribute('role')).toBe('button')
    expect(chip.getAttribute('tabindex')).toBe('0')
    chip.dispatchEvent(
      new KeyboardEvent('keydown', { key: 'Enter', bubbles: true }),
    )
    await nextTick()
    expect(hits.value).toBe(1)
  })
})

describe('EmptyState / TaskIndicator 语义（组件层 Medium）', () => {
  it('EmptyState 根带 role=status', async () => {
    const el = document.createElement('div')
    document.body.appendChild(el)
    const app = createApp(EmptyState, { title: '暂无数据' })
    app.use(i18n())
    app.mount(el)
    await nextTick()
    expect(el.querySelector('.empty-state')?.getAttribute('role')).toBe(
      'status',
    )
  })

  it('TaskIndicator 的进度条带 progressbar 语义与数值', async () => {
    const TaskIndicator = (await import('@/components/TaskIndicator.vue'))
      .default
    const el = document.createElement('div')
    document.body.appendChild(el)
    const app = createApp(TaskIndicator)
    app.use(i18n())
    app.mount(el)
    await nextTick()
    const bar = el.querySelector<HTMLElement>('[role="progressbar"]')
    if (!bar) throw new Error('Missing test element: bar')
    expect(bar).not.toBeNull()
    expect(bar.getAttribute('aria-valuemin')).toBe('0')
    expect(bar.getAttribute('aria-valuemax')).toBe('10')
    expect(bar.getAttribute('aria-valuenow')).toBe('3')
    expect(el.querySelector('[role="status"]')).not.toBeNull()
  })
})
