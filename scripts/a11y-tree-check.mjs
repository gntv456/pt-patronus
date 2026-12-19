#!/usr/bin/env node
// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

// a11y-tree-check.mjs —— 从 Android 模拟器导出真实无障碍节点树并做检查。
//
// 为什么需要它：Web 端可以用 Playwright 读 DOM，但 Flutter 的语义树只有
// 运行时才存在。这里读的是 Android 无障碍框架最终交给读屏的节点，与
// TalkBack 实际朗读的内容同源——这是「读屏能不能用」最接近真机的证据。
//
// 数据来源（两条互补通道，缺一不可）：
//   A. 无障碍探针（mobile/android/app/src/debug/.../A11yProbeService.kt）
//      直接遍历 AccessibilityNodeInfo，能拿到 hintText。
//      Flutter 把 Semantics.label 映射成 TextView 的 hintText
//      （engine/.../AccessibilityBridge.java:1071），所以输入框的标签只在这里。
//   B. uiautomator dump 的 XML，留档做交叉校验（它不导出 hintText，
//      只看它会把「有标签的输入框」误判成无名称——这是工具盲区，不是缺陷）。
//
// 用法：
//   node scripts/a11y-tree-check.mjs --name login     # 导出 + 判定
//   node scripts/a11y-tree-check.mjs --name login --dump-only
//
// 判定规则（HIG accessibility.md › Vision）：
//   1. 可交互（clickable/checkable）节点必须有可访问名
//      （content-desc / text / hintText 任一）
//   2. 可交互节点的命中区不得小于 44x44 dp
//   3. 开关/复选必须能被播报状态
//
// 关于「裁切」：滚动容器里露出一半的卡片，无障碍树里的 bounds 只有可见部分，
// 直接拿它量尺寸会把「正常大小的卡片滚到边缘」误判成「命中区过小」。
// 所以尺寸判定只看完整落在屏幕内、且上下都没贴着视口边缘的节点。
import { execFileSync } from 'node:child_process'
import { mkdirSync, writeFileSync } from 'node:fs'
import { join, resolve } from 'node:path'

const args = process.argv.slice(2)
const outDir = resolve(args[args.indexOf('--out') + 1] || 'docs/apple-review')
const dumpOnly = args.includes('--dump-only')
const ADB = process.env.ADB || join(process.env.LOCALAPPDATA || '', 'Android', 'Sdk', 'platform-tools', 'adb.exe')

const adb = (...a) => execFileSync(ADB, a, { encoding: 'utf8', maxBuffer: 64 * 1024 * 1024 })

const PKG = process.env.PKG || 'com.hxpt.ptpatronus'
const ACTION_DUMP = `${PKG}.A11Y_DUMP`
const NODE_RE =
  /^(\s*)cls=(\S+) text="((?:[^"\\]|\\.)*)" desc="((?:[^"\\]|\\.)*)" hint="((?:[^"\\]|\\.)*)" checkable=(\w+) checked=(\w+) clickable=(\w+) bounds=(-?\d+),(-?\d+),(\d+),(\d+) viewport=(\S+)/

const unescape = (s) => s.replace(/\\n/g, '\n')

/** A. 触发无障碍探针，从 logcat 取含 hintText 的节点树。 */
function probeTree(label) {
  adb('logcat', '-c')
  adb('shell', 'am', 'broadcast', '-a', ACTION_DUMP, '--es', 'label', label)
  // 探针是同步遍历后一次性打印，等日志落盘再读，避免读到半截。
  const deadline = Date.now() + 8000
  let text = ''
  while (Date.now() < deadline) {
    text = adb('logcat', '-d', '-s', 'A11YPROBE:I')
    if (text.includes('=== END ===')) break
    Atomics.wait(new Int32Array(new SharedArrayBuffer(4)), 0, 0, 200)
  }
  const start = text.lastIndexOf('=== DUMP')
  const end = text.indexOf('=== END ===', start)
  if (start < 0 || end < 0) return { nodes: [], raw: text, error: '探针没有输出（服务未启用？）' }
  const body = text.slice(start, end)
  const nodes = []
  for (const line of body.split('\n')) {
    const body = line.includes('A11YPROBE: ') ? line.slice(line.indexOf('A11YPROBE: ') + 11) : line
    const m = body.replace(/\r$/, '').match(NODE_RE)
    if (!m) continue
    nodes.push({
      depth: m[1].length,
      cls: m[2],
      text: unescape(m[3]),
      desc: unescape(m[4]),
      hint: unescape(m[5]),
      checkable: m[6] === 'true',
      checked: m[7] === 'true',
      clickable: m[8] === 'true',
      left: Number(m[9]),
      top: Number(m[10]),
      w: Number(m[11]),
      h: Number(m[12]),
      viewport: m[13] === '-' ? null : m[13].split(',').map(Number),
    })
  }
  return { nodes, raw: body }
}

