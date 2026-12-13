// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

import { describe, expect, it } from 'vitest'
import * as ep from './subscriptionEpisodes'

const parse = ep.parseGotEpisodes
const P = (season: number, have: number[], pack = false) => ({
  season,
  have,
  pack,
})

describe('parseGotEpisodes', () => {
  it('解析单集列表与整季包，按季排序', () => {
    const raw = '{"S02":"pack","S01":[5,1,2]}'
    expect(parse(raw)).toEqual([P(1, [1, 2, 5]), P(2, [], true)])
  })

  it('空串与脏数据返回空数组，不抛错', () => {
    const dirty = [undefined, null, '', '  ', 'not json', '[]', '"x"', '{}']
    for (const bad of dirty) expect(parse(bad)).toEqual([])
  })

  it('丢掉非法集号、非法季键与全空的季', () => {
    // 后端只会写出数字；这里的字符串/小数/非正数是防御性输入。
    const allBad = '{"S01":[0,-3,2.5,"7"],"X1":[1],"S03":[]}'
    expect(parse(allBad)).toEqual([])
    expect(parse('{"S01":[0,"7",3],"S04":[1]}')).toEqual([P(1, [3]), P(4, [1])])
  })
})

describe('gapsOf', () => {
  it('在已见过的范围内找空洞', () => {
    expect(ep.gapsOf(P(1, [1, 2, 5, 6]))).toEqual([3, 4])
  })

  it('连续无缺口、整季包、空集都不报缺', () => {
    expect(ep.gapsOf(P(1, [1, 2, 3]))).toEqual([])
    expect(ep.gapsOf(P(1, [1, 2], true))).toEqual([])
    expect(ep.gapsOf(P(1, []))).toEqual([])
  })
})

describe('summarize', () => {
  it('汇总集数、整季包数与缺集标签', () => {
    const s = ep.summarize([P(1, [1, 2, 5, 6]), P(2, [], true), P(3, [4])])
    expect(s).toEqual({
      episodes: 5,
      packs: 1,
      gaps: ['S01E03', 'S01E04', 'S03E01', 'S03E02', 'S03E03'],
    })
  })

  it('没有任何记录时为空', () => {
    expect(ep.summarize([])).toEqual({ episodes: 0, packs: 0, gaps: [] })
    expect(ep.hasProgress([])).toBe(false)
    expect(ep.hasProgress([P(1, [1])])).toBe(true)
  })
})

describe('progressText', () => {
  // 假翻译：把 key 与参数原样拼出来，断言的是「用了哪些文案、带了什么参数」。
  const t = (k: string, n?: Record<string, unknown>) => {
    const args = n ? `(${Object.values(n).join(',')})` : ''
    return k + args
  }

  it('没有记录时为空串', () => {
    expect(ep.progressText([], t)).toBe('')
  })

  it('只有单集、无缺口', () => {
    expect(ep.progressText([P(1, [1, 2])], t)).toBe('subEp.progress(2,)')
  })

  it('整季包 + 缺集', () => {
    const got = ep.progressText([P(1, [1, 3]), P(2, [], true)], t)
    // 分隔符「 · 」在译文里，假翻译只输出参数。
    expect(got).toBe('subEp.progress(2,subEp.packs(1))subEp.gaps(S01E02)')
  })

  it('缺集超过 6 个时折成「等 N 集」', () => {
    const got = ep.progressText([P(1, [9])], t)
    expect(got).toContain('subEp.more(2)')
  })
})
