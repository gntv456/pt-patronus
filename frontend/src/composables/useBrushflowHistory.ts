// SPDX-License-Identifier: AGPL-3.0-or-later
import { ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useLatestRequest } from '@/composables/useLatestRequest'
import { requestError } from '@/utils/requestError'
import {
  brushflowApi, type BrushFlowTask, type BrushFlowSeed,
} from '@/api/brushflow'

export function useBrushflowHistory() {
  const { t } = useI18n()
  const showSeeds = ref(false)
  const seeds = ref<BrushFlowSeed[]>([])
  // 种子历史单页 500 条封顶：被截断时说出来，否则更早加入的种子在界面上凭空消失。
  const seedWindow = ref<{
    shown: number; total?: number; truncated: boolean
  }>({
    shown: 0,
    total: undefined,
    truncated: false,
  })
  const { running: seedsLoading, run: readSeeds } = useLatestRequest()
  const seedsError = ref('')
  const historyTaskId = ref(0)
  const seedsTask = ref('')

  async function openSeeds(task: BrushFlowTask) {
    seedsTask.value = task.name
    historyTaskId.value = task.id
    showSeeds.value = true
    await loadSeeds()
  }

  async function loadSeeds() {
    seeds.value = []
    seedsError.value = ''
    seedWindow.value = { shown: 0, total: undefined, truncated: false }
    try {
      const page = await readSeeds(() =>
        brushflowApi.seeds(historyTaskId.value))
      if (!page) return
      seeds.value = page.seeds
      seedWindow.value = {
        shown: page.seeds.length, total: page.total, truncated: page.truncated,
      }
    } catch (reason: unknown) {
      const e = requestError(reason)
      seedsError.value = e.userMessage || e.message || t('common.loadFailed')
    }
  }

  return {
    showSeeds, seeds, seedWindow, seedsLoading, seedsError,
    seedsTask, openSeeds, loadSeeds,
  }
}
