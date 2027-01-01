// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

/**
 * 搜索页和推荐页的「确认下载」共用同一套请求生命周期。
 * 行为不变：打开→加载下载器→选默认→推送→显示成功态→可跳下载器任务。
 */
import { ref, computed, watch, onScopeDispose } from 'vue'
import { ElMessage } from 'element-plus'
import { i18n } from '@/i18n'
import { useRouter } from 'vue-router'
import { downloaderApi, type Downloader } from '@/api/downloader'
import type { SiteTorrent } from '@/api/search'

// 扁平表行（Search.vue 中 SearchRow 的本地等价：种子字段 + 来源站点名）。
export type PushRow = SiteTorrent & { site_id: number; site_name: string }

// 下载器类型 → 中文标签（推送对话框下拉显示）。
const dlTypeLabel: Record<string, string> = {
  qb: 'qBittorrent',
  tr: 'Transmission',
  ut: 'uTorrent',
  dl: 'Deluge',
  ar: 'Aria2',
  rt: 'ruTorrent',
  fl: 'Flood',
}
export { dlTypeLabel }

const t = (k: string) => i18n.global.t(k)

export function useSearchPush(title?: () => string) {
  const router = useRouter()

  const visible = ref(false)
  const row = ref<PushRow | null>(null)
  const downloaders = ref<Downloader[]>([])
  const selectedDl = ref<number | null>(null)
  const categories = ref<string[]>([])
  const selectedCategory = ref('')
  const savePath = ref('')
  const showAdvanced = ref(false)
  const paused = ref(false)
  const listFailed = ref(false)
  const loading = ref(false)
  const pushedDlName = ref('')
  const pushedDlId = ref<number | null>(null)

  const subtitle = computed(() => {
    const r = row.value
    if (!r) return ''
    return [r.site_name, title ? title() : r.category].filter(Boolean).join(' · ')
  })

  // 切换下载器、关闭或重开弹窗后，旧请求不再属于当前确认单。
  let generation = 0
  function invalidate() {
    generation++
    selectedDl.value = null
    loading.value = false
  }
  watch(visible, (open) => { if (!open) invalidate() }, { flush: 'sync' })
  onScopeDispose(invalidate)

  watch(selectedDl, async (dlId, _old, onCleanup) => {
    categories.value = []
    selectedCategory.value = ''
    if (dlId == null) return
    let current = true
    onCleanup(() => { current = false })
    try {
      const r = await downloaderApi.categories(dlId)
      if (current) categories.value = r.categories ?? []
    } catch {
      // 分类读取失败仍可手填；切换时已清空旧分类。
    }
  }, { flush: 'sync' })

  async function start(r: PushRow) {
    if (!r.download_url) {
      ElMessage.warning(t('opusesearchpush.k1'))
      return
    }
    row.value = r
    visible.value = true
    selectedDl.value = null
    selectedCategory.value = ''
    savePath.value = ''
    showAdvanced.value = false
    paused.value = false
    categories.value = []
    pushedDlName.value = ''
    pushedDlId.value = null
    await loadDownloaders()
  }

  async function loadDownloaders() {
    const current = ++generation
    loading.value = true
    listFailed.value = false
    selectedDl.value = null
    downloaders.value = []
    try {
      const list = await downloaderApi.list()
      if (current !== generation) return
      downloaders.value = list
      selectedDl.value = (list.find((d) => d.is_default) ?? list[0])?.id ?? null
    } catch {
      if (current === generation) listFailed.value = true
    } finally {
      if (current === generation) loading.value = false
    }
  }

  async function confirm() {
    if (!visible.value || loading.value || pushedDlId.value != null) return
    if (!row.value?.download_url) return
    const dl = downloaders.value.find((d) => d.id === selectedDl.value)
    if (!dl) return
    const current = generation
    loading.value = true
    try {
      const r = await downloaderApi.add(dl.id, row.value.download_url, {
        category: selectedCategory.value || undefined,
        save_path: savePath.value.trim() || undefined,
        paused: paused.value || undefined,
      })
      if (current !== generation) return
      if (r.ok) {
        pushedDlName.value = dl.name || t('spd.downloader')
        pushedDlId.value = dl.id
        ElMessage.success(`${t('spd.pushedTo')} ${pushedDlName.value}`)
      } else {
        ElMessage.warning(r.error || t('opusesearchpush.k4'))
      }
    } catch (e: unknown) {
      if (current === generation) {
        ElMessage.error((e as Error).message || t('opusesearchpush.k4'))
      }
    } finally {
      if (current === generation) loading.value = false
    }
  }

  function gotoDownloaderTasks() {
    const id = pushedDlId.value
    close()
    if (id != null) {
      router.push({ name: 'downloaders', query: { dl: String(id) } })
    } else {
      router.push({ name: 'downloaders' })
    }
  }

  function close() {
    visible.value = false
    row.value = null
    pushedDlName.value = ''
    pushedDlId.value = null
    showAdvanced.value = false
  }

  return {
    visible,
    row,
    downloaders,
    selectedDl,
    categories,
    selectedCategory,
    savePath,
    showAdvanced,
    paused,
    loading,
    listFailed,
    loadDownloaders,
    pushedDlName,
    pushedDlId,
    subtitle,
    start,
    confirm,
    gotoDownloaderTasks,
    close,
  }
}
