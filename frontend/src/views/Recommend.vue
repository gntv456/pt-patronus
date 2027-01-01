<!--
  SPDX-License-Identifier: AGPL-3.0-or-later
  Copyright (C) 2026 The PTPatronus Authors
-->

<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { useRecommendationFeed } from './useRecommendationFeed'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import {
  recommendApi,
  recommendSources,
  recommendCategories,
  type MediaInfo,
  type CalendarEpisode,
} from '@/api/recommend'
import { discoverApi } from '@/api/discover'
import EmptyState from '@/components/EmptyState.vue'
import LoadFailure from '@/components/LoadFailure.vue'
import { useLatestRequest } from '@/composables/useLatestRequest'
import SiteTorrentFindDialog from '@/components/SiteTorrentFindDialog.vue'
import { useFindOnSites } from '@/composables/useFindOnSites'

const { t } = useI18n()
const router = useRouter()

// 两种数据态：信息流（默认）+ 关键词搜索结果（原「探索」并入后共用本页）。
// items 按是否处于搜索态返回对应数组；搜索结果一次性返回，不参与分页。
const searchItems = ref<MediaInfo[]>([])
const searchMode = ref(false)


const searchRequest = useLatestRequest()
const searchLoading = searchRequest.running
const searchError = ref('')
const source = ref('')
const category = ref('movie')
const keyword = ref('')
const {
  load, loadMore, loading, loadingMore, feedItems, sourceErrors, page, hasMore,
} = useRecommendationFeed(source, category, searchMode)
const items = computed(() =>
  searchMode.value ? searchItems.value : feedItems.value,
)

// find-on-sites 弹窗（composable 封装）
const { findVisible, findLoading, findTitle, findPoster, findResults, findError, findOnSites, closeFindDialog, retryFind } =
  useFindOnSites()

function submitSearch(event: Event & Partial<KeyboardEvent>) {
  if (event.isComposing || event.keyCode === 229 || event.repeat) return
  event.preventDefault()
  void doSearch()
}

// 关键词跨源搜索（原「探索」页）：搜索态接管列表，沿用当前选中的源筛选。
async function doSearch() {
  const kw = keyword.value.trim()
  if (!kw) {
    ElMessage.warning(t('search.emptyKeyword'))
    return
  }
  closeCalendar()
  searchMode.value = true
  searchItems.value = []
  searchError.value = ''
  try {
    const items = await searchRequest.run(() => discoverApi.search(kw, 0, source.value))
    if (items) searchItems.value = items
  } catch (e: unknown) {
    searchError.value = (e as Error).message || t('search.searchFailed')
  }
}

// 清空关键词 → 退出搜索态回到信息流。
function clearSearch() {
  searchRequest.invalidate()
  searchError.value = ''
  if (searchMode.value) {
    searchMode.value = false
    searchItems.value = []
  }
}

// 顶部刷新：搜索态重搜，否则刷信息流。
function refresh() {
  if (calMode.value) void selectCalendar(calMode.value)
  else if (searchMode.value) doSearch()
  else load(true)
}

function sourceLabel(key: string) {
  if (!key) return t('cloud.all')
  if (key === 'douban') return t('search.srcDouban')
  if (key === 'cunguangji') return t('search.srcCunguangji')
  return recommendSources.find((s) => s.key === key)?.label ?? key
}

// 与搜索页 MediaResultsGrid 同款徽标：类型/来源统一中文展示。
const TYPE_LABELS = computed<Record<string, string>>(() => ({
  movie: t('search.catMovie'),
  tv: t('search.catTv'),
  music: t('search.catMusic'),
}))
function typeBadge(t: string) {
  return TYPE_LABELS.value[t] ?? ''
}
function genreText(m: MediaInfo) {
  return (m.genres?.length ?? 0) > 0 || (m.countries?.length ?? 0) > 0
}

// 寸光集↔短剧互斥联动：寸光集只产短剧、短剧只在寸光集。选其一时自动校正另一筛选，
// 避免「寸光集 + 热映电影」「豆瓣 + 短剧」这类必然空态组合。后端 CategoryCapable 亦会兜底
// 跳过不支持当前分类的源，但这里联动让选中态始终自洽。
function selectSource(k: string) {
  closeCalendar()
  clearSearch()
  source.value = k
  if (k === 'cunguangji') {
    category.value = 'duanju'
  } else if (category.value === 'duanju') {
    category.value = 'movie'
  }
  load()
}

function selectCategory(k: string) {
  closeCalendar()
  clearSearch()
  category.value = k
  if (k === 'duanju') {
    source.value = ''
  } else if (source.value === 'cunguangji') {
    source.value = ''
  }
  load()
}

// 卡片点击 → 进入媒体详情页，与搜索页影视卡片一致。
function openMediaDetail(m: MediaInfo) {
  router.push({ path: '/media-detail', query: { source: m.source, id: m.source_id } })
}

