<!--
  SPDX-License-Identifier: AGPL-3.0-or-later
  Copyright (C) 2026 The PTPatronus Authors
-->

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { ref, computed, onBeforeMount, onUnmounted, defineAsyncComponent, watch } from 'vue'
import { siteApi } from '@/api/site'
import { useAuthStore } from '@/stores/auth'
import type { DashboardShareData } from '@/utils/dashboardImage'
import { useDashboardData, type TrendMode } from '@/composables/useDashboardData'
import { useDashboardSync } from '@/composables/useDashboardSync'
import { provideDashboardActions } from '@/composables/useDashboardActions'
import { useMobileViewport } from '@/composables/useMobileViewport'
// 导出对话框含 661 行 canvas 绘制逻辑，仅在用户点「导出图片」时需要 → 异步加载，不进首屏 chunk。
const DashboardExportDialog = defineAsyncComponent(() => import('@/components/dashboard/DashboardExportDialog.vue'))
import DashboardRealtimeCard from '@/components/dashboard/DashboardRealtimeCard.vue'
import DashboardResourceCard from '@/components/dashboard/DashboardResourceCard.vue'
import DashboardAutomationCard from '@/components/dashboard/DashboardAutomationCard.vue'
import DashboardAICard from '@/components/dashboard/DashboardAICard.vue'
import DashboardTaskCards from '@/components/dashboard/DashboardTaskCards.vue'
import DashboardActivityTimeline from '@/components/dashboard/DashboardActivityTimeline.vue'
import DashboardRingChart, { type RingSegment } from '@/components/dashboard/DashboardRingChart.vue'
import DashboardSyncCard from '@/components/dashboard/DashboardSyncCard.vue'
import DashboardTrendSection from '@/components/dashboard/DashboardTrendSection.vue'
import DashboardHealthStrip from '@/components/dashboard/DashboardHealthStrip.vue'
import DashboardWorkbench from '@/components/dashboard/DashboardWorkbench.vue'
import DashboardWidgets from '@/components/dashboard/DashboardWidgets.vue'
import EmptyState from '@/components/EmptyState.vue'
import LoadFailure from '@/components/LoadFailure.vue'
import SptIcon from '@/components/SptIcon.vue'
import { useQueryStates } from '@/composables/useUrlState'

const { overview, trendDays, trendMode, trendLoading, changeTrendDays, latestUpdatedText, loading, loadError, load, allSites } =
  useDashboardData()
const { syncing, syncTotal, syncDone, syncStats, abortSync } = useDashboardSync()
// 移动断点与站点页同口径（≤560px 收敛页头）。
const { isMobileViewport: isMobile } = useMobileViewport(560)
// 刷新按钮文案（桌面主按钮 / 移动 tooltip 共用）。
const syncProgressText = computed(() => {
  if (!syncing.value) return t('dashboard.refresh')
  if (!syncTotal.value) return t('dashboard.preparing')
  return t('dashboard.refreshing', {
    done: syncDone.value,
    total: syncTotal.value,
  })
})
const {
  loadCached, refreshConnectivity, connectedCount, healthSegments, unreadCount,
} = provideDashboardActions()

// 空库首屏：无站点且无下载器时只保留新手向导。原顺序把向导排在工作台/部件区
// 之后——新用户第一眼看到的是一排零值指标，引导卡被挤到折叠线以下。
const ready = computed(() => !loading.value && !loadError.value && !!overview.value)
const emptyHome = computed(() =>
  ready.value && !overview.value?.site_count && !overview.value?.downloader_count,
)
const showDashboard = computed(() => ready.value && !emptyHome.value)

// 区③④⑥ 组件 ref：syncStats 完成后触发刷新自动化/AI/时间线数据。
const autoCard = ref<{ refresh: () => Promise<void> } | null>(null)
const aiCard = ref<{ refresh: () => Promise<void> } | null>(null)
const taskCards = ref<{ refresh: () => Promise<void> } | null>(null)
const timelineCard = ref<{ refresh: () => Promise<void> } | null>(null)

