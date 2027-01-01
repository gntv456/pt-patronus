<!--
  SPDX-License-Identifier: AGPL-3.0-or-later
  Copyright (C) 2026 The PTPatronus Authors
-->

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
/**
 * 统一搜索页：[种子 | 影视] 分段切换，共享关键词。
 *  - 种子：跨站 SSE 流式聚合 + 前端筛选排序；结果表/失败容错见 TorrentResultsTable；
 *    下载推送见 SearchPushDialog；详情抽屉见 TorrentDetailDrawer。
 *  - 影视：豆瓣/TMDB/Bangumi 元数据 + 海报卡片（MediaResultsGrid）。后端默认按 movie+tv 过滤，
 *    不含音乐。
 * 本文件仅做编排：搜索状态/请求 + 生命周期 + 顶部搜索栏，具体 UI 拆到子组件。
 */
import { ref, computed, onUnmounted, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { searchApi, type SiteSearchResult } from '@/api/search'
import { seedbrowseApi, type TorrentDetail } from '@/api/seedbrowse'
import type { MediaInfo } from '@/api/media'
import { useSearchScope } from '@/composables/useSearchScope'
import { useLatestRequest } from '@/composables/useLatestRequest'
import LoadFailure from '@/components/LoadFailure.vue'
import EmptyState from '@/components/EmptyState.vue'
import { enrichTorrent } from '@/utils/torrentMeta'
import { useSearchFilter } from '@/composables/useSearchFilter'
import { useSearchPush } from '@/composables/useSearchPush'
import { useMediaSearch } from '@/composables/useMediaSearch'
import SiteFilterDialog from '@/components/SiteFilterDialog.vue'
import TorrentResultsTable from '@/components/TorrentResultsTable.vue'
import MediaResultsGrid from '@/components/MediaResultsGrid.vue'
import SearchPushDialog from '@/components/SearchPushDialog.vue'
import TorrentDetailDrawer from '@/components/TorrentDetailDrawer.vue'

const { t } = useI18n()
const route = useRoute()
const router = useRouter()

type SearchMode = 'torrent' | 'media'
const mode = ref<SearchMode>('torrent')

const keyword = ref('')
const category = ref<'' | 'movie' | 'tv' | 'music'>('')
const results = ref<SiteSearchResult[]>([])
const loading = ref(false)
const error = ref('')
const searched = ref(false)

// 扁平表行：种子字段 + 来源站点名（跨站合并到一张表）。
const rows = computed(() =>
  results.value.flatMap((r) => (r.torrents ?? []).map((t) => ({ ...t, site_id: r.site_id, site_name: r.site_name }))),
)
// 派生筛选 meta + 前端过滤/排序 composable。
const enrichedRows = computed(() => rows.value.map((r) => enrichTorrent(r)))
const filter = useSearchFilter(enrichedRows)

// 站点筛选：空=搜全部启用站；非空=仅搜选中站点。UI/逻辑内聚在 SiteFilterDialog 组件。
const {
  hasSites, selectedSiteIds, activeSites, scopeSiteCount,
  scopePending, scopeError, loadScope,
} = useSearchScope()

// 种子跨站 SSE 流：切换关键词/重复搜索时中断上一流，避免乱序覆盖。
let torrentAbort: AbortController | null = null

function submitKeyword(e: Event & Partial<KeyboardEvent>) {
  if (e.isComposing || e.keyCode === 229 || e.repeat) return
  e.preventDefault()
  void search()
}

async function search() {
  const kw = keyword.value.trim()
  if (!kw) {
    ElMessage.warning(t('search.emptyKeyword'))
    return
  }
  if (mode.value === 'torrent') {
    torrentAbort?.abort()
    const ctrl = new AbortController()
    torrentAbort = ctrl
    loading.value = true
    error.value = ''
    results.value = []
    try {
      await loadScope()
      if (torrentAbort !== ctrl || !scopeSiteCount.value) return
      searched.value = true
      resultsTable.value?.resetShowAll()
      await searchApi.allStream(
        kw,
        category.value,
        selectedSiteIds.value,
        (r) => {
          if (torrentAbort !== ctrl) return
          results.value = [...results.value, { ...r, torrents: r.torrents ?? [] }]
        },
        ctrl.signal,
      )
    } catch (e: unknown) {
      if (torrentAbort === ctrl && (e as Error).name !== 'AbortError') {
        error.value = (e as Error).message || t('search.searchFailed')
      }
    } finally {
      if (torrentAbort === ctrl) {
        loading.value = false
        torrentAbort = null
      }
    }
    return
  }
  await mediaSearch.search(kw, year.value || 0)
}

// —— 确认下载：逻辑在 composable（解构后 ref 在模板自动解包）——
const {
  visible: pushVisible,
  row: pushRow,
  subtitle: pushSubtitle,
  downloaders: pushDownloaders,
  selectedDl,
  categories: pushCategories,
  selectedCategory,
  savePath,
  showAdvanced,
  paused,
  loading: pushLoading,
  listFailed,
  loadDownloaders,
  pushedDlName,
  start: startPush,
  confirm: confirmPush,
  gotoDownloaderTasks,
  close: closePush,
} = useSearchPush()

// —— 种子详情抽屉：抓取并解析单条种子详情页 ——
const detail = ref<TorrentDetail | null>(null)
const {
  running: detailLoading, run: readDetail, invalidate: invalidateDetail,
} = useLatestRequest()
const detailVisible = ref(false)
watch(detailVisible, (open) => {
  if (!open) invalidateDetail()
}, { flush: 'sync' })
onUnmounted(invalidateDetail)

const resultsTable = ref<InstanceType<typeof TorrentResultsTable> | null>(null)

async function openTorrentDetail(row: { site_id: number; detail_url?: string }) {
  if (!row.detail_url) {
    ElMessage.warning(t('search.noDetail'))
    return
  }
  detailVisible.value = true
  detail.value = null
  const url = row.detail_url
  try {
    const r = await readDetail(() => seedbrowseApi.detail(row.site_id, url))
    if (!r) return
    if (!r.detail) throw new Error(t('search.loadDetailFailed'))
    detail.value = r.detail
  } catch (e: unknown) {
    ElMessage.error((e as Error).message || t('search.loadDetailFailed'))
    detailVisible.value = false
  }
}

// —— 影视模式：元数据 + 海报卡片 ——
const mediaResults = ref<MediaInfo[]>([])
const year = ref<number | undefined>(undefined)

// 影视分支是普通 GET、没有流可中断，靠 useLatestRequest 保证连按回车时只有
// 最后一次请求生效（结果/报错/loading 都不被旧请求覆盖）。种子分支见上。
const mediaSearch = useMediaSearch(
  { results: mediaResults, loading, error, searched },
  t('search.searchFailed'),
)

// 卡片点击 → 进入媒体详情页，不再跳外站。
function openMediaDetail(m: MediaInfo) {
  router.push({ path: '/media-detail', query: { source: m.source, id: m.source_id } })
}

function cancelSearch() {
  torrentAbort?.abort()
  torrentAbort = null
  mediaSearch.dispose()
}
onUnmounted(cancelSearch)

// 两种检索共用 loading/error。切换时先取消旧请求，避免旧响应写入新模式。
watch(mode, (next) => {
  cancelSearch()
  loading.value = searched.value = false
  error.value = ''
  results.value = []
  mediaResults.value = []
  if (next === 'torrent') void loadScope()
}, { flush: 'sync' })

// 首次进入和同页跳转走同一条路径，先选模式，再提交关键词。
watch(
  () => [route.query.keyword, route.query.q, route.query.mode] as const,
  ([kw, q, md]) => {
    mode.value = md === 'media' ? 'media' : 'torrent'
    const next = typeof kw === 'string' && kw ? kw : typeof q === 'string' ? q : ''
    if (next.trim()) {
      keyword.value = next
      void search()
    } else if (mode.value === 'torrent') void loadScope()
  },
  { immediate: true },
)
</script>

<template>
  <div class="page">
    <div class="head">
      <h2 class="title">{{ t('search.title') }}</h2>
      <div class="head-right">
        <el-segmented
          v-model="mode"
          :options="[
            { label: t('search.modeTorrent'), value: 'torrent' },
            { label: t('search.modeMedia'), value: 'media' },
          ]"
        />
        <router-link v-if="mode === 'media'" to="/media-settings" class="src-settings-link">{{
          t('search.mediaSettingsLink')
        }}</router-link>
      </div>
    </div>

    <div class="search-bar solid-card">
      <div class="search-main">
        <el-input
          v-model="keyword"
          :placeholder="mode === 'torrent' ? t('search.torrentPlaceholder') : t('search.mediaPlaceholder')"
          :aria-label="mode === 'torrent' ? t('search.torrentPlaceholder') : t('search.mediaPlaceholder')"
          clearable
          size="large"
          @keydown.enter="submitKeyword"
        />
        <div v-if="mode === 'torrent'" class="scope-line">
          <span v-if="scopePending" role="status">{{ t('common.loading') }}</span>
          <template v-else-if="scopeSiteCount">
            <span>{{ t('search.scope', { n: scopeSiteCount }) }}</span>
            <SiteFilterDialog v-model="selectedSiteIds" :sites="activeSites"
              :title="t('search.siteFilterTitle')" />
          </template>
        </div>
      </div>
      <el-input-number
        v-if="mode === 'media'"
        v-model="year"
        :min="1900"
        :max="2099"
        :placeholder="t('search.year')"
        controls-position="right"
      />
      <el-select v-if="mode === 'torrent'" v-model="category"
        :placeholder="t('search.category')" style="width: 110px">
        <el-option :label="t('search.catAll')" value="" />
        <el-option :label="t('search.catMovie')" value="movie" />
        <el-option :label="t('search.catTv')" value="tv" />
        <el-option :label="t('search.catMusic')" value="music" />
      </el-select>
      <el-button type="primary" size="large" :loading="loading" @click="search">{{ t('search.submit') }}</el-button>
    </div>

    <LoadFailure v-if="mode === 'torrent' && scopeError"
      :title="t('dashboard.loadSitesFailed')" :detail="scopeError"
      @retry="keyword.trim() ? search() : loadScope()" />
    <LoadFailure v-else-if="error" :title="t('search.searchFailed')"
      :detail="error" @retry="search" />
    <EmptyState
      v-if="mode === 'torrent' && !scopeError && !scopePending && !scopeSiteCount"
      class="solid-card" :title="t(hasSites ? 'search.sitesDisabled' : 'search.noSitesInScope')"
    >
      <router-link v-if="hasSites" to="/sites">{{ t('search.manageSites') }}</router-link>
      <router-link v-else to="/sites?create=1">{{ t('dashboard.addSite') }}</router-link>
    </EmptyState>
    <TorrentResultsTable
      v-else-if="
        mode === 'torrent' && !scopeError && !scopePending &&
        (!error || rows.length)
      "
      ref="resultsTable"
      :filter="filter"
      :enriched-rows="enrichedRows"
      :results="results"
      :loading="loading"
      :searched="searched"
      :scope-site-count="scopeSiteCount"
      @start-push="startPush"
      @open-detail="openTorrentDetail"
      @retry="search"
    />

    <!-- 影视模式：海报卡片 -->
    <MediaResultsGrid v-else-if="mode === 'media' && !error"
      :results="mediaResults" :loading="loading"
      :searched="searched" @open="openMediaDetail" />

    <SearchPushDialog
      v-model="pushVisible"
      v-model:selected-dl="selectedDl"
      v-model:selected-category="selectedCategory"
      v-model:save-path="savePath"
      v-model:show-advanced="showAdvanced"
      v-model:paused="paused"
      :row="pushRow"
      :subtitle="pushSubtitle"
      :downloaders="pushDownloaders"
      :categories="pushCategories"
      :loading="pushLoading"
    :list-failed="listFailed"
    @retry="loadDownloaders"
      :pushed-dl-name="pushedDlName"
      @confirm="confirmPush"
      @goto-downloader-tasks="gotoDownloaderTasks"
      @close="closePush"
    />

    <TorrentDetailDrawer v-model:visible="detailVisible" :detail="detail" :loading="detailLoading" />
  </div>
