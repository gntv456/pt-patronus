// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

import { http } from './http'

// 通知 Source（对齐后端 notice.SourceXxx 枚举，缺失会导致通知中心标签/图标退化）。
export type NoticeSource =
  | 'site_anniv'
  | 'new_mail'
  | 'assess_pass'
  | 'assess_fail'
  | 'announce'
  | 'host_offline'
  | 'nas_offline'
  | 'camera_offline'
  | 'reseed_done'
  | 'dl_done'
  | 'site_offline'
  | 'backup_done'
  | 'backup_import'
  | 'freeleech'
  | 'subscribe_hit'
  | 'subscribe_check_fail'
  | 'subscribe_list_fail'
  | 'rss_list_fail'
  | 'rss_check_fail'
  | 'rss_download_fail'
  | 'strm_list_fail'
  | 'brushflow_list_fail'
  | 'contract_list_fail'
  | 'dirsync_list_fail'
  | 'brushflow'
  | 'cloud'
  | 'contract'
  | 'mediaserver'
  | 'workflow'
  | 'rss_hit'
  | 'webhook'
  | 'transfer_done'
  | 'transfer_fail'
  | 'subtitle_fix'
  | 'medal_new'
  | 'medal_available'
  | 'medal_price_drop'
  | 'medal_price_rise'
  | 'medal_out_of_stock'
export type NoticeLevel = 'info' | 'success' | 'warning' | 'danger'

export interface Notice {
  id: number
  source: NoticeSource
  key?: string
  title: string
  body?: string
  level: NoticeLevel
  read: boolean
  created_at: string
}

/// 收件箱一页：除了数组还带取数账面（后端有单页上限，默认 200、封顶 1000）。
export interface NoticeListResponse {
  notices: Notice[]
  /** 该筛选下的通知总数；后端计数读不出时省略这个字段 */
  total?: number
  /** 服务端生效的 limit（请求值被归一后的真值） */
  limit: number
  truncated: boolean
  /** 未读总数（与本页筛选无关）；本页装不下全部未读时给角标兜底，读不出则省略 */
  unread_total?: number
}

/** 一条生效中的通知静默；source='*' 表示全部来源 */
export interface NoticeSilence {
  source: string
  until: string
  reason: string
}

/** 外发队列账面：pending>0 且 oldest_pending 很久 = 渠道挂了，告警堆在队列里 */
export interface NoticeOutboxStatus {
  pending: number
  failed: number
  /** 最老一条积压的创建时间；无积压时省略 */
  oldest_pending?: string
  silenced: NoticeSilence[]
}

/**
 * 剥掉 axios 信封。后端动作接口都回 JSON 对象，无泛型时默认按对象解。
 *
 * 注意：prettier 的 printWidth 是 120，会把 ≤120 列的表达式合成一行，而门禁是
 * 80 列——手工折行会被合回去。所以新方法一律先取短别名再调用，让合成一行也不超宽。
 */
type Json = Record<string, unknown>
const unwrap = <T = Json>(p: Promise<{ data: T }>) => p.then((r) => r.data)

/** 立即投递的返回体：sent=本轮发出的消息条数（合并后的摘要算一条）。 */
interface FlushResult {
  sent: number
}

export const noticeApi = {
  // 缺 truncated 字段按「可能被截断」处理：宁可多说一句，不把一页说成整个收件箱。
  listPage: (unread = false) =>
    http
      .get<NoticeListResponse>(`/notices${unread ? '?unread=true' : ''}`)
      .then((r) => ({ ...r.data, truncated: r.data.truncated ?? true })),
  list: (unread = false) => noticeApi.listPage(unread).then((p) => p.notices ?? []),
  read: (id: number) => http.post(`/notices/${id}/read`).then((r) => r.data),
  readAll: () => http.post('/notices/read-all').then((r) => r.data),
  clear: () => http.post('/notices/clear').then((r) => r.data),
  delete: (id: number) => http.delete(`/notices/${id}`).then((r) => r.data),
  outbox: () => unwrap(http.get<NoticeOutboxStatus>('/notices/outbox')),
  // source 留空 = 全部来源静默；minutes 取 1 分钟 ~ 30 天
  silence(minutes: number, reason = '', source = '') {
    const body = { minutes, reason, source }
    return unwrap(http.post('/notices/silence', body))
  },
  unsilence(source = '*') {
    const cfg = { params: { source } } // delete 的查询参数须走 config
    return unwrap(http.delete('/notices/silence', cfg))
  },
  flush: () => unwrap<FlushResult>(http.post('/notices/outbox/flush')),
}