const auth = useAuthStore()
const exportVisible = ref(false)

// 周期(7/30/90)与趋势指标写回 URL query：刷新 / 分享 / 后退可恢复（skill: deep-linking）。
const qs = useQueryStates({ days: '30', mode: 'traffic' })
const VALID_DAYS = [7, 30, 90]
const VALID_MODES: TrendMode[] = ['traffic', 'seeding', 'size', 'bonus']
// 首载前用 query 初始化内部 ref（load() 会按 trendDays 拉趋势数据）。
const initDays = Number(qs.days.value)
if (VALID_DAYS.includes(initDays)) trendDays.value = initDays as 7 | 30 | 90
if (VALID_MODES.includes(qs.mode.value as TrendMode)) trendMode.value = qs.mode.value as TrendMode
watch(trendDays, (v) => {
  if (qs.days.value !== String(v)) qs.days.value = String(v)
})
watch(trendMode, (v) => {
  if (qs.mode.value !== v) qs.mode.value = v
})
watch(
  () => qs.days.value,
  (v) => {
    const n = Number(v)
    if (VALID_DAYS.includes(n) && n !== trendDays.value) void changeTrendDays(n as 7 | 30 | 90)
  },
)
watch(
  () => qs.mode.value,
  (v) => {
    if (VALID_MODES.includes(v as TrendMode) && v !== trendMode.value) trendMode.value = v as TrendMode
  },
)

function onSyncDone() {
  void loadCached().then(() => refreshConnectivity(true))
  autoCard.value?.refresh()
  aiCard.value?.refresh()
  taskCards.value?.refresh()
  timelineCard.value?.refresh()
}

async function handleSync() {
  await syncStats(onSyncDone)
}

// 打开导出配置弹窗：首次拉站点列表(含 base_url)缓存。
async function openExport() {
  if (!allSites.value.length) {
    try {
      allSites.value = await siteApi.list()
    } catch {
      ElMessage.warning(t('dashboard.loadSitesFailed'))
    }
  }
  exportVisible.value = true
}

// 组装导出数据（全量 sites join base_url，排序/筛选交给导出配置 DashboardExportConfig）。
const exportData = computed<DashboardShareData | null>(() => {
  if (!overview.value) return null
  const bu = new Map(allSites.value.map((s) => [s.id, s.base_url]))
  return {
    username: auth.username,
    siteCount: overview.value.site_count,
    downloaderCount: overview.value.downloader_count,
    totals: {
      uploaded: overview.value.totals.uploaded,
      downloaded: overview.value.totals.downloaded,
      seeding: overview.value.totals.seeding,
      seeding_size: overview.value.totals.seeding_size,
      bonus: overview.value.totals.bonus,
    },
    sites: (overview.value.sites ?? []).map((s) => ({
      site_id: s.site_id,
      site_name: s.site_name,
      username: s.username,
      user_id: s.user_id,
      email: s.email,
      level: s.level,
      uploaded: s.uploaded,
      downloaded: s.downloaded,
      ratio: s.ratio,
      seeding: s.seeding,
      leeching: s.leeching,
      seeding_size: s.seeding_size,
      uploads: s.uploads,
      bonus: s.bonus,
      bonus_per_hour: s.bonus_per_hour,
      join_date: s.join_date,
      updated_at: s.updated_at,
      base_url: bu.get(s.site_id) || '',
    })),
  }
})

const { t } = useI18n()
async function loadDashboard() {
  await load()
  if (showDashboard.value && overview.value?.site_count) {
    void loadCached().then(() => refreshConnectivity())
  }
}
// 概览在页面之间共享，渲染前进入加载态，避免回到首页时挂载两次工作台。
onBeforeMount(loadDashboard)
// 离开仪表盘时中止逐站同步循环（下一站前退出，避免后台空转刷统计）。
onUnmounted(() => abortSync())
</script>

