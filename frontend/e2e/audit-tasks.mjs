// SPDX-License-Identifier: AGPL-3.0-or-later
// Run after the Playwright setup in an isolated acceptance database.
import { chromium, webkit } from 'playwright'
import { fileURLToPath } from 'node:url'
import { mkdirSync, writeFileSync } from 'node:fs'
import { join, resolve } from 'node:path'
import assert from 'node:assert/strict'

const dir = resolve(process.argv[2] || '.tmp/ux-tasks')
mkdirSync(dir, { recursive: true })
const browser = await (process.env.APPLE_ENGINE === 'webkit' ? webkit : chromium).launch()
const rows = []
const targets = [
  ...[
    ['Docker', 'Docker', 'docker'], ['磁盘', 'Disk', 'disk'], ['数据库', 'Database', 'database'],
    ['进程', 'Processes', 'process'], ['系统监控', 'System monitor', 'monitor'],
    ['终端', 'Terminal', 'terminal'], ['SSH', 'SSH', 'ssh'],
  ].map(([zh, en, key]) => [zh, en, `/ops-center?tab=${key}`, `#ops-${key}[aria-selected=true]`]),
  ['插件市场', 'Plugin market', '/plugins?tab=market', '.nav-tabs [role=tab]:last-child[aria-selected=true]'],
  ['RSS 订阅', 'RSS subscriptions', '/subscriptions?tab=rss', '#tab-rss[aria-selected=true]'],
  ['待整理', 'Pending transfers', '/transfer?view=pending', '.list-actions input[value=pending]:checked'],
  ['娱乐总览', 'Entertainment overview', '/entertainment/overview', '.eo .title'],
  ['新建工作流', 'New workflow', '/workflow-editor', '.editor .t-title'],
  ['关于', 'Browser extension', '/settings#about', '#about:focus'],
]

