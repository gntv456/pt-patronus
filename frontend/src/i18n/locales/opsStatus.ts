// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

// 通知外发队列 + 定时任务运行状态的文案（独立模块，不塞进两张主翻译表）。
//
// 为什么独立：zh-CN.ts / en-US.ts 都在 scripts/check_file_length.sh 的行数棘轮上
// （只许缩不许涨）。这两块都是「随功能增长」的状态文案，放进主表会让它们持续
// 顶线、逼出无意义的压缩。做法与 key 映射约定见 locales/cameraBridge.ts。
//
// 键名沿用主表约定「页.区块.元素」：
//   notices.outbox.*  → 通知中心的外发状态条
//   schp.jobs.*       → 设置页「自动化」下的任务运行清单
export default {
  zh: {
    notices: {
      outbox: {
        pendingOne: '{n} 条通知待推送到外部渠道',
        pendingMany: '{n} 条通知待推送到外部渠道',
        pendingSince: '最早一条已等待 {t}',
        failed: '{n} 条始终发不出去',
        silenceAll: '全部静默',
        silenceHint: '暂停向外部渠道推送，站内收件箱照常记录',
        silencedUntil: '已静默至 {t}',
        silencedAll: '全部来源',
        silenceLifted: '已解除静默',
        silenceFailed: '静默设置失败',
        flushNow: '立即投递',
        flushed: '已投递 {n} 条',
        unsilence: '解除静默',
        minute: '1 分钟',
        hour: '1 小时',
        hours8: '8 小时',
        day: '1 天',
      },
    },
    schp: {
      jobs: {
        title: '定时任务运行状态',
        intro: '全部后台任务的执行情况：上次何时跑、跑了多久、有没有被跳过。',
        off: '调度器未启动（安全模式下不运行后台任务）。',
        empty: '没有注册任何定时任务。',
        colJob: '任务',
        colSpec: '频率',
        colLast: '上次执行',
        colNext: '下次执行',
        colState: '状态',
        never: '尚未执行',
        ok: '正常',
        skipped: '被跳过',
        running: '执行中',
        ranIn: '耗时 {s} 秒',
        skippedNote: '累计跳过 {n} 次',
        noNext: '未排期',
        loadFailed: '任务状态加载失败',
      },
    },
  },
  en: {
    notices: {
      outbox: {
        pendingOne: '{n} external notification is queued',
        pendingMany: '{n} external notifications are queued',
        pendingSince: 'oldest waiting {t}',
        failed: '{n} could not be delivered',
        silenceAll: 'Silence all',
        silenceHint: 'Pause external push; the in-app inbox keeps recording',
        silencedUntil: 'Silenced until {t}',
        silencedAll: 'All sources',
        silenceLifted: 'Silence lifted',
        silenceFailed: 'Could not change silence',
        flushNow: 'Deliver now',
        flushed: '{n} delivered',
        unsilence: 'Lift silence',
        minute: '1 minute',
        hour: '1 hour',
        hours8: '8 hours',
        day: '1 day',
      },
    },
    schp: {
      jobs: {
        title: 'Scheduled jobs',
        intro: 'Each background job: last run, duration, skips.',
        off: 'Scheduler is not running (safe mode runs no background jobs).',
        empty: 'No scheduled jobs are registered.',
        colJob: 'Job',
        colSpec: 'Schedule',
        colLast: 'Last run',
        colNext: 'Next run',
        colState: 'State',
        never: 'Not yet',
        ok: 'OK',
        skipped: 'Skipped',
        running: 'Running',
        ranIn: 'took {s}s',
        skippedNote: 'skipped {n} times',
        noNext: 'Not scheduled',
        loadFailed: 'Could not load job status',
      },
    },
  },
}
