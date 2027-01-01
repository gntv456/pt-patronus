// SPDX-License-Identifier: AGPL-3.0-or-later
// Offline consistency check of the retained evidence. This does not launch browsers.
import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { createHash } from 'node:crypto'
const read = file => readFileSync(new URL(file, import.meta.url))
const load = file => JSON.parse(read(`${file}.json`))
const sum = xs => xs.reduce((a, b) => a + b, 0)
const build = load('build')
assert.equal(build.runningId, build.id)
assert.equal(build.binarySHA256, build.containerBinarySHA256)
assert.notEqual(build.oldId, build.id)
assert.equal(build.differences, 0)
const matrix = new Set()
let total = 0, visible = 0, failedBefore = 0
for (const engine of ['chromium', 'webkit']) {
  const old = load(`old-${engine}`), current = load(`new-${engine}`)
  assert.equal(new Set(current.map(row => row.key)).size, 8)
  assert.deepEqual(current.map(row => row.key), old.map(row => row.key))
  current.forEach((row, index) => {
    const baseline = old[index]
    const checks = Object.keys(row.checks)
    assert.equal(checks.length, 62)
    assert.deepEqual(checks, Object.keys(baseline.checks))
    assert.ok(checks.every(k => row.checks[k] === true))
    assert.deepEqual(row.errors, [])
    assert.deepEqual(row.failed, [])
    assert.ok(row.traversal.length > 4)
    assert.ok(row.traversal.every(x => x.visible && x.correct))
    assert.equal(row.imeRequests, 0)
    assert.equal(row.excess, 0)
    for (const name of ['site', 'downloader', 'password', 'logout']) {
      assert.ok(row[name].contrast >= 4.5)
      assert.ok(row[name].excess <= 1)
    }
    total += checks.length
    visible += row.traversal.length
    failedBefore += checks.filter(k => !baseline.checks[k]).length
  })
  const search = load(`search-${engine}`)
  assert.deepEqual(search.map(x => x.width), [360, 1360])
  for (const item of search) {
    assert.equal(item.beforeCommit, 0)
    assert.deepEqual(item.queries, ['星海'])
    assert.ok(item.passed)
  }
  const pages = load(`pages-${engine}`)
  assert.equal(pages.length, 150)
  for (const page of pages) {
    assert.deepEqual(page.errors, [])
    assert.ok([360,1360].includes(page.width))
    assert.ok(page.overflow <= 1 && !page.clipped)
    matrix.add(`${page.path} ${page.width} ${engine}`)
  }
}
assert.equal(matrix.size, 300)
console.log({ total, failedBefore, failedAfter: 0, visible, pageChecks: matrix.size })
const runtime = load('runtime')
assert.equal(runtime.results.length, 68)
assert.equal(runtime.narrow.length, 34)
for (const page of runtime.results) {
  for (const key of ['lowContrast','tinyTargets','unnamed','unmeasured']) {
    assert.deepEqual(page[key], [])
  }
}
for (const page of [...runtime.results, ...runtime.narrow]) assert.ok(page.overflowX <= 1)
for (const key of ['reducedMotion','consoleErrors','httpErrors','unstableRoutes']) {
  assert.deepEqual(runtime[key], [])
}
console.log({
  text: sum(runtime.results.map(row => row.textCount)),
  interactive: sum(runtime.results.map(row => row.interCount)),
})
const logs = read('checks.txt').toString()
for (const text of ['43 passed', '21 passed', '718 passed']) assert.ok(logs.includes(text))
for (const [file, hash] of Object.entries(load('sha256'))) {
  assert.equal(createHash('sha256').update(read(file)).digest('hex'), hash, file)
}
console.log('Evidence checks passed.')
