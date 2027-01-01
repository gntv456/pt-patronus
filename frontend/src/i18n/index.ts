// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

// vue-i18n 接入（组合式 API 模式）。
// 约定（见 README/前端i18n接入评估.md）：
//   - locale 持久化在 localStorage('locale')，默认 zh-CN
//   - key 命名 `页.区块.元素`（如 login.form.username / nav.items.dashboard）
//   - 渲染侧用 t(key, 原中文兜底)——未抽取的 key 走数据里的原始文案，防漏译白屏
//   - element-plus 内置文案经 App.vue 的 ElConfigProvider 联动同一 locale
//
// 懒加载：两张翻译表各 ~145KB（gzip ~50KB），静态 import 会全部进首屏 chunk。
// 改为按需动态 import——只载当前语言，切换时再载另一张。载入前 messages 为空
// 对象，t() 走兜底文案不白屏；main.ts 在 mount 前 await i18nBoot 保证首帧有文案。
import { createI18n } from 'vue-i18n'

export const LOCALE_KEY = 'locale'
export type AppLocale = 'zh-CN' | 'en-US'

function initialLocale(): AppLocale {
  try {
    return localStorage.getItem(LOCALE_KEY) === 'en-US' ? 'en-US' : 'zh-CN'
  } catch {
    return 'zh-CN'
  }
}

export const i18n = createI18n({
  legacy: false,
  locale: initialLocale(),
  fallbackLocale: 'zh-CN',
  messages: { 'zh-CN': {}, 'en-US': {} },
  missingWarn: false,
  fallbackWarn: false,
})

// 已载入标记：避免重复动态 import（测试/热重载多次调用）。
const loaded = new Set<AppLocale>()

// 附加翻译模块：键是 `zh`/`en`（不是 `zh-CN`/`en-US`），须显式映射。
//
// 这些模块独立于主表，因为主表在行数棘轮上（只许缩不许涨），而随功能增长的
// 文案放主表迟早要靠压缩既有代码腾行。新模块加进清单即可，不要再各写一遍映射——
// cameraBridge 当初就是手写 `bridge.default[l]`（键名对不上）导致整个模块静默失效。
//
// 导出给一致性测试：实际 messages = 主表 + 本清单全部模块，测试与运行时共用同一份
// 清单，不会因为一边加了模块另一边没跟进而漏检。
export const extraModules = [
  () => import('./locales/nextStep'),
  () => import('./locales/cameraBridge'),
  () => import('./locales/opsStatus'),
  () => import('./locales/pluginUi'),
  () => import('./locales/mediaNavigation'),
  () => import('./locales/securityCopy'),
]

/** 附加翻译模块的默认导出形状：{ zh: {...}, en: {...} }。 */
type LocaleModule = Record<string, Record<string, unknown> | undefined>
/** 一份翻译表的形状（顶层键 → 命名空间）。 */
type Messages = Record<string, unknown>

/** 动态载入某语言的翻译表。幂等；失败时保留空表（t() 回落兜底文案，不白屏）。 */
export async function loadLocale(l: AppLocale) {
  if (loaded.has(l)) return
  const mod = l === 'en-US' ? await import('./locales/en-US') : await import('./locales/zh-CN')
  // 附加模块键是 zh/en（非 zh-CN/en-US）：先把语言名映射到模块里的段名，再逐个合并。
  // 段缺失时宁可跳过该模块，也不要把 undefined 展开进 messages。
  const seg = l === 'en-US' ? 'en' : 'zh'
  const merged: Messages = { ...mod.default }
  for (const load of extraModules) {
    const extra = (await load()).default as unknown as LocaleModule
    if (extra[seg]) deepMerge(merged, extra[seg])
  }
  i18n.global.setLocaleMessage(l, merged)
  loaded.add(l)
}

/**
 * 把 src 深合并进 dst（只递归纯对象，其余直接覆盖）。导出供一致性测试复用，
 * 保证「实际 messages 怎么合的」只有这一份实现。
 *
 * 为什么不能浅合并：附加模块可能复用主表已有的命名空间（如 opsStatus 往
 * notices 下加 outbox）。浅合并会让模块里的 notices 整个替换主表的 notices，
 * 同级其余键全部丢失——通知中心文案瞬间全坏。cameraBridge 用的是全新的顶级键
 * 所以没暴露这个问题。
 */
export function deepMerge(dst: Messages, src: Messages): void {
  for (const key of Object.keys(src)) {
    const sv = src[key]
    const dv = dst[key]
    if (isPlainObject(sv) && isPlainObject(dv)) {
      deepMerge(dv, sv)
    } else if (isPlainObject(sv)) {
      dst[key] = deepClone(sv)
    } else {
      dst[key] = sv
    }
  }
}

function isPlainObject(v: unknown): v is Record<string, unknown> {
  return typeof v === 'object' && v !== null && !Array.isArray(v)
}

/** 复制一份嵌套对象：模块默认导出是共享单例，不能让 messages 与它指向同一份数据。 */
function deepClone(src: Record<string, unknown>): Record<string, unknown> {
  const out: Record<string, unknown> = {}
  deepMerge(out, src)
  return out
}

/** 切换语言：先确保目标表已载入再切，避免切换瞬间整页回落兜底中文闪烁。 */
export async function setLocale(l: AppLocale) {
  await loadLocale(l)
  ;(i18n.global.locale as unknown as { value: AppLocale }).value = l
  try {
    localStorage.setItem(LOCALE_KEY, l)
  } catch {
    /* 隐身模式等存储不可用：仅当前会话生效 */
  }
}

// 启动即载当前语言；main.ts 在 app.mount 前 await 它，保证首帧渲染就有完整文案。
export const i18nBoot: Promise<void> = loadLocale(initialLocale())
