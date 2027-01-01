// SPDX-License-Identifier: AGPL-3.0-or-later
// Exercise navigation and recovery with local, deterministic media data.
import { chromium, webkit } from 'playwright'
import { fileURLToPath } from 'node:url'
import { mkdirSync, writeFileSync } from 'node:fs'
import { join, resolve } from 'node:path'
import assert from 'node:assert/strict'

const dir = resolve(process.argv[2])
mkdirSync(dir, { recursive: true })
const browser = await (process.env.APPLE_ENGINE === 'webkit' ? webkit : chromium).launch()
const rows = []
async function run(width) {
  const en = width === 360
  const r = { width, checks: [], errors: [] }
  const p = await browser.newPage({
    storageState: fileURLToPath(new URL('./.auth/state.json', import.meta.url)),
    baseURL: 'http://127.0.0.1:18489', reducedMotion: 'reduce',
    viewport: { width, height: 800 }, hasTouch: width < 700,
    colorScheme: en ? 'dark' : 'light',
  })
  p.setDefaultTimeout(12000)
  const el = s => p.locator(s).first()
  const shot = name => p.screenshot({ path: join(dir, `${width}-${name}.png`) })
  const click = s => width < 700 ? el(s).tap() : el(s).click()
  const check = (label, ok) => { assert.ok(ok, label); r.checks.push(label) }
  p.on('pageerror', e => r.errors.push(e.name))
  const item = { title: 'Local sample', source: 'tmdb', source_id: 'movie:1', type: 'movie', year: 2026 }
  let feeds = 0, calendars = 0, details = 0
  try {
    await p.addInitScript(lang => localStorage.setItem('locale', lang), en ? 'en-US' : 'zh-CN')
    await p.route('**/media/recommend/stream?*', route => {
      const failed = ++feeds === 1 ? ['Demo: ' + 'offline'.repeat(32)] : []
      return route.fulfill({ contentType: 'text/event-stream', body:
        `event: batch\ndata: ${JSON.stringify({ results: [item] })}\n\nevent: done\ndata: ${JSON.stringify({ failed })}\n\n` })
    })
    await p.route('**/media/calendar?*', route => {
      calendars++
      return route.fulfill({ json: { calendar: {} } })
    })
    await p.goto('/recommend')
    await el('.source-status').waitFor()
    await el('.rec-card').waitFor()
    check('partial results', !await el('.el-message').isVisible() && await el('.rec-card').isVisible())
    await click('.search-trigger')
    await el('.cp-input').waitFor()
    await p.keyboard.press('Escape')
    await click('.source-status summary')
    await el('.source-status details[open] li').waitFor()
    check('readable details', await el('.source-status').evaluate(e => e.scrollWidth <= e.clientWidth))
    await shot('partial')
    await click('.source-status button')
    await el('.rec-card').waitFor()
    check('retry', feeds === 2 && !await el('.source-status').isVisible())
    await click('.filter-group:nth-child(3) button:first-child')
    await el('.calendar-view .empty-state').waitFor()
    await click('main .head button')
    await el('.calendar-view .empty-state').waitFor()
    check('refresh calendar only', calendars === 2 && feeds === 2)
    await click('.filter-group:nth-child(2) button:first-child')
    await el('.rec-card').waitFor()
    check('switch to recommendations', feeds === 3 && !await el('.calendar-view').isVisible())
    await p.route('**/media/detail?*', route => ++details === 1
      ? route.fulfill({ status: 502, json: { error: 'Offline' } })
      : route.fulfill({ json: { result: item } }))
    await p.goto('/media-detail')
    await el('.error-state h1').waitFor()
    check('incomplete URL', details === 0 && !/source\/id/.test(await el('.error-state').innerText()))
    await click('.error-state button')
    await el('.src-settings-link').waitFor()
    check('media mode', new URL(p.url()).searchParams.get('mode') === 'media')
    await p.goto('/media-detail?source=tmdb&id=movie:1')
    await el('.error-state .err-text').waitFor()
    await click('.error-state button')
    await el('.hero .t-title').waitFor()
    check('valid retry', details === 2 && (await el('.hero .t-title').innerText()).includes(item.title))
    await shot('detail')
    await p.goto('/filter-rules')
    if (width < 700) {
      await el('.rules-list summary').waitFor()
      await click('.rules-list summary')
      const rule = el('.rules-list details[open]')
      await rule.waitFor()
      r.rule = await rule.evaluate(e => ({
        fields: e.querySelectorAll('dd').length,
        excess: e.scrollWidth - e.clientWidth,
        hit: e.querySelector('summary').offsetHeight,
        codeLength: e.querySelector('code').textContent.length,
      }))
      check('rule layout', r.rule.fields === 4 && !r.rule.excess && r.rule.hit >= 44 && r.rule.codeLength > 1)
      await shot('rule')
      await p.setViewportSize({ width: 1360, height: 860 })
    }
    await el('#pane-builtin .el-table__body tr').waitFor()
    check('desktop table', !await el('.rules-list').isVisible())
  } catch (e) {
    r.errors.push(e.message.split('\n')[0] + ' on ' + new URL(p.url()).pathname)
    await shot('failure')
  } finally {
    rows.push(r)
    console.log(width, r.checks.length, r.errors)
    await p.close()
  }
}
try {
  for (const width of [360, 320, 1360]) await run(width)
} finally {
  await browser.close()
  writeFileSync(join(dir, 'recovery.json'), JSON.stringify(rows, null, 2) + '\n')
  if (rows.some(r => r.errors.length)) process.exitCode = 1
}
