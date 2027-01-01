// SPDX-License-Identifier: AGPL-3.0-or-later
// Offline detail panels on the isolated acceptance site.
import { chromium, webkit } from 'playwright'
import { mkdirSync, writeFileSync } from 'node:fs'
import { join, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'
const dir = resolve(process.argv[2])
mkdirSync(dir, { recursive: true })
const engine = process.env.APPLE_ENGINE === 'webkit' ? webkit : chromium
const browser = await engine.launch()
const rows = []
const container = {
  ID: 'sample',
  Names: 'sample',
  Image: 'sample',
  Status: 'Up',
  State: 'running',
  Ports: '',
}
const task = {
  name: 'Sample task',
  hash: 'a'.repeat(40),
  state: 'downloading',
  size: 200,
  progress: 0.5,
  ratio: 1,
  added_on: 1,
  downloaded: 100,
  uploaded: 100,
}
try {
  for (const width of [360, 1360])
    for (const section of ['gobang', 'torrent', 'docker']) {
      const row = { width, section, tabs: [], errors: [] }
      rows.push(row)
      const p = await browser.newPage({
        baseURL: 'http://127.0.0.1:18489',
        storageState: fileURLToPath(new URL('./.auth/state.json', import.meta.url)),
        viewport: { width, height: 800 },
        hasTouch: width < 720,
        reducedMotion: 'reduce',
      })
      p.setDefaultTimeout(18000)
      p.on('pageerror', (e) => row.errors.push(e.name + ' ' + e.message.slice(0, 70)))
      await p.route(/\/api\/v1\/(system\/features|downloaders|ops\/docker|entertainment)/, (r) => {
        const path = new URL(r.request().url()).pathname.split('/api/v1/')[1]
        if (r.request().method() !== 'GET') row.errors.push('unexpected write ' + path)
        const data = {
          'system/features': { entertainment: true },
          entertainment: { sites: [{ id: 1, name: 'Sample' }] },
          'entertainment/1/games': { games: [{ id: 'pting_gobang', name: 'Sample' }] },
          'entertainment/1/games/pting_gobang/gobang-state': {
            matches: [],
            leaderboards: { STANDARD: [], HARD: [], NIGHTMARE: [] },
          },
          downloaders: {
            downloaders: [{ id: 1, type: 'qb', name: 'Sample', url: 'http://sample.invalid', enabled: true }],
          },
          'downloaders/1/torrents': { torrents: [task] },
          'ops/docker/local/status': { available: true },
          'ops/docker/local/list': { containers: [container], images: [], networks: [], volumes: [] },
          'ops/docker/local/stats': { stats: [] },
          'ops/docker/local/containers/sample/inspect': {
            Name: 'sample',
            Config: { Env: [] },
            NetworkSettings: { Networks: {} },
            Mounts: [],
            State: { Status: 'running' },
          },
          'ops/docker/local/containers/sample/logs': { logs: 'Sample' },
        }
        return r.fulfill({
          json: data[path] || { ok: true, files: [], trackers: [], peers: [], projects: [] },
        })
      })
      const el = (s) => p.locator(s).first()
      const click = async (s) => {
        await el(s).scrollIntoViewIfNeeded()
        await el(s).click()
      }
      try {
        let tabs
        if (section === 'gobang') {
          await p.goto('/entertainment')
          tabs = ['STANDARD', 'HARD', 'NIGHTMARE']
        }
        if (section === 'torrent') {
          await p.goto('/downloaders')
          await click('.card-actions button')
          await click('.name-cell')
          tabs = ['overview', 'peers', 'files', 'trackers']
        }
        if (section === 'docker') {
          await p.goto('/ops-center?tab=docker')
          await el('.docker-card').waitFor()
          await p.screenshot({ path: join(dir, width + '-cards.png') })
          row.icons = await p
            .locator('.docker-stats svg, .docker-card .btn-ico')
            .evaluateAll((list) => list.map((v) => v.getBoundingClientRect().width))
          if (!row.icons.length || row.icons.some((w) => w < 10 || w > 32)) row.errors.push('icon size')
          await click('.card-btn:has(+ .card-btn.danger)')
          tabs = ['info', 'network', 'storage', 'env', 'logs', 'terminal', 'raw']
        }
        for (const name of tabs) {
          await click('#tab-' + name)
          await el('#pane-' + name).waitFor({ state: section === 'gobang' ? 'attached' : 'visible' })
          await el('#tab-' + name + '[aria-selected=true]').waitFor()
          row.tabs.push(name)
        }
        await p.screenshot({ path: join(dir, width + '-' + section + '.png') })
        if (section !== 'gobang') {
          await p.keyboard.press('Escape')
          await el('#tab-' + tabs[0]).waitFor({ state: 'hidden' })
          row.dismissed = true
        }
        if (section === 'docker') {
          await click('.view-btn:last-child')
          await click('.td-actions .mini-btn:has(+ .mini-btn + .mini-btn.danger)')
          await p.getByText('Sample', { exact: true }).and(p.locator('.log-viewer pre')).waitFor()
          row.logs = true
          await p.keyboard.press('Escape')
          await el('.el-drawer:visible').waitFor({ state: 'hidden' })
          await click('.cards-actions .el-button:last-child')
          await click('.docker-table thead input')
          await el('.docker-table tbody input:checked').waitFor()
          row.selectAll = true
          await click('.docker-table thead input')
          await el('.docker-table tbody input:not(:checked)').waitFor()
          await click('.td-actions .mini-btn.danger')
          await el('.el-message-box:visible').waitFor()
          const text = await el('.el-message-box:visible').innerText()
          if (!text.includes('sample')) row.errors.push('unspecific confirmation')
          await click('.el-message-box__btns button:first-child')
          await el('.el-message-box').waitFor({ state: 'hidden' })
          row.cancelled = true
        }
      } catch (e) {
        row.errors.push(e.message.split('\n')[0])
        await p.screenshot({ path: join(dir, width + '-' + section + '-error.png') })
      }
      console.log(row)
      await p.close()
    }
} finally {
  await browser.close()
  writeFileSync(join(dir, 'detail.json'), JSON.stringify(rows, null, 2) + '\n')
  if (rows.length !== 6 || rows.some((x) => x.errors.length)) process.exitCode = 1
}
