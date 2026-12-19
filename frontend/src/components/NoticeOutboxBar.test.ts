// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

// @vitest-environment jsdom
// 通知外发状态条：它存在的唯一理由是让「告警发不出去」和「推送被静默」被看见。
// 所以首要断言是「正常时完全不渲染」，其次是三种异常各自的话要说对，
// 以及静默/投递这些管理操作不对非管理员露出。
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { createApp, nextTick } from 'vue'
import { createI18n } from 'vue-i18n'
import { createPinia } from 'pinia'
import ElementPlus from 'element-plus'
import zhCN from '@/i18n/locales/zh-CN'

const state = vi.hoisted(() => ({
  status: {} as Record<string, unknown>,
  fail: false,
  silence: vi.fn(async (_minutes: number) => ({})),
  unsilence: vi.fn(async (_source: string) => ({})),
  flush: vi.fn(async () => ({ sent: 0 })),
}))

vi.mock('@/api/notice', () => ({
  noticeApi: {
    outbox: vi.fn(async () => {
      if (state.fail) throw new Error('读不到账面')
      return state.status
    }),
    silence: state.silence,
    unsilence: state.unsilence,
    flush: state.flush,
  },
}))

import NoticeOutboxBar from '@/components/NoticeOutboxBar.vue'

let app: ReturnType<typeof createApp> | null = null
let el: HTMLElement | null = null

const zh = { legacy: false, locale: 'zh-CN', messages: { 'zh-CN': zhCN } }

/** 把登录身份写进 localStorage（auth store 启动时从这里读 user）。 */
function asUser(isAdmin: boolean): void {
  const user = { username: isAdmin ? 'a' : 'u', is_admin: isAdmin }
  localStorage.setItem('user', JSON.stringify(user))
}

async function mount(): Promise<HTMLElement> {
  el = document.createElement('div')
  document.body.appendChild(el)
  app = createApp(NoticeOutboxBar)
  app.use(createI18n(zh))
  app.use(ElementPlus)
  app.use(createPinia())
  app.mount(el)
  await nextTick()
  await nextTick()
  return el
}

function text(): string {
  return el?.textContent?.replace(/\s+/g, ' ').trim() ?? ''
}

const norm = (b: Element) => (b.textContent ?? '').replace(/\s+/g, ' ').trim()

function buttons(): string[] {
  return Array.from(el?.querySelectorAll('button') ?? []).map(norm)
}

/** 按显示文本找到第一个包含它的按钮。 */
function findButton(label: string): HTMLButtonElement {
  if (!el) throw new Error('尚未 mount')
  const all = Array.from(el.querySelectorAll<HTMLButtonElement>('button'))
  const hit = all.find((b) => norm(b).includes(label))
  if (!hit) throw new Error(`找不到按钮「${label}」，现有：${buttons().join(' / ')}`)
  return hit
}

/** 当前挂载根下第一个匹配选择器的元素（已 mount 才有）。 */
function query(selector: string): Element | null {
  if (!el) throw new Error('尚未 mount')
  return el.querySelector(selector)
}

/** 点按钮并等它的事件处理跑完。 */
async function click(label: string): Promise<void> {
  findButton(label).click()
  await nextTick()
  await nextTick()
}

