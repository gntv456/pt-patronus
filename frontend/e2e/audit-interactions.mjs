// SPDX-License-Identifier: AGPL-3.0-or-later
// Empty, isolated acceptance database only. Run after e2e setup.
import { chromium, webkit } from 'playwright'
import { mkdirSync, writeFileSync } from 'node:fs'
import { join, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'
const dir = resolve(process.argv[2] || '.tmp/interactions')
mkdirSync(dir, { recursive: true })
const engine = process.env.APPLE_ENGINE === 'webkit' ? webkit : chromium
const browser = await engine.launch()
const results = []
const cases = [
  [320, 568, 'zh-CN', 'dark'], [320, 640, 'en-US', 'light', 2],
  [360, 800, 'zh-CN', 'light'], [390, 844, 'en-US', 'dark'],
  [667, 320, 'zh-CN', 'light'], [768, 680, 'en-US', 'dark', 2],
  [1360, 900, 'zh-CN', 'light'], [1360, 900, 'en-US', 'dark'],
]
async function run([width, height, lang, colorScheme, scale = 1]) {
  const key = `${width}-${lang}-${colorScheme}-${scale}`
  const touch = width < 1000
  const r = { key, height, touch, checks: {}, errors: [] }
  const check = (name, ok) => { r.checks[name] = !!ok }
  const ctx = await browser.newContext({
    storageState: fileURLToPath(new URL('./.auth/state.json', import.meta.url)),
    viewport: { width, height }, colorScheme, hasTouch: touch, reducedMotion: 'reduce',
    baseURL: 'http://127.0.0.1:18489',
  })
  const p = await ctx.newPage()
  p.setDefaultTimeout(12000)
  p.on('pageerror', e => {
    const path = e.message.match(/127\.0\.0\.1:18489(\/api\/[\w/-]+)/)?.[1] || ''
    r.errors.push(`${e.name} ${path} on ${new URL(p.url()).pathname}`)
  })
  const press = k => p.keyboard.press(k)
  const el = s => p.locator(s).first()
  const inFocus = s => p.evaluate(sel => !!document.activeElement.closest(sel), s)
  const shot = async tag => {
    await p.waitForTimeout(120)
    await p.screenshot({ path: join(dir, `${key}-${tag}.png`) })
  }
  const trigger = el('.search-trigger')
  const input = el('.cp-input')
  const open = async () => {
    await trigger.focus()
    await press('Control+k')
    await input.waitFor()
  }
  const home = async () => {
    // Wait for route startup requests before replacing the entire document.
    if (p.url() !== 'about:blank') await p.waitForLoadState('networkidle')
    await p.goto('/dashboard')
    await el('.ob-step').waitFor()
    await p.evaluate(n => { document.documentElement.style.fontSize = `${16 * n}px` }, scale)
  }
  const action = async s => {
    if (!(await el(s).count())) return false
    const box = await el(s).boundingBox()
    if (!box) return false
    if (touch) await el(s).tap()
    else await el(s).click()
    return Math.min(box.width, box.height) >= (touch ? 44 : 28)
  }
  try {
    await p.addInitScript(l => localStorage.setItem('locale', l), lang)
    await home()
    await open()
    check('focus', await inFocus('.cp-input'))
    check('label', await input.getAttribute('aria-label'))
    await shot('open')
    r.labelSize = await el('.cp-label').evaluate(b => parseFloat(getComputedStyle(b).fontSize))
    check('textSize', r.labelSize >= 16 * scale - 0.1)
    await input.fill('search')
    r.searchResults = await p.locator('.cp-label').allTextContents()
    check('oneSearch', r.searchResults.filter(s => /搜索|^Search/.test(s)).length === 1)
    await press('Enter')
    await p.waitForURL('**/search**')
    await el('.search-main input').waitFor()
    await p.waitForTimeout(250)
    check('jumpOnly', !new URL(p.url()).search && !(await el('.search-main input').inputValue()))
    await home()
    await open()
    await input.fill('a')
    const count = await p.locator('.cp-item').count()
    r.traversal = []
    // Observe the result without scrolling from the test, including after a layout change.
    const selection = index => p.evaluate(async expected => {
        const started = performance.now()
        for (;;) {
          await new Promise(done => requestAnimationFrame(done))
          const list = document.querySelector('.cp-list')
          const item = document.querySelector('.cp-item.active')
          const id = document.querySelector('.cp-input').getAttribute('aria-activedescendant')
          const b = list.getBoundingClientRect(), a = item.getBoundingClientRect()
          const correct = item.id === id && id === `cp-option-${expected}`
          const visible = a.top >= b.top - 1 && a.bottom <= b.bottom + 1
          const paintMs = Math.round(performance.now() - started)
          if ((correct && visible) || paintMs >= 1000) {
            return { expected, id, topGap: a.top - b.top, bottomGap: b.bottom - a.bottom,
              correct, visible, paintMs, focused: document.activeElement.matches('.cp-input'),
              listHeight: list.scrollHeight }
          }
        }
      }, index)
    const move = async (key, index) => {
      await press(key)
      r.traversal.push(await selection(index))
    }
    await move('ArrowUp', count - 1)
    await shot('last')
    if (width === 768) {
      r.reflow = []
      for (const size of [16, 32]) {
        await p.evaluate(px => { document.documentElement.style.fontSize = `${px}px` }, size)
        await p.waitForFunction(px =>
          parseFloat(getComputedStyle(document.querySelector('.cp-label')).fontSize) === px, size)
        r.reflow.push(await selection(count - 1))
      }
      check('resizedSelection', r.reflow[1].listHeight > r.reflow[0].listHeight &&
        r.reflow.every(s => s.visible && s.correct && s.focused))
      await shot('resized')
    }
    for (let i = 0; i <= count; i++) await move('ArrowDown', i % count)
    check('movement', count > 4 && r.traversal.every(x => x.correct))
    check('visible', r.traversal.every(x => x.visible))
    await input.fill('Orion'.repeat(18))
    await shot('empty')
    r.excess = await el('.cp-list').evaluate(l => l.scrollWidth - l.clientWidth)
    check('emptyFit', !r.excess)
    check('clear', await action('.cp-clear') && !(await input.inputValue()) && await inFocus('.cp-input'))
    await input.fill('')
    await press('Shift+Tab')
    check('reverseTab', await inFocus('.cp-close'))
    await press('Tab')
    check('forwardTab', await inFocus('.cp-input'))
    r.imeRequests = 0
    const countScope = req => { if (new URL(req.url()).pathname === '/api/v1/sites') r.imeRequests++ }
    p.on('request', countScope)
    await input.dispatchEvent('keydown', { key: 'Enter', isComposing: true, bubbles: true })
    await p.waitForTimeout(160)
    p.off('request', countScope)
    check('noEarlySearch', !r.imeRequests)
    check('ime', await input.isVisible() && new URL(p.url()).pathname === '/dashboard')
    if (!(await input.isVisible())) { await home(); await open() }
    check('close', await action('.cp-close') && !await input.isVisible())
    if (await input.isVisible()) await press('Escape')
    check('return', await inFocus('.search-trigger'))
    await open()
    await press('Escape')
    check('escape', !(await input.isVisible()) && await inFocus('.search-trigger'))
    await open()
    const word = '星海 Orion 2026 & 未来'
    await input.fill(word)
    check('searchAction', await action('.cp-empty button'))
    if (await input.isVisible()) await press('Enter')
    await p.waitForURL('**/search?*')
    check('query', new URL(p.url()).searchParams.get('keyword') === word)
    await el('.search-main input').waitFor()
    await p.waitForTimeout(250)
    check('wordPreserved', await el('.search-main input').inputValue() === word)
    await open()
    await input.fill(word)
    const media = el('.cp-empty button:last-child')
    if (await p.locator('.cp-empty button').count() === 2) {
      await media.click()
      await p.waitForURL('**/search?*mode=media*')
      await p.waitForTimeout(250)
    }
    check('mediaSearch', new URL(p.url()).searchParams.get('mode') === 'media' && await el('.search-main input').inputValue() === word)
    for (const kind of ['site', 'downloader', 'password', 'logout']) {
      await home()
      if (kind === 'site' || kind === 'downloader') {
        await p.locator('.ob-body > a').nth(kind === 'site' ? 0 : 1).click()
      } else {
        await el('.user-trigger').click()
        await p.locator('.account-menu [role=menuitem]').nth(kind === 'password' ? -2 : -1).click()
      }
      const panel = el('.el-dialog:visible,.el-message-box:visible')
      await panel.waitFor()
      await p.waitForTimeout(220)
      await shot(kind)
      await panel.locator('.el-dialog__footer button,.el-message-box__btns button').last().hover()
      await p.waitForTimeout(180)
      const m = r[kind] = await panel.evaluate(b => {
        const body = b.querySelector('.el-dialog__body,.el-message-box__content')
        const foot = b.querySelector('.el-dialog__footer,.el-message-box__btns')
        const buttons = [...foot.querySelectorAll('button')]
        const controls = [...b.querySelectorAll('.el-input__wrapper,.el-select__wrapper')]
        const box = b.getBoundingClientRect()
        const field = controls[0]?.getBoundingClientRect()
        const area = body.getBoundingClientRect()
        const title = b.querySelector('.el-dialog__title,.el-message-box__title')
        const css = getComputedStyle(buttons[1])
        const lum = color => color.match(/[0-9.]+/g).slice(0,3).reduce((t, s, i) => {
          const v = Number(s) / 255
          return t + [0.2126,0.7152,0.0722][i] * (v <= 0.04045 ? v/12.92 : ((v+0.055)/1.055)**2.4)
        }, 0)
        const a = lum(css.color), c = lum(css.backgroundColor)
        return {
          title: title.textContent.trim(), titleSize: parseFloat(getComputedStyle(title).fontSize),
          actionSize: parseFloat(css.fontSize), colors: [css.color,css.backgroundColor],
          contrast: (Math.max(a,c)+0.05)/(Math.min(a,c)+0.05),
          firstVisible: !!field && field.top >= area.top - 1 && field.bottom <= area.bottom + 1,
          fieldsFit: controls.every(el => el.scrollHeight <= el.clientHeight+1),
          bottom: box.bottom, top: box.top, remaining: body.clientHeight, content: body.scrollHeight,
          excess: Math.max(body.scrollWidth - body.clientWidth, foot.scrollWidth - foot.clientWidth),
          actions: buttons.map(el => [el.innerText, el.offsetWidth, el.offsetHeight]),
          fields: controls.map(el => el.offsetHeight),
          close: b.querySelector('button').offsetHeight,
          footerVisible: buttons.every(el => {
            const a = el.getBoundingClientRect()
            return a.top >= box.top && a.bottom <= box.bottom + 1 && a.left >= box.left && a.right <= box.right
          }),
        }
      })
      check(`${kind}Fit`, m.top >= 0 && m.bottom <= height + 1 && m.excess <= 1 && (kind === 'logout' ? m.content <= m.remaining + 1 : m.remaining > 36) && m.footerVisible)
      check(`${kind}Language`, lang === 'en-US' ? !/[\u4e00-\u9fff]/.test(m.title) : /[\u4e00-\u9fff]/.test(m.title))
      check(`${kind}Scale`, m.titleSize >= 17 * scale && m.actionSize >= 14 * scale && m.fieldsFit)
      check(`${kind}Hover`, m.contrast >= 4.5)
      const min = touch ? 44 : 28
      check(`${kind}Actions`, m.close >= min && m.actions.length === 2 && m.actions.every(([,w,h]) => Math.min(w,h) >= min))
      if (kind !== 'logout') check(`${kind}First`, m.firstVisible)
      if (kind !== 'logout') check(`${kind}Fields`, m.fields.length && m.fields.every(h => h >= min))
      if (kind === 'site') {
        const help = el('.cookie-guide button')
        r.helpHeight = await help.evaluate(b => b.offsetHeight)
        check('guide', await action('.cookie-guide button') && await el('.cookie-help').isVisible())
        await help.click()
        await panel.locator('.el-dialog__footer button').last().click()
        await el('.el-form-item__error').waitFor()
        await shot('invalid')
        check('validation', await el('.el-form-item__error').evaluate(e => {
          const a = e.getBoundingClientRect(), b = e.closest('.el-dialog__body').getBoundingClientRect()
          return a.top >= b.top - 1 && a.bottom <= b.bottom + 1
        }))
      } else if (kind === 'downloader') {
        const options = p.locator('.type-option')
        r.options = await options.evaluateAll(rows => rows.map(x => {
          const a = x.getBoundingClientRect(), b = x.closest('.el-dialog__body').getBoundingClientRect()
          const label = x.querySelector('.el-radio__label')
          return a.left >= b.left - 1 && a.right <= b.right + 1 && label.scrollWidth <= label.clientWidth + 1
        }))
        check('types', r.options.length >= 4 && r.options.every(Boolean))
        await options.nth(1).click()
        check('chooseType', await options.nth(1).locator('input').isChecked())
        await panel.locator('.el-dialog__footer button').last().click()
        await el('.el-form-item__error').waitFor()
        check('downloaderError', await inFocus('.el-form-item.is-error input'))
      } else if (kind === 'password') {
        await panel.locator('.el-dialog__footer button').last().click()
        await el('.pwd-error').waitFor()
        await shot('wrong-password')
        check('invalidFocus', await inFocus('input[aria-invalid=true]'))
      } else {
        check('specificAction', /退出登录|Sign out|Log out/i.test(m.actions[1][0]))
        check('cancelLocale', m.actions[0][0] === (lang === 'en-US' ? 'Cancel' : '取消'))
      }
      await press('Control+k')
      await p.waitForTimeout(100)
      check(`${kind}Exclusive`, !await input.isVisible() && await panel.isVisible())
      if (await input.isVisible()) await press('Control+k')
      await press('Escape')
      await panel.waitFor({state: 'hidden'})
      check(`${kind}Dismiss`, new URL(p.url()).pathname !== '/login')
    }
  } catch (e) {
    r.errors.push(e.message.split('\n')[0])
  } finally {
    await ctx.close()
  }
  r.failed = Object.keys(r.checks).filter(k => !r.checks[k])
  console.log(key, Object.keys(r.checks).length, r.failed.join(','), r.errors)
  results.push(r)
}
try {
  await Promise.all(Array.from({ length: 2 }, async () => {
    while (cases.length) await run(cases.shift())
  }))
  results.sort((a,b) => a.key.localeCompare(b.key))
  writeFileSync(join(dir, 'interactions.json'), JSON.stringify(results, null, 2) + '\n')
  if (results.some(r => r.failed.length || r.errors.length)) process.exitCode = 1
} finally {
  await browser.close()
}
