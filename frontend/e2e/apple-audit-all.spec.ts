// SPDX-License-Identifier: AGPL-3.0-or-later
// Apple HIG 全界面运行时审查：遍历所有已登录路由，在真实浏览器中实测
//   - 文本对比度（WCAG，按字号判定 4.5:1 / 3:1）
//   - 可交互元素可访问名
//   - 触控目标尺寸（macOS 20px 下限 / 44px 目标）
//   - 横向溢出（窄屏 390px）
// 输出 JSON 供文档引用。
import { expect, test } from '@playwright/test'
import { writeFileSync, mkdirSync } from 'node:fs'
import { dirname, join } from 'node:path'
import { fileURLToPath } from 'node:url'

const here = dirname(fileURLToPath(import.meta.url))
const ROUTES = [
  'dashboard','sites','sites/1','search','subscriptions','workflow','plugins',
  'workflow-editor','rss','transfer','assistant','media-detail','downloaders',
  'reseed','nas-server','ops-center','entertainment','entertainment/overview',
  'freeleech','announcements','site-requests','savept','adapter-health',
  'brushflow','contract','mediaserver','harem','assessment','medal-wall',
  'messages','notices','recommend','files','settings',
]

// ── 取证方式：像素取样 ──
// 纯几何合成（祖先 background-color 叠加）会被四类真实渲染效果骗过：
//   1) backdrop-filter 玻璃层（计算样式里没有最终颜色）
//   2) 渐变背景（background-image）
//   3) 绝对定位的兄弟层（EP segmented/radio 的选中块，pointer-events:none 不进 elementsFromPoint）
//   4) 半透明遮罩叠在整页之上（对话框打开时）
// 因此改为：先截屏，再把每个文本元素矩形内的像素取众数当背景色。
// 文字像素是少数派，众数即背景，能如实反映最终渲染结果。
const COLLECT = () => {
  // 不改滚动位置：调用方（逐屏取证）负责定位，这里只如实读取当前视口坐标。
  const visible = (el) => {
    const r = el.getBoundingClientRect()
    if (r.width < 1 || r.height < 1) return false
    const s = getComputedStyle(el)
    return s.visibility !== 'hidden' && s.display !== 'none' && parseFloat(s.opacity) > 0.05
  }
  const out = []
  for (const el of Array.from(document.querySelectorAll('body *'))) {
    if (['SCRIPT', 'STYLE', 'NOSCRIPT'].includes(el.tagName)) continue
    const hasText = Array.from(el.childNodes).some((n) => n.nodeType === 3 && n.textContent.trim().length > 0)
    if (!hasText || !visible(el)) continue
    const r = el.getBoundingClientRect()
    const s = getComputedStyle(el)
    // 遮挡检测：中心点最上层若不是自身/祖先/后代，说明被别的层盖住
    // （典型是首屏骨架屏还没撤）。此时像素取样量到的是遮罩色，不是该文字的真实底。
    const cx = r.left + r.width / 2
    const cy = r.top + r.height / 2
    const top = document.elementsFromPoint(cx, cy)[0]
    const occluded = !!top && top !== el && !el.contains(top) && !top.contains(el)
    out.push({
      text: el.textContent.trim().slice(0, 40),
      // rect 用视口坐标：与 page.screenshot 的取景范围一致（逐屏取证，不跨滚动）
      rect: [r.left, r.top, r.width, r.height],
      color: s.color,
      size: parseFloat(s.fontSize),
      weight: parseInt(s.fontWeight, 10) || 400,
      cls: (el.className || '').toString().slice(0, 60),
      tag: el.tagName,
      disabled: !!el.closest('.is-disabled, [disabled], [aria-disabled="true"]'),
      occluded,
    })
  }
  return out
}

