// SPDX-License-Identifier: AGPL-3.0-or-later
// Run with Node from any folder. No network, credentials, or dependencies.
import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { createHash } from 'node:crypto'
const read = (name) => readFileSync(new URL(name, import.meta.url))
const get = (name) => JSON.parse(read(name + '.json'))
const digest = (name) => createHash('sha256').update(read(name)).digest('hex')
const report = {}
const sources = get('sources')
const named = sources.routes.filter((x) => x.name)
assert.equal(sources.routes.length, 47)
assert.equal(named.length, 44)
assert.equal(named.filter((r) => r.redirect).length, 8)
assert.equal(sources.sources.length, 227)
assert.equal(sources.declarations.length, 207)
const build = get('build')
assert.equal(build.id, build.runningId)
assert.equal(build.id, build.businessId)
assert.equal(build.binarySHA256, build.containerBinarySHA256)
assert.equal(build.binarySHA256, build.businessBinarySHA256)
assert.equal(build.differences, 0)
assert.equal(build.distFilesCompared, 249)
assert.equal(build.productionGoFilesCompared, 835)
assert.equal(get('rebuild').indexSHA256, build.indexSHA256)
assert.equal(get('rebuild').differences, 0)
report.image = build.id
const match = (a, b) => assert.deepEqual([...new Set(a)].sort(), [...new Set(b)].sort())
let paths
for (const engine of ['chromium', 'webkit']) {
  const counts = (report[engine] = {})
  for (const [key, count] of Object.entries({
    pages: 150,
    links: 2,
    navigation: 6,
    flows: 4,
    panels: 3,
    paths: 2,
    interactions: 8,
    shell: 16,
    'search-entry': 2,
    views: 132,
    detail: 6,
    additional: 2,
  })) {
    const rows = get(key + '-' + engine)
    assert.equal(rows.length, count, key)
    let total = 0
    for (const row of rows) {
      assert.deepEqual(row.errors, [], key)
      assert.deepEqual(row.failed || [], [], key)
      if (Array.isArray(row.checks)) {
        assert.ok(
          row.checks.every((c) => c.pass === true),
          key,
        )
        total += row.checks.length
      } else if (row.checks) {
        assert.ok(Object.values(row.checks).every(Boolean), key)
        total += Object.keys(row.checks).length
      }
      if (key === 'links') {
        assert.equal(new Set(row.links.map((l) => l.path)).size, 36)
        for (const l of row.links) {
          assert.ok(l.visible && l.dismissed && l.actual.startsWith('/'))
          assert.deepEqual(l.current, [l.path])
        }
      }
      if (key === 'search-entry') assert.equal(row.passed, true)
      if (key === 'paths') {
        for (const r of [
          'redirect /',
          'redirect /old-unknown-page',
          'empty selection blocked',
          'cancel does not organize',
          'out-of-order',
        ])
          assert.ok(row.passed.includes(r))
        assert.equal(row.passed.length, 20)
      }
      if (key === 'additional') assert.equal(new Set(row.opened).size, 9)
      if (key === 'detail') {
        if (row.section === 'docker')
          assert.ok(row.logs && row.selectAll && row.cancelled && row.icons.every((w) => w >= 10 && w <= 32))
        if (row.section !== 'gobang') assert.ok(row.dismissed)
      }
      if (key === 'pages') assert.ok(row.textLength > 0 && !row.overflow && !row.clipped)
    }
    if (key === 'pages') {
      for (const width of [360, 1360]) {
        const group = rows.filter((row) => row.width === width)
        match(
          group.map((r) => r.name).filter(Boolean),
          named.map((r) => r.name),
        )
        const routes = group.map((row) => row.path)
        assert.equal(new Set(routes).size, 75)
        if (paths) match(routes, paths)
        paths = routes
      }
    }
    if (key === 'views')
      for (const width of [320, 360, 1360]) {
        const group = rows.filter((row) => row.width === width)
        assert.equal(new Set(group.map((row) => row.id)).size, 44)
        assert.ok(group.every((row) => row.selected === 1 && row.textLength > 0 && row.overflow <= 1))
      }
    if (key === 'detail')
      for (const width of [360, 1360])
        assert.equal(rows.filter((r) => r.width === width).flatMap((r) => r.tabs).length, 14)
    counts[key] = { records: count, ...(total ? { checks: total } : {}) }
  }
  for (const [key, count] of Object.entries({
    panels: 231,
    interactions: 496,
    flows: 99,
    navigation: 54,
    shell: engine === 'chromium' ? 210 : 204,
  }))
    assert.equal(counts[key].checks, count, key)
}
assert.equal(sources.mobile.length, 65)
const matrix = read('matrix.log').toString()
for (const item of sources.mobile) {
  assert.ok(item.tested)
  for (const spec of [
    '360.0px offline, 1.0x',
    '360.0px offline, 2.0x',
    '320.0px offline, 1.0x',
    '1024.0px offline, 1.3x',
  ])
    assert.ok(matrix.includes(`${spec}: ${item.name}`), item.name)
}
assert.ok(matrix.includes('+261: All tests passed!'))
assert.ok(read('flutter.log').toString().includes('+524: All tests passed!'))
assert.ok(read('analyze.log').toString().includes('No issues found'))
const ext = get('extension'),
  plugins = get('plugins')
assert.equal(ext.length, 30)
assert.equal(plugins.length, 9)
for (const width of [360, 1024])
  for (const view of ['popup', 'options']) {
    const html = sources.html.find((h) => h.file === `extension/${view}.html`)
    match(
      html.sections,
      ext.filter((e) => e.width === width && e.view === view).map((e) => e.key),
    )
  }
assert.ok(ext.every((e) => e.selected && e.visible && !e.overflow))
assert.ok(plugins.every((e) => e.ok && !e.errors.length && !e.overflow))
for (const width of [300, 360, 1024])
  match(
    plugins.filter((e) => e.width === width).map((e) => e.file + '/web/index.html'),
    sources.html.filter((h) => !h.sections.length).map((h) => h.file),
  )
const hig = get('runtime-audit')
assert.equal(hig.results.length, 68)
assert.equal(hig.narrow.length, 34)
for (const k of ['reducedMotion', 'consoleErrors', 'httpErrors', 'unstableRoutes'])
  assert.deepEqual(hig[k], [])
for (const r of hig.results) {
  for (const k of ['lowContrast', 'tinyTargets', 'unnamed', 'unmeasured']) assert.deepEqual(r[k], [])
  assert.equal(r.overflowX, 0)
}
assert.ok(hig.narrow.every((r) => !r.overflowX))
report.measuredText = hig.results.reduce((n, r) => n + r.textCount, 0)
report.measuredControls = hig.results.reduce((n, r) => n + r.interCount, 0)
for (const [file, pattern] of Object.entries({
  'desktop.log': '43 passed',
  'narrow.log': '21 passed',
  'extension.log': 'PASS 55 / 55',
  'extension-tests.log': 'pass 134',
  'frontend.log': '718 passed',
}))
  assert.ok(read(file).toString().includes(pattern), file)
for (const line of read('SHA256SUMS').toString().trim().split(/\r?\n/)) {
  const [hash, name] = line.split('  ')
  assert.equal(digest(name), hash, name)
}
console.log(JSON.stringify(report, null, 2))
console.log('PASS: source inventory, recorded outcomes, image and evidence checksums')
