<!--
  SPDX-License-Identifier: AGPL-3.0-or-later
  Copyright (C) 2026 The PTPatronus Authors
-->

<script setup lang="ts">
// 表单对象经 props 传入并双向编辑(宿主 ref 直改深层字段),整文件豁免。
// 工作台（天序工作台）：问候语 + 体检分 + 今日流转节点（可点选过滤今日摘要）
// + 今日待办/动态（带进度条）双栏 + 今日摘要指标 + 媒体库态势。
// 数据源：GET /dashboard/workbench 单接口聚合；60s 自动轮询。
import { requestError } from '@/utils/requestError'
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { useRouter } from 'vue-router'
import { dashboardApi, type Workbench, type WorkbenchNode } from '@/api/dashboard'
import { useAuthStore } from '@/stores/auth'
import { useI18n } from 'vue-i18n'

const { t } = useI18n()
import { fmtBytes } from '@/utils/format'
import { registerPolling } from '@/composables/usePolling'
import SptIcon from '@/components/SptIcon.vue'
import DashboardNextAction from './DashboardNextAction.vue'

defineProps<{ siteCount?: number; downloaderCount?: number }>()
const router = useRouter()
const auth = useAuthStore()

const wb = ref<Workbench | null>(null)
const loading = ref(false)
const loadError = ref('')
const activeNode = ref<string>('') // 选中的流转节点 key（空=总览）
async function load(silent = false) {
  // silent=true 供 60s 轮询复用：不再整块置 v-loading，避免阅读中途闪遮罩。
  if (!silent) loading.value = true
  loadError.value = ''
  try {
    wb.value = await dashboardApi.workbench()
  } catch (reason: unknown) {
    const e = requestError(reason)
    loadError.value = e.message || t('wb.loadFailed')
  } finally {
    if (!silent) loading.value = false
  }
}

// 统一轮询调度器：后台标签页暂停、切回补拉（原裸 setInterval 后台照跑 60s 打 API）。
// immediate 承担首载（替代原 onMounted 里的显式 load()）。
const stopPolling = registerPolling(() => void load(true), 60_000, { runOnShow: true })
onMounted(() => void load())
onUnmounted(stopPolling)

// 时段问候语不传递信息（HIG writing.md）：换成可核对的当天日期 + 星期，
// 用户名保留；不新增 i18n key，直接用 toLocaleDateString 本地格式化。
const greeting = computed(() =>
  new Date().toLocaleDateString('zh-CN', { month: 'long', day: 'numeric', weekday: 'long' }),
)

const todayInsight = computed(() => {
  if (!wb.value) return ''
  const s = wb.value.summary
  const parts: string[] = []
  if (s.uploaded_delta > 0) parts.push(t('wb.i.uploaded', { v: fmtBytes(s.uploaded_delta) }))
  if (s.downloads_done > 0) parts.push(t('wb.i.organized', { n: s.downloads_done }))
  if (s.organize_failed > 0) parts.push(t('wb.i.pending', { n: s.organize_failed }))
  if (!parts.length) return t('wb.i.quiet')
  return parts.join(' · ')
})

const scoreColor = computed(() => {
  const s = wb.value?.health_score ?? 100
  if (s >= 85) return 'var(--pt-success)'
  if (s >= 60) return 'var(--pt-warn)'
  return 'var(--pt-danger)'
})

// 结构性图标统一用单色 SptIcon（去 emoji）。
const nodeIcon: Record<string, string> = {
  site: 'globe',
  subscribe: 'bell',
  download: 'download',
  organize: 'folder',
  library: 'film',
  watch: 'play',
}
function goActiveNode() {
  const n = wb.value?.nodes?.find((x) => x.key === activeNode.value)
  if (n) goNode(n)
}

function pickNode(n: WorkbenchNode) {
  activeNode.value = activeNode.value === n.key ? '' : n.key
}

const NODE_ROUTES: Record<string, string> = {
  site: '/sites',
  subscribe: '/subscriptions',
  download: '/downloaders',
  organize: '/transfer',
  library: '/mediaserver',
  watch: '/mediaserver',
}

function goNode(n: WorkbenchNode) {
  if (NODE_ROUTES[n.key]) router.push(NODE_ROUTES[n.key])
}

