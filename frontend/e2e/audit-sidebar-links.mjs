// SPDX-License-Identifier: AGPL-3.0-or-later
// Click all sidebar destinations in a clean test profile. No business mutations.
import { chromium, webkit } from 'playwright'
import { mkdirSync, writeFileSync } from 'node:fs'
import { join, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'
const dir = resolve(process.argv[2] || '.tmp/sidebar-links')
mkdirSync(dir, { recursive: true })
const browser = await (process.env.APPLE_ENGINE === 'webkit' ? webkit : chromium).launch()
const redirects = new Set(['/cloud','/subtitle','/trakt','/mediaquality','/filter-rules','/backup','/doctor'])
const baseURL = 'http://127.0.0.1:18489'
const results = []
async function inspect(width) {
  const row = { width, links: [], errors: [], checks: {} }
  results.push(row)
  const p = await browser.newPage({
    storageState: fileURLToPath(new URL('./.auth/state.json', import.meta.url)),
    viewport: { width, height: width === 360 ? 800 : 900 }, hasTouch: width === 360,
    reducedMotion: 'reduce', baseURL,
  })
  // Hundreds of external site logos can starve WebKit's route chunks.
  // Exercise the missing-image fallback without depending on live PT sites.
  await p.route(url => url.origin !== baseURL, route =>
    route.request().resourceType() === 'image'
      ? route.abort('blockedbyclient')
      : route.continue())
  p.on('pageerror', e => row.errors.push([e.name, new URL(p.url()).pathname]))
  p.setDefaultTimeout(12000)
  const drawer = p.locator('#app-sidebar')
  const nav = async () => {
    if (width === 360) await p.locator('[aria-controls=app-sidebar]').tap()
  }
  const activate = loc => width === 360 ? loc.tap() : loc.click()
  // Vue Router changes history in-place. WebKit can cancel a provisional
  // navigation even when the SPA has reached the right URL.
  const arrived = path => p.waitForFunction(({ path, redirected }) => {
    const u = new URL(location.href)
    return redirected
      ? u.pathname === '/settings' && u.searchParams.get('tab') === path.slice(1)
      : u.pathname === path && !u.search
  }, { path, redirected: redirects.has(path) })
  try {
    await p.goto('/dashboard')
    await drawer.waitFor({state:'attached'})
    await nav()
    const links = await drawer.locator('a').evaluateAll(a => a.map(x => x.pathname))
    row.checks.inventory = new Set(links).size === 36
    for (const path of links) {
      const a = drawer.locator(`a[href="${path}"]`)
      await activate(a)
      await arrived(path)
      await p.waitForFunction(() => !!document.querySelector('main')?.innerText.trim())
      const dismissed = width !== 360 || await drawer.getAttribute('inert') !== null
      await nav()
      await p.waitForTimeout(100)
      const current = await drawer.locator('[aria-current=page]').evaluateAll(list => list.map(el => el.pathname))
      const visible = await a.evaluate(node => {
        const b = node.getBoundingClientRect()
        const c = (node.closest('.nav') || node.closest('aside')).getBoundingClientRect()
        return b.top >= c.top - 1 && b.bottom <= c.bottom + 1
      })
      const destination = new URL(p.url())
      const actual = destination.pathname + destination.search
      row.links.push({path, current, dismissed, visible, actual})
    }
    const star = drawer.locator('a[href="/downloaders"] + button')
    await activate(star)
    await activate(drawer.locator('button.nav-group-title-row').first())
    await p.reload()
    await drawer.waitFor({state:'attached'})
    await nav()
    const favorite = drawer.locator('.fav-group a[href="/downloaders"]')
    row.checks.pinPersists = await favorite.isVisible()
    row.checks.collapsePersists = await drawer.locator('button.nav-group-title-row').first().getAttribute('aria-expanded') === 'false'
    await activate(favorite)
    await arrived('/downloaders')
    row.checks.pinWorks = await favorite.getAttribute('aria-current') === 'page'
  } catch (e) {
    row.errors.push(e.message.split('\n').slice(0,3))
  } finally {
    await p.close()
    console.log(width, row.links.length, row.checks, row.errors)
  }
}
try {
  await Promise.all([360,1360].map(inspect))
  writeFileSync(join(dir,'links.json'), JSON.stringify(results,null,2) + '\n')
  if (results.some(r => r.errors.length || !Object.values(r.checks).every(Boolean) ||
    r.links.some(x => !x.dismissed || !x.visible || x.current.length !== 1 || x.current[0] !== x.path))) process.exitCode = 1
} finally { await browser.close() }
