// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

// useFileExtraOps — 文件管理扩展操作（在线编辑/压缩/解压/权限/目录大小/预览）。
// 从 useFileOps 抽出，独立 composable，避免单文件超 400 行。复用同一 fm 状态对象。
import { ElMessage, ElMessageBox } from 'element-plus'
import { i18n } from '@/i18n'
import { fileApi } from '@/api/filemanager'
import type { FileEntry } from '@/api/filemanager'
import type { useFileManager } from './useFileManager'

type FileManager = ReturnType<typeof useFileManager>

const t = (k: string) => i18n.global.t(k)

export function useFileExtraOps(fm: FileManager, refresh: () => void) {
  // ── 在线编辑 ──
  let editVersion = 0
  let editStorage: number | undefined
  function openEditFile(e: FileEntry) {
    const fs = fm.curFs.value
    if (!fs) return
    const version = ++editVersion
    editStorage = fs.id
    fm.editTarget.value = e
    fm.editContent.value = ''
    fm.editVisible.value = true
    fm.editLoading.value = true
    fileApi
      .readFile(fs.id, e.path)
      .then((c) => {
        if (version !== editVersion || !fm.editVisible.value) return
        fm.editContent.value = c
      })
      .catch((err) => {
        if (version !== editVersion || !fm.editVisible.value) return
        ElMessage.error(err.message || t('opusefileextraops.k1'))
        fm.editVisible.value = false
      })
      .finally(() => {
        if (version !== editVersion || !fm.editVisible.value) return
        fm.editLoading.value = false
      })
  }
  async function doSaveFile() {
    const fs = fm.curFs.value
    if (!fs || fs.id !== editStorage || fm.editLoading.value) return
    if (!fm.editVisible.value || !fm.editTarget.value) return
    const version = editVersion
    fm.editLoading.value = true
    try {
      await fileApi.writeFile(fs.id, fm.editTarget.value.path, fm.editContent.value)
      ElMessage.success(t('common.saved'))
      if (version === editVersion) fm.editVisible.value = false
      if (fm.curFs.value?.id === fs.id) refresh()
    } catch (e: unknown) {
      ElMessage.error((e as Error).message || t('common.saveFailed'))
    } finally {
      if (version === editVersion) fm.editLoading.value = false
    }
  }

  // ── 压缩 ──
  function openArchive(e: FileEntry) {
    fm.archiveTarget.value = e
    fm.archiveName.value = e.is_dir
      ? e.name
      : e.name.replace(/\.[^.]+$/, '') || e.name
    fm.archiveFmt.value = 'targz'
    fm.archiveVisible.value = true
  }
  async function doArchive() {
    const fs = fm.curFs.value
    if (!fs) return
    if (!fm.archiveTarget.value || !fm.archiveName.value.trim())
      return ElMessage.warning(t('opusefileextraops.k2'))
    if (fm.archiveLoading.value) return
    const base = fm.archiveName.value.trim().replace(/\.(zip|tar\.gz|tgz)$/i, '')
    if (!base || /[\\/:*?"<>|]/.test(base))
      return ElMessage.warning(t('filemanager.invalidName'))
    const ext = fm.archiveFmt.value === 'zip' ? '.zip' : '.tar.gz'
    fm.archiveLoading.value = true
    try {
      const dst = fm.path.value.replace(/\/$/, '') + '/' + base + ext
      await fileApi.archive(fs.id, fm.archiveTarget.value.path, dst)
      ElMessage.success(t('opusefileextraops.k3'))
      fm.archiveVisible.value = false
      refresh()
    } catch (e: unknown) {
      ElMessage.error((e as Error).message || t('opusefileextraops.k4'))
    } finally {
      fm.archiveLoading.value = false
    }
  }

  // ── 解压 ──
  async function doExtract(e: FileEntry) {
    const fs = fm.curFs.value
    if (!fs) return
    const dir = fm.path.value
    try {
      await ElMessageBox.confirm(
        `解压 ${e.name} 到当前目录？`,
        t('opusefileextraops.k5'),
        { type: 'info' },
      )
    } catch {
      return
    }
    try {
      if (fm.curFs.value?.id !== fs.id || fm.path.value !== dir) return
      await fileApi.extract(fs.id, e.path, dir)
      ElMessage.success(t('opusefileextraops.k6'))
      refresh()
    } catch (err: unknown) {
      ElMessage.error((err as Error).message || t('opusefileextraops.k7'))
    }
  }

  // ── 权限 ──
  function openChmod(e: FileEntry) {
    fm.chmodTarget.value = e
    fm.chmodMode.value = '755'
    fm.chmodRecursive.value = false
    fm.chmodVisible.value = true
  }
  async function doChmod() {
    const fs = fm.curFs.value
    if (!fs) return
    if (!fm.chmodTarget.value) return
    const mode = fm.chmodMode.value.trim()
    if (!/^0?[0-7]{1,3}$/.test(mode))
      return ElMessage.warning(t('opusefileextraops.k8'))
    const oct = parseInt(mode, 8)
    fm.chmodLoading.value = true
    try {
      await fileApi.chmod(
        fs.id,
        fm.chmodTarget.value.path,
        oct,
        fm.chmodRecursive.value,
      )
      ElMessage.success(t('opusefileextraops.k9'))
      fm.chmodVisible.value = false
    } catch (e: unknown) {
      ElMessage.error((e as Error).message || t('opusefileextraops.k10'))
    } finally {
      fm.chmodLoading.value = false
    }
  }

  // ── 目录大小 ──
  async function calcDirSize(e: FileEntry) {
    const fs = fm.curFs.value
    if (!fs) return
    fm.dirSizeLoading.value = { ...fm.dirSizeLoading.value, [e.path]: true }
    try {
      const r = await fileApi.dirSize(fs.id, e.path)
      fm.dirSizeMap.value = { ...fm.dirSizeMap.value, [e.path]: r.sizeStr }
    } catch (err: unknown) {
      ElMessage.error((err as Error).message || t('opusefileextraops.k11'))
    } finally {
      fm.dirSizeLoading.value = { ...fm.dirSizeLoading.value, [e.path]: false }
    }
  }

  // ── 文件预览（文本） ──
  let previewVersion = 0
  function openPreview(e: FileEntry) {
    const fs = fm.curFs.value
    if (!fs) return
    const version = ++previewVersion
    fm.previewTarget.value = e
    fm.previewContent.value = ''
    fm.previewVisible.value = true
    fm.previewLoading.value = true
    fileApi
      .readFile(fs.id, e.path)
      .then((c) => {
        if (version !== previewVersion || !fm.previewVisible.value) return
        fm.previewContent.value = c
      })
      .catch((err) => {
        if (version !== previewVersion || !fm.previewVisible.value) return
        ElMessage.error(err.message || t('opusefileextraops.k1'))
        fm.previewVisible.value = false
      })
      .finally(() => {
        if (version !== previewVersion || !fm.previewVisible.value) return
        fm.previewLoading.value = false
      })
  }

  return {
    openEditFile,
    doSaveFile,
    openArchive,
    doArchive,
    doExtract,
    openChmod,
    doChmod,
    calcDirSize,
    openPreview,
  }
}