// ---- 开播日历 / 订阅日历（第三视图，与信息流/搜索并列） ----
const calMode = ref<'' | 'tv' | 'movie' | 'mine'>('')
const calendarRequest = useLatestRequest()
const calLoading = calendarRequest.running
const calendarError = ref('')
const calData = ref<Record<string, CalendarEpisode[]>>({})
const calDays = ref(14)
const calDates = computed(() => Object.keys(calData.value).sort())
function fmtDateLabel(d: string) {
  const dt = new Date(d + 'T00:00:00')
  const weekday = t('recommend.weekday.' + dt.getDay())
  return t('recommend.dateLabel', { m: dt.getMonth() + 1, d: dt.getDate(), w: weekday })
}
function closeCalendar() {
  calendarRequest.invalidate()
  calMode.value = ''
  calendarError.value = ''
  calData.value = {}
}
async function selectCalendar(mode: '' | 'tv' | 'movie' | 'mine') {
  closeCalendar()
  if (mode === '') return
  calMode.value = mode
  try {
    const data = await calendarRequest.run(() =>
      mode === 'mine' ? recommendApi.subscriptionCalendar(30) : recommendApi.calendar(mode, calDays.value))
    if (data) calData.value = data
  } catch (e: unknown) {
    calendarError.value = (e as Error).message || t('recommend.calendarLoadFailed')
  }
}
function openCalendarDetail(ep: CalendarEpisode) {
  // tmdb_id 形如 "tv:123"/"movie:456"（tmdb 命名空间下的类型前缀）；source 必须是
  // "tmdb"——把前缀当 source 传给 /media/detail 会报 unknown media source。
  const [ns, id] = ep.tmdb_id.split(':')
  if (ns && id) router.push({ path: '/media-detail', query: { source: 'tmdb', id: `${ns}:${id}` } })
}

onMounted(() => load())
onUnmounted(() => {
  searchRequest.invalidate()
  calendarRequest.invalidate()
  closeFindDialog()
})
</script>

