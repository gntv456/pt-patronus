// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

// @vitest-environment jsdom
// 审查报告「三、Web 自动化与系统页面」修复后的 DOM 断言证据：
// C2 表单可访问名称、C3 权限风险文字、H4 弹窗响应式宽度。
import { describe, expect, it } from 'vitest'
import { createApp, h, nextTick } from 'vue'
import { createI18n } from 'vue-i18n'
import ElementPlus from 'element-plus'
import zhCN from '@/i18n/locales/zh-CN'
import enUS from '@/i18n/locales/en-US'
import PluginAuditDialog from './PluginAuditDialog.vue'
import PluginLogsDialog from './PluginLogsDialog.vue'
import PluginTrustDialog from './PluginTrustDialog.vue'
import PluginActionDialog from './PluginActionDialog.vue'

async function mount(
  comp: unknown,
  props: Record<string, unknown>,
  locale = 'zh-CN',
) {
  document.body.replaceChildren()
  const el = document.createElement('div')
  document.body.appendChild(el)
  const i18n = createI18n({
    legacy: false,
    locale,
    messages: { 'zh-CN': zhCN, 'en-US': enUS },
  })
  const app = createApp({ render: () => h(comp as never, props as never) })
  app.use(i18n)
  app.use(ElementPlus)
  app.mount(el)
  await nextTick()
  await new Promise((r) => setTimeout(r, 0))
  return document.body
}

const dialogStyle = () =>
  document.querySelector('.el-dialog')?.getAttribute('style') || ''

describe('C2 / C3 / H4 修复后 DOM 证据', () => {
  it('C3 权限风险同时给出可读文字（不只靠颜色）', async () => {
    await mount(PluginAuditDialog, {
      visible: true,
      target: { id: 'p', name: 'P', permissions: ['site:cookie', 'kv:read'] },
      logs: [],
      releases: [],
      loading: false,
      rollbacking: null,
    })
    expect(document.body.textContent).toContain('高风险')
    expect(document.body.textContent).toContain('低风险')
    expect(document.querySelector('[aria-label*="高风险"]')).toBeTruthy()
  })

  it('C3 英文界面给出 High risk / Low risk', async () => {
    await mount(
      PluginAuditDialog,
      {
        visible: true,
        target: { id: 'p', name: 'P', permissions: ['site:cookie', 'kv:read'] },
        logs: [],
        releases: [],
        loading: false,
        rollbacking: null,
      },
      'en-US',
    )
    expect(document.body.textContent).toContain('High risk')
    expect(document.body.textContent).toContain('Low risk')
  })

  it('H4 审计弹窗宽度是 min(980px, 94vw)', async () => {
    await mount(PluginAuditDialog, {
      visible: true,
      target: { id: 'p', name: 'P' },
      logs: [],
      releases: [],
      loading: false,
      rollbacking: null,
    })
    expect(dialogStyle()).toContain('94vw')
  })

  it('H4 日志弹窗宽度是 min(900px, 94vw)，筛选下拉有可访问名称', async () => {
    await mount(PluginLogsDialog, {
      visible: true,
      plugins: [],
      logs: [],
      logPlugin: '',
      loading: false,
    })
    expect(dialogStyle()).toContain('94vw')
    expect(document.querySelector('[aria-label="插件"]')).toBeTruthy()
  })

  it('C2 信任弹窗的 label 与 textarea 通过 for/id 关联', async () => {
    await mount(PluginTrustDialog, {
      visible: true,
      loading: false,
      saving: false,
      officialKey: 'KEY',
      keysText: '',
      allowUnsigned: false,
    })
    for (const id of ['trust-official', 'trust-extra']) {
      expect(document.querySelector('label[for=' + id + ']')).toBeTruthy()
      const control = document.getElementById(id)
      expect(control).toBeTruthy()
      expect(['TEXTAREA', 'INPUT']).toContain(control?.tagName)
    }
  })

  it('C2 JSON 输入框有 aria-label，动作弹窗宽度为 94vw', async () => {
    await mount(PluginActionDialog, {
      visible: true,
      spec: { label: 'A' },
      inputForm: {},
      inputText: '{}',
      output: '',
      running: false,
      hasSchema: false,
    })
    const ta = document.querySelector('textarea') as HTMLElement | null
    expect(ta?.getAttribute('aria-label')).toBe('输入参数（JSON）')
    expect(dialogStyle()).toContain('94vw')
  })
})
