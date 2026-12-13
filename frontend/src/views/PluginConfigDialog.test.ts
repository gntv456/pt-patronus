// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

// @vitest-environment jsdom
// 插件配置弹窗：分组各自独立折叠、密码显示「已设置」、有改动时的提示与关闭确认。
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { createApp, h, nextTick, ref } from 'vue'
import { createI18n } from 'vue-i18n'
import ElementPlus, { ElMessageBox } from 'element-plus'
import PluginConfigDialog from './PluginConfigDialog.vue'
import type { PluginConfigField, PluginInfo } from '@/api/plugin'
import zhCN from '@/i18n/locales/zh-CN'
import pluginUi from '@/i18n/locales/pluginUi'

const confirm = vi.spyOn(ElMessageBox, 'confirm')

type Over = Partial<PluginConfigField>

const field = (over: Over): PluginConfigField => ({
  key: 'k',
  label: '字段',
  type: 'text',
  ...over,
})

const NAME = field({ key: 'name', label: '名称', required: true })
const KEY = field({ key: 'api_key', label: '密钥', type: 'password' })
const ADV = field({ key: 'adv', label: '甲', group: '高级' })
const CRON = field({ key: 'cron', label: '乙', group: '定时' })

const q = (sel: string) => document.querySelector(sel) as HTMLElement | null
const qa = (sel: string) => [...document.querySelectorAll<HTMLElement>(sel)]

/** 按文字找按钮；限定范围时传 scope。 */
function buttonByText(s: string, scope = 'button') {
  return qa(scope).find((b) => b.textContent?.includes(s)) as HTMLElement
}

const clearBody = () => document.body.replaceChildren()

const FOOTER = '.el-dialog__footer button'
const FLUSH = async () => {
  await nextTick()
  await Promise.resolve()
  await nextTick()
}

/** 挂弹窗，像真实页面一样受控：父级持有 visible，响应 update:visible 把它置为 false。
 *  changed 传 undefined 表示调用方不提供脏状态。 */
async function mount(changed?: PluginConfigField[]) {
  const el = document.createElement('div')
  document.body.appendChild(el)
  const events: string[] = []
  const messages = { 'zh-CN': { ...zhCN, plu: pluginUi.zh.plu } }
  const i18n = createI18n({ legacy: false, locale: 'zh-CN', messages })
  // 弹窗只读 target.name 与 target.config，其余字段用不着
  const brief = { name: '刷流', config: { api_key: 'saved' } }
  const target = brief as unknown as PluginInfo
  const visible = ref(true)
  const app = createApp({
    setup() {
      return () =>
        h(PluginConfigDialog, {
          visible: visible.value,
          target,
          form: { name: 'n', api_key: '', adv: '', cron: '' },
          expanded: ['高级'],
          titledGroups: [
            { name: '高级', fields: [ADV] },
            { name: '定时', fields: [CRON] },
          ],
          untitledFields: [NAME, KEY],
          saving: false,
          changed,
          'onUpdate:visible': (v: boolean) => {
            visible.value = v
            events.push('visible:' + v)
          },
          onSave: () => events.push('save'),
          onReset: () => events.push('reset'),
        })
    },
  })
  app.use(i18n)
  app.use(ElementPlus)
  app.mount(el)
  await FLUSH()
  // el-dialog 用 teleport 渲染到 body
  const root = q('.plugin-cfg-dialog')
  /** 遮罩是否还显示着（el-dialog 关闭后遮罩 display:none）。 */
  const isOpen = () => {
    const ov = root?.closest('.el-overlay') as HTMLElement | null
    return !!ov && getComputedStyle(ov).display !== 'none'
  }
  return { events, root, isOpen, unmount: () => app.unmount() }
}

type Guard = (done: () => void) => void
type Inst = { props: Record<string, unknown>; parent?: Inst }
type Node = HTMLElement & { __vueParentComponent?: Inst }

/** el-dialog 的关闭守卫（ESC、点遮罩都会调它）。el-dialog 是 teleport 出来的，
 *  从它的根元素往上找第一个带 beforeClose 的组件实例。 */
function closeGuard(): Guard {
  let vm = (q('.el-dialog') as Node | null)?.__vueParentComponent
  for (let i = 0; vm && i < 6; i++) {
    const guard = vm.props.beforeClose
    if (typeof guard === 'function') return guard as Guard
    vm = vm.parent
  }
  throw new Error('没找到 el-dialog 的 beforeClose')
}

const bodyText = () => document.body.textContent?.replace(/\s+/g, ' ') ?? ''

