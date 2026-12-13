// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

// @vitest-environment jsdom
// 存储的鉴权模式无法识别时，界面必须把这件事说出来。
// 后端把认不出的值按白名单模式处理，名单为空时机器人不响应任何人——
// 界面若只显示「仅白名单用户」，用户只看到 bot 不理人，无从知道是自己存的值坏了。
import { afterEach, describe, expect, it } from 'vitest'
import { createApp, h, nextTick } from 'vue'
import { createI18n } from 'vue-i18n'
import ElementPlus from 'element-plus'
import zhCN from '@/i18n/locales/zh-CN'
import securityCopy from '@/i18n/locales/securityCopy'

const AuthMode = (await import('./TgBotAuthMode.vue')).default

const INVALID_TITLE = '保存的鉴权模式无法识别'
const LEGACY_TITLE = '请确认机器人的使用权限'

let app: ReturnType<typeof createApp> | undefined

afterEach(() => {
  app?.unmount()
  app = undefined
})

async function renderText(props: Record<string, unknown>): Promise<string> {
  document.body.innerHTML = ''
  const el = document.createElement('div')
  document.body.appendChild(el)
  const i18n = createI18n({
    legacy: false,
    locale: 'zh-CN',
    messages: { 'zh-CN': { ...zhCN, ...securityCopy.zh } },
  })
  app = createApp({
    render: () =>
      h(AuthMode, {
        modelValue: 'allowlist',
        serverMode: 'allowlist',
        dirty: false,
        ...props,
      }),
  })
  app.use(ElementPlus).use(i18n).mount(el)
  await nextTick()
  return el.textContent ?? ''
}

describe('TgBotAuthMode：存储值无法识别的提示', () => {
  it('invalid=true 时显示告警，并写明空名单下机器人不响应', async () => {
    const text = await renderText({ invalid: true })
    expect(text).toContain(INVALID_TITLE)
    expect(text).toContain('机器人不响应任何人')
  })

  it('合法值不显示这条告警', async () => {
    expect(await renderText({ invalid: false })).not.toContain(INVALID_TITLE)
  })

  it('用户改过表单后不再提示（保存一次即落成合法值）', async () => {
    const text = await renderText({ invalid: true, dirty: true })
    expect(text).not.toContain(INVALID_TITLE)
  })

  it('与旧配置提示不同时出现：无法识别优先', async () => {
    const text = await renderText({
      invalid: true, serverMode: 'legacy_open', modelValue: 'open',
    })
    expect(text).toContain(INVALID_TITLE)
    expect(text).not.toContain(LEGACY_TITLE)
  })

  it('旧配置提示本身照常工作（回归保护）', async () => {
    const legacy = { serverMode: 'legacy_open', modelValue: 'open' }
    const text = await renderText(legacy)
    expect(text).toContain(LEGACY_TITLE)
    expect(text).not.toContain(INVALID_TITLE)
  })
})
