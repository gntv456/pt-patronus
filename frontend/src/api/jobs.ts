// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

import { http } from './http'

/** 定时任务运行结果（对齐后端 scheduler.Result*）。 */
export type JobResult = 'ok' | 'error' | 'skipped' | 'never'

/** 一个定时任务的可观测状态（对应后端 GET /schedule/jobs 的单行）。 */
export interface JobState {
  name: string
  spec: string
  running: boolean
  last_run?: string
  last_end?: string
  /** 最近一次执行耗时（毫秒） */
  duration_ms: number
  result: JobResult
  prev?: string
  next?: string
  /** 累计被跳过次数（进程生命周期内） */
  skips: number
  /** 需要用户注意的原因；空=正常 */
  attention?: string
}

export interface JobsResponse {
  jobs: JobState[]
  /** safe-mode 下不起调度：此时清单为空，且这里是 false */
  scheduler_running: boolean
  server_time?: string
}

const unwrap = <T>(p: Promise<{ data: T }>) => p.then((r) => r.data)

export const jobsApi = {
  list: () => unwrap(http.get<JobsResponse>('/schedule/jobs')),
}
