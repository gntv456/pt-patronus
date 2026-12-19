<!--
  SPDX-License-Identifier: AGPL-3.0-or-later
  Copyright (C) 2026 The PTPatronus Authors
-->

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { useWs } from '@/composables/useWs'
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import type { Site, SiteConnectivityStatus } from '@/api/site'
import type { SiteStatItem } from '@/api/dashboard'
import { dashboardApi } from '@/api/dashboard'
import SiteMatrixTable from './SiteMatrixTable.vue'
import SiteMobileCards from './SiteMobileCards.vue'
import { useMobileViewport } from '@/composables/useMobileViewport'
import SiteMatrixHistoryDialog from './SiteMatrixHistoryDialog.vue'
import {
  useSiteMatrixData,
  type MatrixFilter,
  type MatrixLayout,
} from '@/composables/useSiteMatrixData'
import { useInactiveSiteVisit } from '@/composables/useInactiveSiteVisit'
import { alertBox } from '@/utils/alertBox'

const props = withDefaults(
  defineProps<{
    sites: Site[]
    connectivity: Record<number, SiteConnectivityStatus>
    connectivityLoading?: boolean
    cookieAlerts?: readonly string[]
    loadingSites?: boolean
    testingSiteId?: number | null
    checkiningSiteId?: number | null
    canDelete?: boolean
  }>(),
  {
    connectivityLoading: false,
    cookieAlerts: () => [],
    loadingSites: false,
    testingSiteId: null,
    checkiningSiteId: null,
    canDelete: false,
  },
)

const emit = defineEmits<{
  create: []
  edit: [site: Site]
  remove: [site: Site]
  batchRemove: [sites: Site[]]
  test: [site: Site]
  checkin: [site: Site]
  detail: [site: Site]
}>()

const route = useRoute()
const panelRef = ref<HTMLElement | null>(null)
const panelWidth = ref(0)
const matrixLayout = computed<MatrixLayout>(() => {
  // 手机宽度用卡片列表（SiteMobileCards）替换表格：表格在 <560px 只能露几列
  // 还要横向滚动，一屏几乎全是框架元素（UX 实测：390px 下数据区不足 1/3）。
  if (isMobileViewport.value) return 'mobile'
  if (panelWidth.value >= 1450) return 'wide'
  if (panelWidth.value >= 1050) return 'balanced'
  return 'compact'
})
let resizeObserver: ResizeObserver | null = null

const { isMobileViewport } = useMobileViewport(560)

// 移动工具条的筛选下拉项与当前档位图标（chips 收敛成一行图标钮）。
const filterOptions = computed(() => [
  { value: 'all' as MatrixFilter, label: t('sh.all') },
  { value: 'issues' as MatrixFilter, label: t('som.issues') },
  { value: 'connected' as MatrixFilter, label: t('som.connected') },
  { value: 'disabled' as MatrixFilter, label: t('som.disabled') },
])
const filterIcon = computed(() => {
  if (matrixFilter.value === 'all') return 'sites'
  if (matrixFilter.value === 'connected') return 'shield'
  return 'alert'
})
const { t } = useI18n()
const {
  siteQuery,
  matrixFilter,
  sortKey,
  sortDir,
  currentPage,
  pageSize,
  historyVisible,
  historyLoading,
  historySiteName,
  history,
  selectedSites,
  rows,
  siteBaseUrl,
  siteConfig,
  allRows,
  inactiveSiteCount,
  siteHasIssue,
  onSortChange,
  matrixRows,
  pagedRows,
  pageRange,
  reload,
  syncAll,
  syncOne,
  viewHistory,
  matrixRowClassName,
  handleSelectionChange,
  syncing,
  loadError,
  refreshing,
} = useSiteMatrixData(props)

const rangeInfo = computed(() => ({
  shown: pageRange.value,
  matched: matrixRows.value.length,
  total: allRows.value.length,
}))

// W4：全站同步进度改吃 WS task-progress 实时帧（后端逐站推送）；未连接 WS 时回退
// 到本地静态总量提示。顶栏 TaskIndicator 与此处同源。
const { taskProgress } = useWs()
const liveSyncText = computed(() => {
  const p = taskProgress.value['site-sync']
  if (!p) return ''
  return `（${p.done}/${p.total}）`
})

