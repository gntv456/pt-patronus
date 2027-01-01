import http from 'node:http'
import fs from 'node:fs'
import path from 'node:path'
import { fileURLToPath } from 'node:url'
import { createRequire } from 'node:module'
import { verifyPtFlows } from './ui-pt-flows.mjs'

const require = createRequire(import.meta.url)
const { chromium } = require('../../frontend/node_modules/playwright')
const ROOT = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..')
const read = (p) => fs.readFileSync(path.join(ROOT, p), 'utf8')
const results = []
const out = path.resolve(process.argv[2] || path.join(ROOT, 'test'))
fs.mkdirSync(out, { recursive: true })
function check(name, cond, detail) {
  const ok = !!cond
  results.push({ name, ok, detail: detail || '' })
  console.log((ok ? 'PASS  ' : 'FAIL  ') + name + (detail ? ' | ' + detail : ''))
}

// ===== A. 源码级断言（可复现的静态证据） =====
const ph = read('popup.html')
const pj = read('popup.js')
const oh = read('options.html')
const oj = read('options.js')
const tc = read('theme.css')

check('C1-a autosyncEnabled aria-labelledby 指向标题', oh.indexOf('id="autosyncEnabled" aria-labelledby="autosyncTitle"') !== -1 && oh.indexOf('id="autosyncTitle"') !== -1)
check('C1-b privacyMode aria-labelledby 指向标题', oh.indexOf('id="privacyMode" aria-labelledby="privacyModeTitle"') !== -1 && oh.indexOf('id="privacyModeTitle"') !== -1)
check('C2 状态文本标记 ↑/— 与 aria-label', pj.indexOf("hasUpload ? '↑ ' : '— '") !== -1 && pj.indexOf("setAttribute('aria-label'") !== -1)
check('H1-a body 宽度改为 max-width:378px', ph.indexOf('body { width: 100%; max-width: 378px; }') !== -1 && ph.indexOf('body { width: 378px; }') === -1)
check('H1-b 固定高度改为 viewport 相对值', ph.indexOf('min-height: min(318px, 42vh)') !== -1 && ph.indexOf('max-height: min(260px, 40vh)') !== -1 && ph.indexOf('max-height: min(268px, 40vh)') !== -1 && ph.indexOf('max-height: min(336px, 46vh)') !== -1)
check('H1-c popup.html 无 px 字号', !/font-size:\s*\d+(?:\.\d+)?px/.test(ph) && !/font:\s*\d+\s+\d+px/.test(ph))
check('H1-d theme.css 基准字号改 rem', tc.indexOf('font: 0.78125rem/1.5') !== -1 && !/font-size:\s*\d+(?:\.\d+)?px/.test(tc))
check('M1 prefers-contrast:more 媒体查询', tc.indexOf('@media (prefers-contrast: more)') !== -1)
check('M1 forced-colors:active 媒体查询 + 系统色', tc.indexOf('@media (forced-colors: active)') !== -1 && tc.indexOf('CanvasText') !== -1 && tc.indexOf('Highlight') !== -1)
const pwIds = ['localPass','pin','credPin','cePass','aiToken','wdPass','ccPass']
const revealCount = (oh.match(/data-reveal=/g) || []).length
check('M2 七个输入均有 reveal 按钮且带 aria-label', revealCount === 7 && pwIds.every((id) => oh.indexOf('data-reveal="' + id + '" aria-label=') !== -1), 'count=' + revealCount)
check('M3 按钮标签空格已统一', oh.indexOf('登 录') === -1 && oh.indexOf('添 加') === -1)
check('Low-1 ::selection 跟随主题色', tc.indexOf('::selection { background: color-mix(in srgb, var(--accent) 35%, transparent); }') !== -1)
check('Low-2 toast 不再定时消失且有关闭按钮', oj.indexOf('toastTimer = setTimeout') === -1 && oj.indexOf("'关闭提示'") !== -1)

// ===== B. 运行时断言：真实 Chromium 渲染 popup/options =====
const server = http.createServer((req, res) => {
  let p = decodeURIComponent(req.url.split('?')[0])
  if (p === '/') p = '/popup.html'
  const fp = path.join(ROOT, p)
  if (!fp.startsWith(ROOT)) { res.writeHead(403); res.end(); return }
  fs.readFile(fp, (err, data) => {
    if (err) { res.writeHead(404); res.end(); return }
    const ext = path.extname(fp)
    const types = { '.html':'text/html', '.js':'text/javascript', '.css':'text/css', '.svg':'image/svg+xml', '.png':'image/png' }
    res.writeHead(200, { 'Content-Type': types[ext] || 'application/octet-stream' })
    res.end(data)
  })
})
await new Promise((r) => server.listen(0, '127.0.0.1', r))
const base = 'http://127.0.0.1:' + server.address().port

