// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

// 侧栏可达性回归：这 9 项曾经只存在于命令面板（palette-only），
// 用户不知道关键词就永远点不到 —— HIG `search.md` 要求搜索是导航的补充而非唯一入口。
// 这里锁住两件事：它们必须在 navGroups（＝侧栏真的画出来）里，且图标不重复。
import { describe, expect, it } from 'vitest'
import { navGroups, paletteOnly } from './navConfig'

const MUST_BE_VISIBLE = [
  'rss',
  'transfer',
  'filter-rules',
  'cloud',
  'subtitle',
  'trakt',
  'mediaquality',
  'backup',
  'doctor',
]

describe('侧栏导航可达性', () => {
  it('原本 palette-only 的 9 项现在都在可见分组里', () => {
    const visible = new Set(
      navGroups.flatMap((g) => g.items.map((i) => i.name)),
    )
    const missing = MUST_BE_VISIBLE.filter((n) => !visible.has(n))
    expect(missing, `这些入口又退回只靠搜索可达：${missing.join(', ')}`).toEqual([])
  })

  it('paletteOnly 不再承载任何「只在这里」的入口', () => {
    expect(paletteOnly).toEqual([])
  })

  it('同一屏可见项不共用图标', () => {
    const byIcon = new Map<string, string[]>()
    for (const g of navGroups) {
      for (const it of g.items) {
        byIcon.set(it.icon, [...(byIcon.get(it.icon) ?? []), it.label])
      }
    }
    const dups = [...byIcon.entries()].filter(([, labels]) => labels.length > 1)
    expect(dups, `同图标会让用户分不出入口：${JSON.stringify(dups)}`).toEqual([])
  })

  it('侧栏实际渲染的条目数与去重后的全集一致（不再有只能搜索的页）', () => {
    // 数字直接写死：日后加页面却忘了进组，这里会红。
    const visible = navGroups.flatMap((g) => g.items)
    expect(visible.length).toBe(35)
    expect(new Set(visible.map((i) => i.name)).size).toBe(35)
  })

  it('每个可见项都有名称与图标', () => {
    for (const g of navGroups) {
      for (const it of g.items) {
        expect(it.label.trim(), `${g.title} 有入口缺名称`).not.toBe('')
        expect(it.icon.trim(), `${it.label} 缺图标`).not.toBe('')
      }
    }
  })
})
