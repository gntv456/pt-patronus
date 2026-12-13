// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

// @vitest-environment jsdom
// 定时任务运行状态清单：它存在的唯一理由是回答「哪个任务没在跑、为什么」。
// 所以断言围绕：异常要说出来、调度器没开与没有任务是两种说法、读失败不伪装成空。
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { createApp, nextTick } from 'vue'
import { createI18n } from 'vue-i18n'
import ElementPlus from 'element-plus'
import { deepMerge, extraModules } from '@/i18n'
import zhCN from '@/i18n/locales/zh-CN'

const state = vi.hoisted(() => ({
  resp: {} as Record<string, unknown>,
  fail: false,
}))

vi.mock('@/api/jobs', () => ({
  jobsApi: {
    list: vi.fn(async () => {
      if (state.fail) throw new Error('读不到')
      return state.resp
    }),
  },
}))

// 组件经 unplugin-vue-components 自动注册；测试里显式引入。
import JobStatusPanel from './JobStatusPanel.vue'

let app: ReturnType<typeof createApp> | null = null
let el: HTMLElement | null = null

/**
 * 主表 + 附加模块合并成完整 messages（与 loadLocale 同口径）。
 * 返回类型按主表断言：附加模块只往里加键，不改变已有键的类型。
 */
async function messages(): Promise<typeof zhCN> {
  // 附加模块的形状：按语言（zh / en）分组的一棵文案树。
  type LocaleModule = Record<string, Record<string, unknown>>
  const merged: Record<string, unknown> = { ...zhCN }
  for (const load of extraModules) {
    const mod = (await load()).default as LocaleModule
    deepMerge(merged, mod.zh)
  }
  return merged as typeof zhCN
}

async function mount(): Promise<HTMLElement> {
  el = document.createElement('div')
  document.body.appendChild(el)
  const i18n = createI18n({
    legacy: false,
    locale: 'zh-CN',
    messages: { 'zh-CN': await messages() },
  })
  app = createApp(JobStatusPanel)
  app.use(i18n)
  app.use(ElementPlus)
  app.mount(el)
  await nextTick()
  await nextTick()
  await nextTick()
  return el
}

function text(): string {
  return el?.textContent?.replace(/\s+/g, ' ').trim() ?? ''
}

function firstRowText(): string {
  const row = el?.querySelector('tbody tr')
  return row?.textContent?.replace(/\s+/g, ' ').trim() ?? ''
}

function job(name: string, over: Record<string, unknown> = {}) {
  return {
    name,
    spec: '*/5 * * * *',
    running: false,
    duration_ms: 1200,
    result: 'ok',
    skips: 0,
    last_run: new Date(Date.now() - 3 * 60_000).toISOString(),
    next: new Date(Date.now() + 2 * 60_000).toISOString(),
    ...over,
  }
}

describe('JobStatusPanel 任务运行状态清单', () => {
  beforeEach(() => {
    state.fail = false
    state.resp = { jobs: [], scheduler_running: true }
  })

  afterEach(() => {
    app?.unmount()
    app = null
    el?.remove()
    el = null
  })

  it('调度器没启动 → 明说「未启动」，不说成「没有任务」', async () => {
    state.resp = { jobs: [], scheduler_running: false }
    await mount()
    expect(text()).toContain('调度器未启动')
    expect(text()).not.toContain('没有注册任何定时任务')
  })

  it('调度器在跑但没有任务 → 「没有任务」', async () => {
    await mount()
    expect(text()).toContain('没有注册任何定时任务')
  })

  it('读失败 → 明说加载失败，不显示成空清单', async () => {
    state.fail = true
    await mount()
    expect(text()).toContain('任务状态加载失败')
    expect(text()).not.toContain('没有注册任何定时任务')
  })

  it('需要 attention 的任务排在最前，并把原因写出来', async () => {
    const overlap = job('z-overlap', {
      attention: '执行时间已超过触发周期',
      result: 'skipped',
    })
    state.resp = { scheduler_running: true, jobs: [job('a-normal'), overlap] }
    await mount()
    const first = firstRowText()
    expect(first).toContain('z-overlap')
    expect(first).toContain('执行时间已超过触发周期')
  })

  it('正常任务：显示名称、频率、相对时间与耗时', async () => {
    state.resp = { scheduler_running: true, jobs: [job('site-snapshot')] }
    await mount()
    const row = firstRowText()
    expect(row).toContain('site-snapshot')
    expect(row).toContain('*/5 * * * *')
    expect(row).toContain('分钟前')
    expect(row).toContain('耗时')
    expect(row).toContain('正常')
  })

  it('从未触发的任务：上次执行显示「尚未执行」，不显示耗时', async () => {
    const fresh = job('brand-new', {
      result: 'never',
      last_run: undefined,
      duration_ms: 0,
    })
    state.resp = { scheduler_running: true, jobs: [fresh] }
    await mount()
    const row = firstRowText()
    expect(row).toContain('尚未执行')
    expect(row).not.toContain('耗时')
  })

  it('执行中的任务：显示「执行中」，即使上一轮结果是被跳过', async () => {
    state.resp = {
      scheduler_running: true,
      jobs: [job('slow', { running: true, result: 'skipped', skips: 4 })],
    }
    await mount()
    const row = firstRowText()
    expect(row).toContain('执行中')
    expect(row).toContain('累计跳过 4 次')
  })

  it('出错的任务：状态显示「失败」', async () => {
    state.resp = {
      scheduler_running: true,
      jobs: [job('boom', { result: 'error' })],
    }
    await mount()
    expect(firstRowText()).toContain('失败')
  })

  it('亚秒任务显示毫秒，不显示成「耗时 0 秒」', async () => {
    const fast = job('fast', { duration_ms: 240 })
    state.resp = { scheduler_running: true, jobs: [fast] }
    await mount()
    expect(firstRowText()).toContain('240 ms')
  })

  it('点刷新会重新取数', async () => {
    const { jobsApi } = await import('@/api/jobs')
    await mount()
    const calls = () => vi.mocked(jobsApi.list).mock.calls.length
    const before = calls()
    if (!el) throw new Error('尚未 mount')
    const btn = el.querySelector('button')
    if (!btn) throw new Error('找不到刷新按钮')
    btn.click()
    await vi.waitFor(() => expect(calls()).toBeGreaterThan(before))
  })
})
