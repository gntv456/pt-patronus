// SPDX-License-Identifier: AGPL-3.0-or-later
// Run after setup, against the empty Docker acceptance database (before creating any sites).
import { chromium, webkit } from 'playwright'
import { mkdirSync, writeFileSync } from 'node:fs'
import { join, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'
const dir = resolve(process.argv[2] || '.tmp/apple-shell')
mkdirSync(dir, { recursive: true })
const engine = process.env.APPLE_ENGINE === 'webkit' ? webkit : chromium
const browser = await engine.launch()
const results = []
async function inspect(width, dark, scale, touch, high) {
  const mobile = width <= 720
  const height = mobile ? 800 : 900
  const lang = width === 320 || width === 768 ? 'en-US' : 'zh-CN'
  const key = `${width}-${dark ? 'dark' : 'light'}-${scale}${high ? '-high' : ''}`
  const result = { key, lang, touch, checks: {}, errors: [] }
  const ctx = await browser.newContext({
    storageState: fileURLToPath(new URL('./.auth/state.json', import.meta.url)),
    viewport: { width, height },
    hasTouch: touch,
    colorScheme: dark ? 'dark' : 'light',
    reducedMotion: 'reduce',
  })
  const p = await ctx.newPage()
  const el = (s) => p.locator(s).first()
  const press = (k) => p.keyboard.press(k)
  const shot = (tag) => p.screenshot({ path: join(dir, `${key}-${tag}.png`) })
  const check = (name, ok) => {
    result.checks[name] = !!ok
  }
  p.on('pageerror', (e) => result.errors.push(e.name))
  try {
    if (high) {
      const cdp = await ctx.newCDPSession(p)
      await cdp.send('Emulation.setEmulatedMedia', {
        features: [
          { name: 'prefers-contrast', value: 'more' },
          { name: 'prefers-reduced-transparency', value: 'reduce' },
          { name: 'prefers-reduced-motion', value: 'reduce' },
          { name: 'prefers-color-scheme', value: dark ? 'dark' : 'light' },
        ],
      })
    }
    await p.addInitScript((l) => localStorage.setItem('locale', l), lang)
    await p.goto('http://127.0.0.1:18489/dashboard')
    await el('.ob-step').waitFor({ timeout: 9000 })
    await p.waitForLoadState('networkidle')
    await p.evaluate((n) => {
      document.documentElement.style.fontSize = `${16 * n}px`
    }, scale)
    await p.waitForFunction((n) => {
      const text = document.querySelector('.ob-body p')
      return text && parseFloat(getComputedStyle(text).fontSize) >= 14 * n - 0.1
    }, scale, { timeout: 2000 })
    const metrics = await p.evaluate(() => {
      const one = (s) => document.querySelector(s)
      const css = (s) => getComputedStyle(one(s))
      const rect = (s) => one(s).getBoundingClientRect()
      const links = [...document.querySelectorAll('.ob-body > a')]
      return {
        controls: [...document.querySelectorAll('.topbar button,.topbar a')].map((b) => {
          const r = b.getBoundingClientRect()
          return [b.classList[0], r.width, r.height, r.left, r.right]
        }),
        stepContentSize: parseFloat(css('.ob-body p').fontSize),
        stepsVisible: links.filter((a) => a.getBoundingClientRect().bottom <= rect('main').bottom).length,
        stepOverlap: links.some((a) => a.scrollWidth > a.clientWidth + 1 || a.scrollHeight > a.clientHeight + 1),
        overflow: Math.max(
          0,
          one('main').scrollWidth - one('main').clientWidth,
          document.documentElement.scrollWidth - innerWidth,
        ),
        secondary: css('.ob-header p').color,
        foreground: css('body').color,
        transition: css('.sidebar').transitionDuration,
        blur: css('.sidebar').backdropFilter,
        dark: document.documentElement.classList.contains('dark'),
        reduced: matchMedia('(prefers-reduced-motion: reduce)').matches,
      }
    })
    Object.assign(result, metrics)
    check('appearance', metrics.dark === dark)
    check('motion', metrics.reduced && metrics.transition.split(',').every((t) => parseFloat(t) <= 0.001))
    check('solidSurface', metrics.blur === 'none')
    if (high) check('increasedContrast', metrics.secondary === metrics.foreground)
    check('layout', !metrics.overflow && !metrics.stepOverlap)
    check(
      'topbar',
      metrics.controls.length >= 5 &&
        metrics.controls.every(([, w, h, l, r]) => Math.min(w, h) >= (touch ? 44 : 28) && l >= 0 && r <= width),
    )
    if (scale === 1 && lang === 'zh-CN') check('firstScreen', metrics.stepsVisible === 3)
    if (scale > 1) check('largerText', metrics.stepContentSize >= 14 * scale - 0.1)
    await shot('home')
    const focusIn = (s) => p.evaluate((sel) => !!document.activeElement.closest(sel), s)
    const menu = el('.topbar .icon-btn')
    if (mobile) {
      await el('.skip-link').focus()
      await press('Tab')
      result.tabX = await p.evaluate(() => document.activeElement.getBoundingClientRect().left)
      check('closedTab', await focusIn('.topbar'))
      await menu.focus()
      await press('Enter')
      await el('.mobile-open').waitFor()
      await p.waitForTimeout(100)
      check('openFocus', await focusIn('.sidebar'))
      await shot('nav')
      await press('Shift+Tab')
      check('wrapBack', await focusIn('.sidebar'))
      await press('Tab')
      check('wrapForward', await focusIn('.sidebar'))
    }
    if (await el('.fav-btn').count()) {
      const fav = await el('.fav-btn').evaluate((b) => {
        const r = b.getBoundingClientRect()
        return { w: r.width, h: r.height, opacity: getComputedStyle(b).opacity, nested: !!b.closest('a') }
      })
      result.star = fav
      check('star', !fav.nested && (!touch || (fav.w >= 44 && fav.h >= 44 && fav.opacity === '1')))
    }
    if (mobile) {
      await press('Escape')
      await p.waitForTimeout(90)
      check('dismissNav', !(await el('.mobile-open').count()) && (await focusIn('.icon-btn')))
      if (await el('.mobile-open').count()) await p.mouse.click(width - 6, 300)
    }
    await el('.nc-bell').focus()
    await press('Enter')
    await el('.nc-panel').waitFor()
    await p.waitForTimeout(120)
    const panel = await el('.nc-panel').boundingBox()
    result.panel = panel
    check('panel', panel.x >= 0 && panel.x + panel.width <= width && panel.y + panel.height <= height)
    await shot('notify')
    await press('Tab')
    check('panelAction', await focusIn('.nc-actions'))
    await press('Escape')
    await el('.nc-panel').waitFor({ state: 'detached', timeout: 2000 })
    await p.waitForFunction(() => !!document.activeElement.closest('.nc-bell'), null, { timeout: 2000 })
    check('dismissPanel', !(await el('.nc-panel').count()) && (await focusIn('.nc-bell')))
  } catch (e) {
    result.errors.push(e.message.split('\n')[0])
  } finally {
    await ctx.close()
  }
  result.failed = Object.keys(result.checks).filter((k) => !result.checks[k])
  console.log(key, result.failed.join(','), result.errors)
  results.push(result)
}
try {
  const jobs = [320, 360, 390, 768, 1360].flatMap((w) => [false, true].map((d) => [w, d, 1, w < 1000, false]))
  for (const w of [320, 360, 1360]) for (const d of [false, true]) jobs.push([w, d, 2, w < 1000, engine === chromium])
  await Promise.all(
    Array.from({ length: 3 }, async () => {
      while (jobs.length) await inspect(...jobs.shift())
    }),
  )
  results.sort((a, b) => a.key.localeCompare(b.key))
  writeFileSync(join(dir, 'shell.json'), JSON.stringify(results, null, 2) + '\n')
  if (results.some((r) => r.failed.length || r.errors.length)) process.exitCode = 1
} finally {
  await browser.close()
}