const { visitInactiveSites } = useInactiveSiteVisit(
  computed(() =>
    allRows.value
      .map((row) => ({ row, site: siteConfig(row.site_id) }))
      .filter(({ row, site }) => {
        if (!site?.is_active) return false
        if (!/^https?:\/\//i.test(site.base_url)) return false
        const t0 = new Date(row.last_access_at).getTime()
        const cut = Date.now() - 30 * 24 * 60 * 60 * 1000
        return Number.isFinite(t0) && t0 > 0 && t0 < cut
      }),
  ),
  // 每访问完一个站点就重新抓取其统计（「最近访问」由站点侧记录，需同步才能取回新值），
  // 否则矩阵里该站的最后访问时间要等用户手动刷新才会更新。
  ({ row, site }) => {
    if (!site) return
    void refreshSiteStat(site.id, row.site_name)
  },
)

function showConnectivityReason(row: SiteStatItem) {
  const status = props.connectivity[row.site_id]
  if (!status || status.status === 'connected') return
  const title =
    status.status === 'disabled'
      ? t('som.disabledTitle', { name: row.site_name })
      : t('som.offlineTitle', { name: row.site_name })
  const site = siteConfig(row.site_id)
  const detail = status.error || t('som.noErrDetail')
  const url = site?.base_url ? t('som.siteUrl', { url: site.base_url }) : ''
  alertBox(detail + url, title, {
    type: status.status === 'disabled' ? 'warning' : 'error',
    confirmButtonText: t('som.gotIt'),
  })
}

function openDetail(row: SiteStatItem) {
  const site = siteConfig(row.site_id)
  if (!site) {
    ElMessage.warning(t('som.noSiteCfg'))
    return
  }
  emit('detail', site)
}

function handleRowCommand(command: string, row: SiteStatItem) {
  if (command === 'refresh') {
    void syncOne(row)
    return
  }
  if (command === 'history') {
    void viewHistory(row)
    return
  }
  const site = siteConfig(row.site_id)
  if (!site) {
    ElMessage.warning(t('som.noSiteCfg'))
    return
  }
  if (command === 'detail') emit('detail', site)
  else if (command === 'checkin') emit('checkin', site)
  else if (command === 'test') emit('test', site)
  else if (command === 'edit') emit('edit', site)
  else if (command === 'remove') emit('remove', site)
}

function routeFilter(value: unknown): MatrixFilter {
  const v = String(value) as MatrixFilter
  const ok = ['issues', 'connected', 'disabled'].includes(v)
  return ok ? v : 'all'
}

// 静默刷新单个站点统计：只更新 rows，不弹成功提示（访问流程中逐站调用，提示会刷屏）。
async function refreshSiteStat(siteId: number, siteName: string) {
  refreshing.value.add(siteId)
  try {
    rows.value = (await dashboardApi.syncOne(siteId)).sites ?? []
  } catch {
    // 访问后的统计回捞失败不打断流程，用户仍可手动「刷新统计」。
  } finally {
    refreshing.value.delete(siteId)
  }
}

watch(
  () => route.query.matrix,
  (value) => {
    matrixFilter.value = routeFilter(value)
  },
  { immediate: true },
)
watch([siteQuery, matrixFilter, sortKey, sortDir, pageSize], () => {
  currentPage.value = 1
})
watch(
  () => matrixRows.value.length,
  (length) => {
    const maxPage = Math.max(1, Math.ceil(length / pageSize.value))
    currentPage.value = Math.min(currentPage.value, maxPage)
  },
)

onMounted(() => {
  void reload()
  const panel = panelRef.value
  if (!panel) return
  panelWidth.value = panel.clientWidth
  resizeObserver = new ResizeObserver(([entry]) => {
    panelWidth.value = Math.round(entry.contentRect.width)
  })
  resizeObserver.observe(panel)
})
onBeforeUnmount(() => {
  resizeObserver?.disconnect()
})

defineExpose({ reload, inactiveSiteCount, visitInactiveSites })
</script>

<template>
  <section
    ref="panelRef"
    class="operations-matrix solid-card"
    :class="{ 'is-mobile': matrixLayout === 'mobile' }"
  >
    <!-- 移动端单行工具条（卡片版）：标题/计数省（页面已有「站点」标题，计数看卡片
         同步行）；筛选收 dropdown、同步/批量删除并成图标钮——桌面版工具条整块
         在手机上占约 1/3 屏（UX 实测反馈：卡片上方仍太占空间）。 -->
    <div v-if="matrixLayout === 'mobile'" class="matrix-head is-mobile-bar">
      <el-input v-model="siteQuery"
        clearable
        :placeholder="t('som.searchPh')"
        class="matrix-search"
        size="small"
      />
      <el-dropdown trigger="click" @command="matrixFilter = $event">
        <button
          type="button"
          class="mob-filter-btn"
          :aria-label="t('som.filterAria')"
        >
          <GlassIcon :name="filterIcon" :size="14" />
        </button>
        <template #dropdown>
          <el-dropdown-menu>
            <el-dropdown-item v-for="opt in filterOptions"
              :key="opt.value"
              :command="opt.value"
              :class="{ active: matrixFilter === opt.value }"
            >{{ opt.label }}</el-dropdown-item>
          </el-dropdown-menu>
        </template>
      </el-dropdown>
      <el-tooltip :content="t('som.syncAll') + (liveSyncText || '')"
        placement="bottom"
      >
        <el-button
          size="small"
          :loading="syncing"
          class="mob-sync-btn"
          @click="syncAll"
        >
          <GlassIcon name="refresh" :size="14" />
        </el-button>
      </el-tooltip>
    </div>
    <div v-else class="matrix-head">
      <div>
        <h3>{{ t('som.title') }}</h3>
        <p>{{ t('som.rangeInfo', rangeInfo) }}</p>
      </div>
      <div class="matrix-tools">
        <el-input v-model="siteQuery" clearable class="matrix-search"
          :placeholder="t('som.searchPh')" />
        <div class="matrix-filter" role="group"
          :aria-label="t('som.filterAria')">
          <button v-for="opt in filterOptions" :key="opt.value"
            type="button" :class="{ active: matrixFilter === opt.value }"
            :aria-pressed="matrixFilter === opt.value"
            @click="matrixFilter = opt.value">
            {{ opt.label }}
          </button>
        </div>
        <el-button size="small" :loading="syncing" @click="syncAll">
          {{ t('som.syncAll') }}
          <span v-if="liveSyncText" class="sync-progress">
            {{ liveSyncText }}
          </span>
        </el-button>
        <el-button v-if="canDelete" size="small" type="danger" plain
          :disabled="!selectedSites.length"
          @click="emit('batchRemove', selectedSites)">
          {{ t('som.batchDelete') }}
          {{ selectedSites.length ? `(${selectedSites.length})` : '' }}
        </el-button>
      </div>
    </div>

    <div v-if="loadError" class="matrix-error">
      <span>{{ loadError }}</span>
      <button type="button" @click="reload">{{ t('common.retry') }}</button>
    </div>

    <SiteMobileCards v-if="matrixLayout === 'mobile'"
      :data="matrixRows"
      :connectivity="connectivity"
      :connectivity-loading="connectivityLoading"
      :cookie-alerts="cookieAlerts"
      :can-delete="canDelete"
      :refreshing="refreshing"
      :testing-site-id="testingSiteId"
      :checkining-site-id="checkiningSiteId"
      :site-base-url="siteBaseUrl"
      :site-config="siteConfig"
      @detail="openDetail"
      @refresh="(r) => void syncOne(r)"
      @history="viewHistory"
      @command="handleRowCommand"
      @reason="showConnectivityReason"
      @create="emit('create')"
    />

    <SiteMatrixTable v-else
      :data="pagedRows"
      :layout="matrixLayout"
      :connectivity="connectivity"
      :connectivity-loading="connectivityLoading"
      :cookie-alerts="cookieAlerts"
      :can-delete="canDelete"
      :refreshing="refreshing"
      :testing-site-id="testingSiteId"
      :checkining-site-id="checkiningSiteId"
      :site-base-url="siteBaseUrl"
      :site-config="siteConfig"
      :row-class-name="matrixRowClassName"
      @sort-change="onSortChange"
      @selection-change="handleSelectionChange"
      @detail="openDetail"
      @history="viewHistory"
      @command="handleRowCommand"
      @reason="showConnectivityReason"
      @create="emit('create')"
    />

    <div v-if="matrixLayout !== 'mobile' && matrixRows.length > 8"
      class="matrix-pagination"
    >
      <el-pagination v-model:current-page="currentPage"
        v-model:page-size="pageSize"
        :page-sizes="[8, 15, 30]"
        :total="matrixRows.length"
        layout="total, sizes, prev, pager, next"
        background
      />
    </div>

    <SiteMatrixHistoryDialog :visible="historyVisible"
      :site-name="historySiteName"
      :loading="historyLoading"
      :history="history"
      @update:visible="historyVisible = $event"
    />
  </section>
</template>

<style scoped src="./siteOperationsMatrix.css"></style>
