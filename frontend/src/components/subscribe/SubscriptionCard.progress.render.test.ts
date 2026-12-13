// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

// @vitest-environment jsdom
// 订阅卡片的剧集进度行：后端落了 got_episodes 之后，卡片要真的把它显示出来——
// 字段进了接口类型不等于上了屏幕。同时守住边界：电影、洗版订阅不显示这一行。
import { afterEach, describe, expect, it, vi } from 'vitest'
import { createApp, h, nextTick } from 'vue'
import { createI18n } from 'vue-i18n'
import ElementPlus from 'element-plus'
import zhCN from '@/i18n/locales/zh-CN'
import securityCopy from '@/i18n/locales/securityCopy'

vi.mock('@/api/subscribe', () => ({
  subscribeApi: new Proxy({}, { get: () => vi.fn(async () => ({})) }),
}))
vi.mock('@/components/SiteFilterDialog.vue', () => ({
  default: { name: 'StubDialog', template: '<div />' },
}))
vi.mock('@/components/MediaPoster.vue', () => ({
  default: { name: 'StubPoster', template: '<div />' },
}))

const Card = (await import('./SubscriptionCard.vue')).default

let app: ReturnType<typeof createApp> | undefined

afterEach(() => {
  app?.unmount()
  app = undefined
})

interface Opts {
  type: 'tv' | 'movie'
  got?: string
  bestVersion?: boolean
}

function mountWith(o: Opts): HTMLElement {
  document.body.innerHTML = ''
  const el = document.createElement('div')
  document.body.appendChild(el)
  const sub = {
    id: 1,
    title: '某剧',
    type: o.type,
    source: 'manual',
    status: 'subscribed',
    resolution: '',
    promo_types: [],
    site_ids: [],
    current_priority: 0,
    episode_priority: '',
    got_episodes: o.got,
    poster_url: '',
    created_at: '2026-10-01T00:00:00Z',
  } as never
  app = createApp({
    render: () =>
      h(Card as never, {
        s: sub,
        batchMode: false,
        selected: false,
        checking: null,
        globalDefaults: { resolution: '', site_ids: [], promo_types: [] },
        sites: [],
        promoOptions: [],
        effRatingGuard: () => false,
        effBestVersion: () => !!o.bestVersion,
        effOfficialOnly: () => false,
        statusText: () => '订阅中',
        fmtTime: () => '-',
        promoLabel: (v: string) => v,
      }),
  })
  const messages = { 'zh-CN': { ...zhCN, ...securityCopy.zh } }
  app.use(createI18n({ legacy: false, locale: 'zh-CN', messages }))
  app.use(ElementPlus)
  app.mount(el)
  return el
}

async function progressTextOf(el: HTMLElement): Promise<string | null> {
  await nextTick()
  const row = el.querySelector('[data-test="sub-progress"]')
  return row?.textContent?.trim() ?? null
}

describe('订阅卡片的剧集进度行', () => {
  it('非洗版剧集显示集数与缺集', async () => {
    const el = mountWith({ type: 'tv', got: '{"S01":[1,2,5]}' })
    const text = await progressTextOf(el)
    expect(text).toContain('3 集')
    expect(text).toContain('S01E03')
    expect(text).toContain('S01E04')
  })

  it('推过整季包时显示整季，不报缺', async () => {
    const el = mountWith({ type: 'tv', got: '{"S01":"pack"}' })
    const text = await progressTextOf(el)
    expect(text).toContain('1 季整季')
    expect(text).not.toContain('缺')
  })

  it('没有记录时不显示这一行', async () => {
    expect(await progressTextOf(mountWith({ type: 'tv' }))).toBeNull()
    expect(await progressTextOf(mountWith({ type: 'tv', got: '' }))).toBeNull()
  })

  it('电影与洗版订阅不显示这一行', async () => {
    const movie = mountWith({ type: 'movie', got: '{"S01":[1,2]}' })
    expect(await progressTextOf(movie)).toBeNull()
    const o = { type: 'tv', got: '{"S01":[1,2]}', bestVersion: true } as Opts
    const bv = mountWith(o)
    expect(await progressTextOf(bv)).toBeNull()
  })
})
