// SPDX-License-Identifier: AGPL-3.0-or-later
// Apple HIG 整改回归测试：防止已修复的无障碍/外观/层级问题回潮。
// 覆盖：系统外观跟随(auto)、skip link、aria-current、顶栏命中区、
//       摘要分组、签名流转条、日期问候语、唯一实色主按钮、reduced-motion。
import { expect, test } from '@playwright/test'

test.describe('Apple HIG 整改回归', () => {
  test.beforeEach(async ({ page }) => {
    await page.goto('/')
  })

  test('skip link 是首个可聚焦元素且指向主内容', async ({ page }) => {
    // 断言 DOM 顺序：skip link 是 layout 内第一个可聚焦元素（不依赖当前焦点状态）
    const firstFocusable = await page.locator('a.skip-link').evaluate((el) => {
      const layout = el.parentElement!
      const focusables = layout.querySelectorAll('a[href], button:not([disabled]), input, select, textarea')
      return focusables[0]?.className || ''
    })
    expect(firstFocusable).toContain('skip-link')
    await expect(page.locator('a.skip-link')).toHaveAttribute('href', '#main-content')
    await expect(page.locator('main#main-content')).toHaveCount(1)
  })

  test('当前导航项有 aria-current=page', async ({ page }) => {
    // 仪表盘为当前页 → 侧栏至少一项带 aria-current
    await expect(page.locator('[aria-current="page"]').first()).toBeVisible()
  })

  test('顶栏图标按钮命中区 >= 32px', async ({ page }) => {
    const size = await page.locator('header.topbar .icon-btn').first().evaluate((el) => {
      const r = el.getBoundingClientRect()
      return { w: r.width, h: r.height }
    })
    expect(size.w).toBeGreaterThanOrEqual(32)
    expect(size.h).toBeGreaterThanOrEqual(32)
  })

  test('今日摘要分 3 组，流转条为签名元素', async ({ page }) => {
    await expect(page.locator('.wb-summary-group')).toHaveCount(3)
    await expect(page.locator('.wb-stat')).toHaveCount(12)
    await expect(page.locator('.wb-node')).toHaveCount(6)
    await expect(page.locator('.wb-flow-hint')).toBeVisible()
    const bg = await page.locator('.wb-flow').evaluate((el) => getComputedStyle(el).backgroundColor)
    // 浅色 = #eff6ff(239,246,255)，深色 = rgba(76,141,255,0.14)；两者都非空即通过
    expect(bg).toMatch(/rgb\(239, 246, 255\)|rgba\(76, 141, 255/)
  })

  test('问候语为日期而非时段词', async ({ page }) => {
    const h3 = await page.locator('.wb-hello h3').textContent()
    expect(h3).toMatch(/\d+月\d+日/)
    expect(h3).not.toMatch(/早上好|上午好|中午好|下午好|晚上好|夜深了/)
  })

  test('仪表盘页面级主按钮唯一（其余为 plain）', async ({ page }) => {
    const btns = await page.locator('.el-button--primary').evaluateAll((els) =>
      els.map((e) => ({ text: e.textContent?.trim(), plain: e.classList.contains('is-plain') }))
    )
    const solid = btns.filter((b) => !b.plain).map((b) => b.text)
    // 页面级最多一个实色主按钮；空库时可能为 0
    expect(solid.length).toBeLessThanOrEqual(1)
  })

  test('auto 模式跟随系统外观切换', async ({ browser }) => {
    for (const [scheme, expected] of [['dark', true], ['light', false]] as const) {
      // 未登录上下文：localStorage pref.ui 是唯一偏好源，排除服务端同步干扰
      const ctx = await browser.newContext({ colorScheme: scheme })
      const page = await ctx.newPage()
      await page.goto('/login')
      await expect(page.locator('html')).toHaveClass(expected ? /dark/ : /^(?!.*dark).*$/)
      // 显式锁定 dark 不受浅色系统影响
      await page.evaluate(() => localStorage.setItem('pref.ui', JSON.stringify({ theme: 'dark' })))
      await page.reload()
      await expect(page.locator('html')).toHaveClass(/dark/)
      await ctx.close()
    }
  })
})

// 本轮运行时审查（docs/apple-review/runtime-audit.json）发现并修复的缺陷，
// 用可读的断言锁住，避免以后改 token 时静默回潮。
test.describe('Apple HIG 运行时缺陷回归', () => {
  const contrast = (page, sel, prop = 'color') =>
    page.locator(sel).first().evaluate((el, p) => getComputedStyle(el)[p as never] as string, prop)

  for (const scheme of ['light', 'dark'] as const) {
    test(`${scheme}: 实色主色按钮文字用配对前景色（非白字）`, async ({ page }) => {
      await page.emulateMedia({ colorScheme: scheme })
      await page.goto('/dashboard')
      const btn = page.locator('.el-button--primary:not(.is-plain)').first()
      await expect(btn).toBeVisible()
      const fg = await contrast(page, '.el-button--primary:not(.is-plain)', 'color')
      // 暗色下主色 #4c8dff 上的白字仅 3.20:1；修复后是 #0b1020（on-accent）
      if (scheme === 'dark') expect(fg).toBe('rgb(11, 16, 32)')
      else expect(fg).toBe('rgb(255, 255, 255)')
    })
  }

  test('nav-badge 在选中行上仍是实色填充（不被半透明底压低对比度）', async ({ page }) => {
    await page.goto('/dashboard')
    const badge = page.locator('.nav-badge').first()
    await expect(badge).toBeVisible()
    const bg = await badge.evaluate((el) => getComputedStyle(el).backgroundColor)
    // 半透明底叠在选中行蓝底上曾把 warning 徽标压到 1.67:1
    expect(bg).not.toMatch(/rgba\([^)]*,\s*0?\.\d+\)/)
  })

  test('禁用态按钮文字可读（不是浅色压浅色）', async ({ page }) => {
    // 不依赖业务数据：在真实页面里就地造一个禁用按钮，量的是组件级规则
    await page.goto('/dashboard')
    await expect(page.locator('main#main-content')).toBeVisible()
    const fg = await page.evaluate(() => {
      const b = document.createElement('button')
      b.className = 'el-button el-button--danger is-disabled'
      b.textContent = '禁用态'
      document.querySelector('main')!.appendChild(b)
      const s = getComputedStyle(b)
      const out = { fg: s.color, bg: s.backgroundColor }
      b.remove()
      return out
    })
    expect(fg.fg).not.toBe(fg.bg)
    // 修复前 #fab6b6 on #fef2f2 = 1.54:1；修复后统一为 muted
    expect(fg.fg).toBe('rgb(91, 107, 128)')
  })

  test('390px 窄屏无横向溢出（WsStatusDot 曾把顶栏撑宽 112px）', async ({ page }) => {
    await page.setViewportSize({ width: 390, height: 844 })
    await page.goto('/dashboard')
    const overflow = await page.evaluate(
      () => document.documentElement.scrollWidth - document.documentElement.clientWidth,
    )
    expect(overflow).toBeLessThanOrEqual(1)
  })

  test('行内引导链接的命中区 >= 44px（视觉排版不变）', async ({ page }) => {
    await page.goto('/dashboard')
    const link = page.locator('.wb-empty a').first()
    if ((await link.count()) === 0) test.skip(true, '当前无空态引导链接')
    const h = await link.evaluate((el) => {
      const ps = getComputedStyle(el, '::after')
      return Math.max(el.getBoundingClientRect().height, parseFloat(ps.height) || 0)
    })
    expect(h).toBeGreaterThanOrEqual(44)
  })
})
