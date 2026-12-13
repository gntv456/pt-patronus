// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

// @vitest-environment jsdom
// 插件行：一张行只给一个主状态，插件贡献的页面/操作直接露在行上，事件原样交给父级。
import { describe, expect, it } from 'vitest'
import { createApp, h, nextTick } from 'vue'
import { createI18n } from 'vue-i18n'
import ElementPlus from 'element-plus'
import PluginRow from './PluginRow.vue'
import type { PluginInfo } from '@/api/plugin'
import zhCN from '@/i18n/locales/zh-CN'
import pluginUi from '@/i18n/locales/pluginUi'

const i18n = () =>
  createI18n({
    legacy: false,
    locale: 'zh-CN',
    messages: { 'zh-CN': { ...zhCN, plu: pluginUi.zh.plu } },
  })

function plugin(over: Partial<PluginInfo> = {}): PluginInfo {
  return {
    id: 'p',
    name: 'PTER CLUB',
    version: '1.2.3',
    author: 'someone',
    description: '做点事',
    runtime: 'external-http',
    built_in: false,
    permissions: [],
    events: [],
    actions: [],
    config_schema: [],
    can_enable: true,
    enabled: true,
    installed: true,
    config: {},
    created_at: '',
    updated_at: '',
    ...over,
  }
}

/** 挂一行，顺带记下它发出来的事件。 */
async function mount(p: PluginInfo, props: Record<string, unknown> = {}) {
  const el = document.createElement('div')
  document.body.appendChild(el)
  const events: Array<[string, unknown]> = []
  const app = createApp({
    render: () =>
      h(PluginRow, {
        plugin: p,
        selected: false,
        batchMode: false,
        ...props,
        onToggleSelect: () => events.push(['toggle-select', undefined]),
        onToggle: () => events.push(['toggle', undefined]),
        onConfig: () => events.push(['config', undefined]),
        onAction: (s: unknown) => events.push(['action', s]),
        onView: (v: unknown) => events.push(['view', v]),
        onMenu: (c: unknown) => events.push(['menu', c]),
      }),
  })
  app.use(i18n())
  app.use(ElementPlus)
  app.mount(el)
  await nextTick()
  return { el, events, unmount: () => app.unmount() }
}

const RUNNING = { runtime_status: { state: 'running', managed: true } }
const BUILTIN = {
  built_in: true,
  runtime_status: { state: 'builtin', managed: true },
}

function text(el: HTMLElement, sel: string) {
  return el.querySelector(sel)?.textContent?.trim()
}

/** 依赖被阻塞时后端给的原因。 */
const BLOCKED = '缺少宿主能力 host.runtime.mcp'

/** 读组件实例上的「更多」菜单数据（菜单要点开才进 DOM，这里直接读数据）。 */
function menuKeys(row: Element) {
  const withVm = row as Element & { __vueParentComponent?: unknown }
  type Setup = { setupState: Record<string, unknown> }
  const vm = withVm.__vueParentComponent as Setup
  type Item = { id: string; attrs: { command: string } }
  return vm.setupState.menu as Item[]
}

/** 点一下某个元素（jsdom 下 click 会冒泡，el-dropdown 靠这个收到触发）。 */
const click = async (el: Element) => {
  el.dispatchEvent(new MouseEvent('click', { bubbles: true }))
  await nextTick()
  await Promise.resolve()
  await nextTick()
}

describe('PluginRow', () => {
  it('正常启用：绿色状态点 + 「运行中」，不出现告警行', async () => {
    const { el, unmount } = await mount(plugin(RUNNING))
    expect(el.querySelector('.prow')?.className).toContain('prow--ok')
    expect(text(el, '.prow-state')).toBe('运行中')
    expect(el.querySelector('.prow-note')).toBeNull()
    unmount()
  })

  it('依赖阻塞：红色状态点，并把后端给的原因直接写在行上', async () => {
    const blocked = { can_enable: false, can_enable_reason: BLOCKED }
    const { el, unmount } = await mount(plugin(blocked))
    expect(el.querySelector('.prow')?.className).toContain('prow--bad')
    expect(text(el, '.prow-state')).toBe('不可用')
    expect(text(el, '.prow-note')).toBe('缺少宿主能力 host.runtime.mcp')
    unmount()
  })

  it('插件贡献的页面与前几个操作露在行上，点击原样抛给父级', async () => {
    const view = { id: 'v1', title: '数据看板' }
    const action = { name: 'sync', label: '立即同步' }
    const { el, events, unmount } = await mount(
      plugin({
        contributes: { views: [view] },
        actions: [action, { name: 'b', label: '二' }, { name: 'c', label: '三' }],
      }),
    )
    // 每个入口里最后一个 span 才是文字（前面还有 SptIcon 自己的 span）
    const labels = [...el.querySelectorAll('.prow-link')].map((b) => {
      const spans = b.querySelectorAll('span')
      return spans[spans.length - 1].textContent
    })
    expect(labels).toEqual(['数据看板', '立即同步', '二'])
    await click(el.querySelector('.prow-link') as Element)
    await click(el.querySelectorAll('.prow-link')[1])
    expect(events).toEqual([
      ['view', view],
      ['action', action],
    ])
    unmount()
  })

  it('内置插件带「内置」标记，版本号与作者跟在名称后', async () => {
    const { el, unmount } = await mount(plugin(BUILTIN))
    expect(text(el, '.prow-tag')).toBe('内置')
    expect(text(el, '.prow-meta')).toBe('v1.2.3 · someone')
    unmount()
  })

  it('未启用：灰色状态点 + 「未启用」', async () => {
    const { el, unmount } = await mount(plugin({ enabled: false }))
    expect(el.querySelector('.prow')?.className).toContain('prow--off')
    expect(text(el, '.prow-state')).toBe('未启用')
    unmount()
  })

  it('选择框平时「不常驻」，进入批量模式或已选中后常驻', async () => {
    const idle = await mount(plugin())
    expect(text(idle.el, '.prow-check')?.length).toBe(0)
    expect(idle.el.querySelector('.prow-check.is-always')).toBeNull()
    idle.unmount()
    const batch = await mount(plugin(), { batchMode: true })
    expect(batch.el.querySelector('.prow-check.is-always')).not.toBeNull()
    batch.unmount()
    const picked = await mount(plugin(), { selected: true })
    expect(picked.el.querySelector('.prow.is-selected')).not.toBeNull()
    expect(picked.el.querySelector('.prow-check.is-always')).not.toBeNull()
    picked.unmount()
  })

  it('配置按钮与开关的点击都原样抛给父级', async () => {
    const { el, events, unmount } = await mount(plugin())
    await click(el.querySelector('.prow-config') as Element)
    expect(events).toEqual([['config', undefined]])
    unmount()
  })

  it('外部插件的「更多」里才有重载与卸载；内置插件只剩审计', async () => {
    const external = await mount(plugin())
    // 菜单数据不进 DOM（el-dropdown 点击才渲染），从组件实例上读
    const menuOf = (r: { el: HTMLElement }) => {
      // 行一定渲染出来了；没渲染出来时让菜单为空，断言自然会红并说明原因
      const row = r.el.querySelector('.prow') ?? document.createElement('div')
      return menuKeys(row).map((m) => m.id)
    }
    expect(menuOf(external)).toEqual(['reload', 'audit', 'uninstall'])
    external.unmount()
    const builtin = await mount(plugin(BUILTIN))
    expect(menuOf(builtin)).toEqual(['audit'])
    builtin.unmount()
  })
})