describe('PluginConfigDialog', () => {
  beforeEach(() => {
    confirm.mockReset()
    clearBody()
  })

  it('每个分组的折叠名各不相同（否则一组展开、全部跟着动）', async () => {
    const { root, unmount } = await mount([])
    const panes = root ? [...root.querySelectorAll('.el-collapse-item')] : []
    expect(panes).toHaveLength(2)
    expect(panes[0].className).toContain('is-active')
    expect(panes[1].className).not.toContain('is-active')
    unmount()
  })

  it('标签在控件上方：密码字段也带标签，不再只有文字挤在旁边', async () => {
    const { unmount } = await mount([])
    const labels = qa('.pt-field-label').map((n) => n.textContent?.trim())
    expect(labels).toContain('名称*')
    expect(labels).toContain('密钥')
    unmount()
  })

  it('密码存过值、输入框空着 → 占位是「已设置，留空则不修改」', async () => {
    const { unmount } = await mount([])
    const input = q('.pt-field--password input') as HTMLInputElement | null
    expect(input?.placeholder).toBe('已设置，留空则不修改')
    unmount()
  })

  it('有改动 → 出现「N 项已修改」和放弃按钮；字段旁有改动标记', async () => {
    const { unmount } = await mount([ADV])
    expect(bodyText()).toContain('1 项已修改')
    expect(bodyText()).toContain('放弃修改')
    expect(qa('.pt-field-dot')).toHaveLength(1)
    unmount()
  })

  it('调用方不提供脏状态 → 没有提示条，也不拦关闭', async () => {
    const { isOpen, unmount } = await mount(undefined)
    expect(q('.config-dirty')).toBeNull()
    buttonByText('取消', FOOTER).click()
    await FLUSH()
    expect(confirm).not.toHaveBeenCalled()
    unmount()
  })

  it('没有改动时点取消 → 弹窗真的关掉（不是只发个事件）', async () => {
    const { isOpen, events, unmount } = await mount([])
    expect(isOpen()).toBe(true)
    buttonByText('取消', FOOTER).click()
    await FLUSH()
    await nextTick()
    expect(events).toEqual(['visible:false'])
    unmount()
    expect(isOpen()).toBe(false)
  })

  it('有改动时点取消 → 先问「放弃改动？」；选继续编辑则弹窗还开着', async () => {
    const { isOpen, events, unmount } = await mount([ADV])
    // 用户点「继续编辑」：ElMessageBox 走的是 reject（不是 resolve 一个 'cancel'）
    confirm.mockRejectedValueOnce('cancel')
    buttonByText('取消', FOOTER).click()
    await FLUSH()
    expect(confirm).toHaveBeenCalledTimes(1)
    // 「放弃修改」是确认键（危险操作放主按钮），「继续编辑」是取消键
    const opts = confirm.mock.calls[0]?.[2] as { confirmButtonText?: string }
    expect(opts.confirmButtonText).toBe('放弃修改')
    await FLUSH()
    // 用户说了「继续编辑」：弹窗必须还开着，一个关闭事件都不能发
    expect(events).toEqual([])
    expect(isOpen()).toBe(true)
    unmount()
  })

  it('有改动、确认放弃 → 弹窗关掉', async () => {
    const { isOpen, events, unmount } = await mount([ADV])
    confirm.mockResolvedValueOnce('confirm' as never)
    buttonByText('取消', FOOTER).click()
    await FLUSH()
    await nextTick()
    expect(events).toEqual(['visible:false'])
    unmount()
    expect(isOpen()).toBe(false)
  })

  it('有改动时按 ESC / 点遮罩 → 也走守卫，不许绕过确认直接丢改动', async () => {
    const { isOpen, events, unmount } = await mount([ADV])
    const guard = closeGuard()
    expect(typeof guard).toBe('function')
    confirm.mockRejectedValueOnce('cancel')
    let doneCalled = false
    await guard(() => {
      doneCalled = true
    })
    expect(confirm).toHaveBeenCalledTimes(1)
    expect(doneCalled).toBe(false)
    expect(events).toEqual([])
    expect(isOpen()).toBe(true)
    unmount()
  })

  it('没有改动时按 ESC → 直接关', async () => {
    const { events, unmount } = await mount([])
    const guard = closeGuard()
    let doneCalled = false
    await guard(() => {
      doneCalled = true
    })
    expect(confirm).not.toHaveBeenCalled()
    expect(doneCalled).toBe(true)
    unmount()
  })

  it('保存与放弃的点击原样交给父级（不经过确认框）', async () => {
    const { unmount } = await mount([ADV])
    buttonByText('放弃修改').click()
    await FLUSH()
    buttonByText('保存').click()
    await FLUSH()
    expect(confirm).not.toHaveBeenCalled()
    unmount()
  })
})
