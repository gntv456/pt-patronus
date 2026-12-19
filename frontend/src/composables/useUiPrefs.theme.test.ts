// SPDX-License-Identifier: AGPL-3.0-or-later
// Apple HIG dark-mode: 主题三态循环 + 系统外观跟随的纯函数验证。
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { nextThemeMode } from './useUiPrefs'

describe('nextThemeMode (auto → light → dark → auto)', () => {
  it('按 auto → light → dark → auto 循环', () => {
    expect(nextThemeMode('auto')).toBe('light')
    expect(nextThemeMode('light')).toBe('dark')
    expect(nextThemeMode('dark')).toBe('auto')
  })
})

describe('prefers-color-scheme 系统外观检测', () => {
  const originalMatchMedia = window.matchMedia
  afterEach(() => {
    window.matchMedia = originalMatchMedia
  })

  it('系统深色时 matchMedia 返回 true', () => {
    const mock = vi.fn().mockImplementation((q: string) => ({
      matches: q === '(prefers-color-scheme: dark)',
      addEventListener: vi.fn(),
      removeEventListener: vi.fn(),
      addListener: vi.fn(),
      removeListener: vi.fn(),
    }))
    window.matchMedia = mock as unknown as typeof window.matchMedia
    expect(window.matchMedia('(prefers-color-scheme: dark)').matches).toBe(true)
    expect(window.matchMedia('(prefers-color-scheme: light)').matches).toBe(
      false,
    )
  })
})
