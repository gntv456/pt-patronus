// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

import { http } from './http'

export interface BrushFlowTask {
  id: number
  name: string
  site_id: number
  downloader_id: number
  enabled: boolean
  keyword: string
  category: string
  min_size_mb: number
  max_size_mb: number
  min_seeders: number
  max_seeders: number
  free_only: boolean
  paused: boolean
  delete_ratio: number
  delete_seed_hours: number
  delete_upload_mb: number
  delete_files: boolean
  use_share_limit: boolean
  protect_hr: boolean // H&R 保护：站点有考核未结束的种子时本轮不删
  // 选种优先促销：2X免费 > 免费 > 2X折扣 > 2X > 折扣 > 无促销（同档再比做种人数）
  prefer_promo: boolean
  delete_min_up_rate_kb: number
  delete_inactive_hours: number
  delete_logic: string // 'or' | 'and'
  delete_rule_expr: string
  max_total_size_gb: number
  delete_max_swarm_seeders: number
  delete_min_swarm_leechers: number
  max_seeds: number
  save_path: string
  category_dl: string
  filter_groups: string // 绑定过滤规则组名（| 分隔，空=不过滤）
  total_added: number
  total_deleted: number
  total_upload: number
  last_select_at?: string
  last_sweep_at?: string
  last_error: string
  created_at: string
  updated_at: string
}

export interface BrushFlowSeed {
  id: number
  task_id: number
  downloader_id: number
  source_key: string
  title: string
  size: number
  site_id: number
  added_at: string
  created_at: string
  updated_at: string
}

export interface BrushflowOpResult {
  ok: boolean
  error?: string
}

// 手动选种和扫删在服务端最多执行十分钟。提前报错会诱使用户重复触发同一任务。
const operationTimeout = 610_000

export const brushflowApi = {
  list: () => http.get<{ tasks: BrushFlowTask[] }>('/brushflow').then((r) => r.data.tasks ?? []),
  get: (id: number) => http.get<BrushFlowTask>(`/brushflow/${id}`).then((r) => r.data),
  create: (t: Partial<BrushFlowTask>) => http.post<BrushFlowTask>('/brushflow', t).then((r) => r.data),
  update: (id: number, t: Partial<BrushFlowTask>) => http.put<BrushFlowTask>(`/brushflow/${id}`, t).then((r) => r.data),
  remove: (id: number) => http.delete(`/brushflow/${id}`).then((r) => r.data),
  /** 手动选种/扫删：后端在 200 里带 {ok,error}，失败时抛错让调用方展示 error */
  select: (id: number) =>
    http.post<BrushflowOpResult>(`/brushflow/${id}/select`, null, {
      timeout: operationTimeout,
    }).then((r) => {
      if (r.data && r.data.ok === false) throw new Error(r.data.error || 'select failed')
      return r.data
    }),
  sweep: (id: number) =>
    http.post<BrushflowOpResult>(`/brushflow/${id}/sweep`, null, {
      timeout: operationTimeout,
    }).then((r) => {
      if (r.data && r.data.ok === false) throw new Error(r.data.error || 'sweep failed')
      return r.data
    }),
  seeds: (id: number) =>
    http
      .get<{ seeds: BrushFlowSeed[]; total?: number; limit?: number; truncated?: boolean }>(`/brushflow/${id}/seeds`)
      .then((r) => ({
        seeds: r.data.seeds ?? [],
        total: r.data.total,
        limit: r.data.limit ?? 0,
        // 缺字段按「可能被截断」处理：单页 500 条封顶，别把一页说成全部加入历史。
        truncated: r.data.truncated ?? true,
      })),
}
