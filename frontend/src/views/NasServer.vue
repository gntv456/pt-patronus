<!--
  SPDX-License-Identifier: AGPL-3.0-or-later
  Copyright (C) 2026 The PTPatronus Authors
-->
<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { ref, computed, nextTick, watch } from 'vue'
import SptIcon from '@/components/SptIcon.vue'
import { useFeedback } from '@/composables/useFeedback'
import { useRoute, useRouter } from 'vue-router'
import DeviceCard from '@/components/monitor/DeviceCard.vue'
import DeviceForm from '@/components/monitor/DeviceForm.vue'
import DeviceDetail from '@/components/monitor/DeviceDetail.vue'
import RtspPlayer from '@/components/monitor/RtspPlayer.vue'
import AgentManager from '@/components/monitor/AgentManager.vue'
import NasOpsGrid from '@/components/nas/NasOpsGrid.vue'
import NasExecPanel from '@/components/nas/NasExecPanel.vue'
import NasDeployWorkspace from '@/components/nas/NasDeployWorkspace.vue'
import NasDeployDrawer from '@/components/nas/NasDeployDrawer.vue'
import NasTerminalDrawer from '@/components/nas/NasTerminalDrawer.vue'
import NasCredentialDrawer from '@/components/nas/NasCredentialDrawer.vue'
import NasConfigDrawer from '@/components/nas/NasConfigDrawer.vue'
import NasHelpDialog from '@/components/nas/NasHelpDialog.vue'
import NasAlertDrawer from '@/components/nas/NasAlertDrawer.vue'
import {
  monitorApi,
  commandRunApi,
  credentialApi,
  opsConfigApi,
  parseMetrics,
  type MonitorTarget,
  type Metrics,
  type MonitorAlert,
  type CommandRun,
} from '@/api/monitor'
import { useAuthStore } from '@/stores/auth'
import { tabs, isSSHHost, nasMoreCopy, type MonitorTab, type Workspace } from './nasServerHelpers'
import { useNasDerived } from './useNasDerived'
import { useNasCredentials } from './useNasCredentials'
import { useNasOpsConfigs } from './useNasOpsConfigs'
import { useCommandExec } from './useCommandExec'
import { useDeploy } from './useDeploy'
import { useDeviceCrud } from './useDeviceCrud'
import { useNasLoader } from './useNasLoader'
import { useNasPolling } from './useNasPolling'
import { useCreateOnArrival } from '@/composables/useCreateOnArrival'
import { useNasNav } from './useNasNav'
// 在线终端抽屉已自管理 WebSocket（useTerminal 不再需要）
const { t, locale } = useI18n()
const auth = useAuthStore()
const router = useRouter()
// 头部低频操作入口的文案按当前语言统一（审查 Medium；不新增 i18n key）。
const moreCopy = nasMoreCopy(locale.value)
const targets = ref<MonitorTarget[]>([])
const latestMap = ref<Record<number, Metrics | null>>({})
const alerts = ref<MonitorAlert[]>([])
const activeTab = ref<MonitorTab>('host')
const activeWorkspace = ref<Workspace>('asset')
// Workspace and pane belong to one navigation; never overwrite one with the other.
const route = useRoute()
const groups: Record<string, MonitorTab[]> = {
  asset: ['host', 'nas', 'camera'],
  monitor: ['http', 'tcp', 'process', 'script'],
}
function readPanel(): { workspace: Workspace; tab: MonitorTab } {
  const { ws, tab } = route.query
  const workspace = ws === 'monitor' || ws === 'execute' || ws === 'deploy'
    ? ws : 'asset'
  const choices = groups[workspace] ?? groups.asset
  return { workspace, tab: choices.find(v => v === tab) ?? choices[0] }
}
watch(readPanel, ({ workspace, tab }) => {
  activeWorkspace.value = workspace
  activeTab.value = tab
}, { immediate: true })
watch([activeWorkspace, activeTab], ([ws, tab]) => {
  const current = readPanel()
  if (ws === current.workspace && tab === current.tab) return
  const query = { ...route.query }
  if (ws === 'asset') delete query.ws
  else query.ws = ws
  if (!groups[ws] || tab === 'host') delete query.tab
  else query.tab = tab
  void router.replace({ query })
})
// 卡片列表多选 + 批量删除（把执行面板已有的「全选」推广到资产/监控卡片）。
const selectedIds = ref<number[]>([])
watch([activeWorkspace, activeTab], () => { selectedIds.value = [] })
const feedback = useFeedback()
function toggleSelect(id: number) {
  const i = selectedIds.value.indexOf(id)
  if (i >= 0) selectedIds.value.splice(i, 1)
  else selectedIds.value.push(id)
}
function toggleSelectAll() {
  const list = filtered.value
  selectedIds.value = selectedIds.value.length === list.length ? [] : list.map((x) => x.id)
}
async function batchRemove() {
  const ids = [...selectedIds.value]
  if (!ids.length) return
  const ok = await feedback.confirm({
    title: t('common.remove'),
    detail: t('nas.batchRemoveConfirm', { n: ids.length }),
    danger: true,
  })
  if (!ok) return
  try {
    await Promise.all(ids.map((id) => monitorApi.remove(id)))
    selectedIds.value = []
    feedback.toast(t('common.deleted'))
    await loadAll()
  } catch (e) {
    feedback.error((e as Error).message)
    await loadAll()
  }
}
function go(name: string) {
  router.push({ name })
}
// 工作区切换/终端/导航拆出 useNasNav
const { terminalVisible, terminalTarget, openTerminal, setWorkspace, focusExecPanel, openMonitorTab } = useNasNav(
  activeWorkspace,
  activeTab,
)
const {
  credentials,
  credentialVisible,
  credentialFormVisible,
  editingCredential,
  credentialForm,
  openCredentialCenter,
  openCredentialAdd,
  openCredentialEdit,
  credentialUsage,
  saveCredential,
  removeCredential,
} = useNasCredentials(targets, () => loadAll())

