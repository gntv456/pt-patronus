// SPDX-License-Identifier: AGPL-3.0-or-later
import { nextTick, onBeforeUnmount, onMounted, ref } from 'vue'
import { monitorApi, type MonitorTarget } from '@/api/monitor'
import { isSSHHost } from '@/views/nasServerHelpers'

// 同一套目标筛选与恢复路径，避免把本机或 Agent 当作 SSH 主机自动连接。
export function useOpsHosts(onReady: () => void) {
  const sshTargets = ref<MonitorTarget[]>([])
  const selectedTarget = ref(0)
  const hostState = ref<'loading' | 'failed' | 'empty' | 'ready'>('loading')
  let disposed = false
  onBeforeUnmount(() => { disposed = true })

  async function loadTargets() {
    hostState.value = 'loading'
    try {
      sshTargets.value = (await monitorApi.list()).filter(isSSHHost)
    } catch {
      hostState.value = 'failed'
      return
    }
    const first = sshTargets.value[0]
    if (!first) {
      hostState.value = 'empty'
      return
    }
    selectedTarget.value = first.id
    hostState.value = 'ready'
    await nextTick()
    if (!disposed) onReady()
  }
  onMounted(loadTargets)
  return { sshTargets, selectedTarget, hostState, loadTargets }
}
