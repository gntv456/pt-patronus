<!-- SPDX-License-Identifier: AGPL-3.0-or-later -->
<!-- Copyright (C) 2026 The PTPatronus Authors -->

<!--
  定时任务运行状态清单（设置页「自动化」下，只读）。
  回答的是「哪个任务没在跑、为什么没跑」——此前这个答案只存在于日志里：
  调度器跳过一轮（上一轮还没跑完）只写一行日志，用户无从查证。
  与 SchedulePanel（改两个任务的频率）是两件事，故独立成块、不做表单。
-->
<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { jobsApi, type JobState } from '@/api/jobs'
import { useRelTime } from '@/composables/useRelTime'

const { t } = useI18n()
const { relTime } = useRelTime()

const jobs = ref<JobState[]>([])
const running = ref(true)
const loading = ref(true)
const failed = ref(false)

async function load() {
  loading.value = true
  try {
    const r = await jobsApi.list()
    jobs.value = r.jobs ?? []
    running.value = r.scheduler_running
    failed.value = false
  } catch {
    // 读不到就说读不到：空清单会被读成「没有任务」。
    failed.value = true
  } finally {
    loading.value = false
  }
}

onMounted(load)

/** 有任务需要用户注意时置顶（attention 非空的排前面，其余按名称）。 */
const rows = computed(() =>
  [...jobs.value].sort((a, b) => {
    if (!!a.attention !== !!b.attention) return a.attention ? -1 : 1
    return a.name.localeCompare(b.name)
  }),
)

/** 上次执行：相对时间（具体时刻在 title 里），从未执行显示「尚未执行」。 */
function lastRun(j: JobState): string {
  if (!j.last_run) return t('schp.jobs.never')
  return relTime(j.last_run)
}

/** 下次执行：本地时刻；调度器没在跑或算不出时明说。 */
function nextRun(j: JobState): string {
  if (!running.value) return t('schp.jobs.off')
  if (!j.next) return t('schp.jobs.noNext')
  return new Date(j.next).toLocaleString()
}

function absTime(iso?: string): string {
  if (!iso) return ''
  const d = new Date(iso)
  return Number.isNaN(d.getTime()) ? '' : d.toLocaleString()
}

/** 耗时：1 秒内显示毫秒，避免「耗时 0 秒」看起来像没跑。 */
function duration(ms: number): string {
  if (ms <= 0) return ''
  if (ms < 1000) return `${Math.round(ms)} ms`
  return t('schp.jobs.ranIn', { s: (ms / 1000).toFixed(1) })
}

function stateLabel(j: JobState): string {
  if (j.running) return t('schp.jobs.running')
  if (j.result === 'never' || !j.last_run) return t('schp.jobs.never')
  if (j.result === 'error') return t('common.failed')
  if (j.result === 'skipped') return t('schp.jobs.skipped')
  return t('schp.jobs.ok')
}

/** 行的语义色 class：出错=bad、需注意/被跳过=warn、正常=ok。 */
function rowClass(j: JobState): string {
  if (j.result === 'error') return 'tone-bad'
  if (j.attention || j.result === 'skipped') return 'tone-warn'
  return 'tone-ok'
}

/**
 * 状态后面的附属信息：「· 耗时 1.2 秒 · 累计跳过 4 次」。
 * 只在对应数据存在时出现；拼好后模板里只留一个短表达式。
 */
function extraText(j: JobState): string {
  const parts: string[] = []
  if (j.duration_ms > 0) parts.push(duration(j.duration_ms))
  if (j.skips > 0) parts.push(t('schp.jobs.skippedNote', { n: j.skips }))
  return parts.map((p) => '· ' + p).join(' ')
}
</script>

<template>
  <div class="jobs card solid-card">
    <div class="jobs-head">
      <div>
        <div class="row-title">{{ t('schp.jobs.title') }}</div>
        <p class="jobs-intro">{{ t('schp.jobs.intro') }}</p>
      </div>
      <el-button :loading="loading" @click="load">
        {{ t('common.refresh') }}
      </el-button>
    </div>

    <p v-if="failed" class="jobs-note jobs-note--bad">
      {{ t('schp.jobs.loadFailed') }}
    </p>
    <p v-else-if="!running" class="jobs-note">{{ t('schp.jobs.off') }}</p>
    <p v-else-if="!rows.length" class="jobs-note">{{ t('schp.jobs.empty') }}</p>

    <div v-else class="jobs-table-wrap">
      <table class="jobs-table">
        <thead>
          <tr>
            <th>{{ t('schp.jobs.colJob') }}</th>
            <th>{{ t('schp.jobs.colSpec') }}</th>
            <th>{{ t('schp.jobs.colLast') }}</th>
            <th>{{ t('schp.jobs.colNext') }}</th>
            <th>{{ t('schp.jobs.colState') }}</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="j in rows" :key="j.name" :class="rowClass(j)">
            <td class="c-job">
              <span class="job-name">{{ j.name }}</span>
              <span v-if="j.attention" class="job-attention">
                {{ j.attention }}
              </span>
            </td>
            <td class="c-spec">
              <code>{{ j.spec }}</code>
            </td>
            <td :title="absTime(j.last_run)">{{ lastRun(j) }}</td>
            <td :title="absTime(j.next)">{{ nextRun(j) }}</td>
            <td class="c-state">
              <span class="state-dot" :class="`dot-${j.result}`" />
              {{ stateLabel(j) }}
              <span v-if="extraText(j)" class="muted">{{ extraText(j) }}</span>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
  </div>
</template>

<style scoped src="./JobStatusPanel.css"></style>
