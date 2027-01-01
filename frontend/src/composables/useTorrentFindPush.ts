// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

import { useSearchPush } from '@/composables/useSearchPush'
import type { FindRow } from '@/components/SiteTorrentFindDialog.vue'
import { safeUrl } from '@/utils/safeUrl'

// 推荐页没有直链时允许打开站点详情，其余逻辑与跨站搜索共用。
export function useTorrentFindPush(title: () => string) {
  const push = useSearchPush(title)
  async function start(row: FindRow) {
    const detail = safeUrl(row.detail_url)
    if (!row.download_url && detail) {
      window.open(detail, '_blank', 'noopener')
      return
    }
    await push.start(row)
  }
  return { ...push, start }
}
