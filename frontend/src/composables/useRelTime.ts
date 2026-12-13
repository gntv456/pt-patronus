// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

// 相对时间（「3 分钟前」）的单一实现。
//
// 此前这段逻辑在 Notices.vue 里有一份，新加的通知外发状态条与任务运行清单
// 又各抄了一份——三处同形。阈值（60/3600/86400 秒）改一处漏两处的风险不值得冒，
// 且文案键 notices.relTime.* 本就是公共的。组件内用 const { relTime } = useRelTime()。
import { useI18n } from 'vue-i18n'

export function useRelTime() {
  const { t } = useI18n()

  /** 把 ISO 时间说成相对时间；无效输入返回空串（调用方自行决定显示什么）。 */
  function relTime(iso: string): string {
    const d = new Date(iso)
    if (Number.isNaN(d.getTime())) return ''
    return relSeconds((Date.now() - d.getTime()) / 1000)
  }

  /** 与 relTime 同一套档位，但吃「秒数」：给已知时长（如积压了多久）用。 */
  function relSeconds(diff: number): string {
    if (diff < 60) return t('notices.relTime.justNow')
    if (diff < 3600) return ago('minutesAgo', Math.floor(diff / 60))
    if (diff < 86400) return ago('hoursAgo', Math.floor(diff / 3600))
    return ago('daysAgo', Math.floor(diff / 86400))
  }

  /** 取 notices.relTime.<key> 文案并填入数量。 */
  const ago = (key: string, n: number) => t(`notices.relTime.${key}`, { n })

  return { relTime, relSeconds }
}
