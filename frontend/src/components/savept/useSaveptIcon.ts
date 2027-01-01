// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

import { ref, watch } from 'vue'

// WebKit 原生 lazy 仍可能一次排队数百个站点图标，挤占下一页脚本的请求。
// 整个卡片列表共用一个观察器，离开页面或全部加载后释放。
const pending = new Map<Element, () => void>()
let observer: IntersectionObserver | undefined

function release(node: Element) {
  if (!pending.delete(node)) return
  observer?.unobserve(node)
  if (pending.size === 0) {
    observer?.disconnect()
    observer = undefined
  }
}

export function useSaveptIcon(url: () => string | undefined) {
  const slot = ref<HTMLElement>()
  const src = ref('')
  const failed = ref(false)
  watch([slot, url], ([node, icon], _, onCleanup) => {
    src.value = ''
    failed.value = false
    if (!node || !icon) return
    if (typeof IntersectionObserver === 'undefined') {
      src.value = icon
      return
    }
    observer ??= new IntersectionObserver((entries) => {
      for (const entry of entries) {
        if (entry.isIntersecting) pending.get(entry.target)?.()
      }
    }, { rootMargin: '100px 0px' })
    pending.set(node, () => {
      release(node)
      src.value = icon
    })
    observer.observe(node)
    onCleanup(() => release(node))
  }, { flush: 'post' })

  function onError(event: Event) {
    if (event.target !== slot.value?.firstElementChild) return
    src.value = ''
    failed.value = true
  }
  return { slot, src, failed, onError }
}