<template>
  <div class="dashboard">
    <!-- 移动端（≤560px）：标题+刷新/更多单行；副题/同步时间/导出/周期段全省——
         桌面页头 4 行工具在手机上占近半屏（UX 实测），周期段属趋势区就近呈现。 -->
    <div v-if="isMobile" class="page-head is-mobile-bar">
      <h2 class="page-title">{{ t('dashboard.title') }}</h2>
      <div v-if="showDashboard" class="head-actions">
        <el-dropdown trigger="click">
          <el-button text :aria-label="t('tt.moreActions')">⋯</el-button>
          <template #dropdown>
            <el-dropdown-menu>
              <el-dropdown-item
                v-for="days in [7, 30, 90] as const"
                :key="days"
                :disabled="trendLoading"
                @click="changeTrendDays(days)"
              >
                {{ t('dashboard.trendPeriod') }}
                {{ days }}{{ t('dashboard.daysUnit') }}
              </el-dropdown-item>
              <el-dropdown-item
                divided
                :disabled="!overview"
                @click="openExport"
              >
                {{ t('dashboard.exportImage') }}
              </el-dropdown-item>
            </el-dropdown-menu>
          </template>
        </el-dropdown>
        <el-tooltip
          :content="syncing ? syncProgressText : t('dashboard.refresh')"
          placement="bottom"
        >
          <el-button
            type="primary"
            :loading="syncing"
            :aria-label="t('dashboard.refresh')"
            class="mob-refresh-btn"
            @click="handleSync"
          >
            <SptIcon
              v-if="!syncing"
              name="refresh"
              :size="16"
              class="btn-ico"
              aria-hidden="true"
            />
          </el-button>
        </el-tooltip>
      </div>
    </div>
    <div v-else class="page-head">
      <div class="page-heading">
        <h2 class="page-title">{{ t('dashboard.title') }}</h2>
        <span class="page-subtitle">{{ t('dashboard.subtitle') }}</span>
      </div>
      <div v-if="showDashboard" class="head-actions">
        <span class="updated-at">{{ latestUpdatedText }}</span>
        <div class="period-control" role="group" :aria-label="t('dashboard.trendPeriod')">
          <button
            v-for="days in [7, 30, 90] as const"
            :key="days"
            type="button"
            :class="{ active: trendDays === days }"
            :aria-pressed="trendDays === days"
            :disabled="trendLoading"
            @click="changeTrendDays(days)"
          >
            {{ days }}{{ t('dashboard.daysUnit') }}
          </button>
        </div>
        <el-button :disabled="!overview" @click="openExport">
          <SptIcon name="download" :size="16" class="btn-ico" aria-hidden="true" />
          <span>{{ t('dashboard.exportImage') }}</span>
        </el-button>
        <el-button type="primary" :loading="syncing" @click="handleSync">
          <SptIcon name="refresh" :size="16" class="btn-ico" aria-hidden="true" />
          <span>{{ syncProgressText }}</span>
        </el-button>
      </div>
    </div>

    <!-- 新用户引导向导：空库时置顶展示，工作台/部件区让位（见 emptyHome） -->
    <div v-if="emptyHome" class="onboarding-wizard ops-surface">
      <div class="ob-header">
        <h2>{{ t('dashboard.welcome.title') }}</h2>
        <p>{{ t('dashboard.welcome.subtitle') }}</p>
      </div>
      <ol class="ob-steps" role="list">
        <li class="ob-step">
          <div class="ob-num" aria-hidden="true">1</div>
          <div class="ob-body">
            <h3>{{ t('dashboard.welcome.step1Title') }}</h3>
            <p>{{ t('dashboard.welcome.step1Desc') }}</p>
            <router-link to="/sites?create=1" class="el-button el-button--primary">
              {{ t('dashboard.addSite') }}
            </router-link>
          </div>
        </li>
        <li class="ob-step">
          <div class="ob-num" aria-hidden="true">2</div>
          <div class="ob-body">
            <h3>{{ t('dashboard.welcome.step2Title') }}</h3>
            <p>{{ t('dashboard.welcome.step2Desc') }}</p>
            <router-link to="/downloaders?create=1" class="el-button">
              {{ t('dashboard.addDownloader') }}
            </router-link>
          </div>
        </li>
        <li class="ob-step">
          <div class="ob-num" aria-hidden="true">3</div>
          <div class="ob-body">
            <h3>{{ t('dashboard.welcome.step3Title') }}</h3>
            <p>{{ t('dashboard.welcome.step3Desc') }}</p>
            <router-link to="/search?mode=media" class="el-button">
              {{ t('subscriptions.goSearch') }}
            </router-link>
          </div>
        </li>
      </ol>
    </div>

    <!-- 首屏骨架（W3）：overview 未就绪时用指标骨架占位（替代整页空白/转圈）。
         结构对应工作台问候条 + 三列实时卡，避免布局跳动。 -->
    <div v-if="loading" class="dash-skeleton" aria-busy="true">
      <div class="pt-skeleton sk-greet"></div>
      <div class="dash-sk-grid">
        <div v-for="i in 3" :key="i" class="ops-surface zone-card">
          <div class="pt-skeleton sk-line w40"></div>
          <div class="pt-skeleton sk-block"></div>
          <div class="pt-skeleton sk-line w60"></div>
        </div>
      </div>
    </div>

    <LoadFailure v-else-if="loadError" :title="t('dashboard.loadFailed')"
      :detail="loadError" @retry="loadDashboard" />
    <template v-else-if="showDashboard">
      <DashboardWorkbench
        :site-count="overview?.site_count"
        :downloader-count="overview?.downloader_count"
      />
      <DashboardWidgets />
      <DashboardHealthStrip />
      <DashboardSyncCard />
      <DashboardTrendSection />

      <!-- 区② 实时运维：站点健康分布 · 下载器实时速率 · 系统资源 -->
      <div class="zone zone-3col">
        <section class="ops-surface zone-card">
          <div class="zc-head">
            <h3>{{ t('dashboard.siteHealth') }}</h3>
            <p>{{ t('dashboard.connectivityDist') }}</p>
          </div>
          <DashboardRingChart
            :items="healthSegments"
            :size="116"
            :thickness="13"
            :center-value="String(connectedCount)"
            :center-label="t('dashboard.online')"
          />
          <div class="health-foot">
            {{ t('dashboard.unreadNotices') }}<b>{{ unreadCount }}</b>
          </div>
        </section>
        <section class="ops-surface zone-card"><DashboardRealtimeCard /></section>
        <section class="ops-surface zone-card"><DashboardResourceCard /></section>
      </div>

      <!-- 区②.5 任务卡片 -->
      <div class="zone">
        <section class="ops-surface zone-card">
          <DashboardTaskCards ref="taskCards" />
        </section>
      </div>

      <!-- 区③④ 自动化运行 · AI 用量与成本 -->
      <div class="zone zone-2col">
        <section class="ops-surface zone-card"><DashboardAutomationCard ref="autoCard" /></section>
        <section class="ops-surface zone-card"><DashboardAICard ref="aiCard" /></section>
      </div>

      <!-- 区⑥ 最近活动时间线 -->
      <div class="zone">
        <section class="ops-surface zone-card">
          <DashboardActivityTimeline ref="timelineCard" /></section>
      </div>

      <div v-if="!overview?.site_count" class="setup-card ops-surface">
        <EmptyState :title="t('dashboard.emptyTitle')" :description="t('dashboard.emptyDesc')">
          <router-link to="/sites"
            ><el-button>{{ t('dashboard.addSite') }}</el-button></router-link
          >
          <router-link to="/downloaders"
            ><el-button>{{ t('dashboard.addDownloader') }}</el-button></router-link
          >
        </EmptyState>
      </div>

    </template>

    <!-- 导出图片配置弹窗 -->
    <DashboardExportDialog v-if="exportVisible"
      v-model="exportVisible" :data="exportData" />
  </div>
</template>

<style scoped src="./Dashboard.css"></style>
