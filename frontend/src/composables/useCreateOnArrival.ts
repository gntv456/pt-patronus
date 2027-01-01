// SPDX-License-Identifier: AGPL-3.0-or-later
import { watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'

// 消费一次向导入口，关闭表单后刷新或后退不会再次弹出。
export function useCreateOnArrival(open: () => void) {
  const route = useRoute()
  const router = useRouter()
  const name = route.name
  watch(() => route.query.create, () => {
    if (route.name !== name) return
    if (route.query.create !== '1') return
    const { create: _create, ...query } = route.query
    if (name === 'downloaders') delete query.dl
    void router.replace({ query, hash: route.hash })
    open()
  }, { immediate: true })
}