// chrome.* / fetch 桩：让 popup.js 真正跑完渲染路径（无需真实扩展环境）
const stub = function () {
  const mem = { sync: {}, local: {}, session: {} }
  function bucket(kind) {
    return {
      get: async (d) => Object.assign({}, d || {}, mem[kind]),
      set: async (o) => { Object.assign(mem[kind], o || {}) },
      remove: async (keys) => { (Array.isArray(keys) ? keys : [keys]).forEach((k) => { delete mem[kind][k] }) }
    }
  }
  mem.sync = { server: 'http://127.0.0.1:9', downloaderId: '' }
  mem.local = { token: 'test-token' }
  window.chrome = {
    storage: { sync: bucket('sync'), local: bucket('local'), session: bucket('session'),
    onChanged: { addListener: () => {} } },
    tabs: { query: async () => [{ id: 1 }], create: async () => {}, sendMessage: async () => {} },
    scripting: { executeScript: async () => [{ result: '' }] },
    runtime: { sendMessage: async () => ({ ok: true }), openOptionsPage: () => {}, getURL: (p) => p,
      onMessage: { addListener: () => {} }, onInstalled: { addListener: () => {} } },
    commands: { onCommand: { addListener: () => {} }, getAll: async () => [] },
    contextMenus: { create: () => {}, onClicked: { addListener: () => {} } },
    tabs: Object.assign({ query: async () => [{ id: 1 }], create: async () => {}, sendMessage: async () => {} },
      { onUpdated: { addListener: () => {} }, onActivated: { addListener: () => {} }, onRemoved: { addListener: () => {} } })
  }
  window.fetch = async function (url) {
    const u = String(url)
    let body = {}
    if (u.indexOf('/api/v1/dashboard') !== -1) {
      body = { totals: { uploaded: 1048576, seeding: 2, seeding_size: 4096, bonus: 12.5 }, sites: [
        { site_name: '站点A', uploaded: 5242880 },
        { site_name: '站点B', uploaded: 0 },
      ] }
    }
    return new Response(JSON.stringify(body), { status: 200, headers: { 'Content-Type': 'application/json' } })
  }
}

const browser = await chromium.launch({ headless: true })
const ctx = await browser.newContext({ viewport: { width: 420, height: 760 } })
await ctx.addInitScript(stub)
const pageErrors = []

// ---- popup：H1 布局/字号 + C2 状态文本 + 200% 文字 ----
const page = await ctx.newPage()
page.on('pageerror', (e) => pageErrors.push('popup: ' + String(e)))
await page.goto(base + '/popup.html', { waitUntil: 'networkidle' })
await page.waitForTimeout(300)
const geom = await page.evaluate(() => {
  const b = document.body
  return { maxWidth: getComputedStyle(b).maxWidth, width: b.getBoundingClientRect().width,
    rootFont: parseFloat(getComputedStyle(document.documentElement).fontSize),
    bodyFont: parseFloat(getComputedStyle(b).fontSize),
    scrollW: document.documentElement.scrollWidth, innerW: window.innerWidth }
})
check('H1-e 运行态 max-width 生效且不超宽', geom.maxWidth === '378px' && geom.width <= 378, JSON.stringify(geom))
check('H1-f 基准字号 12.5px 由 0.78125rem 解析', Math.abs(geom.bodyFont - 12.5) < 0.6, 'bodyFont=' + geom.bodyFont)
await page.screenshot({ path: path.join(out, 'popup-100pct.png'), fullPage: true })

const siteRows = await page.evaluate(() => [].slice.call(document.querySelectorAll('#siteList .siteitem')).map((el) => {
  const up = el.querySelector('.up, .bad')
  return { cls: up ? up.className : '', text: up ? up.textContent : '', aria: up ? up.getAttribute('aria-label') : '' }
}))
check('C2 运行态 DOM：↑/— 文本 + aria-label 可区分状态', siteRows.length === 2 &&
  siteRows[0].text.indexOf('↑') === 0 && siteRows[0].aria.indexOf('有上传') === 0 &&
  siteRows[1].text.indexOf('—') === 0 && siteRows[1].aria.indexOf('无上传') === 0, JSON.stringify(siteRows))