/** B. uiautomator 导出，留档交叉校验（不含 hintText）。 */
function dumpTree(name) {
  adb('shell', 'uiautomator', 'dump', '/sdcard/ui.xml')
  const xml = adb('shell', 'cat', '/sdcard/ui.xml')
  mkdirSync(outDir, { recursive: true })
  writeFileSync(join(outDir, `ui-${name}.xml`), xml)
  return xml
}

function parse(xml) {
  const attr = (s, k) => (s.match(new RegExp(k + '="([^"]*)"')) || [, ''])[1]
  return [...xml.matchAll(/<node ([^>]*?)\/?>/g)].map((m) => {
    const n = m[1]
    const b = attr(n, 'bounds').match(/\[(-?\d+),(-?\d+)\]\[(-?\d+),(-?\d+)\]/)
    return {
      cls: attr(n, 'class').split('.').pop(),
      text: attr(n, 'text').replace(/&#10;/g, '\n'),
      desc: attr(n, 'content-desc').replace(/&#10;/g, '\n'),
      hint: '',
      clickable: attr(n, 'clickable') === 'true',
      checkable: attr(n, 'checkable') === 'true',
      checked: attr(n, 'checked') === 'true',
      enabled: attr(n, 'enabled') !== 'false',
      left: b ? Number(b[1]) : 0,
      top: b ? Number(b[2]) : 0,
      w: b ? Number(b[3]) - Number(b[1]) : 0,
      h: b ? Number(b[4]) - Number(b[2]) : 0,
    }
  })
}

/** dp 换算：Android 无障碍用 dp 判定下限，这里按 density 折算成 px。 */
function density() {
  const m = adb('shell', 'wm', 'density').match(/(\d+)/)
  return m ? Number(m[1]) / 160 : 2.625
}

function screenSize() {
  const m = adb('shell', 'wm', 'size').match(/(\d+)x(\d+)/)
  return m ? { w: Number(m[1]), h: Number(m[2]) } : { w: 1080, h: 2400 }
}

/**
 * 节点是否被滚动视口裁切：上下边贴住最近一层可滚动祖先的边界，
 * 说明看到的是「露出来的一截」，量出来的尺寸不代表控件真实大小。
 * 没有滚动祖先（viewport=null）时退回屏幕边界。
 */
function isClipped(n, screen) {
  const top = n.viewport ? n.viewport[0] : 0
  const bottom = n.viewport ? n.viewport[1] : screen.h
  return n.top <= top + 1 || n.top + n.h >= bottom - 1
}

function check(nodes, dp, screen) {
  const unnamed = []
  const tooSmall = []
  const clipped = []
  const noState = []
  for (const n of nodes) {
    if (n.enabled === false) continue
    if (!n.clickable && !n.checkable) continue
    // hintText 是 Flutter 输入框标签的唯一落点，漏掉它会把有标签的输入框误判。
    const name = (n.desc || n.text || n.hint || '').trim()
    if (!name) unnamed.push(n)
    if (n.checkable && !n.checked && !n.desc && !n.text && !n.hint) noState.push(n)
    if (isClipped(n, screen)) {
      clipped.push(n)
      continue
    }
    // 留 0.5dp 容差：44dp 经 density 折算成 px 再除回来会有浮点误差
    // （实测 44.00dp 的节点被算成 43.99 而误报）。
    if (n.w / dp < 43.5 || n.h / dp < 43.5) tooSmall.push(n)
  }
  return { unnamed, tooSmall, noState, clipped }
}

const name = args[args.indexOf('--name') + 1] || 'screen'
// 先取探针快照，再跑 uiautomator 留档：uiautomator 自己会作为临时无障碍服务
// 抢占总线，先跑它会把探针挤掉（实测探针直接无输出）。
const probe = probeTree(name)
const xml = dumpTree(name)
if (probe.raw) {
  mkdirSync(outDir, { recursive: true })
  writeFileSync(join(outDir, `probe-${name}.log`), probe.raw + '\n')
}
if (!probe.nodes.length) {
  // 探针拿不到节点时必须硬失败：退回 uiautomator 会让「0 节点」被当成 PASS，
  // 那是假绿，比漏报更危险。
  console.error(`[a11y] 探针无输出（${probe.error || '空树'}），无法判定。请确认无障碍服务已启用：`)
  console.error(`  adb shell settings put secure enabled_accessibility_services ${PKG}/${PKG}.A11yProbeService`)
  process.exit(2)
}
const nodes = probe.nodes
const dp = density()
const screen = screenSize()
const source = probe.nodes.length ? '无障碍探针（含 hintText）' : 'uiautomator（无 hintText，可能误报）'
console.log(`[a11y] ${name}: ${nodes.length} 个节点，density=${dp.toFixed(2)}，来源=${source}`)
if (probe.error) console.log(`[a11y] 警告：${probe.error}`)
const interactive = nodes.filter((n) => n.clickable || n.checkable)
console.log(`[a11y] 可交互节点 ${interactive.length} 个`)
for (const n of interactive) {
  const label = n.desc || n.text || (n.hint ? `(hint) ${n.hint}` : '')
  console.log(
    `  ${n.cls.padEnd(10)} name="${label.slice(0, 34).replace(/\n/g, ' / ')}" ` +
      `${Math.round(n.w / dp)}x${Math.round(n.h / dp)}dp${n.checkable ? ` checkable=${n.checked}` : ''}`,
  )
}
if (dumpOnly) process.exit(0)

const { unnamed, tooSmall, noState, clipped } = check(nodes, dp, screen)
if (unnamed.length) {
  console.log(`\n[a11y] FAIL：${unnamed.length} 个可交互节点没有可访问名（读屏只会念「按钮」）`)
  for (const n of unnamed) console.log(`  - ${n.cls} ${Math.round(n.w / dp)}x${Math.round(n.h / dp)}dp`)
}
if (noState.length) {
  console.log(`\n[a11y] FAIL：${noState.length} 个开关/复选无名称，读屏无法说明控制对象`)
}
if (tooSmall.length) {
  console.log(`\n[a11y] FAIL：${tooSmall.length} 个可交互节点小于 44x44dp`)
  for (const n of tooSmall) {
    console.log(
      `  - ${n.cls} "${(n.desc || n.text || n.hint).slice(0, 24).replace(/\n/g, ' / ')}" ` +
        `${Math.round(n.w / dp)}x${Math.round(n.h / dp)}dp`,
    )
  }
}
if (clipped.length) {
  console.log(`[a11y] 注：${clipped.length} 个节点被视口裁切，尺寸不计入判定（需滚动后复测）`)
}
// 内容空洞检测：整屏只有标题栏、没有任何可读文本或可交互控件，
// 说明页面要么渲染失败、要么卡在无反馈的加载态。
// 实测「媒体整理」首屏加载时就是一整屏空白，旧版规则给了 PASS——那是漏报。
const readable = nodes.filter((n) => (n.text || n.desc || n.hint || '').trim().length > 0)
const isBlank = readable.length <= 1 && interactive.length <= 2
if (isBlank) {
  console.log(`\n[a11y] FAIL：页面近乎空白（可读节点 ${readable.length} 个、可交互 ${interactive.length} 个）`)
  console.log('  用户看到的是「页面坏了」，不是「没有数据」。加载态要有进度、空态要有说明。')
}
if (!unnamed.length && !noState.length && !tooSmall.length && !isBlank) {
  console.log(`\n[a11y] PASS：${name}`)
}
process.exit(unnamed.length || noState.length || tooSmall.length || isBlank ? 1 : 0)
