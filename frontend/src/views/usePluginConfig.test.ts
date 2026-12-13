// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

// @vitest-environment jsdom
// 插件配置弹窗的状态机：打开、改、放弃、保存。重点看提交给后端的到底是什么。
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { createApp, h } from 'vue'

const api = vi.hoisted(() => ({
  saveConfig: vi.fn(async (_id: string, _cfg: Record<string, unknown>) => ({})),
  warn: vi.fn(),
  ok: vi.fn(),
  fail: vi.fn(),
}))

vi.mock('@/api/plugin', () => ({ pluginApi: { saveConfig: api.saveConfig } }))
vi.mock('element-plus', () => ({
  ElMessage: { warning: api.warn, success: api.ok, error: api.fail },
}))
vi.mock('@/i18n', () => ({ i18n: { global: { t: (k: string) => k } } }))

const { usePluginConfig } = await import('./usePluginConfig')
type Ctx = ReturnType<typeof usePluginConfig>

/** composable 里有 computed，需要在组件 setup 里调用。 */
function setup(reload = vi.fn(async () => {})) {
  let ctx!: Ctx
  const app = createApp({
    setup() {
      ctx = usePluginConfig(reload)
      return () => h('div')
    },
  })
  const el = document.createElement('div')
  document.body.appendChild(el)
  app.mount(el)
  return { ctx, reload, app }
}

const SCHEMA = [
  { key: 'name', label: '名称', type: 'text', required: true },
  { key: 'api_key', label: '密钥', type: 'password' },
  { key: 'opt_a', label: '甲', type: 'text', group: '高级' },
  { key: 'opt_b', label: '乙', type: 'text', group: '定时' },
]

const plugin = (config: Record<string, unknown> = {}) =>
  ({ id: 'p', name: 'P', config_schema: SCHEMA, config }) as never

describe('usePluginConfig', () => {
  beforeEach(() => {
    api.saveConfig.mockClear()
    api.warn.mockClear()
    api.ok.mockClear()
  })

  it('打开：表单 = 默认值 + 已保存配置，但密码框留空；只展开第一个分组', () => {
    const { ctx, app } = setup()
    ctx.open(plugin({ name: '已有', api_key: '明文不该回显', opt_a: 'x' }))
    const want = { name: '已有', api_key: '', opt_a: 'x', opt_b: '' }
    expect(ctx.form.value).toEqual(want)
    // 原值只留在基准里，供「留空 = 不改」回填
    expect(ctx.changed.value).toEqual([])
    expect(ctx.expanded.value).toEqual(['高级'])
    expect(ctx.dirty.value).toBe(false)
    app.unmount()
  })

  it('改了一个字段 → dirty，且能说出改了哪几个', () => {
    const { ctx, app } = setup()
    ctx.open(plugin({ name: '旧' }))
    ctx.form.value.name = '新'
    expect(ctx.dirty.value).toBe(true)
    expect(ctx.changed.value.map((f) => f.key)).toEqual(['name'])
    app.unmount()
  })

  it('密码框留空不算改动；保存时带回原值', async () => {
    const { ctx, app } = setup()
    ctx.open(plugin({ name: 'n', api_key: 'saved-secret' }))
    ctx.form.value.name = '改了'
    expect(ctx.changed.value.map((f) => f.key)).toEqual(['name'])
    await ctx.save()
    const sent = api.saveConfig.mock.calls[0]?.[1]
    expect(sent).toBeDefined()
    expect(sent?.api_key).toBe('saved-secret')
    app.unmount()
  })

  it('必填项没填 → 不发请求，提示里带着字段名', async () => {
    const { ctx, app } = setup()
    ctx.open(plugin({ name: '' }))
    await ctx.save()
    expect(api.saveConfig).not.toHaveBeenCalled()
    expect(api.warn).toHaveBeenCalledWith('plu.cfg.requiredMissing')
    app.unmount()
  })

  it('保存成功 → 关弹窗、刷新列表；失败 → 弹窗留着，改动不丢', async () => {
    const { ctx, reload, app } = setup()
    ctx.open(plugin({ name: 'n' }))
    ctx.form.value.name = 'n2'
    await ctx.save()
    expect(ctx.visible.value).toBe(false)
    expect(reload).toHaveBeenCalled()
    api.saveConfig.mockRejectedValueOnce(new Error('boom'))
    ctx.open(plugin({ name: 'n' }))
    ctx.form.value.name = 'n3'
    await ctx.save()
    expect(ctx.visible.value).toBe(true)
    expect(ctx.form.value.name).toBe('n3')
    expect(api.fail).toHaveBeenCalled()
    app.unmount()
  })

  it('放弃修改 → 回到打开时的样子，密码框仍是空的', async () => {
    const { ctx, app } = setup()
    ctx.open(plugin({ name: '原' }))
    ctx.form.value.name = '改'
    ctx.form.value.api_key = '随手输的'
    ctx.reset()
    // 放弃修改后密码框必须是空的：已存密码的明文不能被还原进输入框
    expect(ctx.form.value.api_key).toBe('')
    ctx.open(plugin({ name: '原', api_key: '已存的明文' }))
    ctx.form.value.name = '改'
    ctx.reset()
    expect(ctx.form.value.api_key).toBe('')
    // 留空不算改动，提交时带回原值
    expect(ctx.dirty.value).toBe(false)
    await ctx.save()
    const calls = api.saveConfig.mock.calls
    const sent = calls.at(-1)?.[1] as Record<string, unknown>
    expect(sent.api_key).toBe('已存的明文')
    expect(ctx.form.value.name).toBe('原')
    expect(ctx.dirty.value).toBe(false)
    app.unmount()
  })
})
