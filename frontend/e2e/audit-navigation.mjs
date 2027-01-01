// SPDX-License-Identifier: AGPL-3.0-or-later
// Run after setup on the isolated Docker project with no sites or downloaders.
import { chromium, webkit } from 'playwright'
import { mkdirSync, writeFileSync } from 'node:fs'
import { join, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'
const dir = resolve(process.argv[2] || '.tmp/navigation')
mkdirSync(dir, { recursive: true })
const engine = process.env.APPLE_ENGINE === 'webkit' ? webkit : chromium
const browser = await engine.launch()
const cases = [
  [1360, 900, 'zh-CN', 'light'], [360, 800, 'zh-CN', 'light'],
  [320, 568, 'zh-CN', 'dark'], [390, 844, 'en-US', 'dark'],
  [768, 680, 'en-US', 'light'], [360, 800, 'en-US', 'dark', 2],
]
async function run([width, height, lang, colorScheme, scale = 1]) {
  const id = `${width}-${lang}-${scale}`
  const r = { id, height, colorScheme, checks: {}, errors: [] }
  const check = (key, ok) => { r.checks[key] = !!ok }
  const ctx = await browser.newContext({
    storageState: fileURLToPath(new URL('./.auth/state.json', import.meta.url)),
    viewport: { width, height }, colorScheme, hasTouch: width < 1000,
    reducedMotion: 'reduce', baseURL: 'http://127.0.0.1:18489',
  })
  const p = await ctx.newPage()
  p.setDefaultTimeout(12000)
  p.on('pageerror', e => r.errors.push(e.name + ' ' + new URL(p.url()).pathname))
  const el = s => p.locator(s).first()
  const click = s => width < 1000 ? el(s).tap() : el(s).click()
  const shot = tag => p.screenshot({ path: join(dir, `${id}-${tag}.png`) })
  const open = async () => {
    if (width <= 720) await click('[aria-controls=app-sidebar]')
    await p.waitForTimeout(180)
  }
  const go = async (url, wait) => {
    await p.goto(url)
    await el(wait).waitFor()
    await p.evaluate(n => { document.documentElement.style.fontSize = `${16 * n}px` }, scale)
    await p.waitForTimeout(240)
  }
  try {
    await p.addInitScript(l => localStorage.setItem('locale', l), lang)
    await go('/dashboard', '.ob-step')
    await open()
    r.links = await p.locator('#app-sidebar a').evaluateAll(links => links.map(a => {
      const b = a.getBoundingClientRect()
      const parent = (a.closest('.nav') || a.closest('aside')).getBoundingClientRect()
      return { path: a.pathname, top: b.top, height: b.height,
        scrollNeeded: Math.ceil(Math.max(0, b.bottom - parent.bottom, parent.top - b.top)) }
    }))
    const link = path => r.links.find(a => a.path === '/' + path)
    r.downloaderRank = r.links.indexOf(link('downloaders')) + 1
    check('coreFirstScreen', ['sites','search','subscriptions','downloaders','transfer'].every(k => link(k)?.scrollNeeded === 0))
    check('settingsPinned', link('settings')?.scrollNeeded === 0)
    check('allReachable', new Set(r.links.map(x => x.path)).size === 36)
    await shot('sidebar')
    if (link('settings')) {
      await click('#app-sidebar a[href="/settings"]')
      r.settingsClicks = 1
    } else {
      if (width <= 720) await click('.close-drawer')
      await click('.user-trigger')
      await p.locator('.account-menu [role=menuitem]').nth(1).click()
      r.settingsClicks = 2
    }
    await el('.settings-sections').waitFor()
    await click('.search-trigger')
    await el('.cp-input').fill('CookieCloud')
    await p.waitForTimeout(150)
    r.matches = await p.locator('.cp-label').allTextContents()
    await shot('find')
    check('directMatch', r.matches[0] === 'CookieCloud')
    await p.keyboard.press('Escape')
    await go('/backup', '.settings-sections')
    await open()
    r.current = await p.locator('#app-sidebar a[aria-current=page]').evaluateAll(list => list.map(a => a.pathname))
    check('backupSelected', r.current.length === 1 && r.current[0] === '/backup')
    await shot('backup')
    await go('/search', '.es-actions a')
    await click('.es-actions a')
    await p.waitForURL('**/sites**')
    const start = Date.now()
    r.addDirect = await el('.el-dialog:visible').waitFor({ timeout: 8000 })
      .then(() => true, () => false)
    r.formWaitMs = Date.now() - start
    await p.waitForTimeout(180)
    check('opensSiteForm', r.addDirect)
    await shot('site')
    const downloaders = [1, 2].map(n => ({ id: n, name: `Lab-${n}`, type: 'qb', url: 'http://localhost', is_default: n === 1 }))
    await p.route('**/api/v1/downloaders', route => route.fulfill({ json: { downloaders } }))
    await p.route('**/api/v1/downloaders/*/*', route => route.fulfill({ json: { torrents: [], categories: [] } }))
    await go('/downloaders?dl=2', '.card-actions')
    await p.waitForTimeout(400)
    check('specificDrawer', (await el('.el-drawer:visible').textContent({timeout: 600}).catch(() => ''))?.includes('Lab-2'))
    await shot('tasks')
    await go('/downloaders?dl=99', '.card-actions')
    check('missingSafe', !await el('.el-drawer:visible').isVisible())
    check('missingFeedback', await el('.el-message--warning').isVisible())
  } catch (e) {
    r.errors.push(e.message.split('\n')[0])
  } finally { await ctx.close() }
  console.log(id, r.downloaderRank, r.errors, Object.keys(r.checks).filter(k => !r.checks[k]))
  return r
}
const rows = []
try {
  for (let i = 0; i < cases.length; i += 2) rows.push(...await Promise.all(cases.slice(i, i+2).map(run)))
  writeFileSync(join(dir, 'navigation.json'), JSON.stringify(rows, null, 2) + '\n')
  if (rows.some(r => r.errors.length || Object.values(r.checks).includes(false))) process.exitCode = 1
} finally { await browser.close() }
