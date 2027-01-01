// SPDX-License-Identifier: AGPL-3.0-or-later
import { watch, type Ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import type { Downloader } from '@/api/downloader'

// 列表读取失败时保留目标，重试成功后再消费；不默认打开其它下载器。
export function useTaskOnArrival(
  list: Ref<Downloader[]>, loading: Ref<boolean>, error: Ref<string>,
  open: (dl: Downloader) => void,
) {
  const route = useRoute()
  const router = useRouter()
  const { t } = useI18n()
  watch([() => route.query.dl, loading], ([id, pending]) => {
    if (
      route.name !== 'downloaders' || id === undefined || pending || error.value
    ) return
    const { dl: _dl, ...query } = route.query
    void router.replace({ query, hash: route.hash })
    const match = list.value.find(item => String(item.id) === id)
    if (match) open(match)
    else ElMessage.warning(t('downloaders.missing'))
  })
}