const summaryRows = computed(() => {
  if (!wb.value) return []
  const s = wb.value.summary
  const all = [
    { node: 'site', label: t('wb.s.sitesActive'), value: `${s.sites_active}`, danger: false, zero: s.sites_active === 0 },
    {
      node: 'site',
      label: t('wb.s.sitesNoData'),
      value: `${s.sites_no_data}`,
      danger: s.sites_no_data > 0,
      zero: s.sites_no_data === 0,
    },
    { node: 'subscribe', label: t('wb.s.subsNew'), value: `${s.subscriptions_new}`, danger: false, zero: s.subscriptions_new === 0 },
    { node: 'subscribe', label: t('wb.s.subHits'), value: `${s.subscription_hits}`, danger: false, zero: s.subscription_hits === 0 },
    { node: 'download', label: t('wb.s.organized'), value: `${s.downloads_done}`, danger: false, zero: s.downloads_done === 0 },
    {
      node: 'organize',
      label: t('wb.s.orgFailed'),
      value: `${s.organize_failed}`,
      danger: s.organize_failed > 0,
      zero: s.organize_failed === 0,
    },
    { node: 'organize', label: t('wb.s.cloudDone'), value: `${s.cloud_tasks_done}`, danger: false, zero: s.cloud_tasks_done === 0 },
    {
      node: 'organize',
      label: t('wb.s.cloudPending'),
      value: `${s.cloud_tasks_pending}`,
      danger: s.cloud_tasks_pending > 10,
      zero: s.cloud_tasks_pending === 0,
    },
    { node: 'organize', label: t('wb.s.strm'), value: `${s.strm_generated}`, danger: false, zero: s.strm_generated === 0 },
    { node: 'watch', label: t('wb.s.played'), value: `${s.played_today}`, danger: false, zero: s.played_today === 0 },
    {
      node: 'site',
      label: t('wb.s.upToday'),
      value: fmtBytes(Math.max(0, s.uploaded_delta)),
      danger: false,
      zero: s.uploaded_delta <= 0,
    },
    {
      node: 'site',
      label: t('wb.s.dlToday'),
      value: fmtBytes(Math.max(0, s.downloaded_delta)),
      danger: false,
      zero: s.downloaded_delta <= 0,
    },
  ]
  return activeNode.value ? all.filter((r) => r.node === activeNode.value) : all
})

// 今日摘要按流转节点分 3 组：站点 / 订阅 / 下载整理（download+organize+watch）。
// 选中某个流转节点时只留对应那一组，和 wb-flow 的点选过滤保持一致；
// 组内 danger 行（无数据站点/整理失败等）排在最前，0 值由模板加 .zero 弱化。
const summaryGroups = computed(() => {
  const rows = summaryRows.value
  const groups = [
    { key: 'site', title: t('sites.title'), nodes: ['site'] },
    { key: 'subscribe', title: t('subscriptions.title'), nodes: ['subscribe'] },
    {
      key: 'download',
      title: `${t('downloaders.title')} / ${t('transfer.title')}`,
      nodes: ['download', 'organize', 'watch'],
    },
  ]
  return groups
    .map((g) => ({
      key: g.key,
      title: g.title,
      rows: rows
        .filter((r) => g.nodes.includes(r.node))
        .sort((a, b) => Number(!!b.danger) - Number(!!a.danger)),
    }))
    .filter((g) => g.rows.length)
})

function timeAgo(iso: string): string {
  const diff = Date.now() - new Date(iso).getTime()
  if (diff < 60_000) return t('wb.ago.now')
  if (diff < 3_600_000) return t('wb.ago.min', { n: Math.floor(diff / 60_000) })
  if (diff < 86_400_000) return t('wb.ago.hour', { n: Math.floor(diff / 3_600_000) })
  return new Date(iso).toLocaleDateString('zh-CN')
}
</script>