const ANALYZE = async ({ b64, cands, vw, vh }) => {
  const parse = (c) => {
    const m = c.match(/rgba?\(([^)]+)\)/)
    if (!m) return null
    const p = m[1].split(',').map((s) => parseFloat(s.trim()))
    return { r: p[0], g: p[1], b: p[2], a: p.length > 3 ? p[3] : 1 }
  }
  const lum = ({ r, g, b }) => {
    const f = (v) => { v /= 255; return v <= 0.03928 ? v / 12.92 : Math.pow((v + 0.055) / 1.055, 2.4) }
    return 0.2126 * f(r) + 0.7152 * f(g) + 0.0722 * f(b)
  }
  const ratio = (a, b) => {
    const [x, y] = [lum(a), lum(b)].sort((p, q) => q - p)
    return (x + 0.05) / (y + 0.05)
  }

  // 解码截屏到离屏画布，坐标按缩放比映射（DPR / 截图与视口比例）
  const blob = await (await fetch('data:image/png;base64,' + b64)).blob()
  const bmp = await createImageBitmap(blob)
  const cv = new OffscreenCanvas(bmp.width, bmp.height)
  const ctx = cv.getContext('2d', { willReadFrequently: true })
  ctx.drawImage(bmp, 0, 0)
  const img = ctx.getImageData(0, 0, bmp.width, bmp.height).data
  const sx = bmp.width / vw
  const sy = bmp.height / vh
  const px = (x, y) => {
    const i = ((y * bmp.width) + x) * 4
    return { r: img[i], g: img[i + 1], b: img[i + 2] }
  }
  /** 元素矩形内的众数颜色 = 背景色（文字像素是少数派）。 */
  const modalBg = (rect) => {
    // 取「元素矩形 ∩ 视口」：滚动后元素可能部分在视口外，
    // 直接按原始 rect 取样会取到视口外的坐标（截屏里没有该区域）→ 误判。
    const x0 = Math.max(0, Math.floor(Math.max(0, rect[0]) * sx))
    const y0 = Math.max(0, Math.floor(Math.max(0, rect[1]) * sy))
    const x1 = Math.min(bmp.width, Math.ceil(Math.min(vw, rect[0] + rect[2]) * sx))
    const y1 = Math.min(bmp.height, Math.ceil(Math.min(vh, rect[1] + rect[3]) * sy))
    if (x1 <= x0 || y1 <= y0) return null
    // 大矩形按步长抽样，保证单页耗时可接受
    const step = Math.max(1, Math.ceil(Math.sqrt(((x1 - x0) * (y1 - y0)) / 20000)))
    const counts = new Map()
    let total = 0
    for (let y = y0; y < y1; y += step) {
      for (let x = x0; x < x1; x += step) {
        const c = px(x, y)
        // 量化到 4 的倍数，抑制抗锯齿噪点把同一背景拆成上千个键
        const k = ((c.r >> 2) << 12) | ((c.g >> 2) << 6) | (c.b >> 2)
        const e = counts.get(k) || { n: 0, r: 0, g: 0, b: 0 }
        e.n++; e.r += c.r; e.g += c.g; e.b += c.b
        counts.set(k, e)
        total++
      }
    }
    let best = null
    for (const e of counts.values()) if (!best || e.n > best.n) best = e
    return best ? { r: best.r / best.n, g: best.g / best.n, b: best.b / best.n, share: best.n / total } : null
  }

  const lowContrast = []
  const unmeasured = []
  for (const c of cands) {
    // 被遮挡的元素不参与判定：量到的是遮罩色，结论无意义。
    // 每屏都重新收集，滚动/骨架屏撤掉后自然会被重新量到。
    if (c.occluded) continue
    const fg = parse(c.color)
    if (!fg) continue
    const bg = modalBg(c.rect)
    if (!bg) { unmeasured.push({ text: c.text, reason: 'rect outside viewport' }); continue }
    const r = ratio(fg, bg)
    const large = c.size >= 24 || (c.size >= 18.66 && c.weight >= 700)
    const need = large ? 3 : 4.5
    if (r < need - 0.05) {
      lowContrast.push({
        disabled: c.disabled,
        text: c.text, ratio: +r.toFixed(2), need, size: c.size,
        color: c.color,
        bg: `rgb(${Math.round(bg.r)},${Math.round(bg.g)},${Math.round(bg.b)})`,
        bgShare: +bg.share.toFixed(2),
        cls: c.cls, tag: c.tag,
      })
    }
  }

  const visible = (el) => {
    const r = el.getBoundingClientRect()
    if (r.width < 1 || r.height < 1) return false
    const s = getComputedStyle(el)
    return s.visibility !== 'hidden' && s.display !== 'none' && parseFloat(s.opacity) > 0.05
  }
  const tinyTargets = []
  const unnamed = []

  const inter = Array.from(document.querySelectorAll('button, a[href], [role=button], input, select, textarea, [tabindex="0"]')).filter(visible)
  for (const el of inter) {
    const r = el.getBoundingClientRect()
    // 命中区可能由 ::after 伪元素撑大（行内链接扩大点击区而不改变排版），
    // 只量元素盒子会漏判，这里取「元素盒 ∪ 伪元素盒」的实际可点范围。
    let hitW = r.width
    let hitH = r.height
    for (const pseudo of ['::after', '::before']) {
      const ps = getComputedStyle(el, pseudo)
      if (!ps || ps.content === 'none' || ps.position !== 'absolute') continue
      const pw = parseFloat(ps.width)
      const ph = parseFloat(ps.height)
      if (!Number.isFinite(pw) || !Number.isFinite(ph)) continue
      hitW = Math.max(hitW, pw)
      hitH = Math.max(hitH, ph)
    }
    if (hitW < 20 || hitH < 20) {
      tinyTargets.push({ w: Math.round(hitW), h: Math.round(hitH), tag: el.tagName, cls: (el.className||'').toString().slice(0,50), text: (el.textContent||'').trim().slice(0,30) })
    }
    const name = (el.getAttribute('aria-label') || el.getAttribute('title') || el.textContent || '').trim()
    const labelled = el.getAttribute('aria-labelledby')
    const hasImgAlt = el.querySelector && el.querySelector('img[alt]:not([alt=""])')
    if (!name && !labelled && !hasImgAlt && el.tagName !== 'INPUT' && el.tagName !== 'SELECT' && el.tagName !== 'TEXTAREA') {
      unnamed.push({ tag: el.tagName, cls: (el.className||'').toString().slice(0,50), html: el.outerHTML.slice(0, 100) })
    }
  }

  return {
    overflowX: document.documentElement.scrollWidth - document.documentElement.clientWidth,
    lowContrast, tinyTargets, unnamed,
    textCount: cands.length, interCount: inter.length, unmeasured,
  }
}

