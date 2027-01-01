// SPDX-License-Identifier: AGPL-3.0-or-later
// Run with the same isolated test DB as audit-navigation.mjs.
import { chromium, webkit } from 'playwright'
import { mkdirSync, writeFileSync } from 'node:fs'
import { join, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'
const dir = resolve(process.argv[2] || '.tmp/pt-flow')
mkdirSync(dir, { recursive: true })
const engine = process.env.APPLE_ENGINE === 'webkit' ? webkit : chromium
const browser = await engine.launch()
const rows = []
async function run(width, admin) {
  const r = { width, admin, checks: {}, errors: [], requests: [] }
  const check = (key, ok) => { r.checks[key] = !!ok }
  const ctx = await browser.newContext({
    storageState: fileURLToPath(new URL('./.auth/state.json', import.meta.url)),
    viewport: { width, height: width === 360 ? 800 : 900 }, hasTouch: width === 360,
    colorScheme: width === 360 ? 'dark' : 'light', reducedMotion: 'reduce',
    baseURL: 'http://127.0.0.1:18489',
  })
  const p = await ctx.newPage()
  p.setDefaultTimeout(10000)
  p.on('pageerror', e => r.errors.push([e.name, e.message.match(/\/api\/[\w/-]+/)?.[0], new URL(p.url()).pathname].join(' ')))
  const el = s => p.locator(s).first()
  const click = s => el(s).click()
  const shot = tag => p.screenshot({ path: join(dir, `${width}-${admin}-${tag}.png`) })
  const open = async () => {
    await click('.find-settings')
    await el('.cp-input').waitFor()
  }
  try {
    await p.addInitScript(isAdmin => {
      localStorage.setItem('locale', 'zh-CN')
      if (!isAdmin) localStorage.setItem('user', JSON.stringify({ username: 'Reader', is_admin: false }))
    }, admin)
    if (!admin) await p.route('**/api/v1/auth/status', route => route.fulfill({ json: {
      authenticated: true, has_local_password: true, user: { username: 'Reader', is_admin: false },
    } }))
    p.on('request', req => {
      const path = new URL(req.url()).pathname
      if (/\/(system\/(doctor|logs)|auth\/oidc\/config|llmgateway\/config|tgbot\/config)$/.test(path)) r.requests.push(path)
    })
    await p.goto('/settings?tab=doctor')
    await el('.settings-sections').waitFor()
    check('roleFallback', await el(`#tab-${admin ? 'doctor' : 'backup'}[aria-selected=true]`).isVisible())
    check('roleSidebar', await el('#app-sidebar a[href="/doctor"]').count() === Number(admin))
    await open()
    r.options = await p.locator('.cp-label').allTextContents()
    check('directory', r.options.length === (admin ? 25 : 20) && r.options.includes('关于与浏览器扩展'))
    for (const label of ['STRM 规则', 'STRM 记录', '任务队列', '自定义规则', '规则组']) {
      check('direct-' + label, r.options.filter(x => x === label).length === 1)
    }
    check('adminOptions', ['诊断','运行日志','OIDC / SSO','AI 网关','Telegram Bot'].every(v => r.options.includes(v) === admin))
    await el('.cp-input').fill('星海 Orion 2026')
    await el('.cp-input').press('Enter')
    check('noTorrent', await el('.cp-empty').isVisible() && new URL(p.url()).pathname === '/settings')
    await el('.cp-input').fill('通知渠道')
    await el('.cp-input').press('Enter')
    await el('#tab-notification[aria-selected=true]').waitFor()
    check('notification', new URL(p.url()).searchParams.get('tab') === 'notification')
    await p.goBack()
    await el(`#tab-${admin ? 'doctor' : 'backup'}[aria-selected=true]`).waitFor()
    check('back', new URL(p.url()).searchParams.get('tab') === 'doctor')
    for (const [q, tab] of [['CookieCloud','cookiecloud'],['定时任务','schedule'],['媒体源设置','media-settings'],['OCR','ocr']]) {
      await click('.search-trigger')
      await el('.cp-input').fill(q)
      await el('.cp-input').press('Enter')
      await p.waitForURL(url => url.pathname === '/settings' && url.searchParams.get('tab') === tab)
      await p.waitForTimeout(320)
      const target = tab === 'schedule' ? 'automation' : tab
      check('visible-' + tab, await el(`#tab-${target}[aria-selected=true]`).evaluate(a => {
        const b = a.getBoundingClientRect(), c = a.closest('.el-tabs__nav-scroll').getBoundingClientRect()
        return b.width && b.left >= c.left - 1 && b.right <= c.right + 1
      }))
      if (tab === 'cookiecloud') await shot('landed')
    }
    await p.waitForLoadState('networkidle')
    await p.reload()
    await el('#tab-ocr[aria-selected=true]').waitFor()
    check('refresh', new URL(p.url()).searchParams.get('tab') === 'ocr')
    if (!admin) {
      await click('.search-trigger')
      await el('.cp-input').fill('诊断')
      check('roleGlobal', !(await p.locator('.cp-label').allTextContents()).includes('诊断'))
      check('noRestrictedLoads', !r.requests.length)
      return
    }
    for (const [path, name] of [['sites','添加站点'], ['downloaders','添加下载器']]) {
      await p.waitForLoadState('networkidle')
      await p.goto('/' + path)
      await click('.search-trigger')
      await el('.cp-input').fill(name)
      await el('.cp-input').press('Enter')
      await el('.el-dialog:visible').waitFor()
      check('samePage-' + path, new URL(p.url()).pathname === '/' + path && !new URL(p.url()).search)
      await p.keyboard.press('Escape')
      await p.waitForLoadState('networkidle')
      await p.reload()
      await el('main .title,main .page-title').waitFor()
      check('noRepeat-' + path, !await el('.el-dialog:visible').isVisible())
    }
    let downloaderCount = 1
    await p.route('**/api/v1/dashboard', async route => {
      const response = await route.fetch()
      await route.fulfill({ json: { ...await response.json(), site_count: 1, downloader_count: downloaderCount } })
    })
    await p.route('**/api/v1/dashboard/workbench', async route => {
      const response = await route.fetch()
      const json = await response.json()
      json.summary.sites_active = 1
      json.summary.downloads_done = 0
      await route.fulfill({ json })
    })
    await p.goto('/dashboard')
    await el('.wb-summary-group').waitFor()
    check('quietDay', !await el('.next-action').isVisible())
    downloaderCount = 0
    await p.waitForLoadState('networkidle')
    await p.reload()
    await click('.next-action .na-go')
    await el('.downloader-dialog').waitFor()
    check('nextStep', new URL(p.url()).pathname === '/downloaders')
    const data = { site_id: 1, site_name: 'Lab', torrents: [{ title: 'Orion', seeders: 4, leechers: 1,
      download_url: 'https://example.invalid/sample.torrent', size: '2 GB' }] }
    await p.route('**/api/v1/sites', route => route.fulfill({ json: { sites: [{ id: 1, name: 'Lab', is_active: true }] } }))
    await p.route('**/api/v1/search/stream?*', route => route.fulfill({contentType: 'text/event-stream',
      body: `event: batch\ndata: ${JSON.stringify({results: [data]})}\n\nevent: done\ndata: {}\n\n` }))
    let calls = 0
    const downloaders = [1,2].map(id => ({ name: `Lab-${id}`, type: 'qb', is_default: id === 2, url: 'http://localhost', id }))
    await p.route('**/api/v1/downloaders', route => {
      calls++
      return route.fulfill(calls === 1 ? {status: 500, json: {error:'Offline'}} : {json: {downloaders: calls === 2 ? [] : downloaders}})
    })
    await p.route('**/api/v1/downloaders/*/*', route => {
      if (route.request().method() === 'POST') r.posted = new URL(route.request().url()).pathname
      return route.fulfill({json: {ok:true, torrents:[], categories:[]}})
    })
    const start = async () => {
      await p.waitForLoadState('networkidle')
      await p.goto('/search?q=Orion')
      const target = width === 360 ? '.torrent-actions' : '.el-table__body'
      await el(target).waitFor()
      check('resultsOnly', !await el('.empty-state').isVisible())
      await el(target).scrollIntoViewIfNeeded()
      if (width === 360) {
        check('actionsFit', await el(target).evaluate(node => {
          const row = node.closest('.torrent-row')
          const actions = [...node.querySelectorAll('button')]
          return row.querySelector('.t-title').innerText === 'Orion' && row.scrollWidth <= row.clientWidth &&
            actions.length === 2 && actions.every(b => b.offsetWidth >= 44 && b.offsetHeight >= 44)
        }))
      }
      await shot('results')
      await click(target + ' .el-button--primary')
    }
    await start()
    await click('.push-setup button')
    await el('.push-setup a').waitFor()
    check('retry', calls === 2 && await el('.search-push-dialog').isVisible())
    await shot('empty')
    await click('.push-setup a')
    await el('.downloader-dialog').waitFor()
    check('setup', new URL(p.url()).pathname === '/downloaders')
    await start()
    await click('.sp-start')
    await click('.sp-actions button')
    await el('.el-drawer:visible').waitFor()
    check('pushed', r.posted === '/api/v1/downloaders/2/torrents')
    check('tasks', (await el('.el-drawer__title').textContent()).includes('Lab-2'))
    check('consumed', !new URL(p.url()).search)
    await p.waitForLoadState('networkidle')
    await p.reload()
    await el('.card-actions').waitFor()
    check('noRepeatDrawer', !await el('.el-drawer:visible').isVisible())
  } catch (e) {
    r.errors.push(e.message.split('\n').slice(0,3).join(' '))
    await shot('error')
  } finally {
    await ctx.close()
    rows.push(r)
    console.log(width, admin, Object.keys(r.checks).filter(k => !r.checks[k]), r.errors)
  }
}
try {
  for (const admin of [true, false]) await Promise.all([360,1360].map(w => run(w, admin)))
  writeFileSync(join(dir,'flows.json'),JSON.stringify(rows,null,2) + '\n')
  if (rows.some(r => r.errors.length || Object.values(r.checks).includes(false))) process.exitCode = 1
} finally { await browser.close() }
