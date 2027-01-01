// SPDX-License-Identifier: AGPL-3.0-or-later
// Open every entertainment panel using offline fixtures. All game endpoints are intercepted locally.
import { chromium, webkit } from 'playwright'
import { mkdirSync, readFileSync, writeFileSync } from 'node:fs'
import { join, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'
const src = readFileSync(resolve('frontend/src/views/Entertainment.vue'), 'utf8')
const ids = [...src.matchAll(/richGame === '([\w]+)'/g)].map((m) => m[1])
for (const m of src.matchAll(
  /(?:const \w+Ids = (\[[^\]]+\])|(\[[^\]]+\])\.includes\(richGame as string\))/g,
)) {
  for (const v of (m[1] || m[2]).matchAll(/'(\w+)'/g)) ids.push(v[1])
}
ids.push('generic_sample')
if (ids.length < 27 || new Set(ids).size !== ids.length) throw Error('Unexpected game list')
const games = ids.map((id, i) => ({ id, name: `示例 ${i + 1}` }))
const dir = resolve(process.argv[2])
mkdirSync(dir, { recursive: true })
const engine = process.env.APPLE_ENGINE === 'webkit' ? webkit : chromium
const browser = await engine.launch()
const rows = []
try {
  for (const width of [320, 360, 1360]) {
    const ctx = await browser.newContext({
      baseURL: 'http://127.0.0.1:18489',
      storageState: fileURLToPath(new URL('./.auth/state.json', import.meta.url)),
      viewport: { width, height: 800 },
      hasTouch: width < 720,
      reducedMotion: 'reduce',
    })
    const p = await ctx.newPage()
    p.setDefaultTimeout(7000)
    let errors = []
    p.on('pageerror', (e) => errors.push(e.name + ': ' + e.message.slice(0, 100)))
    await p.route('**/api/v1/system/features', (r) => r.fulfill({ json: { entertainment: true } }))
    await p.route('**/api/v1/entertainment**', (r) => {
      const path = new URL(r.request().url()).pathname
      if (r.request().method() !== 'GET') {
        // These two adapters implement a read-only state lookup through /play.
        const body = r.request().postDataJSON()
        if (
          path.endsWith('/1/play') &&
          Object.keys(body).length === 1 &&
          ['hdvideo_hilo', 'zmpt_lotto'].includes(body.game)
        )
          return r.fulfill({ json: { success: true } })
        errors.push('Unexpected write ' + path)
      }
      if (path.endsWith('/entertainment'))
        return r.fulfill({ json: { sites: [{ id: 1, name: 'Sample', game_count: games.length }] } })
      if (path.endsWith('/1/games')) return r.fulfill({ json: { games } })
      return r.fulfill({ status: 503, json: { message: 'Offline sample' } })
    })
    await p.goto('/entertainment')
    const chips = p.locator('.quick-chip')
    await chips.last().waitFor()
    for (const [i, id] of ids.entries()) {
      const chip = chips.nth(i)
      if (width < 720) await chip.tap()
      else await chip.click()
      await p.waitForFunction((id) => new URL(location.href).searchParams.get('game') === id, id)
      await p.waitForTimeout(180)
      const data = await p
        .locator('.game-stage')
        .evaluate((s) => ({
          textLength: s.innerText.trim().length,
          height: s.offsetHeight,
          overflow: Math.max(
            0,
            document.documentElement.scrollWidth - innerWidth,
            s.scrollWidth - s.clientWidth,
          ),
          selected: document.querySelectorAll('.quick-chip[aria-pressed=true]').length,
        }))
      if (
        !data.height ||
        !data.textLength ||
        data.overflow > 1 ||
        data.selected !== 1 ||
        (await chip.getAttribute('aria-pressed')) !== 'true'
      )
        errors.push('layout or selection')
      const bounds = await chip.boundingBox()
      if (bounds.height < 44 || bounds.width < 44 || bounds.x < -1 || bounds.x + bounds.width > width + 1)
        errors.push('target')
      if (id.endsWith('_blackjack')) {
        const actions = await p.locator('.bj .op').evaluateAll((nodes) => nodes.map((n) => !n.disabled))
        if (actions.join() !== 'true,false,false,false') errors.push('expected explicit start')
      }
      if (errors.length || i === 0 || id === 'panda_flip' || id === 'audiences_blackjack')
        await p.screenshot({ path: join(dir, `${width}-${id}.png`) })
      rows.push({ width, id, ...data, errors })
      errors = []
    }
    await ctx.close()
  }
} finally {
  await browser.close()
  writeFileSync(join(dir, 'views.json'), JSON.stringify(rows, null, 2) + '\n')
  const failures = rows.filter((x) => x.errors.length)
  console.log(rows.length, failures)
  if (failures.length || rows.length !== ids.length * 3) process.exitCode = 1
}
