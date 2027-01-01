// SPDX-License-Identifier: AGPL-3.0-or-later
// Exercise every named page in the isolated Docker test project. Run the Playwright setup first.
import { chromium, webkit } from 'playwright'
import { readFileSync, mkdirSync, writeFileSync } from 'node:fs'
import { fileURLToPath } from 'node:url'
import { join, resolve } from 'node:path'
const local = (file) => fileURLToPath(new URL(file, import.meta.url))
const baseURL = 'http://127.0.0.1:18489'
const dir = resolve(process.argv[2] || local('../../.tmp/page-review'))
mkdirSync(dir, { recursive: true })
const router = readFileSync(local('../src/router/index.ts'), 'utf8')
const links = [...router.matchAll(/path: '([^']+)',\s*name: '([^']+)',\s*(component|redirect):/g)]
const tabs = {
  connect: ['cloud', 'trakt', 'files', 'oidc', 'llmgateway', 'cookiecloud', 'ocr', 'servarr'],
  media: ['mediaquality', 'subtitle', 'media-settings', 'filter-rules'],
  automation: ['schedule'],
  notify: ['notification', 'tgbot'],
  maintain: ['logs', 'backup', 'doctor'],
}
const pages = links.map(([, path, name, kind]) => ({
  path: '/' + path.replace(/^\//, '').replace(':pluginId/:viewId', 'review/summary').replace(':id', '1'),
  name,
  kind,
}))
for (const [section, names] of Object.entries(tabs)) {
  for (const tab of names) pages.push({ path: `/settings?section=${section}&tab=${tab}`, section, tab })
}
for (const [prefix, names] of Object.entries({
  'ops-center': ['files', 'docker', 'database', 'disk', 'process', 'ssh', 'terminal'],
  'sites/1': ['assessment', 'brushflow', 'reseed', 'freeleech', 'savept'],
  plugins: ['market'],
}))
  for (const tab of names) pages.push({ path: `/${prefix}?tab=${tab}`, tab })
if (process.env.UX_PAGE_GALLERY) {
  pages.push(
    { path: '/settings#about', target: '#about:focus' },
    { path: '/subscriptions?tab=rss', tab: 'rss' },
    { path: '/transfer?view=pending', target: '.list-actions input[value=pending]:checked' },
  )
  for (const [section, tab, param, values] of [
    ['connect', 'cloud', 'cloudTab', ['rules', 'records', 'tasks']],
    ['media', 'filter-rules', 'rulesTab', ['custom', 'group']],
  ]) {
    for (const key of values) pages.push({
      path: `/settings?section=${section}&tab=${tab}&${param}=${key}`,
      section, tab, target: `#tab-${key}[aria-selected=true]`,
    })
  }
}
const sampleSite = { sites: [{ id: 1, name: 'Sample', base_url: '', is_active: true, platform: 'nexusphp' }] }
const samplePlugin = {
  id: 'review',
  name: 'Review',
  contributes: { views: [{ id: 'summary', title: 'Review', path: 'index.html' }] },
}
if (
  links.length !==
  (router.split('router.beforeEach')[0].match(/^\s*(?:\{ path: '[^']+', )?name: '[^']+',/gm) || []).length
)
  throw new Error('Unmapped named route')
const engine = process.env.APPLE_ENGINE === 'webkit' ? webkit : chromium
const browser = await engine.launch()
async function inspect(spec, width) {
  const narrow = width === 360
  const ctx = await browser.newContext({
    baseURL,
    viewport: { width, height: narrow ? 800 : 900 },
    hasTouch: narrow,
    colorScheme: narrow ? 'dark' : 'light',
    reducedMotion: 'reduce',
    storageState: spec.path === '/login' ? undefined : local('./.auth/state.json'),
  })
  const page = await ctx.newPage()
  const log = { ...spec, width, errors: [], http: [], requests: [] }
  try {
    await page.addInitScript(
      (lang) => {
        if (window.top === window) localStorage.setItem('locale', lang)
      },
      narrow ? 'en-US' : 'zh-CN',
    )
    if (spec.path.startsWith('/sites/')) await page.route('**/api/v1/sites', (r) => r.fulfill({ json: sampleSite }))
    if (spec.name === 'plugin-view') {
      await page.route('**/api/v1/plugins/review', (r) => r.fulfill({ json: samplePlugin }))
      await page.route('**/api/v1/plugins/review/assets/ticket', (r) => r.fulfill({ json: {} }))
      await page.route('**/api/v1/plugins/review/assets/index.html', (r) =>
        r.fulfill({ contentType: 'text/html', body: '<main>Local test view</main>' }),
      )
    }
    page.on('pageerror', (e) => log.errors.push(e.name))
    page.on('response', (r) => {
      const u = new URL(r.url())
      if (u.origin !== baseURL) return
      if (u.pathname.startsWith('/api/')) log.requests.push(u.pathname)
      if (r.status() >= 400) log.http.push([u.pathname, r.status()])
    })
    await page.goto(spec.path, { waitUntil: 'domcontentloaded', timeout: 20000 })
    await page.waitForFunction(
      (login) => !!document.querySelector(login ? 'form, .boot-panel' : 'main#main-content')?.innerText.trim(),
      spec.path === '/login',
      { timeout: 7000 },
    )
    if (spec.name === 'plugin-view')
      await page.frameLocator('iframe.plugin-frame').getByText('Local test view').waitFor({ timeout: 7000 })
    if (spec.target) await page.locator(spec.target).first().waitFor({ state: 'attached', timeout: 7000 })
    await page.waitForTimeout(800)
    Object.assign(
      log,
      await page.evaluate(() => {
        const root = document.querySelector('main#main-content') || document.body
        const active = [...root.querySelectorAll('[role=tab][aria-selected=true]')].filter(
          (x) => x.getClientRects().length,
        )
        const body = root.innerText.trim()
        return {
          title: document.title,
          location: location.pathname + location.search + location.hash,
          textLength: body.length,
          mainCount: document.querySelectorAll('main').length,
          selected: active.map((x) => x.id || x.dataset.key || x.innerText),
          alert: !!root.querySelector('[role=alert]'),
          controls: root.querySelectorAll('button,a,input,select,textarea,[role=tab]').length,
          overflow: Math.max(0, document.documentElement.scrollWidth - innerWidth, root.scrollWidth - root.clientWidth),
          clipped: [...root.querySelectorAll('button,a[href],input')].filter((x) => {
            const r = x.getBoundingClientRect()
            return (
              r.width > 0 &&
              r.right > innerWidth + 2 &&
              !x.closest('.el-tabs__nav-scroll,.el-table,.el-scrollbar,.is-scrollable,.vue-flow,.ops-nav')
            )
          }).length,
        }
      }),
    )
    const expectedTab = spec.kind === 'redirect' ? spec.name : spec.tab
    if (!log.title.endsWith(' · PTPatronus')) log.errors.push('Missing title')
    if (!log.textLength || (spec.path !== '/login' && log.mainCount !== 1)) log.errors.push('Main landmark')
    if (log.overflow || log.clipped) log.errors.push('Clipped layout')
    const expectedURL = new URL(spec.path, baseURL)
    const actualURL = new URL(log.location, baseURL)
    if (actualURL.pathname !== (spec.kind === 'redirect' ? '/settings' : expectedURL.pathname) ||
      (expectedURL.hash && actualURL.hash !== expectedURL.hash))
      log.errors.push('Wrong destination')
    if (spec.section && !log.selected.includes('tab-' + spec.section)) log.errors.push('Wrong section')
    if (
      expectedTab &&
      expectedTab !== 'schedule' &&
      !log.selected.some((k) => [expectedTab, 'tab-' + expectedTab, 'ops-' + expectedTab].includes(k))
    )
      log.errors.push('Wrong tab')
    for (const [path, status] of log.http) {
      if (
        path === '/api/v1/plugins/market' &&
        status === 502 &&
        spec.tab === 'market' &&
        (await page.locator('#main-content .empty-state .es-actions button').isVisible())
      )
        continue
      log.errors.push(`HTTP ${status} ${path}`)
    }
    if (process.env.UX_PAGE_GALLERY) {
      log.image = `${String(pages.indexOf(spec) + 1).padStart(2, '0')}-${width}.jpg`
      await page.screenshot({ path: join(dir, log.image), type: 'jpeg', quality: 84 })
    } else if (
      ['plugin-view', 'workflow-editor', 'adapter-health', 'media-detail'].includes(spec.name) ||
      ['ocr', 'servarr', 'database'].includes(spec.tab)
    )
      await page.screenshot({ path: join(dir, `${spec.name || spec.tab}-${width}.png`) })
  } catch (e) {
    log.errors.push(e.name)
  } finally {
    await ctx.close()
  }
  return log
}
try {
  const jobs = pages.flatMap((spec) => [1360, 360].map((w) => [spec, w]))
  const rows = []
  await Promise.all(
    Array.from({ length: 3 }, async () => {
      while (jobs.length) {
        rows.push(await inspect(...jobs.shift()))
        if (rows.length % 20 === 0) console.log('pages checked:', rows.length)
      }
    }),
  )
  rows.sort((a, b) => a.path.localeCompare(b.path) || a.width - b.width)
  writeFileSync(join(dir, 'pages.json'), JSON.stringify(rows, null, 2) + '\n')
  if (rows.some((x) => x.errors.length)) process.exitCode = 1
  console.log(
    'pages:',
    pages.length,
    'measurements:',
    rows.length,
    'errors:',
    rows.filter((x) => x.errors.length).length,
  )
} finally {
  await browser.close()
}
