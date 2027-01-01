// SPDX-License-Identifier: AGPL-3.0-or-later
// Exercise populated notification panels and live progress without real notifications or site actions.
import { chromium, webkit } from 'playwright'
import { mkdirSync, writeFileSync } from 'node:fs'
import { join, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'
const dir = resolve(process.argv[2] || '.tmp/apple-shell')
mkdirSync(dir, { recursive: true })
const engine = process.env.APPLE_ENGINE === 'webkit' ? webkit : chromium
const browser = await engine.launch()
const rows = []
async function run(width, lang) {
  const mobile = width < 720
  const p = await browser.newPage({
    storageState: fileURLToPath(new URL('./.auth/state.json', import.meta.url)),
    viewport: { width, height: 800 },
    hasTouch: mobile,
    colorScheme: lang === 'zh-CN' ? 'dark' : 'light',
    reducedMotion: 'reduce',
  })
  p.setDefaultTimeout(5000)
  const row = { width, lang, errors: [] }
  p.on('pageerror', (e) => row.errors.push(e.name))
  const el = (sel) => p.locator(sel).first()
  const check = (name, pass) => {
    if (!pass) row.errors.push(name)
  }
  const shot = (tag) => p.screenshot({ path: join(dir, `${width}-${lang}-${tag}.png`) })
  try {
    await p.addInitScript((l) => localStorage.setItem('locale', l), lang)
    const notices = ['site_offline', 'site_offline', 'dl_done'].map((source, i) => ({
      id: i + 1,
      source,
      read: false,
      level: 'warning',
      created_at: new Date(Date.now() - 60000 * i).toISOString(),
      title:
        lang === 'zh-CN'
          ? '示例站点暂时离线，请检查站点连接或稍后重试'
          : 'Sample site offline: check the connection and try again',
      body: 'Sample-LongName-0123456789-0123456789-0123456789',
    }))
    await p.route('**/api/v1/notices', (r) => r.fulfill({ json: { notices, unread_total: 3 } }))
    let socket
    await p.routeWebSocket(/\/api\/v1\/ws\?/, (ws) => {
      socket = ws
    })
    await p.goto('http://127.0.0.1:18489/dashboard')
    await el('.nc-badge').waitFor()
    await p.waitForSelector('.ws-dot-wrap:not(.off)')
    socket.send(
      JSON.stringify({ type: 'task-progress', data: { kind: 'site-sync', done: 36, total: 120, finished: false } }),
    )
    await el('.ti-count').waitFor()
    row.headerOverflow = await el('.topbar').evaluate((b) =>
      Math.max(0, b.scrollWidth - b.clientWidth, b.getBoundingClientRect().right - innerWidth),
    )
    check('live progress', !row.headerOverflow)
    await el('.nc-bell').click()
    await el('.nc-group-name').click()
    await el('.nc-del').waitFor()
    await p.waitForTimeout(200)
    await shot('unread')
    const bounds = await el('.nc-panel').evaluate((b) => {
      const r = b.getBoundingClientRect()
      const controls = [...b.querySelectorAll('button,a,[role=button]')].map((e) => e.getBoundingClientRect())
      return {
        x: r.x,
        w: r.width,
        overflow: b.scrollWidth - b.clientWidth,
        fit: controls.every((c) => c.left >= 0 && c.right <= innerWidth),
        minHit: Math.min(...controls.map((c) => Math.min(c.width, c.height))),
      }
    })
    row.bounds = bounds
    check('panel fit', bounds.x >= 0 && bounds.x + bounds.w <= width && bounds.fit && bounds.overflow === 0)
    check('panel targets', bounds.minHit >= (mobile ? 44 : 28))
    await el('.nc-bell').click()
    if (mobile) await el('.icon-btn').tap()
    const star = el('.nav-group:not(.fav-group) .fav-btn')
    if (mobile) await star.tap()
    else {
      await star.focus()
      await p.keyboard.press('Space')
    }
    check('pin without changing page', (await el('.fav-group .nav-item').isVisible()) && p.url().endsWith('/dashboard'))
    await el('.fav-group .fav-btn').click()
    check('unpin', await el('.fav-empty-hint').isVisible())
    if (mobile) {
      if (await el('.close-drawer').count()) await el('.close-drawer').tap()
      else await p.mouse.click(width - 4, 300)
      await el('.user-trigger').tap()
      await el('.el-dropdown-menu__item').waitFor()
      check('account', (await el('.account-identity').isVisible()) || (await el('.user-name').isVisible()))
    }
  } catch (e) {
    row.errors.push(e.message.split('\n')[0])
  } finally {
    await p.close()
  }
  rows.push(row)
  console.log(row)
}
try {
  for (const width of [320, 360, 390, 1360]) await Promise.all(['zh-CN', 'en-US'].map((lang) => run(width, lang)))
  writeFileSync(join(dir, 'live.json'), JSON.stringify(rows, null, 2) + '\n')
  if (rows.some((r) => r.errors.length)) process.exitCode = 1
} finally {
  await browser.close()
}
