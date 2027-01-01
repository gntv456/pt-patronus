// SPDX-License-Identifier: AGPL-3.0-or-later
// Verify the production search UI with a local media fixture and no configured sites.
import { chromium, webkit } from 'playwright'
import { mkdirSync, writeFileSync } from 'node:fs'
import { join, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'
const dir = resolve(process.argv[2] || '.tmp/search-entry')
mkdirSync(dir, { recursive: true })
const engine = process.env.APPLE_ENGINE === 'webkit' ? webkit : chromium
const browser = await engine.launch()
const evidence = []
try {
  for (const width of [360, 1360]) {
    const p = await browser.newPage({
      storageState: fileURLToPath(new URL('./.auth/state.json', import.meta.url)),
      viewport: {width, height: 800}, hasTouch: width === 360,
      colorScheme: width === 360 ? 'dark' : 'light', reducedMotion: 'reduce',
    })
    p.setDefaultTimeout(8000)
    const row = {width, errors: [], queries: []}
    p.on('pageerror', err => row.errors.push(err.name))
    await p.addInitScript(() => localStorage.setItem('locale', 'zh-CN'))
    await p.route('**/api/v1/media/search?*', req => {
      row.queries.push(new URL(req.request().url()).searchParams.get('keyword'))
      return req.fulfill({json: {results: []}})
    })
    await p.goto('http://127.0.0.1:18489/search')
    const action = p.locator('.empty-state .es-actions a')
    await action.waitFor()
    row.target = await action.getAttribute('href')
    row.link = await action.boundingBox()
    await p.screenshot({path: join(dir, `entry-${width}.png`)})
    await p.locator('.el-segmented__item').last().click()
    const field = p.getByPlaceholder(/搜索影视/)
    await field.fill('星海')
    for (const type of ['keydown', 'keyup']) {
      await field.dispatchEvent(type, {key: 'Enter', isComposing: true, bubbles: true})
    }
    await p.waitForTimeout(350)
    row.beforeCommit = row.queries.length
    const request = p.waitForRequest('**/api/v1/media/search?*')
    await field.press('Enter')
    await request
    await p.getByText('没有找到相关影视').waitFor()
    row.passed = row.beforeCommit === 0 && row.queries.length === 1 && row.queries[0] === '星海' &&
      row.target === '/sites?create=1' && Math.min(row.link.width, row.link.height) >= 44 && !row.errors.length
    evidence.push(row)
    await p.close()
  }
  writeFileSync(join(dir,'search-entry.json'), JSON.stringify(evidence, null, 2) + '\n')
  console.log(evidence)
  if (!evidence.every(x => x.passed)) process.exitCode = 1
} finally {
  await browser.close()
}
