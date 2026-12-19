#!/usr/bin/env node
// SPDX-License-Identifier: AGPL-3.0-or-later
// 验证高对比度 / 强制颜色支持已接入（Apple HIG accessibility.md）。
import { readFileSync } from 'node:fs'
import { dirname, resolve, join } from 'node:path'
import { fileURLToPath } from 'node:url'
const ROOT = resolve(dirname(fileURLToPath(import.meta.url)), '..')
const files = [
  'frontend/src/styles/modern.css',
  'extension/theme.css',
]
let failed = 0
for (const f of files) {
  const t = readFileSync(join(ROOT, f), 'utf8')
  const hasContrast = /prefers-contrast:\s*more/.test(t)
  const hasForced = /forced-colors:\s*active/.test(t)
  console.log(`[contrast-mq] ${f}: prefers-contrast=${hasContrast} forced-colors=${hasForced}`)
  if (!hasContrast || !hasForced) failed++
}
process.exit(failed ? 1 : 0)