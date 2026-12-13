// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

// 搜索页的影视分支（TMDB/豆瓣元数据检索）：请求 + 竞态守卫。
//
// 从 Search.vue 抽出：那个文件只做编排，而这段逻辑自带一套守卫，内聚成单元更清楚。
//
// 守卫为什么必须有：种子分支走 SSE 流，可以用 AbortController 掐断上一条；影视分支
// 是普通 GET，没有流可中断。连按回车时旧请求可能晚于新请求返回——覆盖结果、挂上
// 报错、或关掉新请求的 loading。此前同一个 search() 里种子分支防了、影视分支没防。
//
// 状态由调用方持有并传入：loading / error / searched 在搜索页是种子与影视两个分支
// 共用的（模板只认一份），这里不另起一份。
import { type Ref } from 'vue'
import { mediaApi, type MediaInfo } from '@/api/media'
import { useLatestRequest } from '@/composables/useLatestRequest'

interface MediaSearchState {
  results: Ref<MediaInfo[]>
  loading: Ref<boolean>
  error: Ref<string>
  /** 是否搜过至少一次：区分「还没搜」与「搜了没有」。 */
  searched: Ref<boolean>
}

export function useMediaSearch(state: MediaSearchState, fallbackError: string) {
  const latest = useLatestRequest()

  /** 按关键词与年份检索。被更新的调用取代的那次不产生任何可见效果。 */
  async function search(keyword: string, year: number): Promise<void> {
    state.loading.value = true
    state.error.value = ''
    try {
      const r = await latest.run(() => mediaApi.search(keyword, year))
      if (r === undefined) return // 被更新的搜索取代：loading 由新请求接管
      state.loading.value = false
      state.results.value = r
      state.searched.value = true
    } catch (e: unknown) {
      // 只会接到最新请求的失败：run 已吞掉过期请求的错误。
      state.loading.value = false
      state.error.value = (e as Error).message || fallbackError
    }
  }

  /** 离开页面：在途请求的结果与错误都不再应用。 */
  function dispose() {
    latest.invalidate()
  }

  return { search, dispose }
}
