// SPDX-License-Identifier: AGPL-3.0-or-later
import { ref, onUnmounted, type Ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { ElMessage } from 'element-plus'
import { recommendApi, type MediaInfo } from '@/api/recommend'

export function useRecommendationFeed(
  source: Ref<string>, category: Ref<string>, searchMode: Ref<boolean>,
) {
  const { t } = useI18n()
  const loading = ref(false)
  const sourceErrors = ref<string[]>([])
  const feedItems = ref<MediaInfo[]>([])
  // 分页：首页加载后用「加载更多」追加下一页。不同源每页条数不一，故用最小阈值
  // 推断是否还有下一页（单页返回不足阈值 → 视为末页）。
  const page = ref(1)
  const loadingMore = ref(false)
  const hasMore = ref(true)
  const PAGE_MIN_HINT = 8

  let generation = 0
  let abortCtrl: AbortController | null = null

  async function load(refresh = false) {
    generation++
    loadingMore.value = false
    abortCtrl?.abort()
    const ctrl = new AbortController()
    abortCtrl = ctrl
    loading.value = true
    searchMode.value = false
    page.value = 1
    hasMore.value = true
    feedItems.value = []
    sourceErrors.value = []
    try {
      await recommendApi.feedStream(
        source.value,
        category.value,
        1,
        refresh,
        (items) => {
          if (abortCtrl === ctrl) feedItems.value.push(...items)
        },
        ctrl.signal,
        (sum) => {
          // 后端每个源各 15s 超时（与 axios 全局超时同值）：某源没回来时页面只是少几行卡片，
          // 看着像「今天就这些」，所以要把「哪几个源没回来」说出来。
          if (abortCtrl === ctrl) sourceErrors.value = sum.failed ?? []
        },
      )
      if (abortCtrl === ctrl) {
        hasMore.value = feedItems.value.length >= PAGE_MIN_HINT
      }
    } catch (e: unknown) {
      // 切换筛选时 abort 上一次流，AbortError 是预期，不报错
      if (abortCtrl === ctrl && (e as Error).name !== 'AbortError') {
        sourceErrors.value = [(e as Error).message || t('recommend.loadFailed')]
        hasMore.value = false
      }
    } finally {
      if (abortCtrl === ctrl) {
        loading.value = false
        abortCtrl = null
      }
    }
  }

  async function loadMore() {
    if (loading.value || loadingMore.value || !hasMore.value) return
    const current = generation
    loadingMore.value = true
    const next = page.value + 1
    try {
      const more = await recommendApi.feed(source.value, category.value, next)
      if (current !== generation) return
      if (!more.length) {
        hasMore.value = false
      } else {
        feedItems.value.push(...more)
        page.value = next
        if (more.length < PAGE_MIN_HINT) hasMore.value = false
      }
    } catch (e: unknown) {
      if (current !== generation) return
      ElMessage.error((e as Error).message || t('recommend.loadMoreFailed'))
    } finally {
      if (current === generation) loadingMore.value = false
    }
  }

  onUnmounted(() => {
    generation++
    abortCtrl?.abort()
    abortCtrl = null
  })
  return {
    load, loadMore, loading, loadingMore, feedItems, sourceErrors,
    page, hasMore,
  }
}
