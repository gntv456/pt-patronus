// SPDX-License-Identifier: AGPL-3.0-or-later
import { computed, ref } from 'vue'
import { siteApi, type Site } from '@/api/site'
import { i18n } from '@/i18n'

// 自动搜索和手动回车共用同一次读取。null 表示未知，[] 才是没有启用站点。
export function useSearchScope() {
  const sites = ref<Site[] | null>(null)
  const hasSites = ref(false)
  const scopeError = ref('')
  const selectedSiteIds = ref<number[]>([])
  const activeSites = computed(() => sites.value ?? [])
  const scopeSiteCount = computed(
    () => selectedSiteIds.value.length || activeSites.value.length,
  )
  const scopePending = computed(() => sites.value === null && !scopeError.value)
  let pending: Promise<void> | undefined

  function loadScope() {
    if (sites.value !== null) return Promise.resolve()
    if (pending) return pending
    scopeError.value = ''
    pending = siteApi.list()
      .then((list) => {
        hasSites.value = list.length > 0
        sites.value = list.filter((s) => s.is_active)
      })
      .catch((e: unknown) => {
        scopeError.value =
          (e as Error).message || i18n.global.t('common.loadFailed')
      })
      .finally(() => {
        pending = undefined
      })
    return pending
  }

  return {
    hasSites, activeSites, selectedSiteIds, scopeSiteCount,
    scopePending, scopeError, loadScope,
  }
}
