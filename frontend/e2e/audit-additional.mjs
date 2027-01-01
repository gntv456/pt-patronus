// SPDX-License-Identifier: AGPL-3.0-or-later
// Isolated empty project; test access and cancellation only.
import { chromium, webkit } from 'playwright'
import { mkdirSync, writeFileSync } from 'node:fs'
import { join, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'
const dir = resolve(process.argv[2])
mkdirSync(dir, { recursive: true })
const browser = await (process.env.APPLE_ENGINE === 'webkit' ? webkit : chromium).launch()
const rows = []
try {
  for (const width of [360, 1360]) {
    const p = await browser.newPage({
      baseURL: 'http://127.0.0.1:18489',
      storageState: fileURLToPath(new URL('./.auth/state.json', import.meta.url)),
      viewport: { width, height: 800 },
      hasTouch: width < 720,
      reducedMotion: 'reduce',
    })
    const row = { width, opened: [], errors: [] }
    rows.push(row)
    p.setDefaultTimeout(16000)
    p.on('pageerror', (e) => row.errors.push(e.name + ' ' + new URL(p.url()).pathname))
    await p.route(/\/api\/v1\/(workflows?|nas|monitor|webhooks?)/, (r) => {
      if (r.request().method() === 'GET') return r.continue()
      row.errors.push('unexpected write')
      return r.fulfill({ status: 405, json: {} })
    })
    const el = (s) => p.locator(s).first()
    const click = async (l) => (width === 360 ? l.tap() : l.click())
    const go = async (path) => {
      if (p.url() !== 'about:blank') await p.waitForLoadState('networkidle')
      await p.goto(path)
      await el('main').waitFor()
    }
    const seen = async (key, selector) => {
      const panel = el(selector)
      await panel.waitFor()
      await p.waitForTimeout(260)
      const box = await panel.boundingBox()
      if (!box || box.x < -1 || box.x + box.width > width + 1 || !(await panel.innerText()).trim())
        row.errors.push(key + ' bounds')
      row.opened.push(key)
      await p.screenshot({ path: join(dir, width + '-' + key + '.png') })
    }
    const modal = '.el-dialog:visible',
      drawer = '.el-drawer:visible'
    const close = async (s) => {
      await p.keyboard.press('Escape')
      await el(s).waitFor({ state: 'hidden' })
    }
    try {
      await go('/workflow')
      await click(p.getByRole('button', { name: 'Webhook 入口' }))
      await seen('webhooks', modal)
      await click(el('.el-dialog:visible .el-button--primary'))
      await seen('new-webhook', '.el-dialog:visible:has(input)')
      await close('.el-dialog:visible:has(input)')
      await go('/workflow-editor')
      await click(p.getByRole('button', { name: '模板', exact: true }))
      await seen('templates', modal)
      await close(modal)
      await go('/nas-server')
      const buttons = p.locator('.ops-shortcuts button')
      await click(buttons.nth(1))
      await seen('execute', '.exec-panel')
      await click(buttons.nth(2))
      await seen('deploy', drawer)
      await close(drawer)
      for (const [index, key] of [
        [5, 'credentials'],
        [6, 'configs'],
      ]) {
        await click(buttons.nth(index))
        await seen(key, drawer)
        await click(el('.el-drawer:visible .cred-toolbar button'))
        await seen('new-' + key, modal)
        await close(modal)
        if (await el(drawer).isVisible()) await close(drawer)
      }
    } catch (e) {
      row.errors.push(e.message.split('\n')[0])
      await p.screenshot({ path: join(dir, width + '-error.png') })
    }
    console.log(row)
    await p.close()
  }
} finally {
  await browser.close()
  writeFileSync(join(dir, 'additional.json'), JSON.stringify(rows, null, 2) + '\n')
  if (rows.some((r) => r.errors.length || r.opened.length !== 9)) process.exitCode = 1
}
