// SPDX-License-Identifier: AGPL-3.0-or-later
// Isolated Compose project only. No user data or real drives.
import { chromium, webkit } from 'playwright'
import { mkdirSync, writeFileSync } from 'node:fs'
import { join, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'
const dir = resolve(process.argv[2])
mkdirSync(dir, { recursive: true })
const engine = process.env.APPLE_ENGINE === 'webkit' ? webkit : chromium
const browser = await engine.launch()
const baseline = process.env.UX_BEFORE === '1'
const baseURL = 'http://127.0.0.1:18489'
const auth = fileURLToPath(new URL('./.auth/state.json', import.meta.url))
const rows = []
async function exercise(width, lang, colorScheme) {
  const id = `${width}-${lang}`
  const ctx = await browser.newContext({
    baseURL,
    storageState: auth,
    viewport: { width, height: width > 900 ? 900 : 800 },
    colorScheme,
    hasTouch: width < 1000,
    reducedMotion: 'reduce',
  })
  await ctx.addInitScript((l) => localStorage.setItem('locale', l), lang)
  const p = await ctx.newPage()
  p.setDefaultTimeout(18000)
  const errors = [],
    checks = [],
    measurements = {},
    dialogs = []
  const row = { id, colorScheme, checks, errors, measurements, dialogs }
  rows.push(row)
  p.on('pageerror', (e) => errors.push(e.name + ' ' + new URL(p.url()).pathname))
  const el = (s) => p.locator(s).first()
  const click = (s) => (width < 1000 ? el(s).tap() : el(s).click())
  const shot = (name) => p.screenshot({ path: join(dir, `${id}-${name}.png`) })
  const go = async (url, selector) => {
    if (p.url().startsWith(baseURL)) await p.waitForLoadState('networkidle')
    await p.goto(url, { waitUntil: 'domcontentloaded' })
    await el(selector).waitFor()
    await p.waitForLoadState('networkidle')
  }
  const check = (key, pass) => {
    checks.push({ key, pass: !!pass })
  }
  const sample = async (name, selector, expected) => {
    if (!baseline) await el('#pane-' + expected + ':visible').waitFor()
    const tabs = await p.locator(selector + ' [role=tab]:visible').evaluateAll((nodes) =>
      nodes.map((x) => {
        const r = x.getBoundingClientRect(),
          scroll = x.closest('.el-tabs__nav-scroll').getBoundingClientRect()
        return {
          key: x.id.slice(4),
          active: x.getAttribute('aria-selected') === 'true',
          visible: r.left >= scroll.left - 1 && r.right <= scroll.right + 1 && r.right <= innerWidth + 1,
          height: r.height,
          width: r.width,
        }
      }),
    )
    measurements[name] = tabs
    check(
      name + '-active',
      tabs.filter((t) => t.active).length === 1 && tabs.find((t) => t.active)?.key === expected,
    )
    check(name + '-fit', tabs.length > 0 && tabs.every((t) => t.visible && t.height >= 44 && t.width >= 44))
    check(name + '-content', await el('#pane-' + expected).isVisible())
    await shot(name)
  }
  const dialog = async (name, trigger, kind = '.el-dialog') => {
    await click(trigger)
    const box = el(`${kind}:visible`)
    await box.waitFor()
    await p.waitForTimeout(300)
    const m = await box.evaluate((b) => {
      const r = b.getBoundingClientRect(),
        body = b.querySelector('.el-dialog__body,.el-drawer__body')
      return {
        width: r.width,
        left: r.left,
        right: r.right,
        viewport: innerWidth,
        clipped: body ? body.scrollWidth - body.clientWidth : 0,
        title: (b.querySelector('header')?.innerText || b.getAttribute('aria-label') || '').trim(),
        controls: [...b.querySelectorAll('button:enabled,input')].filter((e) => e.offsetWidth).length,
      }
    })
    dialogs.push({ name, ...m })
    check(name + '-fits', m.left >= -1 && m.right <= width + 1 && m.clipped <= 2)
    check(name + '-interactive', m.controls > 0 && m.title.length > 0)
    await shot(name)
    await p.keyboard.press('Escape')
    await box.waitFor({ state: 'hidden' })
    check(name + '-closed', true)
  }
  const step = async (name, fn) => {
    try {
      await fn()
    } catch (e) {
      errors.push(name + ': ' + e.message.split('\n')[0])
      await shot('error-' + name)
    }
  }
  const tab = async (k) => {
    await click('#tab-' + k)
    await el('#pane-' + k + ':visible').waitFor()
    check('click-' + k, await el('#tab-' + k + '[aria-selected=true]').isVisible())
  }
  await p.route('**/api/v1/sites', (r) =>
    r.fulfill({
      json: { sites: [{ id: 1, name: 'Sample', platform: 'nexusphp', base_url: '', is_active: true }] },
    }),
  )
  await step('cloud', async () => {
    const enterCloud = async (url, selector) => {
      // Cloud preloads all panes on mount. Don't leave while those responses are still in flight.
      const loads = ['rules', 'records', 'tasks'].map((pane) =>
        p.waitForResponse((r) => new URL(r.url()).pathname === '/api/v1/cloud/' + pane),
      )
      const responses = await Promise.all([...loads, go(url, selector)])
      for (const r of responses.slice(0, 3)) {
        if (!r.ok() || (await r.finished())) throw Error('cloud preload failed')
      }
    }
    await enterCloud('/cloud', '#tab-drives')
    await sample('cloud', '#pane-cloud .el-tabs', 'drives')
    if (baseline) return
    await dialog('drive', '#pane-drives .es-actions .el-button--primary')
    await tab('rules')
    await dialog('strm', '#pane-rules .pane-bar button')
    await tab('records')
    await tab('tasks')
    check(
      'nested-link',
      new URL(p.url()).searchParams.get('tab') === 'cloud' &&
        new URL(p.url()).searchParams.get('cloudTab') === 'tasks',
    )
    await enterCloud('/settings?section=connect&tab=tasks', '#pane-tasks')
    check('legacy', new URL(p.url()).searchParams.get('cloudTab') === 'tasks')
    await dialog('import', '#pane-tasks .el-button--primary')
    await click('#pane-tasks .el-select')
    const req = p.waitForResponse(
      (r) => r.url().includes('/cloud/tasks?') && new URL(r.url()).searchParams.get('status') === 'failed',
    )
    await click('.el-select-dropdown:visible li:last-child')
    const response = await req
    check('filter', response.ok() && !(await response.finished()))
  })
  await step('rules', async () => {
    await go('/filter-rules', '#tab-builtin')
    await tab('custom')
    await p.waitForTimeout(240)
    await sample('rules', '#pane-filter-rules', 'custom')
    measurements.emptyCopies = await el('#pane-custom').evaluate(
      (x) =>
        [...x.querySelectorAll('.el-table__empty-block,.empty-state')].filter((e) => e.offsetWidth).length,
    )
    check('one-empty', measurements.emptyCopies === 1)
    if (baseline) return
    await dialog('custom', '#pane-custom .el-button--primary')
    await tab('group')
    await dialog('group', '#pane-group .toolbar .el-button--primary')
    await p.waitForLoadState('networkidle')
    await p.reload()
    await el('#pane-group:visible').waitFor()
    await p.waitForLoadState('networkidle')
    check('group-reload', true)
  })
  await step('monitor', async () => {
    await go('/nas-server?ws=monitor', '#tab-http')
    await sample('monitor', '.np-tabs', 'http')
    if (baseline) {
      await click('.sc-alert')
      await p.waitForTimeout(550)
      measurements.alertPath = new URL(p.url()).pathname
      check('alert', await el('.alert-drawer').isVisible())
      return
    }
    for (const k of ['tcp', 'process', 'script']) await tab(k)
    await dialog('alert', '.sc-alert', '.el-drawer')
    await click('.ops-shortcuts button:first-child')
    await el('#pane-host').waitFor()
    for (const k of ['nas', 'camera']) await tab(k)
    await click('.ops-shortcuts button:nth-child(4)')
    await el('#pane-http').waitFor()
    await tab('script')
    await p.waitForLoadState('networkidle')
    await p.reload()
    await el('#pane-script:visible').waitFor()
    await p.waitForLoadState('networkidle')
    check('monitor-reload', new URL(p.url()).searchParams.get('ws') === 'monitor')
  })
  await step('subscriptions', async () => {
    await go('/subscriptions?tab=stale&from=review', '#tab-rss')
    await sample('subscriptions', '.page-tabs', 'media')
    if (baseline) return
    await dialog('global', '.global-btn')
    await tab('rss')
    await el('.rss-embed .empty-state').waitFor()
    check(
      'rss-actions',
      !(await el('.global-btn').isVisible()) &&
        (await p.locator('.rss-embed .el-button--primary:visible').count()) === 1,
    )
    await dialog('rss', '.rss-embed .empty-state button')
    await tab('media')
    check('query-preserved', new URL(p.url()).searchParams.get('from') === 'review')
  })
  await step('site', async () => {
    await go('/sites/1', '#tab-savept')
    await sample('site', 'main .el-tabs', 'overview')
    if (baseline) return
    for (const k of ['brushflow', 'reseed', 'freeleech', 'savept', 'assessment']) await tab(k)
    await click('#pane-assessment .tab-body > button')
    await p.waitForURL('**/assessment**')
    check('global-assess', true)
  })
  await step('transfer', async () => {
    await go('/transfer', '.header .actions button')
    await shot('transfer')
    measurements.transferButtons = await p
      .locator('main button:visible')
      .evaluateAll((nodes) => nodes.map((b) => ({ label: b.innerText, height: b.offsetHeight })))
    check('transfer-targets', width > 720 || measurements.transferButtons.every((b) => b.height >= 44))
    if (baseline) return
    await dialog('organize', '.header .actions .el-button--primary')
    await dialog('watch', '.header .actions button:last-child')
    await dialog('config', '.header .actions button:nth-child(3)')
    await click('.list-actions .el-radio-button:last-child')
    await el('.pending-panel').waitFor()
    check(
      'pending-actions',
      !(await el('.list-actions .el-button--danger,.list-actions .status-filter').isVisible()),
    )
  })
  await p.waitForLoadState('networkidle')
  await ctx.close()
  console.log(
    id,
    checks.length,
    checks.filter((x) => !x.pass).map((c) => c.key),
    errors,
  )
}
try {
  const cases = [
    [360, 'zh-CN', 'light'],
    [1360, 'zh-CN', 'light'],
    [320, 'en-US', 'dark'],
  ]
  await Promise.all(cases.map((args) => exercise(...args)))
  writeFileSync(join(dir, 'panels.json'), JSON.stringify(rows, null, 2) + '\n')
  if (!baseline && rows.some((r) => r.errors.length || r.checks.some((c) => !c.pass))) process.exitCode = 1
} finally {
  await browser.close()
}