async function run(width, en, admin) {
  const touch = width < 720
  const key = `${width}-${en ? 'en' : 'zh'}-${admin ? 'admin' : 'reader'}`
  const r = { key, destinations: [], scopes: [], checks: [], errors: [] }
  const p = await browser.newPage({
    storageState: fileURLToPath(new URL('./.auth/state.json', import.meta.url)),
    viewport: { width, height: 820 }, hasTouch: touch, reducedMotion: 'reduce',
    colorScheme: en ? 'dark' : 'light', baseURL: 'http://127.0.0.1:18489',
  })
  const el = s => p.locator(s).first()
  const shot = name => p.screenshot({ path: join(dir, `${key}-${name}.png`) })
  const click = s => touch ? el(s).tap() : el(s).click()
  const input = el('.cp-input')
  const find = async (word, trigger = '.search-trigger') => {
    await click(trigger)
    await input.fill(word)
    await el('.cp-item.active,.cp-empty').waitFor()
  }
  const choose = () => touch ? click('.cp-item.active') : input.press('Enter')
  const check = (name, value) => { assert.ok(value, name); r.checks.push(name) }
  p.setDefaultTimeout(9000)
  p.on('pageerror', err => r.errors.push(`${err.name} on ${new URL(p.url()).pathname}`))
  try {
    await p.addInitScript(({ admin, en }) => {
      localStorage.setItem('locale', en ? 'en-US' : 'zh-CN')
      if (!admin) localStorage.setItem('user', JSON.stringify({ username: 'Reader', is_admin: false }))
    }, { admin, en })
    if (!admin) await p.route('**/api/v1/auth/status', route => route.fulfill({ json: {
      authenticated: true, has_local_password: true, user: { username: 'Reader', is_admin: false },
    } }))
    await p.goto('/dashboard')
    if (!admin) {
      await find(en ? 'Plugin market' : '插件市场')
      check('market hidden', !await el('.cp-item').isVisible())
      return
    }
    // Exercise both a cold failure and a failed refresh with a previous list.
    let attempts = 0
    await p.route(/\/api\/v1\/plugins\/market(?:\?.*)?$/, route => {
      attempts++
      return attempts % 2
        ? route.fulfill({ status: 502, json: { error: 'Market offline' } })
        : route.fulfill({ json: { plugins: [{ id: 'local-demo', name: `Sample ${attempts}`, version: '1.0' }] } })
    })
    for (const [zh, english, dest, selector] of targets) {
      const word = en ? english : zh
      await find(word)
      const first = await el('.cp-item.active .cp-label').innerText()
      if (zh === 'SSH' || zh === '插件市场') await shot(zh === 'SSH' ? 'ssh' : 'market')
      await choose()
      const expected = new URL(dest, p.url())
      await p.waitForURL(url => url.pathname === expected.pathname && url.hash === expected.hash &&
        [...expected.searchParams].every(([k,v]) => url.searchParams.get(k) === v))
      await el(selector).waitFor({ state: zh === '待整理' ? 'attached' : 'visible' })
      r.destinations.push({ word, first, dest, actual: new URL(p.url()).pathname + new URL(p.url()).search + new URL(p.url()).hash })
      if (zh === '插件市场') {
        const retry = '.market-section .empty-state .es-actions button'
        await el(retry).waitFor()
        check('inline failure only', !await el('.el-message--error').isVisible())
        await shot('offline')
        await click(retry)
        await p.getByText('Sample 2', { exact: true }).waitFor()
        check('first retry', attempts === 2)
        await click('.head-actions button.el-button:last-child')
        await el('.market-stale[role=status]').waitFor()
        await el('.market-grid .el-loading-mask').waitFor({ state: 'hidden' })
        check('cached list on failure', await p.getByText('Sample 2', { exact: true }).isVisible())
        check('localized action', (await el('.mcard-foot button').innerText()).trim() === (en ? 'Incompatible' : '不兼容'))
        await shot('stale')
        if (touch) {
          r.targets = await p.locator([
            '.nav-tabs .nav-tab', '.head-actions .el-input__wrapper', '.head-actions .el-button',
            '.market-section .cat-pill', '.market-stale button', '.mcard-fav',
          ].join(',')).evaluateAll(nodes => nodes.map(n => ({
            label: n.innerText.trim() || n.getAttribute('aria-label') || 'search',
            width: n.offsetWidth, height: n.offsetHeight,
          })))
          check('market touch sizes', r.targets.length >= 10 && r.targets.every(t => t.width >= 44 && t.height >= 44))
          check('selected market filter', await p.locator('.cat-pill[aria-pressed=true]').count() === 1)
        }
        await click('.market-stale button')
        await p.getByText('Sample 4', { exact: true }).waitFor()
        check('updated list', attempts === 4 && !await el('.market-stale').isVisible())
        const filter = el('.market-actions input')
        await filter.fill('no-such-item')
        await p.getByText(en ? 'No plugins match the current filter.' : '没有符合当前筛选的插件。').waitFor()
        await filter.fill('')
        await p.getByText('Sample 4', { exact: true }).waitFor()
        check('filter cleared without refetch', attempts === 4)
      }
      if (zh === 'RSS 订阅') {
        check('no lingering error', !await el('.el-message--error').isVisible())
        await shot('rss')
      }
    }
    await find(en ? 'version' : '版本', '.find-settings')
    check('settings isolated', !await el('.cp-scopes').isVisible())
    await choose()
    await el('#about:focus').waitFor()
    check('extension in view', await el('#about a[download]').evaluate(a => {
      const b = a.getBoundingClientRect()
      return b.top >= 0 && b.bottom <= innerHeight
    }))
    await shot('about')
    await find(en ? 'Change password' : '修改密码')
    await choose()
    await el('.el-dialog:visible').waitFor()
    await p.keyboard.press('Escape')
    await el('.el-dialog:visible').waitFor({ state: 'hidden' })
    check('password cancelled', new URL(p.url()).pathname === '/settings')
    for (const mode of ['media','torrent']) {
      const word = en ? 'Messages' : '消息'
      await find(word)
      check(`${mode} also matches a page`, await el('.cp-item.active').isVisible())
      const sizes = await p.locator('.cp-scopes button').evaluateAll(btns => btns.map(b => [b.offsetWidth,b.offsetHeight]))
      check(`${mode} targets`, sizes.length === 2 && sizes.flat().every(n => n >= 44))
      await shot(mode)
      await click('.cp-scopes button:' + (mode === 'media' ? 'last' : 'first') + '-child')
      await p.waitForURL(u => u.pathname === '/search' && u.searchParams.get('mode') === mode)
      await p.waitForFunction(w => document.querySelector('.search-main input')?.value === w, word)
      r.scopes.push({ mode, word, sizes })
    }
    await find('')
    await shot('recent')
    check('recent', (await p.locator('.cp-sub').allTextContents()).includes(en ? 'Recently visited' : '最近访问'))
    await choose()
    await p.waitForURL(u => u.pathname === '/settings')
    await el('.settings-sections').waitFor()
    check('return to settings', await el('.settings-sections').isVisible())
  } catch (e) {
    r.errors.push(`${e.message.split('\n')[0]} on ${new URL(p.url()).pathname}`)
    await shot('failure')
  } finally {
    rows.push(r)
    console.log(key, r.destinations.length, r.checks.length, r.errors)
    await p.close()
  }
}
try {
  for (const [en, admin] of [[false,true],[true,true],[false,false],[true,false]]) {
    await Promise.all([360,1360].map(w => run(w,en,admin)))
  }
} finally {
  await browser.close()
  writeFileSync(join(dir,'tasks.json'), JSON.stringify(rows,null,2) + '\n')
  if (rows.some(r => r.errors.length)) process.exitCode = 1
}
