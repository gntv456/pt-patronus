// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

// @vue-flow/controls 的缩放/适配/交互锁定按钮没有可访问名（上游组件把 svg 直接塞进
// button，无 aria-label、无 title、无文字）。实测 Playwright 全界面审查在
// /workflow-editor 上稳定报 4 个 unnamed button，读屏只念「按钮」。
//
// 上游 ControlProps 只暴露 showZoom / showFitView / showInteractive / position，
// 没有透传 aria 的入口，因此这里在挂载后按 DOM 顺序给按钮补名。
// 顺序由上游模板固定：zoom-in → zoom-out → fit-view → interactive。
//
// HIG accessibility.md › Vision：控件必须向辅助技术暴露用途。
import { onBeforeUnmount, onMounted, type Ref } from 'vue'

const SELECTOR = '.vue-flow__controls-button'

export function useFlowControlsA11y(
  container: Ref<HTMLElement | null>,
  labels: () => string[],
) {
  let observer: MutationObserver | null = null

  function apply() {
    const root = container.value
    if (!root) return
    const buttons = Array.from(
      root.querySelectorAll<HTMLButtonElement>(SELECTOR),
    )
    const names = labels()
    buttons.forEach((btn, i) => {
      const name = names[i]
      if (!name) return
      if (btn.getAttribute('aria-label') !== name)
        btn.setAttribute('aria-label', name)
      // title 同时服务鼠标用户（HIG offering-help.md：悬停提示说明控件用途）
      if (btn.getAttribute('title') !== name) btn.setAttribute('title', name)
    })
  }

  onMounted(() => {
    apply()
    const root = container.value
    if (!root) return
    // 控件按钮由 Vue Flow 在画布就绪后渲染，可能晚于本组合式函数挂载
    observer = new MutationObserver(() => apply())
    observer.observe(root, { childList: true, subtree: true })
  })

  onBeforeUnmount(() => {
    observer?.disconnect()
    observer = null
  })

  return { apply }
}
