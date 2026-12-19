// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

// 审查 C1 回归测试：删除快捷键不得劫持输入控件里的 Backspace/Delete。
import { describe, expect, it } from 'vitest'
import {
  isEditableTarget,
  resolveEditorShortcut,
  type EditorShortcut,
} from './workflowEditorKeys'

function ev(
  key: string,
  target: Element | null,
  mods: { ctrlKey?: boolean; metaKey?: boolean } = {},
) {
  return { key, target, ...mods }
}

describe('isEditableTarget（C1 输入焦点判定）', () => {
  it('input / textarea / select / contenteditable 及子元素均判定为可编辑', () => {
    document.body.innerHTML =
      '<input id="i"><textarea id="t"></textarea><select id="s"></select>' +
      '<div id="ce" contenteditable="true"><span id="ce-child">x</span></div>' +
      '<div id="plain">x</div>'
    for (const id of ['i', 't', 's', 'ce', 'ce-child']) {
      expect(isEditableTarget(document.getElementById(id)), id).toBe(true)
    }
    expect(isEditableTarget(document.getElementById('plain'))).toBe(false)
    expect(isEditableTarget(null)).toBe(false)
  })
})

describe('resolveEditorShortcut（C1 不劫持输入）', () => {
  const input = document.createElement('input')
  const div = document.createElement('div')

  it.each([
    ['Backspace', 'delete-node'],
    ['Delete', 'delete-node'],
  ] as const)('%s 在画布上删除选中节点，在输入框内不删除', (key, expected) => {
    expect(
      resolveEditorShortcut(ev(key, div), true, false),
    ).toBe<EditorShortcut>(expected)
    expect(
      resolveEditorShortcut(ev(key, input), true, false),
    ).toBe<EditorShortcut>(null)
  })

  it('边选中时同理：输入框内退格不删除边', () => {
    expect(
      resolveEditorShortcut(ev('Backspace', div), false, true),
    ).toBe<EditorShortcut>('delete-edge')
    expect(
      resolveEditorShortcut(ev('Backspace', input), false, true),
    ).toBe<EditorShortcut>(null)
  })

  it('Escape 在画布上取消选中，在输入框内不接管', () => {
    expect(
      resolveEditorShortcut(ev('Escape', div), true, false),
    ).toBe<EditorShortcut>('deselect')
    expect(
      resolveEditorShortcut(ev('Escape', input), true, false),
    ).toBe<EditorShortcut>(null)
  })

  it('Ctrl/Cmd+S 在输入框内仍可保存', () => {
    expect(
      resolveEditorShortcut(ev('s', input, { ctrlKey: true }), true, false),
    ).toBe<EditorShortcut>('save')
    expect(
      resolveEditorShortcut(ev('s', input, { metaKey: true }), true, false),
    ).toBe<EditorShortcut>('save')
  })
})
