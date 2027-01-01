// SPDX-License-Identifier: AGPL-3.0-or-later
// Run with Node from any folder. No network, credentials, or dependencies.
import assert from 'node:assert/strict'
import { readFileSync, readdirSync } from 'node:fs'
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
assert.equal(sources.sources.length, 228)
assert.equal(sources.declarations.length, 207)
const build = get('build')
assert.equal(build.id, build.runningId)
assert.equal(build.id, build.businessId)
assert.equal(build.binarySHA256, build.containerBinarySHA256)
assert.equal(build.binarySHA256, build.businessBinarySHA256)
assert.equal(build.differences, 0)
assert.equal(build.distFilesCompared, 249)
assert.equal(build.productionGoFilesCompared, 835)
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
      if (key === 'interactions') {
        assert.equal(Object.keys(row.checks).length, row.key.startsWith('768-') ? 63 : 62)
        const isVisible = (s) => s.correct && s.focused && s.visible &&
          s.id === `cp-option-${s.expected}` && s.topGap >= -1 && s.bottomGap >= -1
        const n = row.traversal.length - 2
        assert.ok(n > 4 && row.traversal.every(isVisible), row.key)
        assert.deepEqual(row.traversal.map(s => s.expected),
          [n - 1, ...Array.from({length: n + 1}, (_, i) => i % n)])
        if (row.key.startsWith('768-')) {
          assert.equal(n, 30)
          assert.equal(row.reflow.length, 2)
          assert.ok(row.reflow.every(s => s.expected === 29 && isVisible(s)))
          assert.ok(row.reflow[1].listHeight > row.reflow[0].listHeight)
        }
      }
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
    interactions: 497,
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
const cases = get('cases')
const expected = cases.map(x => x.id)
assert.equal(new Set(expected).size, 104)
for (const item of cases) {
  const current = sources.declarations[item.id]
  assert.equal(item.tag, current.tag)
  assert.equal(item.file, current.file)
  assert.equal(item.line, current.line)
}
for (const engine of ['chromium', 'webkit']) {
  const depth = get('depth-' + engine), files = get('files-' + engine), wizard = get('wizard-' + engine)
  for (const width of [360, 1360]) {
    const records = depth.filter(r => r.width === width)
    assert.equal(records.length,84)
    assert.equal(records.filter(r => r.exit).length,73)
    const reached = new Set()
    for(const row of records) {
      assert.ok(!row.error && !row.issues.length, row.id)
      assert.ok(row.info.title.trim() && row.info.over <= 1, row.id)
      const [x,y,w,h]=row.info.bounds
      assert.ok(x >= -1 && y >= -1 && x+w <= width+1 && y+h <= 811 && w>0 && h>0, row.id)
      for(const id of row.covered) reached.add(id)
    }
    assert.equal(reached.size,92)
    const w = records.find(r=>r.id===72)
    assert.equal(w.steps.length,6)
    assert.ok(w.steps.every(s=>s.over<=1))
    const contrasts=records.find(r=>r.id===135).contrast
    assert.ok(contrasts.length===2 && contrasts.every(c=>c.ratio>=4.5))
    const f = files.find(r=>r.width===width)
    assert.equal(f.passed.length,20)
    assert.deepEqual(f.errors,[])
    assert.deepEqual(f.writes,[['archive','/自定义.zip']])
    assert.equal(new Set(f.covered).size,11)
    const linkSet=get('links-'+engine).find(r=>r.width===width)
    assert.ok(linkSet.links.length===36)
    match([...reached,...f.covered,116], expected)
    const entry=wizard.find(r=>r.width===width)
    assert.ok(entry.search && entry.cancelled && !entry.errors.length && entry.writes===0)
    assert.ok(entry.steps.length===6 && entry.steps.every(x=>x.overflow<=1))
  }
  report[engine].extra = '104 x 2'
}
const coverage = get('coverage')
assert.equal(coverage.length,207)
assert.equal(new Set(coverage.map(r => r.id)).size, 207)
for(const entry of coverage) {
  const source = sources.declarations[entry.id]
  assert.equal(source.file,entry.file)
  assert.equal(source.tag,entry.tag)
  assert.ok(entry.label.endsWith(':' + source.line))
  assert.ok(read(entry.evidence).length)
  assert.ok(read(entry.evidence.replace('-chromium.', '-webkit.')).length)
}
const reader = get('reader-check')
assert.deepEqual(reader.map(r => r.width),[360,1280])
for (const r of reader) {
  assert.equal(r.figures,9)
  assert.equal(r.measurements,300)
  assert.deepEqual(r.errors,[])
  assert.deepEqual(r.groups,{'Web 页面':75,'Flutter':65,'全部控件':207,'本轮补测':104,'扩展与插件':18})
}
const batches = ['interactions', 'pages', 'shell', 'nav', 'side', 'panel', 'files', 'wizard',
  'path', 'pt', 'detail', 'add', 'search', 'views']
const exits = read('browser-exits.log').toString().trim().split(/\r?\n/)
assert.deepEqual(exits.sort(), batches.flatMap(name => ['c', 'w'].map(e => `latest-${name}-${e} 0`)).sort())
assert.equal(get('rechecks').fixedBuild,build.id)
for(const line of read('checks.log').toString().trim().split(/\r?\n/))assert.ok(/ 0$/.test(line),line)

const names = []
for (const line of read('SHA256SUMS').toString().trim().split(/\r?\n/)) {
  const [hash, name] = line.split('  ')
  assert.ok(/^[\w./-]+$/.test(name) && !name.startsWith('/') &&
    (!name.includes('..') || name === '../apple-depth.md'))
  names.push(name)
  assert.equal(digest(name), hash, name)
}
const expectedFiles = readdirSync(new URL('.', import.meta.url),{ recursive:true, withFileTypes:true })
  .filter(e => e.isFile() && e.name !== 'SHA256SUMS')
  .map(e => e.parentPath.replaceAll('\\','/').endsWith('/images') ? 'images/' + e.name : e.name)
assert.deepEqual(names.sort(),[...expectedFiles,'../apple-depth.md'].sort())
report.verifiedFiles = names.length
console.log(JSON.stringify(report, null, 2))
console.log('PASS: source inventory, recorded outcomes, image and evidence checksums')