<template>
  <section class="workbench solid-card" :aria-busy="loading">
    <el-skeleton v-if="loading && !wb" :rows="6" animated class="wb-skeleton" />
    <!-- 读取失败必须可见（原实现 loadError 只赋值不渲染）：接口挂了会落到
         wb=null 的「暂无待办/去添加媒体服务器」空态，用户会把故障当清零、
         误去重配媒体服务器。 -->
    <template v-else>
    <el-alert
      v-if="loadError"
      class="wb-incomplete"
      type="error"
      :closable="false"
      show-icon
      :title="loadError"
    >
      <el-button size="small" @click="load()">
        {{ t('common.retry') }}
      </el-button>
    </el-alert>
    <!-- 数据不完整：后端某些区块读失败时会跳过对应待办与扣分，不提示就会让人
         把「看不见」当成「没问题」。 -->
    <el-alert
      v-if="wb?.errors?.length"
      class="wb-incomplete"
      type="warning"
      :closable="false"
      show-icon
      :title="t('wb.incomplete')"
    >
      <div v-for="e in wb.errors" :key="e" class="wb-incomplete-line">{{ e }}</div>
    </el-alert>
    <!-- 顶栏：问候 + 体检分 -->
    <div class="wb-top">
      <div class="wb-hello">
        <h3>{{ greeting }}，{{ auth.username || t('wb.friend') }}</h3>
        <p class="wb-insight">{{ todayInsight }}</p>
        <!-- 今日上传/下载双大数（对齐 iOS 仪表盘头卡；零值也展示——「今天的流量」
             本身是用户每日关心的两个数字，空态文案替代不了） -->
        <div class="wb-today">
          <div class="wb-today-cell up">
            <SptIcon name="upload" :size="14" aria-hidden="true" />
            <span>{{ t('wb.todayUp') }}</span>
            <b>{{ fmtBytes(wb?.summary?.uploaded_delta ?? 0) }}</b>
          </div>
          <div class="wb-today-cell down">
            <SptIcon name="download" :size="14" aria-hidden="true" />
            <span>{{ t('wb.todayDown') }}</span>
            <b>{{ fmtBytes(wb?.summary?.downloaded_delta ?? 0) }}</b>
          </div>
        </div>
      </div>
      <button
        type="button"
        class="wb-score"
        :title="t('wb.scoreTip')"
        :aria-label="t('wb.scoreTip')"
        @click="router.push({ name: 'settings', query: { section: 'maintain' } })"
      >
        <svg viewBox="0 0 36 36" class="score-ring">
          <circle cx="18" cy="18" r="15.5" fill="none" stroke="var(--divider)" stroke-width="4" />
          <circle
            cx="18"
            cy="18"
            r="15.5"
            fill="none"
            :stroke="scoreColor"
            stroke-width="4"
            stroke-linecap="round"
            :stroke-dasharray="`${((wb?.health_score ?? 100) / 100) * 97.4} 97.4`"
            transform="rotate(-90 18 18)"
          />
          <text x="18" y="21.5" text-anchor="middle" class="score-num">{{ wb?.health_score ?? '--' }}</text>
        </svg>
        <span class="score-label">{{ t('wb.score') }}</span>
      </button>
    </div>

    <!-- 今日流转：真实流水线的签名元素——单击筛选摘要、双击直达；紧跟问候语建立层级 -->
    <div class="wb-flow" v-if="wb?.nodes?.length">
      <div class="wb-flow-head">
        <span class="wb-flow-label">{{ t('wb.flow') }}</span>
        <span class="wb-flow-hint">单击筛选摘要 · 双击前往</span>
      </div>
      <div class="wb-flow-nodes">
        <template v-for="(n, i) in wb.nodes" :key="n.key">
          <button
            type="button"
            class="wb-node"
            :class="{ active: activeNode === n.key }"
            :title="t('wb.nodeTip', { hint: n.hint, count: n.count, label: n.label })"
            @click="pickNode(n)"
            @dblclick="goNode(n)"
          >
            <SptIcon :name="nodeIcon[n.key] ?? 'activity'" :size="18" class="wb-node-ico" aria-hidden="true" />
            <span class="wb-node-name">{{ n.label }}</span>
            <span class="wb-node-count">{{ n.count }}</span>
          </button>
          <SptIcon v-if="i < wb.nodes.length - 1" name="chevron-right" :size="16" class="wb-flow-arrow" aria-hidden="true" />
        </template>
        <button v-if="activeNode" type="button" class="wb-node overview" @click="activeNode = ''">{{ t('wb.overview') }}</button>
        <button v-if="activeNode" type="button" class="wb-node go" @click="goActiveNode">
          <SptIcon name="arrow-right" :size="16" aria-hidden="true" /> 前往
        </button>
      </div>
    </div>

    <!-- 下一最佳行动：按数据派生的中段引导（可关闭，三步走完自动消失） -->
    <DashboardNextAction
      :wb="wb" :site-count="siteCount" :downloader-count="downloaderCount"
    />


    <!-- 待办 / 动态 -->
    <div class="wb-mid">
      <div class="wb-todos">
        <div class="wb-sec-title">{{ t('wb.todos') }}</div>
        <div v-if="!wb?.todos?.length" class="wb-empty">{{ t('wb.noTodos') }}</div>
        <button
          v-for="(t, i) in wb?.todos ?? []"
          :key="i"
          class="wb-todo"
          :class="`lv-${t.level}`"
          @click="t.link && router.push(t.link)"
        >
          <span class="todo-title">{{ t.title }}</span>
          <span v-if="t.detail" class="todo-detail">{{ t.detail }}</span>
        </button>
      </div>
      <div class="wb-events" role="list">
        <div class="wb-sec-title">{{ t('wb.events') }}</div>
        <div v-if="!wb?.events?.length" class="wb-empty" role="status">{{ t('wb.noEvents') }}</div>
        <div
          v-for="(e, i) in wb?.events ?? []"
          :key="i"
          class="wb-event"
          role="listitem"
          :class="`lv-${e.level}`"
        >
          <div class="event-line">
            <span class="event-title">{{ e.title }}</span>
            <span class="event-time">{{ timeAgo(e.created_at) }}</span>
          </div>
          <el-progress
            v-if="e.progress != null"
            :percentage="e.progress"
            :stroke-width="6"
            :show-text="false"
            :status="e.progress >= 100 ? 'success' : undefined"
          />
        </div>
      </div>
    </div>

    <!-- 今日摘要 + 媒体库态势 -->
    <div class="wb-bottom">
      <div class="wb-summary">
        <div class="wb-sec-title">
          {{ t('wb.summary')
          }}<template v-if="activeNode"> · {{ wb?.nodes.find((n) => n.key === activeNode)?.label }}</template>
        </div>
        <!-- 今日摘要按站点 / 订阅 / 下载整理分 3 组：异常值置顶并保留 danger 语义色，
             零值弱化（.stat-value.zero），12 个数字砖不再同权抢焦点。 -->
        <div class="wb-summary-groups">
          <div v-for="g in summaryGroups" :key="g.key" class="wb-summary-group">
            <div class="wb-summary-group-title">{{ g.title }}</div>
            <div class="wb-summary-grid">
              <div v-for="(r, i) in g.rows" :key="i" class="wb-stat">
                <span class="stat-value" :class="{ danger: r.danger, zero: r.zero && !r.danger }">{{ r.value }}</span>
                <span class="stat-label">{{ r.label }}</span>
              </div>
            </div>
          </div>
        </div>
      </div>
      <div class="wb-library">
        <div class="wb-sec-title">{{ t('wb.library') }}</div>
        <template v-if="wb?.media_library?.configured">
          <div v-for="s in wb.media_library.servers" :key="s.server_id" class="wb-lib-row">
            <span class="lib-name">{{ s.server_name }}</span>
            <span class="lib-counts"><SptIcon name="film" :size="14" aria-hidden="true" /> {{ t('wb.libCounts', { m: s.movies, s: s.series }) }}</span>
            <span class="lib-time">{{ timeAgo(s.synced_at) }}</span>
          </div>
        </template>
        <!-- 读不到配置 ≠ 没配置：这里若落到下面的「去添加」引导，用户会重复新建一遍 -->
        <div v-else-if="wb?.media_library?.error" class="wb-empty wb-lib-error">
          {{ wb.media_library.error }}
        </div>
        <div v-else class="wb-empty">
          {{ t('wb.noLibrary') }}
          <router-link to="/mediaserver">{{ t('wb.goAdd') }}</router-link>
        </div>
      </div>
    </div>
    </template>
  </section>
</template>

<style scoped src="./DashboardWorkbench.css"></style>
