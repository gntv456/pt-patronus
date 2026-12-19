// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

// 工作流编辑器的键盘快捷键判定（纯函数，便于单测）。
// 审查 C1：window 级 Delete/Backspace 不能在用户编辑名称/描述/cron 时误删节点。

export type EditorShortcut =
  'save' | 'delete-node' | 'delete-edge' | 'deselect' | null

// 输入中、文本域、下拉框、可编辑区：这些地方退格属于文本编辑，不是删除节点。
const EDITABLE_SELECTOR =
  'input, textarea, select, [contenteditable]:not([contenteditable="false"])'

/** 焦点是否落在可编辑控件（或其子元素）内。 */
export function isEditableTarget(target: EventTarget | null): boolean {
  return target instanceof Element && !!target.closest(EDITABLE_SELECTOR)
}

/**
 * 把一个 keydown 事件映射成编辑器动作。
 * Ctrl/Cmd+S 在任何位置都保留（编辑中也能保存）；其余快捷键在输入控件内一律让位给文本编辑。
 */
export function resolveEditorShortcut(
  e: {
    key: string
    ctrlKey?: boolean
    metaKey?: boolean
    target: EventTarget | null
  },
  hasNodeSelection: boolean,
  hasEdgeSelection: boolean,
): EditorShortcut {
  if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 's') return 'save'
  if (isEditableTarget(e.target)) return null
  if (e.key === 'Delete' || e.key === 'Backspace') {
    if (hasNodeSelection) return 'delete-node'
    if (hasEdgeSelection) return 'delete-edge'
  }
  if (e.key === 'Escape') return 'deselect'
  return null
}
