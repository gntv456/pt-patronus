// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

import { describe, expect, it } from 'vitest'
import { faviconCandidates, primaryFaviconUrl } from './siteFavicon'

describe('faviconCandidates', () => {
  const SITE = 'https://pt.example.com/torrents'
  const PROXY = '/api/v1/sites/icon-by-url?url='

  it('首选同源的服务端代理，站点地址作为查询参数编码', () => {
    const got = faviconCandidates(SITE)
    expect(got[0]).toBe(PROXY + encodeURIComponent(SITE))
    expect(got[0]).toContain('%3A%2F%2F')
  })

  it('不含任何第三方图标解析服务', () => {
    // 此前每次打开站点页都会向 DuckDuckGo / Google 报告在用哪些站。
    const got = faviconCandidates('https://pt.example.com').join('\n')
    for (const third of ['duckduckgo', 'google', 'faviconkit', 'icons.duck']) {
      expect(got).not.toContain(third)
    }
  })

  it('代理之后是站点自己的常见图标位置（代理不可用时的回落）', () => {
    const got = faviconCandidates('https://pt.example.com')
    expect(got.slice(1)).toEqual([
      'https://pt.example.com/favicon.ico',
      'https://pt.example.com/favicon.png',
      'https://pt.example.com/apple-touch-icon.png',
    ])
  })

  it('带子路径的站点：子路径下与根域名下各给一份，且不重复', () => {
    const got = faviconCandidates('https://pt.example.com/pt/')
    expect(got).toContain('https://pt.example.com/pt/favicon.ico')
    expect(got).toContain('https://pt.example.com/favicon.ico')
    expect(new Set(got).size).toBe(got.length)
  })

  it('非法地址返回空', () => {
    for (const bad of ['', '  ', 'not a url', 'ftp://x', 'javascript:x']) {
      expect(faviconCandidates(bad)).toEqual([])
    }
  })

  it('primaryFaviconUrl 返回首选（代理）', () => {
    expect(primaryFaviconUrl('https://pt.example.com')).toMatch(/^\/api\/v1\//)
    expect(primaryFaviconUrl('')).toBe('')
  })
})