<template>
  <div class="page" v-loading="searchLoading">
    <div class="head">
      <h2 class="title">{{ t('recommend.title') }}</h2>
      <el-button :loading="calMode ? calLoading : loading || searchLoading" @click="refresh">{{ t('common.refresh') }}</el-button>
    </div>

    <div class="filter-bar solid-card">
      <div class="filter-group">
        <button
          v-for="s in recommendSources"
          :key="s.key"
          class="filter-chip"
          :class="{ on: source === s.key }"
          :aria-pressed="source === s.key"
          @click="selectSource(s.key)"
        >
          {{ sourceLabel(s.key) }}
        </button>
      </div>
      <div class="filter-group">
        <button
          v-for="c in recommendCategories"
          :key="c.key"
          class="filter-chip"
          :class="{ on: category === c.key && !calMode }"
          :aria-pressed="category === c.key && !calMode"
          @click="selectCategory(c.key)"
        >
          {{ t('recommend.filters.' + c.key) }}
        </button>
      </div>
      <!-- 开播日历视图：剧集/电影日历 + 我的订阅日历（单集粒度） -->
      <div class="filter-group">
        <button class="filter-chip" :class="{ on: calMode === 'tv' }" :aria-pressed="calMode === 'tv'" @click="selectCalendar(calMode === 'tv' ? '' : 'tv')">
          <SptIcon name="calendar" :size="16" aria-hidden="true" /> {{ t('recommend.tvCalendar') }}
        </button>
        <button
          class="filter-chip"
          :class="{ on: calMode === 'movie' }"
          :aria-pressed="calMode === 'movie'"
          @click="selectCalendar(calMode === 'movie' ? '' : 'movie')"
        >
          <SptIcon name="calendar" :size="16" aria-hidden="true" /> {{ t('recommend.movieCalendar') }}
        </button>
        <button
          class="filter-chip"
          :class="{ on: calMode === 'mine' }"
          :aria-pressed="calMode === 'mine'"
          @click="selectCalendar(calMode === 'mine' ? '' : 'mine')"
        >
          <SptIcon name="bookmark" :size="16" aria-hidden="true" /> {{ t('recommend.myCalendar') }}
        </button>
      </div>
      <!-- 搜索框：置于分类筛选右侧，原「探索」并入。回车/点按钮触发，清空回到信息流。 -->
      <div class="search-group">
        <el-input
          v-model="keyword"
          :aria-label="t('recommend.searchPlaceholder')"
          :placeholder="t('recommend.searchPlaceholder')"
          clearable
          size="small"
          @keydown.enter="submitSearch"
          @clear="clearSearch"
        />
        <el-button size="small" type="primary" :loading="searchLoading" @click="doSearch">{{
          t('common.search')
        }}</el-button>
      </div>
    </div>

    <p v-if="loading && !items.length && !searchMode && !calMode" class="sub">{{ t('common.loading') }}</p>
    <div
      v-if="sourceErrors.length && !searchMode && !calMode"
      class="source-status"
    >
      <span role="status">
        {{ t('recommend.partialSources', { n: sourceErrors.length }) }}
      </span>
      <el-button :loading="loading" @click="refresh">
        {{ t('common.retry') }}
      </el-button>
      <details>
        <summary>{{ t('recommend.sourceDetails') }}</summary>
        <ul><li v-for="(reason, i) in sourceErrors" :key="i">{{ reason }}</li></ul>
      </details>
    </div>

    <!-- 日历视图：按日期分组的开播/上映条目 -->
    <div v-if="calMode" v-loading="calLoading" class="calendar-view">
      <LoadFailure
        v-if="calendarError" :title="t('recommend.calendarLoadFailed')"
        :detail="calendarError" @retry="refresh"
      />
      <template v-else-if="calDates.length">
        <div v-for="d in calDates" :key="d" class="cal-day card solid-card">
          <div class="cal-date">
            {{ fmtDateLabel(d) }}<span class="text-muted small">（{{ d }}）</span>
          </div>
          <div
            v-a11y-button
            v-for="(ep, i) in calData[d]"
            :key="i"
            class="cal-ep clickable"
            @click="openCalendarDetail(ep)"
          >
            <span v-if="ep.poster_url" class="cal-poster"><MediaPoster :url="ep.poster_url" kind="movie" /></span>
            <span v-if="ep.season" class="pt-chip pt-chip--info"
              >S{{ String(ep.season).padStart(2, '0') }}E{{ String(ep.episode ?? 0).padStart(2, '0') }}</span
            >
            <span class="cal-title">{{ ep.title }}</span>
            <span v-if="ep.overview" class="text-muted small cal-overview">{{ ep.overview.slice(0, 60) }}</span>
          </div>
        </div>
      </template>
      <EmptyState
        v-else-if="!calLoading"
        :title="calMode === 'mine' ? t('recommend.calEmptyMine') : t('recommend.calEmpty')"
        :description="calMode === 'mine' ? t('recommend.calEmptyMineDesc') : t('recommend.calEmptyDesc')"
      />
    </div>

    <LoadFailure v-else-if="searchError" :title="t('search.searchFailed')" :detail="searchError" @retry="doSearch" />
    <div v-else class="cards">
      <div
        v-a11y-button
        v-for="(m, i) in items"
        :key="`${m.source}:${m.source_id || i}`"
        class="rec-card solid-card clickable"
        @click="openMediaDetail(m)"
      >
        <div class="poster"><MediaPoster :url="m.poster_url" :kind="m.type === 'music' ? 'music' : 'movie'" /></div>
        <div class="info">
          <div class="t-title">{{ m.title }}</div>
          <div class="t-meta">
            <span v-if="typeBadge(m.type)" class="badge">{{ typeBadge(m.type) }}</span>
            <span class="src" :data-src="m.source">{{ sourceLabel(m.source) }}</span>
            <span v-if="m.year">· {{ m.year }}</span>
            <span v-if="m.rating">· <SptIcon name="star" :size="14" aria-hidden="true" /> {{ m.rating.toFixed(1) }}</span>
          </div>
          <!-- 类型/产地：豆瓣榜单自 card_subtitle 结构化，TMDB/寸光集自带；有则展示，与详情页一致 -->
          <div v-if="genreText(m)" class="t-tags">
            <el-tag v-for="g in (m.genres || []).slice(0, 3)" :key="g" size="small" effect="plain">{{ g }}</el-tag>
            <span v-for="cA in (m.countries || []).slice(0, 1)" :key="cA" class="t-country">{{ cA }}</span>
          </div>
          <div v-if="m.overview" class="t-overview">{{ m.overview }}</div>
          <el-button size="small" type="primary" plain class="find-btn" @click.stop="findOnSites(m)">{{
            t('recommend.findOnSites')
          }}</el-button>
        </div>
      </div>
    </div>

    <EmptyState
      v-if="!items.length && !calMode && (searchMode ? !searchLoading && !searchError : !loading && !sourceErrors.length)"
      
      :title="searchMode ? t('recommend.noSearchResults') : t('recommend.emptyFeed')"
      :description="searchMode ? t('recommend.noSearchResultsDesc') : t('recommend.emptyFeedDesc')"
    >
      <el-button v-if="searchMode" @click="clearSearch">{{ t('recommend.backToFeed') }}</el-button>
      <el-button v-else :loading="loading" @click="refresh">{{ t('common.refresh') }}</el-button>
    </EmptyState>

    <!-- 分页：加载更多（仅信息流；搜索结果一次性返回） -->
    <div v-if="items.length && !searchMode && !calMode" class="pager">
      <span class="page-info text-muted">{{ t('recommend.pageInfo', { page: page, n: items.length }) }}</span>
      <el-button v-if="hasMore" :loading="loadingMore" @click="loadMore">{{ t('recommend.loadMore') }}</el-button>
      <span v-else class="text-muted no-more">{{ t('recommend.noMore') }}</span>
    </div>

    <SiteTorrentFindDialog
      v-model="findVisible"
      :title="findTitle"
      :poster-url="findPoster"
      :loading="findLoading"
      :results="findResults"
      :error="findError"
      @retry="retryFind"
      @close="closeFindDialog"
    />
  </div>
</template>

<style scoped src="./Recommend.css"></style>
