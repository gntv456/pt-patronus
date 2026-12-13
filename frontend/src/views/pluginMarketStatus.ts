// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

// 插件市场卡片的状态推导。
//
// 卡片和已安装列表共用同一套「状态点 + 文字」语言：一个点一种语义色，读者扫一眼就知道
// 这张卡能不能装、装了没、值不值得信。此前四个标签（信任/分类/兼容/安装数）等权重平铺，
// 真正该被看见的两件事被淹在里面。
import type { PluginMarketItem } from '@/api/plugin'
import { trustType } from './pluginsHelpers'

/** 与已安装行（pluginRowStatus.ts）同一组取值：点只有这几种颜色。 */
export type MarketTone = 'ok' | 'off' | 'warn' | 'bad'

/** 取文案的函数（就是 vue-i18n 的 t）。 */
type Translate = (key: string) => string

/** 文案键。卡片与测试共用同一份，键名只写一遍。 */
export const MK = {
  available: 'plu.mk.available',
  installed: 'plu.mk.installed',
  updatable: 'plu.mk.updatable',
  incompatible: 'plu.mk.incompatible',
  prereq: 'plu.mk.prereq',
} as const

/** 信任等级 → 语义色。签名有效是正常的；只验证了发布者或未签名，都该提醒一句。 */
export function trustTone(level?: string): MarketTone {
  const kind = trustType(level)
  if (kind === 'success' || kind === 'primary') return 'ok'
  return kind === 'warning' ? 'warn' : 'bad'
}

/** 信任等级 → 文案键。卡片上只放得下几个字，所以不用主表里那句完整的长标签。
 * 没有等级信息时按未签名处理（宁可多提醒，也不要默认可信）。 */
export function trustKey(level?: string): string {
  const keys: Record<string, string> = {
    'verified-signed': 'plu.mk.trustVerified',
    signed: 'plu.mk.trustSigned',
    'publisher-verified': 'plu.mk.trustPublisher',
  }
  return keys[level || ''] || 'plu.mk.trustUnsigned'
}

/** 安装状态 → 语义色 + 结论。优先级：不兼容 > 缺前置 > 已安装/可升级 > 可安装。 */
export function marketCardStatus(item: PluginMarketItem, t: Translate) {
  if (!item.compatible) {
    const reason = item.compatibility_reason
    return { tone: 'bad', label: t(MK.incompatible), note: reason }
  }
  if (item.installable === false) {
    return { tone: 'warn', label: t(MK.prereq), note: item.install_reason }
  }
  if (item.installed) {
    const key = item.update_available ? MK.updatable : MK.installed
    return { tone: 'ok', label: t(key) }
  }
  return { tone: 'off', label: t(MK.available) }
}
