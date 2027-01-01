// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

import { ref, shallowRef } from 'vue'
import { useI18n } from 'vue-i18n'

// 下载器常用 HTTP 200 返回业务错误；切换任务时旧响应也不能覆盖新任务。
export function useTorrentList<T>(
  request: () => Promise<{ data?: T[]; ok?: boolean; error?: string }>,
) {
  const { t } = useI18n()
  const rows = shallowRef<T[]>([])
  const loading = ref(false)
  const error = ref('')
  let version = 0
  async function load() {
    const n = ++version
    loading.value = true
    error.value = ''
    rows.value = []
    try {
      const result = await request()
      if (result.ok === false || result.error)
        throw new Error(result.error || t('common.loadFailed'))
      if (n === version) rows.value = result.data ?? []
    } catch (e) {
      if (n === version)
        error.value = (e as Error)?.message || t('common.loadFailed')
    } finally {
      if (n === version) loading.value = false
    }
  }
  return { rows, loading, error, load }
}