test.setTimeout(600000)
test('全界面 HIG 运行时审查', async ({ page }) => {
  const results: {
    scheme: string
    route: string
    lowContrast: { text: string; color: string; bg: string; disabled?: boolean }[]
    tinyTargets: { w: number; h: number; tag: string; cls: string; text: string }[]
    unnamed: { html: string }[]
    unmeasured: unknown[]
    textCount: number
    interCount: number
    overflowX: number
    unstable?: boolean
  }[] = []
  const consoleErrors: string[] = []
  const httpErrors: { route: string; status: number; path: string }[] = []
  page.on('response', (res) => {
    if (res.status() < 400) return
    const path = new URL(res.url()).pathname
    httpErrors.push({ route: new URL(page.url()).pathname, status: res.status(), path })
  })
  const unstableRoutes: string[] = []
  page.on('console', (m) => { if (m.type() === 'error') consoleErrors.push(m.text().slice(0, 200)) })

  /**
   * 逐屏取证：应用正文在 main.content 内部滚动，document 本身不滚，
   * 单张整页截屏只能拍到视口。这里枚举所有内部滚动容器，把每个容器滚到
   * 0, h, 2h… 逐屏截屏，每屏只量「当前可见」的文字，最后按元素合并结果。
   */
  const auditScrolled = async (cands) => {
    const merged: {
      lowContrast: { text: string; color: string; bg: string; disabled?: boolean }[]
      tinyTargets: { w: number; h: number; tag: string; cls: string; text: string }[]
      unnamed: { html: string }[]
      unmeasured: unknown[]
      textCount: number
      interCount: number
      overflowX: number
      navigated: boolean
    } = {
      lowContrast: [],
      tinyTargets: [],
      unnamed: [],
      unmeasured: [],
      textCount: 0,
      interCount: 0,
      overflowX: 0,
      navigated: false,
    }
    const seen = new Set<string>()
    const vp = page.viewportSize() || { width: 1280, height: 720 }
    // 页面在取证途中自己跳走（路由守卫等数据到达后重定向）会销毁执行上下文，
    // 让 page.evaluate 抛「Execution context was destroyed」。取证工具不能因此崩掉：
    // 捕获后标记 navigated，调用方会等页面落定再完整重来一遍，避免把半截结果
    // 当成整页结果（那样会漏掉跳转后页面上的问题）。
    const isNav = (e) => /Execution context was destroyed|Target closed|navigat/i.test(String(e))
    const safeEval = async <A, R>(fn: (a: A) => R, arg?: A): Promise<{ ok: boolean; value: R | undefined }> => {
      try {
        return { ok: true, value: (await page.evaluate(fn as never, arg as never)) as R }
      } catch (e) {
        if (!isNav(e)) throw e
        merged.navigated = true
        return { ok: false, value: undefined }
      }
    }
    // 需要滚动的容器：文档 + 所有内部可滚元素
    const containersEval = await safeEval((): { sel: string; max: number }[] => {
      const list = [{ sel: 'document', max: document.documentElement.scrollHeight - window.innerHeight }]
      document.querySelectorAll('*').forEach((el, i) => {
        const s = getComputedStyle(el)
        if (!/(auto|scroll)/.test(s.overflowY)) return
        const max = el.scrollHeight - el.clientHeight
        if (max > 8) list.push({ sel: 'el:' + i, max })
      })
      return list
    })
    if (!containersEval.ok || !containersEval.value) return merged
    const containers = containersEval.value
    for (const c of containers) {
      if (merged.navigated) break
      // 每个容器从顶部开始，避免沿用上一次的滚动位置
      await page.evaluate((sel) => {
        if (sel === 'document') { window.scrollTo(0, 0); return }
        const el = document.querySelectorAll('*')[Number(sel.slice(3))]
        if (el) el.scrollTop = 0
      }, c.sel)
      const steps = Math.max(1, Math.ceil(c.max / Math.max(200, vp.height - 80)) + 1)
      for (let step = 0; step < steps; step++) {
        const top = Math.min(c.max, step * Math.max(200, vp.height - 80))
        const scrolled = await safeEval(({ sel, top }) => {
          if (sel === 'document') { window.scrollTo(0, top); return }
          const idx = Number(sel.slice(3))
          const el = document.querySelectorAll('*')[idx]
          if (el) el.scrollTop = top
        }, { sel: c.sel, top })
        if (!scrolled.ok) break
        await page.waitForTimeout(90)
        // 每屏重新收集：滚动后 rect 全部变化，复用首屏快照会量错位置。
        const collected = await safeEval(COLLECT)
        if (!collected.ok || !collected.value) break
        const inView = collected.value.filter((cd) => {
          const [, y, , h] = cd.rect
          return y + h > 0 && y < vp.height
        })
        if (!inView.length) continue
        const shot = await page.screenshot({ fullPage: false })
        const partEval = await safeEval(ANALYZE, {
          b64: shot.toString('base64'), cands: inView, vw: vp.width, vh: vp.height,
        })
        if (!partEval.ok) break
        // ANALYZE 是 async 函数（page.evaluate 会等待它），类型上推成 Promise；
        // 这里按解析后的形状声明，避免整条链路都是 any。
        const part = partEval.value as unknown as {
          lowContrast: { text: string; color: string; bg: string; disabled?: boolean }[]
          tinyTargets: { w: number; h: number; tag: string; cls: string; text: string }[]
          unnamed: { html: string }[]
          unmeasured?: unknown[]
        }
        for (const i of part.lowContrast) {
          const k = i.text + '|' + i.color + '|' + i.bg
          if (seen.has(k)) continue
          seen.add(k)
          merged.lowContrast.push(i)
        }
        for (const t of part.tinyTargets) {
          const k = 't|' + t.tag + t.cls + t.text + t.w + t.h
          if (seen.has(k)) continue
          seen.add(k)
          merged.tinyTargets.push(t)
        }
        for (const u of part.unnamed) {
          const k = 'u|' + u.html
          if (seen.has(k)) continue
          seen.add(k)
          merged.unnamed.push(u)
        }
        merged.unmeasured.push(...(part.unmeasured || []))
      }
    }
    merged.textCount = cands.length
    const inter = await safeEval(() => document.querySelectorAll('button, a[href], [role=button], input, select, textarea, [tabindex="0"]').length)
    if (inter.ok) merged.interCount = inter.value ?? 0
    const ox = await safeEval(() => document.documentElement.scrollWidth - document.documentElement.clientWidth)
    if (ox.ok) merged.overflowX = ox.value ?? 0
    return merged
  }

  // Vite 首次编译较慢时，固定延时可能只采到空 HTML。必须等目标路由正文出现。
  async function visit(route: string) {
    await page.goto(`/${route}`, { waitUntil: 'domcontentloaded' })
    await page.waitForFunction((path) =>
      location.pathname === path &&
      !!document.querySelector<HTMLElement>('main#main-content')?.innerText.trim(),
      `/${route}`, { timeout: 15000 })
  }

  for (const scheme of ['light', 'dark'] as const) {
    for (const route of ROUTES) {
      await page.emulateMedia({ colorScheme: scheme })
      await visit(route)
      // 等首屏骨架屏撤除：骨架屏是纯白/纯灰遮罩，固定 sleep 会在数据到达前
      // 截到遮罩，把「白字压在自己的实色按钮上」误判成「白字压在白底上」。
      await page
        .waitForFunction(
          () => !document.querySelector('.pt-shimmer, .skeleton, [data-skeleton], .el-skeleton__item'),
          undefined,
          { timeout: 5000 },
        )
        .catch(() => {})
      await page.waitForTimeout(600)
      // 三段式取证：DOM 收集 → 逐屏截屏 → 像素分析背景色
      // 正文在 main.content 内部滚动（document 不滚），整页截屏只能拍到视口。
      // 因此对每个滚动容器逐屏滚动取证，直到所有文字都被量过一遍。
      // 取证途中页面若自己跳走（数据到达后路由重定向），这一轮结果只覆盖了跳转前
      // 的半页——丢掉重来，最多两次；仍不稳定就如实标记，不假装量完了。
      let data = null
      for (let attempt = 0; attempt < 3 && !data; attempt++) {
        try {
          const cands = await page.evaluate(COLLECT)
          const got = await auditScrolled(cands)
          if (!got.navigated && got.textCount && got.interCount) data = got
        } catch (e) {
          // 跳转也可能正好发生在第一轮收集时（不只在滚动取证里）。
          // 只吞「页面跳走了」这一类；其余错误照旧抛，别掩盖真实问题。
          if (!/Execution context was destroyed|Target closed|navigat/i.test(String(e))) throw e
        }
        if (data) break
        // 整页重载会把页面带到别处（实测是 Vite 客户端在 HMR
        // 连接断开重连后执行 location.reload()）。重试前必须回到目标路由，
        // 否则量的是重载后停下来的那一页，结果张冠李戴。
        await visit(route)
        await page.waitForTimeout(800)
        await page
          .waitForFunction(
            () => !document.querySelector('.pt-shimmer, .skeleton, [data-skeleton], .el-skeleton__item'),
            undefined,
            { timeout: 5000 },
          )
          .catch(() => {})
        await page.waitForTimeout(800)
      }
      if (!data) {
        data = { lowContrast: [], tinyTargets: [], unnamed: [], unmeasured: [], textCount: 0, interCount: 0, overflowX: 0, unstable: true }
        unstableRoutes.push(`${scheme}/${route}`)
      }
      delete data.navigated
      results.push({ scheme, route, ...data })
    }
  }

  // 窄屏 390px 横向溢出检查（iPhone 15 逻辑宽度）
  await page.setViewportSize({ width: 390, height: 844 })
  const narrow = []
  for (const route of ROUTES) {
    await visit(route)
    await page.waitForTimeout(900)
    // 同 auditScrolled：页面若在此时跳走，量到的是新页面，不能算这一条的结果。
    const o = await page
      .evaluate(() => ({
        overflowX: document.documentElement.scrollWidth - document.documentElement.clientWidth,
      }))
      .catch(() => null)
    if (o) narrow.push({ route, ...o })
    else unstableRoutes.push(`narrow/${route}`)
  }

  // 减少动态效果：HIG motion.md 要求尊重系统偏好。
  // 逐路由检查是否仍有无限循环动画在跑（装饰性动效必须停下）。
  await page.setViewportSize({ width: 1280, height: 720 })
  await page.emulateMedia({ colorScheme: 'light', reducedMotion: 'reduce' })
  const reducedMotion = []
  for (const route of ROUTES) {
    await visit(route)
    await page.waitForTimeout(900)
    const offenders = await page
      .evaluate(() => {
        const out = []
        for (const el of document.querySelectorAll('body *')) {
          const s = getComputedStyle(el)
          if (!s.animationName || s.animationName === 'none') continue
          if (!s.animationIterationCount.includes('infinite')) continue
          out.push((el.className || '').toString().slice(0, 50) + ' @ ' + s.animationName)
        }
        return out.slice(0, 5)
      })
      .catch(() => null)
    if (offenders === null) unstableRoutes.push(`reduced-motion/${route}`)
    else if (offenders.length) reducedMotion.push({ route, offenders })
  }

  const out = process.env.E2E_AUDIT_DIR || join(here, '..', '..', 'docs', 'apple-review')
  mkdirSync(out, { recursive: true })
  writeFileSync(join(out, 'runtime-audit.json'),
    JSON.stringify({ results, narrow, reducedMotion, consoleErrors, httpErrors, unstableRoutes }, null, 2))

  const sum = { pages: results.length, lowContrast: 0, disabledLowContrast: 0, tinyTargets: 0, unnamed: 0, overflow: 0 }
  for (const r of results) {
    sum.lowContrast += r.lowContrast.length
    sum.disabledLowContrast += r.lowContrast.filter((c) => c.disabled).length
    sum.tinyTargets += r.tinyTargets.length
    sum.unnamed += r.unnamed.length
    if (r.overflowX > 1) sum.overflow++
  }
  console.log('AUDIT_SUMMARY ' + JSON.stringify(sum))
  if (unstableRoutes.length) console.log('UNSTABLE ' + unstableRoutes.join(' '))
  // 取证不稳定不能当没事发生：那几页根本没被量过，“0 违规”是假的。
  // 失败信息直接列出路由，下次看日志就知道要重跑哪一页。
  expect(unstableRoutes, `以下页面取证不稳定，未完成量测：${unstableRoutes.join(', ')}`).toEqual([])
  for (const r of results) {
    if (r.lowContrast.length || r.tinyTargets.length || r.unnamed.length || r.overflowX > 1) {
      console.log(`PAGE ${r.scheme}/${r.route} contrast=${r.lowContrast.length} tiny=${r.tinyTargets.length} unnamed=${r.unnamed.length} overflow=${r.overflowX}`)
    }
  }
  for (const n of narrow) if (n.overflowX > 1) console.log(`NARROW_OVERFLOW ${n.route} ${n.overflowX}px`)
  for (const r of reducedMotion) console.log(`REDUCED_MOTION ${r.route} ${r.offenders.join(' ; ')}`)
})





