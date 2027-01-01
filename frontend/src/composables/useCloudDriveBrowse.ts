// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

import { requestError } from '@/utils/requestError'
import { ref } from 'vue'
import { i18n } from '@/i18n'
import { cloudApi, type CloudDrive, type CloudFile } from '@/api/cloud'

const t = (k: string, args = {}) => i18n.global.t(k, args)

export function useCloudDriveBrowse() {
  const showBrowse = ref(false)
  const browseDrive = ref<CloudDrive | null>(null)
  const browsePath = ref('/')
  const browseFiles = ref<CloudFile[]>([])
  const browseLoading = ref(false)
  const browseFailed = ref(false)
  const browseTarget = ref<((p: string) => void) | null>(null)
  // 请求序号：快速连续切目录时丢弃过期响应，避免旧目录列表覆盖新目录。
  let browseSeq = 0

  async function fetchBrowse() {
    if (!browseDrive.value) return
    const seq = ++browseSeq
    browseLoading.value = true
    browseFailed.value = false
    try {
      const files = await cloudApi.browse(
        browseDrive.value.id, browsePath.value,
      )
      if (seq !== browseSeq) return
      browseFiles.value = files
    } catch (reason: unknown) {
      const e = requestError(reason)
      if (seq !== browseSeq) return
      ElMessage.error(e.message || t('opuseclouddrivebrowse.k1'))
      browseFailed.value = true
      browseFiles.value = []
    } finally {
      if (seq === browseSeq) browseLoading.value = false
    }
  }

  async function openBrowse(
    d: CloudDrive, target: ((p: string) => void) | null = null,
  ) {
    browseDrive.value = d
    browseTarget.value = target
    browsePath.value = d.root_path || '/'
    showBrowse.value = true
    await fetchBrowse()
  }

  function enterDir(f: CloudFile) {
    if (!f.is_dir) return
    browsePath.value = f.path
    fetchBrowse()
  }

  function browseUp() {
    if (browsePath.value === '/') return
    const parts = browsePath.value.split('/').filter(Boolean)
    parts.pop()
    browsePath.value = '/' + parts.join('/')
    fetchBrowse()
  }

  function pickDir() {
    if (browseTarget.value) browseTarget.value(browsePath.value)
    showBrowse.value = false
  }

  const organizing = ref(false)
  async function doOrganize() {
    if (!browseDrive.value) {
      ElMessage.warning(t('cloud.pickDriveOnly'))
      return
    }
    if (organizing.value || browseLoading.value || browseFailed.value) return
    const drive = browseDrive.value
    const path = browsePath.value || '/'
    organizing.value = true
    try {
      const message = t('cloud.confirmOrganize', { drive: drive.name, path })
      const confirmed = await ElMessageBox.confirm(message, t('cloud.organize'), {
        type: 'warning', confirmButtonText: t('cloud.organize'),
        cancelButtonText: t('common.cancel'),
      }).then(() => true, () => false)
      if (!confirmed || !showBrowse.value || drive !== browseDrive.value ||
          path !== browsePath.value) return
      const r = await cloudApi.organize({
        drive_id: drive.id,
        src_dir: path,
        rename: true,
      })
      if (showBrowse.value && drive === browseDrive.value) {
        void fetchBrowse()
      }
      ElMessage.success(t('cloud.organizeDone', {
        moved: r.moved ?? r.Moved ?? 0,
        skipped: r.skipped ?? r.Skipped ?? 0,
      }))
    } catch (e) {
      ElMessage.error((e as Error).message || t('cloud.organizeFailed'))
    } finally {
      organizing.value = false
    }
  }

  return {
    organizing,
    doOrganize,
    showBrowse,
    browseDrive,
    browsePath,
    browseFiles,
    browseLoading,
    browseFailed,
    browseTarget,
    openBrowse,
    fetchBrowse,
    enterDir,
    browseUp,
    pickDir,
  }
}

export function fmtSize(n: number) {
  if (!n) return '-'
  const g = 1 << 30
  if (n >= g) return (n / g).toFixed(1) + ' GB'
  if (n >= 1 << 20) return (n / (1 << 20)).toFixed(1) + ' MB'
  return (n / (1 << 10)).toFixed(1) + ' KB'
}
