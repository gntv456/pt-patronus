// SPDX-License-Identifier: AGPL-3.0-or-later
// Read-only interaction samples for the isolated acceptance project.
import { chromium, webkit } from 'playwright'
import { mkdirSync, writeFileSync } from 'node:fs'
import { join, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'
const dir = resolve(process.argv[2])
mkdirSync(dir, { recursive: true })
const engine = process.env.APPLE_ENGINE === 'webkit' ? webkit : chromium
const browser = await engine.launch()
const results = []
async function audit(width) {
  const log = { width, passed: [], failed: [], errors: [] }
  results.push(log)
  const ctx = await browser.newContext({
    viewport: { width, height: 800 },
    hasTouch: width < 720,
    reducedMotion: 'reduce',
    baseURL: 'http://127.0.0.1:18489',
    storageState: fileURLToPath(new URL('./.auth/state.json', import.meta.url)),
  })
  await ctx.addInitScript(() => localStorage.setItem('locale', 'zh-CN'))
  const p = await ctx.newPage()
  p.setDefaultTimeout(12000)
  p.on('pageerror', (e) => log.errors.push(e.name + ' ' + new URL(p.url()).pathname))
  const el = (s) => p.locator(s).first()
  const click = (s) => (width < 720 ? el(s).tap() : el(s).click())
  const go = async (url, s) => {
    await p.goto(url)
    await el(s).waitFor()
  }
  const shot = (k) => p.screenshot({ path: join(dir, width + '-' + k + '.png') })
  const check = (k, v) => log[v ? 'passed' : 'failed'].push(k)
  const step = async (k, fn) => {
    try {
      await fn()
    } catch (e) {
      log.errors.push(k + ': ' + e.message.split('\n')[0])
      await shot('error-' + k)
    }
  }
  for (const path of ['/', '/old-unknown-page'])
    await step('redirect', async () => {
      await go(path, '.ob-step')
      check('redirect ' + path, new URL(p.url()).pathname === '/dashboard')
    })
  await step('search', async () => {
    for (const [label, pane] of [
      ['STRM 规则', 'rules'],
      ['STRM 记录', 'records'],
      ['任务队列', 'tasks'],
      ['自定义规则', 'custom'],
      ['规则组', 'group'],
    ]) {
      await click('.search-trigger')
      await el('.cp-input:visible').fill(label)
      await p.getByText(label, { exact: true }).and(p.locator('.cp-label:visible')).first().click()
      await el('#pane-' + pane + ':visible').waitFor()
      check('jump ' + pane, true)
    }
  })
  await step('assistant', async () => {
    await go('/assistant', '.side-actions button[aria-label]')
    await click('.side-actions button[aria-label]')
    for (const key of ['settings', 'tools', 'stats']) {
      await click('.el-dialog #tab-' + key)
      await el('.el-dialog #pane-' + key).waitFor()
      check('assistant ' + key, true)
    }
    await shot('assistant')
    await p.keyboard.press('Escape')
    await el('.el-dialog').waitFor({ state: 'hidden' })
    let writes = 0
    await p.route('**/api/v1/agent/config', async (r) => {
      if (r.request().method() === 'GET') return r.continue()
      writes++
      return r.fulfill({ json: {} })
    })
    await p.route('**/api/v1/agent/tools', (r) =>
      r.fulfill({ json: { tools: [{ name: 'Sample', description: 'Offline', category: 'read' }] } }),
    )
    await click('.side-actions button[aria-label]')
    await click('.el-dialog #tab-tools')
    await click('.tool-perms .el-switch')
    await click('.tool-perms .el-checkbox')
    await el('.tool-perms [role=alert]').waitFor()
    await click('.el-dialog:visible footer .el-button--primary')
    await el('.el-message--warning').waitFor()
    check('empty selection blocked', writes === 0 && (await el('.tool-perms [role=alert]').isVisible()))
    await p.keyboard.press('Escape')
  })
  await step('cloud-retry', async () => {
    let offline = true,
      folderError = true,
      requests = 0
    await p.route('**/api/v1/cloud/drives', (r) =>
      offline
        ? r.fulfill({ status: 503, json: {} })
        : r.fulfill({
            json: { drives: [{ id: 7, name: 'ReviewDrive', type: '115', root_path: '/library' }] },
          }),
    )
    await p.route('**/api/v1/cloud/drives/7/list**', (r) =>
      folderError
        ? r.fulfill({ status: 503, json: {} })
        : r.fulfill({ json: { files: [{ name: 'Example', is_dir: true, path: '/library/Example' }] } }),
    )
    await p.route('**/api/v1/cloud/organize', (r) => {
      requests++
      return r.fulfill({ json: { moved: 0, skipped: 0 } })
    })
    await go('/cloud', '#pane-drives .load-failure')
    check('no false empty', !(await el('#pane-drives .empty-state').isVisible()))
    offline = false
    await click('#pane-drives .load-failure button')
    await el('#pane-drives .card').getByText('浏览', { exact: true }).click()
    await el('.el-dialog:visible .load-failure').waitFor()
    check(
      'folder error disables action',
      await el('.el-dialog:visible footer button:last-child').isDisabled(),
    )
    folderError = false
    await click('.el-dialog:visible .load-failure button')
    await click('.el-dialog:visible .browse-item')
    await p.getByText('/library/Example', { exact: true }).waitFor()
    await click('.el-dialog:visible footer button:last-child')
    const box = el('.el-message-box:visible')
    await box.waitFor()
    const text = await box.innerText()
    check('specific folder', text.includes('/library/Example') && text.includes('ReviewDrive'))
    await shot('confirm')
    await click('.el-message-box__btns button:first-child')
    await box.waitFor({ state: 'hidden' })
    check('cancel does not organize', requests === 0)
    await p.keyboard.press('Escape')
  })
  await step('rules-retry', async () => {
    let fail = true
    await p.route('**/api/v1/filter/rules/custom', (r) =>
      fail ? r.fulfill({ status: 503, json: {} }) : r.fulfill({ json: { rules: [] } }),
    )
    await go('/settings?section=media&tab=filter-rules&rulesTab=custom', '#pane-custom .load-failure')
    check('rule failure distinct', !(await el('#pane-custom .empty-state').isVisible()))
    fail = false
    await click('#pane-custom .load-failure button')
    await el('#pane-custom .empty-state').waitFor()
    check('rule retry succeeds', true)
  })
  await step('transfer-order', async () => {
    let release
    const gate = new Promise((resolve) => {
      release = resolve
    })
    const active = p.waitForRequest('**/api/v1/transfer/summary**')
    const history = [{ id: 1, title: 'Current review', type: 'movie', status: 'success', mode: 'copy' }]
    await p.route('**/api/v1/transfer/history**', (r) => r.fulfill({ json: { history } }))
    await p.route('**/api/v1/transfer/summary**', async (r) => {
      await gate
      await r.fulfill({ json: { enabled: true, pending: 37, pending_items: [] } })
    })
    try {
      await go('/transfer?view=pending', '.list-actions')
      await active
      await click('.list-actions .el-radio-button:first-child')
      await el('.media-cell').getByText('Current review').waitFor()
      const done = p.waitForResponse((r) => r.url().includes('/transfer/summary'))
      release()
      await done
      await p.waitForTimeout(300)
      check(
        'out-of-order',
        (await el('.media-cell').getByText('Current review').isVisible()) &&
          !(await el('.pending-panel').isVisible()),
      )
    } finally {
      release()
    }
  })
  await step('alert-close', async () => {
    await go('/nas-server?ws=monitor&tab=host', '.sc-alert')
    check('conflicting tab', await el('#pane-http').isVisible())
    await click('.sc-alert')
    await click('.el-drawer:visible .el-drawer__close-btn')
    await el('.el-drawer').waitFor({ state: 'hidden' })
    check('visible alert close', new URL(p.url()).pathname === '/nas-server')
  })
  await ctx.close()
  console.log(width, log.passed.length, log.failed, log.errors)
}
try {
  await Promise.all([360, 1360].map(audit))
  writeFileSync(join(dir, 'paths.json'), JSON.stringify(results, null, 2) + '\n')
  if (results.some((r) => r.failed.length || r.errors.length)) process.exitCode = 1
} finally {
  await browser.close()
}
