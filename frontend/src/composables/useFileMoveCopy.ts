// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

import { ElMessage, ElMessageBox } from 'element-plus'
import { i18n } from '@/i18n'
import { fileApi, targetReadFailedNotice } from '@/api/filemanager'
import type { FileEntry } from '@/api/filemanager'
import type { useFileManager } from './useFileManager'

export function useFileMoveCopy(fm: ReturnType<typeof useFileManager>) {
  const refresh = fm.refresh
  const t = (k: string) => i18n.global.t(k)
  function openMoveCopy(mode: 'move' | 'copy', sources: FileEntry[]) {
    fm.moveCopyMode.value = mode
    fm.moveCopySources.value = sources
    fm.moveCopyPath.value = fm.path.value
    fm.moveCopyVisible.value = true
    refreshMoveCopy()
  }
  async function refreshMoveCopy() {
    if (!fm.curFs.value) return
    const id = fm.curFs.value.id
    const dst = fm.moveCopyPath.value
    const current = () =>
      fm.curFs.value?.id === id && fm.moveCopyPath.value === dst
    fm.moveCopyLoading.value = true
    fm.moveCopyEntries.value = []
    try {
      const all = await fileApi.files(id, dst)
      if (current()) fm.moveCopyEntries.value = all.filter((e) => e.is_dir)
    } catch (e) {
      if (current())
        ElMessage.error((e as Error).message || t('common.loadFailed'))
    } finally {
      if (current()) fm.moveCopyLoading.value = false
    }
  }
  function moveCopyEnter(e: FileEntry) {
    fm.moveCopyPath.value = e.path
    refreshMoveCopy()
  }
  function moveCopyUp() {
    const parts = fm.moveCopyPath.value
      .replace(/\/$/, '')
      .split('/')
      .filter(Boolean)
    parts.pop()
    fm.moveCopyPath.value = '/' + parts.join('/')
    if (fm.moveCopyPath.value !== '/') fm.moveCopyPath.value += '/'
    refreshMoveCopy()
  }
  async function doMoveCopy() {
    if (
      !fm.curFs.value ||
      !fm.moveCopySources.value.length ||
      fm.submitting.value
    )
      return
    fm.submitting.value = true
    try {
      await submitMoveCopy(
        fm.curFs.value.id,
        fm.moveCopyPath.value,
        fm.moveCopyMode.value,
        fm.moveCopySources.value,
      )
    } finally {
      fm.submitting.value = false
    }
  }
  async function submitMoveCopy(
    id: number,
    dst: string,
    mode: 'move' | 'copy',
    sources: FileEntry[],
  ) {
    const current = () =>
      fm.moveCopyVisible.value &&
      fm.curFs.value?.id === id &&
      fm.moveCopyPath.value === dst &&
      fm.moveCopyMode.value === mode &&
      fm.moveCopySources.value === sources
    // 目标目录同名覆盖确认：先取目标已有文件名，源 basename 命中则弹确认（后端静默覆盖会丢数据）。
    // 列目录失败不再当「预检通过」：读不到目标就等于无法确认同名，交给用户决定。
    try {
      const targetEntries = await fileApi.files(id, dst)
      if (!current()) return
      const existing = new Set(targetEntries.map((e) => e.name))
      const conflicts = sources.filter((s) => existing.has(s.name))
      if (conflicts.length) {
        const key = mode === 'move' ? 'opusefileops.k12' : 'opusefileops.k13'
        const verb = t(key)
        try {
          await ElMessageBox.confirm(
            `目标存在同名 ${conflicts.length} 项（如「${conflicts[0].name}」），` +
              `${verb}将覆盖，是否继续？`,
            t('opusefileops.k4'),
            { type: 'warning' },
          )
        } catch {
          return // 用户取消覆盖
        }
      }
    } catch {
      // 读不到目标 ≠ 没有同名项（后端 move/copy 是同名静默覆盖）：这份不确定要交给用户决定，
      // 从前这里当作「预检通过」直接放行，用户毫不知情就把同名文件盖掉了。
      if (!current()) return
      const n = targetReadFailedNotice(mode, sources.length)
      const go = await ElMessageBox.confirm(n.body, n.title, {
        type: 'warning',
      }).catch(() => false)
      if (!go) return
    }
    if (!current()) return
    const fn = mode === 'move' ? fileApi.move : fileApi.copy
    const verb = mode === 'move' ? '移动' : '复制'
    let ok = 0
    for (const e of sources) {
      try {
        await fn(id, e.path, dst)
        ok++
      } catch (err) {
        ElMessage.error(`「${e.name}」${verb}失败：${(err as Error).message}`)
      }
    }
    if (ok > 0) {
      ElMessage.success(`已${verb} ${ok} 项`)
      if (current()) fm.moveCopyVisible.value = false
      if (fm.curFs.value?.id === id) await refresh()
    } else {
      ElMessage.error(`选中项全部${verb}失败`)
    }
  }

  return {
    openMoveCopy,
    refreshMoveCopy,
    moveCopyEnter,
    moveCopyUp,
    doMoveCopy,
  }
}