</template>

<style scoped>
.page {
  display: flex;
  flex-direction: column;
  gap: var(--sp-4);
}
.head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--sp-3);
}
.head-right {
  display: flex;
  align-items: center;
  gap: var(--sp-3);
}
.src-settings-link {
  font-size: var(--fs-body);
  color: var(--pt-primary);
  text-decoration: none;
  white-space: nowrap;
}
.src-settings-link:hover {
  text-decoration: underline;
}
.title {
  margin: 4px 0;
  font-size: var(--fs-title);
  font-weight: 700;
}
.search-bar {
  display: flex;
  gap: var(--sp-3);
  padding: 14px;
  align-items: center;
}
.search-main {
  flex: 1;
  min-width: 0;
}
.scope-line {
  display: flex;
  align-items: center;
  gap: var(--sp-2);
  margin-top: 7px;
  color: var(--text-muted);
  font-size: var(--fs-xs);
}
.scope-line a {
  color: var(--pt-primary);
  text-decoration: none;
}
.scope-line a:hover {
  text-decoration: underline;
}
@media (max-width: 720px) {
  .head,
  .search-bar {
    align-items: stretch;
    flex-direction: column;
  }
  .head-right {
    justify-content: space-between;
  }
  .search-bar :deep(.el-select),
  .search-bar :deep(.el-button) {
    width: 100%;
  }
}
</style>
