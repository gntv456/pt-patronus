// SPDX-License-Identifier: AGPL-3.0-or-later
import { computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'

// 详情页带来的站点范围和选择器用同一个来源，清除后刷新也不会恢复旧条件。
export function useSiteScope() {
  const route = useRoute()
  const router = useRouter()
  const selectedSiteIds = computed<number[]>({
    get() {
      const raw = route.query.site_id
      const parts = Array.isArray(raw) ? raw : [raw]
      return parts.map(Number).filter(n => Number.isSafeInteger(n) && n > 0)
    },
    set(ids) {
      const query = { ...route.query }
      delete query.site_name
      if (ids.length) query.site_id = ids.map(String)
      else delete query.site_id
      void router.replace({ query, hash: route.hash })
    },
  })
  return { route, selectedSiteIds }
}
