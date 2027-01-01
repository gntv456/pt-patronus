// SPDX-License-Identifier: AGPL-3.0-or-later
// Read-only UI journeys on the isolated Docker instance. Run Playwright setup first.
import { chromium, webkit } from 'playwright'
import { mkdirSync, writeFileSync } from 'node:fs'
import { join, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'
const dir = resolve(process.argv[2])
mkdirSync(dir, { recursive: true })
const engine = process.env.APPLE_ENGINE === 'webkit' ? webkit : chromium
const browser = await engine.launch()
const rows = []
async function inspect(width, lang) {
  const row = { width, lang, errors: [], checks: [], targets: [] }
  rows.push(row)
  const ctx = await browser.newContext({
    baseURL: 'http://127.0.0.1:18489',
    storageState: fileURLToPath(new URL('./.auth/state.json', import.meta.url)),
    viewport: { width, height: width < 700 ? 800 : 900 }, hasTouch: width < 700,
    colorScheme: lang === 'zh-CN' ? 'light' : 'dark', reducedMotion: 'reduce',
  })
  await ctx.addInitScript(l => localStorage.setItem('locale', l), lang)
  const p = await ctx.newPage()
  p.setDefaultTimeout(6000)
  p.on('pageerror', e => row.errors.push(e.name))
  const el = s => p.locator(s).first()
  const shot = k => p.screenshot({ path: join(dir, `${width}-${lang}-${k}.png`) })
  const check = (label, pass) => {
    if (!pass) throw new Error(label)
    row.checks.push(label)
  }
  const action = 'main .empty-state .es-actions button'
  const alert = 'main .load-failure button'
  const dialog = '.el-dialog:visible'
  const box = async (label, selector) => {
    await el(selector).waitFor()
    const r = await el(selector).boundingBox()
    row.targets.push({ label, ...r })
    check(label, r.x >= -1 && r.x + r.width <= width + 1 && r.y >= 0 && r.y + r.height <= 900 &&
      (width >= 700 || (r.height >= 44 && r.width >= 44)))
  }
  const close = async () => {
    await p.keyboard.press('Escape')
    await el(dialog).waitFor({ state: 'hidden' })
  }

  const failure = r => r.fulfill({ status: 503, json: { message: 'Offline' } })
  const monitors = '**/api/v1/monitors'
  const sites = '**/api/v1/sites'
  const site = { id: 2, name: 'Example PT', is_active: true, platform: 'nexusphp' }
  const sample = { site_id: 2, site_name: site.name, notices: [] }
  const batch = results => ({ contentType: 'text/event-stream', body:
    'event: batch\ndata: ' + JSON.stringify({ results }) + '\n\nevent: done\ndata: {}\n\n' })
  let step = 'start'
  try {
    step = 'return'
    await p.goto('/media-detail')
    await el('.back-row button').click()
    await p.waitForURL('**/search?mode=media')
    check('direct return to media', await el('main').isVisible())
    for (const path of ['announcements','freeleech','assessment','messages','medal-wall','harem','site-requests']) {
      step = path
      await p.goto('/' + path)
      await box(`add site ${path}`, action)
      if (path === 'assessment') await shot('assessment')
      await el(action).click()
      await el('.pt-entry-dialog:visible input').waitFor()
      await p.waitForURL('**/sites')
      check('opened ' + path, await el(dialog).isVisible())
      await close()
    }
    step = 'configured'
    await p.route(sites, r => r.fulfill({ json: { sites: [site] } }))
    await p.goto('/announcements')
    await el('main .es-actions a[href="/sites"]').click()
    await p.waitForURL('**/sites')
    check('configured opens management', !await el(dialog).isVisible())
    await p.unroute(sites)
    await p.route(sites, failure, { times: 1 })
    await p.goto('/announcements')
    await el(alert).click()
    await el(action).waitFor()
    check('inventory retry', !await el(alert).isVisible())
    for (const tab of ['disk','process','ssh','terminal']) {
      step = tab
      await p.route(monitors, failure, { times: 1 })
      await p.goto('/ops-center?tab=' + tab)
      await el(alert).waitFor()
      check('failed without add ' + tab, !await el(action).isVisible())
      await p.route(monitors, r => r.fulfill({ json: { targets: [
        { id: 4, type: 'host', name: 'Local', protocol: 'local' },
      ] } }), { times: 1 })
      await el(alert).click()
      await box(`add SSH ${tab}`, action)
      check('no invalid controls ' + tab, !(await el('#ops-panel .el-select').isVisible()))
      if (tab === 'ssh') {
        await shot('ssh')
        row.tabs = await p.locator('.ops-tab').evaluateAll(xs => xs.map(x => {
          const r = x.getBoundingClientRect()
          return [r.left,r.right,r.height,x.scrollWidth - x.clientWidth]
        }))
        check('eight visible tabs', row.tabs.length === 8 &&
          row.tabs.every(([l,r,h,clip]) => l >= 0 && r <= width && (width >= 700 || h >= 44) && clip <= 1))
      }
      await el(action).click()
      await p.waitForURL('**/nas-server')
      await el(dialog + ' .el-select__selected-item:visible').waitFor()
      const protocol = p.locator(dialog + ' .el-select__selected-item:visible').filter({ hasText: /SSH/i })
      await protocol.first().waitFor()
      check('SSH preselected ' + tab, await protocol.count() === 1)
      if (tab === 'ssh') await shot('host')
      await close()
      await el('.np-head .el-button--primary').click()
      await el(dialog + ' .el-select__selected-item:visible').waitFor()
      check('new default ' + tab, !await protocol.count())
      await close()
    }
    step = 'storage'
    for (const url of ['/files','/ops-center?tab=files','/settings?section=connect&tab=files']) {
      await p.goto(url)
      const btn = '.fm-sidebar .es-actions button'
      await box('storage ' + url, btn)
      check('single state ' + url, await p.locator('.fm-page .empty-state').count() === 1)
      if (url === '/files') await shot('files')
      await el(btn).click()
      await el(dialog + ' input').waitFor()
      await close()
    }

    step = 'clear scope'
    const line = JSON.stringify(sample) + '\n{"done":true}\n'
    await p.route('**/freeleech/stream*', r => r.fulfill({ body: line }))
    await p.route('**/assessment/stream*', r => r.fulfill(batch([
      { ...sample, status: 'SAFE', metrics: [], remaining_days: 2, progress_percent: 84 },
    ])))
    for (const [path,card] of [['freeleech','.site-card'],['assessment','.assess-card']]) {
      step = path + ' reset'
      await p.goto(`/${path}?site_id=7&site_name=Example&origin=sample`)
      await el(action).waitFor()
      if (path === 'freeleech') await shot('filtered')
      await el(action).click()
      await el(card).waitFor()
      const q = new URL(p.url()).searchParams
      check(step, !q.has('site_name') && !q.has('site_id') && q.get('origin') === 'sample')
      if (path === 'freeleech') await shot('freeleech')
      await p.reload()
      await el(card).waitFor()
      check(path + ' reload', (await el(card).innerText()).includes(site.name))
    }
    step = 'medals'
    await p.route('**/medalwall/stream*', r => r.fulfill(batch([
      { ...sample, name: 'Aurora', medal_id: 'a', price: 100, purchase_status: 'AVAILABLE' },
    ])))
    await p.goto('/medal-wall')
    await el('.medal-card').waitFor()
    await p.locator('.filter-chip').last().click()
    await el(action).waitFor()
    await shot('medal')
    await el(action).click()
    await el('.medal-card').waitFor()
    check('reset medal filter', (await el('.medal-card').innerText()).includes('Aurora'))
    step = 'picker'
    const long = 'Example-Private-Tracker-Long-Name-1234567890'
    await p.route('**/freeleech/stream*', r => r.fulfill({
      body: JSON.stringify({ ...sample, site_id: 1, site_name: long }) + '\n' + line,
    }))
    await p.goto('/freeleech')
    await el('.site-card').waitFor()
    check('long names fit', await p.evaluate(() => {
      const root = document.querySelector('main')
      return root.scrollWidth <= root.clientWidth && document.documentElement.scrollWidth <= innerWidth
    }))
    await shot('long')
    await el('.scope-filter-btn').click()
    const input = '.site-filter-search input'
    await el(input).fill('missing')
    await el('.site-filter-empty button').click()
    await el('.site-filter-cell').waitFor()
    const label = el('.site-filter-cell .el-checkbox__label')
    check('name wraps', await label.evaluate(x => x.scrollWidth <= x.clientWidth + 1))
    await box('option size', '.site-filter-cell')
    await shot('picker')
    await el(input).fill('Private')
    await el('.site-filter-cell').click()
    await el('.site-filter-dialog .el-dialog__footer .el-button--primary').click()
    await el('.scope-count').waitFor()
    check('applied', await p.locator('.site-card').count() === 1)
    await el('.scope-filter-btn').click()
    await el(input).waitFor()
    check('fresh query', await el(input).inputValue() === '' && await p.locator('.site-filter-cell').count() === 2)
    await close()
    step = 'failed stream'
    await p.route('**/freeleech/stream*', failure, { times: 1 })
    await p.goto('/freeleech')
    await el(alert).waitFor()
    check('failure distinct', !(await el(action).isVisible()))
    await el(alert).click()
    await el('.site-card').waitFor()
    check('retry restores results', !(await el(alert).isVisible()))
  } catch (err) {
    row.errors.push([step, err.message.split('\n').slice(0, 3).join(' ')])
    await shot('failed').catch(() => {})
  } finally {
    console.log(width, lang, row.checks.length, JSON.stringify(row.errors))
    await ctx.close()
  }
}
try {
  for (const [w, l] of [[360, 'zh-CN'], [320, 'en-US'], [1360, 'en-US']]) await inspect(w, l)
  writeFileSync(join(dir, 'next-step.json'), JSON.stringify(rows, null, 2))
  if (rows.some(r => r.errors.length)) process.exitCode = 1
} finally {
  await browser.close()
}