await page.addStyleTag({ content: 'html { font-size: 200% !important; }' })
await page.waitForTimeout(200)
const zoom = await page.evaluate(() => {
  const bad = [].slice.call(document.querySelectorAll('button, #status, #dlName, .chip, .tabbar button')).filter((el) => {
    const cs = getComputedStyle(el)
    return el.scrollWidth > el.clientWidth + 1 && cs.overflowX !== 'hidden' && cs.textOverflow !== 'ellipsis'
  }).map((el) => el.id || el.className || el.tagName)
  return { rootFont: parseFloat(getComputedStyle(document.documentElement).fontSize),
    bodyFont: parseFloat(getComputedStyle(document.body).fontSize),
    scrollW: document.documentElement.scrollWidth, innerW: window.innerWidth, clipped: bad }
})
check('H1-g 200% 根字号生效、正文字号同步翻倍', zoom.rootFont >= 31 && zoom.bodyFont >= 24,
  JSON.stringify({ rootFont: zoom.rootFont, bodyFont: zoom.bodyFont }))
check('H1-h 200% 无横向溢出、无按钮文字裁切', zoom.scrollW <= zoom.innerW + 1 && zoom.clipped.length === 0,
  JSON.stringify({ scrollW: zoom.scrollW, innerW: zoom.innerW, clipped: zoom.clipped }))
await page.screenshot({ path: path.join(out, 'popup-200pct.png'), fullPage: true })

// ---- options：C1 可访问名 + M2 显示切换 ----
const op = await ctx.newPage()
op.on('pageerror', (e) => pageErrors.push('options: ' + String(e)))
await op.goto(base + '/options.html', { waitUntil: 'networkidle' })
await op.waitForTimeout(300)
const c1dom = await op.evaluate(() => {
  function acc(id) {
    const el = document.getElementById(id)
    const ref = el && el.getAttribute('aria-labelledby')
    const t = ref && document.getElementById(ref)
    return { id: id, ref: ref, name: t ? t.textContent.trim() : '' }
  }
  return [acc('autosyncEnabled'), acc('privacyMode')]
})
check('C1 运行态 DOM：两个开关可访问名解析到可见标题',
  c1dom[0].name === '自动同步' && c1dom[1].name === '隐私模式', JSON.stringify(c1dom))

const reveal = await op.evaluate(() => {
  const btn = document.querySelector('button[data-reveal="localPass"]')
  const input = document.getElementById('localPass')
  if (!btn || !input) return { ok: false }
  const before = input.type
  btn.click()
  const after = input.type
  const pressed = btn.getAttribute('aria-pressed')
  const label = btn.getAttribute('aria-label')
  const txt = btn.textContent.trim()
  btn.click()
  return { ok: true, before: before, after: after, restored: input.type, pressed: pressed, label: label, txt: txt }
})
check('M2 运行态 DOM：点击切换 password/text 并更新 aria-pressed',
  reveal.ok && reveal.before === 'password' && reveal.after === 'text' && reveal.restored === 'password' &&
  reveal.pressed === 'true' && !!reveal.label && reveal.txt === '隐藏', JSON.stringify(reveal))
await op.screenshot({ path: path.join(out, 'options-reveal.png'), fullPage: false })

// Click each actual destination in both layouts. Use only the offline stub.
const sections = []
for (const width of [360, 1024]) {
  for (const [view, target, selector] of [
    ['popup', page, '.tabbar button'], ['options', op, '#sideNav [data-page]'],
  ]) {
    await target.setViewportSize({ width, height: 760 })
    await target.reload({ waitUntil: 'networkidle' })
    const links = target.locator(selector)
    check(`${view}-${width} 入口数量`, await links.count() === (view === 'popup' ? 4 : 11))
    for (const link of await links.all()) {
      const key = await link.evaluate(e => e.dataset.page || e.id.slice(3).toLowerCase())
      if (width === 1024) await link.press('Enter')
      else await link.click()
      const panel = (view === 'popup' ? '#panel-' : '#page-') + key
      const selected = await link.getAttribute('aria-current') === 'page'
      const visible = await target.locator(panel).isVisible()
      const overflow = await target.evaluate(() => document.documentElement.scrollWidth - innerWidth)
      sections.push({ view, width, key, selected, visible, overflow })
      check(`${view}-${width} ${key}`, selected && visible && overflow <= 1, `overflow=${overflow}`)
    }
  }
}
fs.writeFileSync(path.join(out, 'sections.json'), JSON.stringify(sections, null, 2))
try {
  await verifyPtFlows(page, op, check)
} catch (e) {
  check('扩展 PT 流程', false, String(e))
}
check('无运行时 JS 异常', pageErrors.length === 0, pageErrors.join(' | '))
await browser.close()
server.close()

const failed = results.filter((r) => !r.ok)
console.log('=== SUMMARY ===')
console.log('PASS ' + (results.length - failed.length) + ' / ' + results.length)
if (failed.length) {
  console.log('FAILED: ' + failed.map((r) => r.name).join(' , '))
  process.exitCode = 1
}