describe('NoticeOutboxBar 外发状态条', () => {
  beforeEach(() => {
    localStorage.clear()
    state.fail = false
    state.status = {}
    state.silence.mockClear()
    state.unsilence.mockClear()
    state.flush.mockClear()
    state.flush.mockResolvedValue({ sent: 0 })
  })

  afterEach(() => {
    app?.unmount()
    app = null
    el?.remove()
    el = null
    localStorage.clear()
  })

  it('队列空、无静默 → 整个组件不渲染（不给通知列表添常驻噪音）', async () => {
    state.status = { pending: 0, failed: 0, silenced: [] }
    const root = await mount()
    expect(root.querySelector('.outbox')).toBeNull()
  })

  it('读账面失败 → 也当作没有，不渲染、不抛错（状态条是增益信息）', async () => {
    state.fail = true
    const root = await mount()
    expect(root.querySelector('.outbox')).toBeNull()
  })

  // 回归：后端空库时曾把 nil 切片序列化成 "silenced": null，
  // 组件里 .length 直接抛 TypeError，整个通知中心被错误边界接管成白屏 + 弹窗。
  it('silenced 为 null（后端 nil 切片）→ 不崩，按无静默处理', async () => {
    state.status = { pending: 0, failed: 0, silenced: null as never }
    const root = await mount()
    expect(root.querySelector('.outbox')).toBeNull()
  })

  it('silenced 为 null 但有积压 → 正常显示积压，且不渲染静默行', async () => {
    state.status = { pending: 2, failed: 0, silenced: null as never }
    const root = await mount()
    expect(text()).toContain('2 条通知待推送到外部渠道')
    expect(root.querySelector('.ob-line--muted')).toBeNull()
  })

  it('有积压 → 报出条数；不足 10 分钟不催「等了多久」', async () => {
    state.status = {
      pending: 3,
      failed: 0,
      oldest_pending: new Date(Date.now() - 2 * 60_000).toISOString(),
      silenced: [],
    }
    await mount()
    expect(text()).toContain('3 条通知待推送到外部渠道')
    expect(text()).not.toContain('最早一条已等待')
  })

  it('积压超过 10 分钟 → 追加已等待时长（渠道挂了的唯一线索）', async () => {
    state.status = {
      pending: 1,
      failed: 0,
      oldest_pending: new Date(Date.now() - 45 * 60_000).toISOString(),
      silenced: [],
    }
    await mount()
    expect(text()).toContain('1 条通知待推送到外部渠道')
    expect(text()).toContain('最早一条已等待')
  })

  it('有终态失败 → 明说「始终发不出去」，与普通积压区分', async () => {
    state.status = { pending: 0, failed: 2, silenced: [] }
    await mount()
    expect(text()).toContain('2 条始终发不出去')
    expect(el?.querySelector('.ob-line--bad')).not.toBeNull()
  })

  it('静默生效中 → 显示静默到几点，并标明是全部来源', async () => {
    const until = new Date(Date.now() + 8 * 3600_000).toISOString()
    state.status = {
      pending: 0,
      failed: 0,
      silenced: [{ source: '*', until, reason: '' }],
    }
    await mount()
    expect(text()).toContain('已静默至')
    expect(text()).toContain('全部来源')
  })

  it('非管理员：看得到状态，但没有任何操作按钮', async () => {
    asUser(false)
    state.status = { pending: 5, failed: 0, silenced: [] }
    await mount()
    expect(text()).toContain('5 条通知待推送到外部渠道')
    expect(buttons()).toEqual([])
  })

  it('管理员：有积压时给「立即投递」，投递后如实回报条数', async () => {
    asUser(true)
    const now = new Date().toISOString()
    state.status = { pending: 4, failed: 0, oldest_pending: now, silenced: [] }
    state.flush.mockImplementation(async () => {
      state.status = { pending: 0, failed: 0, silenced: [] }
      return { sent: 4 }
    })
    await mount()
    expect(buttons()).toContain('立即投递')
    await click('立即投递')
    await vi.waitFor(() => expect(state.flush).toHaveBeenCalledTimes(1))
    // 投递 → 刷新账面 → 重新渲染，中间隔着真实的 await，不能靠数 tick。
    await vi.waitFor(() => expect(query('.outbox')).toBeNull())
  })

  it('管理员：静默中给「解除静默」，调用对应来源', async () => {
    asUser(true)
    const until = new Date(Date.now() + 3600_000).toISOString()
    state.status = {
      pending: 0,
      failed: 0,
      silenced: [{ source: 'contract', until, reason: '太吵' }],
    }
    await mount()
    expect(text()).toContain('contract')
    const { unsilence } = state
    await click('解除静默')
    await vi.waitFor(() => expect(unsilence).toHaveBeenCalledWith('contract'))
  })

  it('管理员：无静默时「全部静默」展开时长预设，选 8 小时即静默 480 分钟', async () => {
    asUser(true)
    state.status = { pending: 1, failed: 0, silenced: [] }
    await mount()
    await click('全部静默')
    expect(buttons()).toContain('8 小时')
    await click('8 小时')
    await vi.waitFor(() => expect(state.silence).toHaveBeenCalledWith(480))
  })
})