const {
  opsConfigs,
  configVisible,
  configFormVisible,
  editingConfig,
  configHistory,
  configHistoryTarget,
  configForm,
  openConfigCenter,
  openConfigAdd,
  openConfigEdit,
  saveConfig,
  removeConfig,
  showConfigHistory,
} = useNasOpsConfigs()

const helpVisible = ref(false)
const agentVisible = ref(false)

const { filtered, unreadCount, hostCount, monitorCount, configCount, activeAlertCount, sshTargets } = useNasDerived({
  targets,
  alerts,
  opsConfigs,
  activeTab,
})

const {
  scriptFileInput,
  execTargetIds,
  execCommand,
  execTimeout,
  execRunning,
  execLogs,
  commandHistory,
  commandRuns,
  selectedCommandRun,
  selectedExecTargets,
  loadCommandHistory,
  selectAllExecTargets,
  selectOnlineExecTargets,
  clearExecTargets,
  applyCommand,
  pickScriptFile,
  importScriptFile,
  showCommandRun,
  runBatchCommand,
} = useCommandExec(sshTargets, focusExecPanel)

const {
  deployVisible,
  deployConfigId,
  deployForm,
  deployProfiles,
  deployRuns,
  deploySteps,
  openDeployPanel,
  loadDeployProfile,
  saveDeployProfile,
  runDeployCommand,
  buildDeployCommand,
  buildRollbackCommand,
} = useDeploy({
  sshTargets,
  selectedExecTargets,
  opsConfigs,
  commandRuns,
  execTargetIds,
  execCommand,
  execTimeout,
  runBatchCommand,
  focusExecPanel,
  enterDeployWorkspace: () => setWorkspace('deploy'),
})

// 全量加载(设备/告警/凭据/配置/执行历史/最新指标)拆出 useNasLoader
const { error, firstLoad, alertsFailed, alertsTruncated, alertsTotal, runsTruncated, runsTotal, loadAll, retry } =
  useNasLoader({ isAdmin: auth.isAdmin, targets, alerts, credentials, opsConfigs, commandRuns, latestMap, t })

// 告警被上限截断时的提示（标题与内容同源，避免两处各算一遍）。
const cappedText = computed(() =>
  t('nas.alertsCapped', { shown: alerts.value.length, total: alertsTotal.value }),
)
// 资产/监控两组 Tab 只按工作区切换，不各自维护一份可见列表。
const visibleTabs = computed(() =>
  tabs.filter((item) => (groups[activeWorkspace.value] ?? []).includes(item.name)).map(item => ({
    ...item, label: item.name === 'nas' ? 'NAS' : t(`deviceform.type.${item.name}`),
  })),
)
const {
  formVisible,
  editing,
  formDefaultType,
  detailVisible,
  detailTarget,
  previewVisible,
  previewTarget,
  alertVisible,
  openAddAsset,
  openAddMonitorItem,
  openAdd,
  openEdit,
  onSubmit,
  onProbe,
  onRemove,
  onDetail,
  onPreview,
  onReadAlert,
  onAckAlert,
  onSilenceAlert,
  onDeleteAlert,
  onClearAlerts,
} = useDeviceCrud(auth, { activeWorkspace, activeTab, credentials, reload: loadAll, setWorkspace })

const startWithSsh = ref(false)
useCreateOnArrival(() => {
  startWithSsh.value = true
  openAddAsset()
})
watch(formVisible, visible => { if (!visible) startWithSsh.value = false })
useNasPolling(loadAll, 15000, loadCommandHistory)
</script>

