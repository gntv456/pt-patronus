// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

// 插件行的状态推导（纯函数，零组件状态耦合）。
//
// 此前一张卡片把「内置 / 运行中 / 依赖阻塞 / 运行状态 / 未配定时」五个徽章全平铺在名称行，
// 读者要自己从一堆等权重的色块里拼出「这个插件现在能不能用」。这里改成一次推导出
// 有优先级的结论：主状态（能不能用）、原因（为什么不能）、提示（能用但要注意）。
import type { PluginInfo } from '@/api/plugin'
import { runtimeState, scheduleNotConfigured } from './pluginsHelpers'

/** 取文案的函数（就是 vue-i18n 的 t）。 */
type Translate = (key: string) => string

/** 行的主状态。ok=正常可用；off=未启用；warn=启用着但需要注意；bad=不可用。 */
export type PluginRowTone = 'ok' | 'off' | 'warn' | 'bad'

export interface PluginRowStatus {
  tone: PluginRowTone
  /** 主状态文案。 */
  label: string
  /** 不可用时的原因（后端给的中文句子，直接显示）。tone=bad 时才有。 */
  reason?: string
  /** 能用但要注意的一件事。 */
  hint?: string
  /** 提示的类型，供模板决定是否可点（「未配定时」点进去就是配置）。 */
  hintKey?: 'lastError' | 'scheduleUnset'
}

/**
 * rowStatus 推导一行的状态。优先级从重到轻：
 *   依赖阻塞 > 启用但报错 > 未启用 > 进程退出/停止 > 启用但没配定时 > 正常
 * 「内置」是身份不是状态，不单独占一个状态位。
 */
export function rowStatus(p: PluginInfo, t: Translate): PluginRowStatus {
  const state = runtimeState(p)

  if (!p.can_enable) {
    return {
      tone: 'bad',
      label: t('plu.status.blocked'),
      reason: p.can_enable_reason,
    }
  }
  if (p.enabled && p.last_error) {
    return {
      tone: 'warn',
      label: t('plu.status.error'),
      hint: p.last_error,
      hintKey: 'lastError',
    }
  }
  if (!p.enabled) {
    return { tone: 'off', label: t('plu.status.off') }
  }
  // 到这里都是「已启用」。再看进程：退出和停止都不是正常。
  if (state === 'exited') {
    return { tone: 'bad', label: t('plu.status.exited') }
  }
  if (state === 'stopped') {
    return { tone: 'warn', label: t('plu.status.stopped') }
  }
  if (scheduleNotConfigured(p)) {
    return {
      tone: 'warn',
      label: t('plu.status.on'),
      hint: t('plu.status.scheduleHint'),
      hintKey: 'scheduleUnset',
    }
  }
  return { tone: 'ok', label: t('plu.status.on') }
}
