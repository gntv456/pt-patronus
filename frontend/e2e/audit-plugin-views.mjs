// SPDX-License-Identifier: AGPL-3.0-or-later
// Offline render check for the standalone views shipped with this repository.
import { chromium } from 'playwright'
import fs from 'node:fs'
import p from 'node:path'
import { pathToFileURL, fileURLToPath } from 'node:url'
const root = fileURLToPath(new URL('../../', import.meta.url))
const out = p.resolve(process.argv[2] || p.join(root, '.tmp/plugin-review'))
fs.mkdirSync(out, { recursive: true })
const b = await chromium.launch(),
  rows = []
try {
  for (const file of [
    'market-plugins/ptp-cd2-assistant',
    'market-plugins/ptp-miwifi',
    'examples/plugins/external-http-demo',
  ])
    for (const width of [300, 360, 1024]) {
      const page = await b.newPage({ viewport: { width, height: 800 } })
      const errors = []
      page.on('pageerror', (e) => errors.push(e.name))
      await page.route(/^https?:/, (r) => r.abort())
      await page.addInitScript(() => {
        let value = 0
        const name = 'Workshop-Home-Example-LongName-0123456789'
        window.PTPatronus = {
          kv: { get: async () => ({ value }), set: async (k, v) => (value = v) },
          publish: async () => {},
          log: async () => {},
          action: async () => ({
            instances: [{ name, status: 'ok' }],
            routers: [{ name, status: 'ok', devices: [], wifi: [] }],
          }),
        }
      })
      await page.goto(pathToFileURL(p.resolve(root, file, 'web/index.html')).href)
      if (file.startsWith('examples')) await page.locator('#increment').click()
      else if (file.includes('miwifi')) await page.locator('#btnRefresh').click()
      const x = await page.evaluate(() => ({
        title: document.title,
        overflow: document.documentElement.scrollWidth - innerWidth,
        ok: document.querySelector('#count')?.innerText === '1' || !!document.querySelector('#root .card'),
      }))
      rows.push({ file, width, ...x, errors })
      await page.screenshot({ path: p.join(out, p.basename(file) + width + '.png') })
      await page.close()
    }
  fs.writeFileSync(p.join(out, 'plugins.json'), JSON.stringify(rows, null, 2))
  console.table(rows)
  if (rows.some((r) => r.overflow || r.errors.length || !r.ok)) process.exitCode = 1
} finally {
  await b.close()
}