<template>
  <div class="nas-page">
    <header class="np-head solid-card">
      <div class="np-title">
        <h2>{{ t('nas.title') }}</h2>
      </div>
      <div class="np-actions">
        <!-- 查看未读告警不是破坏性操作，不用 danger（审查 Medium）。 -->
        <el-button :type="alertsFailed ? 'warning' : unreadCount ? 'primary' : 'default'" @click="alertVisible = true">
          {{ t('nas.alerts') }}<span v-if="unreadCount" class="badge">{{ unreadCount }}</span>
          <!-- 读不到 / 被上限截断都要说出来：不能因为拉取失败或只取了最近 200 条就显示成「没有未读」 -->
          <span v-else-if="alertsFailed" class="badge">?</span>
          <span v-if="alertsTruncated" class="badge" :title="cappedText">
            {{ cappedText }}
          </span>
        </el-button>
        <!-- 7 个等权头部按钮收敛：仅保留「新增资产」为主 CTA，低频操作进「更多」下拉 -->
        <el-dropdown trigger="click">
          <el-button :aria-label="moreCopy.aria">{{ moreCopy.label }}<SptIcon name="chevron-down" :size="14" aria-hidden="true" /></el-button>
          <template #dropdown>
            <el-dropdown-menu>
              <el-dropdown-item @click="helpVisible = true">{{ t('nas.help') }}</el-dropdown-item>
              <el-dropdown-item v-if="auth.isAdmin" @click="openCredentialCenter">{{ t('nas.credentials') }}</el-dropdown-item>
              <el-dropdown-item v-if="auth.isAdmin" @click="openConfigCenter">{{ t('trakt.config') }}</el-dropdown-item>
              <el-dropdown-item v-if="auth.isAdmin" @click="agentVisible = true">{{ moreCopy.agent }}</el-dropdown-item>
              <el-dropdown-item @click="openAddMonitorItem()">{{ t('nas.addMonitorItem') }}</el-dropdown-item>
            </el-dropdown-menu>
          </template>
        </el-dropdown>
        <el-button type="primary" @click="openAddAsset">{{ t('nas.addAsset') }}</el-button>
      </div>
    </header>

    <div v-if="error" class="empty solid-card error-state" role="alert">
      <div class="err-text">
        <SptIcon name="alert-triangle" :size="20" aria-hidden="true" /> {{ error }}
      </div>
      <el-button size="small" @click="retry">{{ t('common.retry') }}</el-button>
    </div>

    <NasOpsGrid
      v-if="!error"
      :active-workspace="activeWorkspace"
      :host-count="hostCount"
      :monitor-count="monitorCount"
      :ssh-target-count="sshTargets.length"
      :credential-count="credentials.length"
      :config-count="configCount"
      :active-alert-count="activeAlertCount"
      @workspace="(w: string) => setWorkspace(w as Workspace)"
      @execute="focusExecPanel"
      @go="go"
      @deploy="openDeployPanel"
      @credentials="openCredentialCenter"
      @configs="openConfigCenter"
      @monitor="openMonitorTab"
      @alerts="alertVisible = true"
    />

    <NasExecPanel
      v-if="!error && activeWorkspace === 'execute'"
      :exec-target-ids="execTargetIds"
      :ssh-targets="sshTargets"
      :selected-exec-targets="selectedExecTargets"
      :selected-command-run="selectedCommandRun"
      :exec-command="execCommand"
      :exec-timeout="execTimeout"
      :exec-running="execRunning"
      :command-history="commandHistory"
      :command-runs="commandRuns"
      :runs-truncated="runsTruncated"
      :runs-total="runsTotal"
      :exec-logs="execLogs"
      :is-admin="auth.isAdmin"
      @update:exec-target-ids="execTargetIds = $event"
      @update:exec-command="execCommand = $event"
      @update:exec-timeout="execTimeout = $event"
      @select-online="selectOnlineExecTargets"
      @select-all="selectAllExecTargets"
      @clear-targets="clearExecTargets"
      @apply-command="applyCommand"
      @pick-script-file="pickScriptFile"
      @import-script-file="importScriptFile"
      @run-batch="runBatchCommand()"
      @show-command-run="showCommandRun"
      @terminal="openTerminal"
    />

    <el-tabs
      v-if="!error && (activeWorkspace === 'asset' || activeWorkspace === 'monitor')"
      v-model="activeTab"
      class="np-tabs"
    >
      <el-tab-pane v-for="tab in visibleTabs" :key="tab.name" :name="tab.name">
        <template #label>
          <span class="tab-label"
            >{{ tab.label }}
            <span class="tab-count">{{ targets.filter((t) => t.type === tab.name).length }}</span></span
          >
        </template>
        <div v-if="filtered.length > 1" class="card-batch-bar">
          <el-checkbox
            :model-value="filtered.length > 0 && selectedIds.length === filtered.length"
            :indeterminate="selectedIds.length > 0 && selectedIds.length < filtered.length"
            @change="toggleSelectAll"
            >{{ t('nas.selectAll') }}</el-checkbox
          >
          <span v-if="selectedIds.length" class="cb-count">{{ t('nas.selectedCount', { n: selectedIds.length }) }}</span>
          <el-button v-if="selectedIds.length" size="small" type="danger" plain @click="batchRemove">{{
            t('common.remove')
          }}</el-button>
        </div>
        <div v-if="filtered.length" class="card-grid">
          <div v-for="device in filtered" :key="device.id" class="card-select-item">
            <el-checkbox
              class="card-select-cb"
              :model-value="selectedIds.includes(device.id)"
              :aria-label="t('nas.selectDevice', { name: device.name })"
              @change="toggleSelect(device.id)"
            />
            <DeviceCard
              :target="device"
              :metrics="latestMap[device.id]"
              @edit="openEdit"
              @detail="onDetail"
              @probe="onProbe"
              @remove="onRemove"
              @preview="onPreview"
              @terminal="openTerminal"
            />
          </div>
        </div>
        <div v-else class="empty-state solid-card">
          <p style="margin-bottom: 8px"><SptIcon name="inbox" :size="40" aria-hidden="true" /></p>
          <p>
            {{ t('nas.emptyGroup', { type: tab.label }) }}
          </p>
          <el-button
            type="primary"
            @click="activeWorkspace === 'monitor' ? openAddMonitorItem(tab.name) : openAddAsset()"
          >
            {{ activeWorkspace === 'monitor' ? t('nas.addMonitorItemAction') : t('nas.addFirst') }}
          </el-button>
        </div>
      </el-tab-pane>
    </el-tabs>

    <NasDeployWorkspace
      v-if="!error && activeWorkspace === 'deploy'"
      :steps="deploySteps"
      :runs="deployRuns"
      @configs="openConfigCenter"
      @open-panel="openDeployPanel"
      @show-run="showCommandRun"
    />

    <DeviceForm
      v-model:visible="formVisible"
      :target="editing"
      :default-type="formDefaultType"
      :start-with-ssh="startWithSsh"
      :credentials="credentials"
      @submit="onSubmit"
    />
    <AgentManager v-model:visible="agentVisible" @changed="loadAll" />
    <DeviceDetail v-model:visible="detailVisible" :target="detailTarget" />

    <NasDeployDrawer
      :visible="deployVisible"
      :config-id="deployConfigId"
      v-model:form="deployForm"
      :profiles="deployProfiles"
      :runs="deployRuns"
      :steps="deploySteps"
      :ssh-targets="sshTargets"
      :deploy-command="buildDeployCommand()"
      @update:visible="deployVisible = $event"
      @update:config-id="deployConfigId = $event"
      @load-profile="() => loadDeployProfile(deployConfigId)"
      @save-profile="saveDeployProfile"
      @run="runDeployCommand"
    />

    <NasTerminalDrawer
      :visible="terminalVisible"
      :target="terminalTarget"
      @update:visible="terminalVisible = $event"
      @closed="terminalVisible = false"
    />

    <NasCredentialDrawer
      :drawer-visible="credentialVisible"
      :credentials="credentials"
      :form-visible="credentialFormVisible"
      :editing="editingCredential"
      v-model:form="credentialForm"
      :credential-usage="credentialUsage"
      @update:drawer-visible="credentialVisible = $event"
      @update:form-visible="credentialFormVisible = $event"
      @add="openCredentialAdd"
      @edit="openCredentialEdit"
      @remove="removeCredential"
      @save="saveCredential"
    />

    <NasConfigDrawer
      :drawer-visible="configVisible"
      :configs="opsConfigs"
      :history="configHistory"
      :history-target="configHistoryTarget"
      :form-visible="configFormVisible"
      :editing="editingConfig"
      v-model:form="configForm"
      @update:drawer-visible="configVisible = $event"
      @update:form-visible="configFormVisible = $event"
      @add="openConfigAdd"
      @edit="openConfigEdit"
      @remove="removeConfig"
      @show-history="showConfigHistory"
      @save="saveConfig"
    />

    <NasHelpDialog v-model:visible="helpVisible" />

    <el-dialog
      v-model="previewVisible"
      :title="previewTarget?.name + ' · ' + t('nas.liveView')"
      width="640px"
      destroy-on-close
    >
      <RtspPlayer v-if="previewTarget" :target="previewTarget" />
    </el-dialog>

    <NasAlertDrawer
      :visible="alertVisible"
      :alerts="alerts"
      @update:visible="alertVisible = $event"
      @read="onReadAlert"
      @ack="onAckAlert"
      @silence="onSilenceAlert"
      @del="onDeleteAlert"
      @clear="onClearAlerts"
    />
  </div>
</template>

<style scoped src="./NasServer.css"></style>
