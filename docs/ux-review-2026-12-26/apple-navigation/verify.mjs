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
const first = load('build-first')
assert.equal(first.id, first.runningId)
assert.equal(first.binarySHA256, first.containerBinarySHA256)
const dist = load('dist-comparison')
assert.equal(dist.files.length, build.distFilesCompared)
for (const index of [0,1]) assert.equal(new Set(dist.files.map(f => f[index])).size, 248)
for (const file of dist.files) assert.equal(file[3],file[4])
const matrix = new Set()
let total = 0, destinations = 0
function check(rows, count, expectedChecks) {
  assert.equal(rows.length, count)
  const checks = rows.flatMap(r => {
    assert.deepEqual(r.errors, [])
    return Object.values(r.checks)
  })
  assert.equal(checks.length, expectedChecks)
  assert.ok(checks.every(x => x === true))
  total += checks.length
}
for (const engine of ['chromium', 'webkit']) {
  const old = load(`before-${engine}`), updated = load(`verified-${engine}`)
  check(updated, 6, 54)
  assert.deepEqual(old.map(r => r.id), updated.map(r => r.id))
  updated.forEach((row,i) => {
    const link = r => r.links.find(x => x.path === '/downloaders')
    assert.ok(link(old[i]).scrollNeeded > 0)
    assert.equal(link(row).scrollNeeded, 0)
    assert.equal(old[i].downloaderRank, 23)
    assert.equal(row.downloaderRank, 5)
    assert.deepEqual(row.current, ['/backup'])
    assert.ok(row.addDirect && row.matches[0] === 'CookieCloud')
  })
  const links = load(`links-${engine}`)
  check(links, 2, 8)
  for (const row of links) {
    assert.equal(new Set(row.links.map(x => x.path)).size, 36)
    for (const x of row.links) {
      assert.ok(x.visible && x.dismissed)
      assert.deepEqual(x.current, [x.path])
      destinations++
    }
  }
  const flows = load(`final-flow-${engine}`)
  check(flows, 4, 79)
  check(load(`bundle-${engine}`), 4, 79)
  for (const r of flows) {
    assert.equal(r.options.length, r.admin ? 19 : 14)
    if (!r.admin) assert.deepEqual(r.requests, [])
    else assert.equal(r.posted, '/api/v1/downloaders/2/torrents')
  }
  check(load(`final-${engine}`), 8, 496)
  check(load(`shell-${engine}`), 16, engine === 'chromium' ? 210 : 204)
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
assert.equal(destinations, 144)
console.log({ total, destinations, pageChecks: matrix.size })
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
