// SPDX-License-Identifier: AGPL-3.0-or-later
// Inventory source declarations independently from the saved browser results.
import { parse } from '@vue/compiler-sfc'
import ts from 'typescript'
import { readFileSync, readdirSync, writeFileSync, mkdirSync } from 'node:fs'
import { join, resolve, relative } from 'node:path'
import { fileURLToPath } from 'node:url'
const root = fileURLToPath(new URL('../../', import.meta.url))
const read = (f) => readFileSync(join(root, f), 'utf8')
const files = (folder, re) =>
  readdirSync(join(root, folder), { recursive: true, withFileTypes: true })
    .filter((f) => f.isFile() && re.test(f.name))
    .map((f) => relative(root, join(f.parentPath, f.name)).replaceAll('\\', '/'))
    .sort()
const dir = resolve(process.argv[2])
mkdirSync(dir, { recursive: true })
const routes = [],
  declarations = [],
  mobile = [],
  html = [],
  sources = []
const router = 'frontend/src/router/index.ts'
const ast = ts.createSourceFile(router, read(router), ts.ScriptTarget.Latest, true)
function walk(n) {
  if (ts.isObjectLiteralExpression(n)) {
    const obj = Object.fromEntries(
      n.properties.filter(ts.isPropertyAssignment).map((p) => [p.name.getText(), p.initializer]),
    )
    if (obj.path && (obj.component || obj.redirect))
      routes.push({
        path: obj.path.text,
        name: obj.name?.text,
        component: obj.component?.getText().match(/@\/(.+\.vue)/)?.[1],
        redirect: obj.redirect?.getText(),
        line: ast.getLineAndCharacterOfPosition(n.getStart()).line + 1,
      })
  }
  ts.forEachChild(n, walk)
}
walk(ast)
for (const file of files('frontend/src', /\.vue$/)) {
  const { descriptor, errors } = parse(read(file), { filename: file })
  if (errors.length) throw new Error(file)
  const src = { file, buttons: 0, actions: 0, panels: 0 }
  sources.push(src)
  function visit(n) {
    if (n.type === 1) {
      const props = Object.fromEntries(
        n.props.map((p) => [
          p.type === 6 ? p.name : p.arg?.content || p.name,
          p.value?.content || p.exp?.content || true,
        ]),
      )
      if (['button', 'el-button', 'router-link', 'a'].includes(n.tag)) src.buttons++
      if (props.click || props.command || props.submit) src.actions++
      const tag = n.tag.replace(/([a-z])([A-Z])/g, '$1-$2').toLowerCase()
      if (
        [
          'el-dialog',
          'el-drawer',
          'dialog',
          'el-tabs',
          'el-tab-pane',
          'el-segmented',
          'el-radio-group',
          'el-steps',
          'el-collapse-item',
        ].includes(tag) ||
        ['dialog', 'tab', 'tablist', 'tabpanel'].includes(props.role) ||
        props.role?.includes?.("'dialog'")
      ) {
        src.panels++
        declarations.push({
          file,
          line: n.loc.start.line,
          tag,
          role: props.role,
          label: props.title || props.label || props['aria-label'] || props['aria-labelledby'],
          key: props.name || props.id || props.model || props['model-value'],
          loop: props.for,
          header: props['with-header'],
          close: props['show-close'],
          width: props.width || props.size,
        })
      }
    }
    for (const child of n.children ?? []) visit(child)
  }
  if (descriptor.template?.ast) visit(descriptor.template.ast)
}
for (const file of files('mobile/lib', /\.dart$/)) {
  const input = read(file)
  for (const m of input.matchAll(
    /class (\w+(?:Page|Screen|Shell|View)) extends (?:Stateless|Stateful)Widget/g,
  )) {
    if (m[1].endsWith('View') && !file.endsWith('_view.dart')) continue
    mobile.push({
      file,
      name: m[1],
      line: input.slice(0, m.index).split('\n').length,
      tested: read('mobile/test/page_matrix_test.dart').includes(`'${m[1]}':`),
      native: m[1].includes('WebView'),
    })
  }
}
for (const folder of ['extension', 'examples', 'market-plugins', 'frontend/public']) {
  for (const file of files(folder, /\.html$/)) {
    const src = read(file)
    html.push({ file, sections: [...src.matchAll(/(?:data-page="|id="panel-)([\w-]+)"/g)].map((m) => m[1]) })
  }
}
const result = { routes, mobile, html, sources, declarations }
writeFileSync(join(dir, 'sources.json'), JSON.stringify(result, null, 2) + '\n')
console.log(
  Object.entries(result).map(([k, v]) => [k, v.length]),
  html,
)
console.log(
  Object.fromEntries(
    [...new Set(declarations.map((d) => d.tag))].map((k) => [
      k,
      declarations.filter((d) => d.tag === k).length,
    ]),
  ),
)
if (mobile.some((m) => !m.tested) || !declarations.length || !routes.length) process.exitCode = 1
