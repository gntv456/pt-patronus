#!/usr/bin/env node
// SPDX-License-Identifier: AGPL-3.0-or-later
// 验证 app 图标满幅方形、无预圆角掩膜（Apple HIG app-icons.md）。
// 用法：node scripts/check-app-icons.mjs
import { readdirSync, readFileSync } from 'node:fs'
import { join, dirname, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'
const ROOT = resolve(dirname(fileURLToPath(import.meta.url)), '..')

// PNG IHDR: width/height at bytes 16-23, color type at byte 25
function pngInfo(file) {
  const b = readFileSync(file)
  if (b.slice(1,4).toString() !== 'PNG') throw new Error('not PNG: ' + file)
  return { width: b.readUInt32BE(16), height: b.readUInt32BE(20), colorType: b[25] }
}

const dirs = [
  'mobile/ios/Runner/Assets.xcassets/AppIcon.appiconset',
  'mobile/macos/Runner/Assets.xcassets/AppIcon.appiconset',
]
let count = 0, failed = 0
for (const dir of dirs) {
  for (const name of readdirSync(join(ROOT, dir))) {
    if (!name.endsWith('.png')) continue
    const info = pngInfo(join(ROOT, dir, name))
    if (info.width !== info.height) { console.error('  non-square:', name); failed++ }
    if (info.colorType === 3) { console.error('  palette/transparency index:', name); failed++ }
    count++
  }
}
console.log('[app-icons] checked', count, 'icons; non-square/palette:', failed)
process.exit(failed ? 1 : 0)