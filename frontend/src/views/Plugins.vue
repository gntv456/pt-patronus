<!--
  SPDX-License-Identifier: AGPL-3.0-or-later
  Copyright (C) 2026 The PTPatronus Authors
-->

<script setup lang="ts">
import { computed, nextTick, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { useQueryState } from '@/composables/useUrlState'
import { useFeedback } from '@/composables/useFeedback'
import { Checked, Delete, Document, MoreFilled, Refresh, Search, Setting } from '@element-plus/icons-vue'
import { pluginApi, type PluginInfo } from '@/api/plugin'
import PluginConfigDialog from './PluginConfigDialog.vue'
import PluginActionDialog from './PluginActionDialog.vue'
import PluginAuditDialog from './PluginAuditDialog.vue'
import PluginLogsDialog from './PluginLogsDialog.vue'
import PluginMarketSection from './PluginMarketSection.vue'
import PluginTrustDialog from './PluginTrustDialog.vue'
import PluginRow from './PluginRow.vue'
import EmptyState from '@/components/EmptyState.vue'
import { usePlugins } from './usePlugins'
import { usePluginTrust } from './usePluginTrust'
import { runtimeState, runtimeType, runtimeLabel, confirmPermissions, scheduleNotConfigured } from './pluginsHelpers'
import { useAdminTabs } from '@/composables/useAdminTabs'

type PluginViewContribution = NonNullable<NonNullable<PluginInfo['contributes']>['views']>[number]

const router = useRouter()
const { t } = useI18n()
// 插件市场的读侧是 GET /plugins/market（RequireAdmin）：非管理员不给这个 Tab，
// 也就不会一点就吃 403、把市场区画成空白。
const { canSeeTab } = useAdminTabs(['market'])
const feedback = useFeedback()
// Tab / 筛选 / 搜索写回 URL query，刷新与分享可恢复。
const tabQuery = useQueryState('tab', 'installed')
const filterQuery = useQueryState('filter', 'all')
const searchQuery = useQueryState('q', '')

const {
  plugins,
  logs,
  loading,
  logsLoading,
  filter,
  logPlugin,
  activeTab,
  marketSources,
  marketSourceVisible,
  marketSourceDraft,
  marketSourceOfficial,
  market,
  marketLoading,
  marketError,
  installing,
  logsVisible,
  configVisible,
  configTarget,
  configForm,
  configExpanded,
  savingConfig,
  actionVisible,
  actionSpec,
  actionInputForm,
  actionInputText,
  actionOutput,
  actionRunning,
  auditVisible,
  auditTarget,
  auditLogs,
  auditLogsNotice,
  auditReleases,
  auditLoading,
  rollbacking,
  marketCategory,
  marketCharts,
  favoritePlugins,
  marketView,
  toggleFavorite,
  instancesVisible,
  instancePluginId,
  instances,
  singleInstance,
  openInstances,
  createInstance,
  toggleInstance,
  removeInstance,
  moveInstance,
  pluginSearch,
  marketSearch,
  filteredPlugins,
  enabledCount,
  actionHasSchema,
  marketCategories,
  filteredMarketPlugins,
  configTitledGroups,
  configUntitledFields,
  load,
  loadLogs,
  openLogs,
  openAudit,
  triggerRollback,
  loadMarket,
  openMarketSource,
  addMarketSourceRow,
  removeMarketSourceRow,
  restoreOfficialSource,
  saveMarketSources,
  installMarketPlugin,
  reloadPlugin,
  uninstallPlugin,
  togglePlugin,
  openConfig,
  saveConfig,
  configChanged,
  resetConfig,
  openAction,
  handleOpenPluginView,
  runAction,
} = usePlugins({
  openPluginView: (p: PluginInfo, view: PluginViewContribution) => {
    router.push({ name: 'plugin-view', params: { pluginId: p.id, viewId: view.id }, query: { tab: tabQuery.value } })
  },
})

const {
  trustVisible,
  trustLoading,
  trustSaving,
  trustOfficialKey,
  trustKeysText,
  trustAllowUnsigned,
  openTrust,
  saveTrust,
} = usePluginTrust()

watch(
  tabQuery,
  (v) => {
    if (v === 'market' && !canSeeTab('market')) return
    if (v === 'installed' || v === 'market') activeTab.value = v
  },
  { immediate: true },
)
watch(activeTab, (v) => {
  if (v !== tabQuery.value) tabQuery.value = v
})
watch(
  filterQuery,
  (v) => {
    if (v === 'all' || v === 'enabled' || v === 'available') filter.value = v as 'all' | 'enabled' | 'available'
  },
  { immediate: true },
)
watch(filter, (v) => {
  if (v !== filterQuery.value) filterQuery.value = v
})
watch(
  searchQuery,
  (v) => {
    if (v !== pluginSearch.value) pluginSearch.value = v
  },
  { immediate: true },
)
watch(pluginSearch, (v) => {
  if (v !== searchQuery.value) searchQuery.value = v
})

// 自定义 tablist 补方向键导航（对照 OpsCenter.stepTab，审查 Medium）。
const pluginTabs = computed<Array<'installed' | 'market'>>(() =>
  canSeeTab('market') ? ['installed', 'market'] : ['installed'],
)
function stepTab(dir: -1 | 1) {
  const tabs = pluginTabs.value
  const i = Math.max(0, tabs.indexOf(activeTab.value as 'installed' | 'market'))
  const next = tabs[(i + dir + tabs.length) % tabs.length]
  activeTab.value = next
  void nextTick(() => {
    document.querySelector<HTMLButtonElement>('.nav-tab[data-key=' + next + ']')?.focus()
  })
}

// 批量启停：进入批量模式后统一勾选与操作，避免逐个确认 / 逐个刷新。
// 选择框只在批量模式（或行 hover）下出现，平时不占每一行的位置。
const batchMode = ref(false)
const selectedIds = ref<string[]>([])
const selectedPlugins = computed(() => plugins.value.filter((p) => selectedIds.value.includes(p.id)))
const allSelected = computed(
  () => filteredPlugins.value.length > 0 && filteredPlugins.value.every((p) => selectedIds.value.includes(p.id)),
)
function toggleSelect(id: string) {
  const i = selectedIds.value.indexOf(id)
  if (i >= 0) selectedIds.value.splice(i, 1)
  else selectedIds.value.push(id)
}
function exitBatch() {
  batchMode.value = false
  selectedIds.value = []
}
function onRowMenu(p: PluginInfo, cmd: 'reload' | 'audit' | 'uninstall') {
  if (cmd === 'reload') reloadPlugin(p)
  else if (cmd === 'audit') openAudit(p)
  else uninstallPlugin(p)
}
function toggleSelectAll() {
  selectedIds.value = allSelected.value ? [] : filteredPlugins.value.map((p) => p.id)
}
async function batchToggle(enabled: boolean) {
  const targets = selectedPlugins.value.filter((p) => p.can_enable && p.enabled !== enabled)
  if (!targets.length) {
    feedback.toast(t('subscriptions.batch.selectFirst'), 'warning')
    return
  }
  const perms = Array.from(new Set(targets.flatMap((p) => p.permissions || [])))
  if (enabled) {
    if (!(await confirmPermissions(t('common.enabled'), perms))) return
  } else {
    const ok = await feedback.confirm({
      title: t('common.confirm'),
      detail: t('subscriptions.batch.selected', { n: targets.length }) + '，' + t('common.disabled'),
      danger: true,
    })
    if (!ok) return
  }
  try {
    for (const p of targets) {
      if (enabled) await pluginApi.enable(p.id, p.permissions || [])
      else await pluginApi.disable(p.id)
    }
    await load()
    feedback.toast(t('common.actionOk'))
  } catch (e: unknown) {
    feedback.error((e as Error).message || t('common.actionFailed'))
  } finally {
    exitBatch()
  }
}
</script>

<template>
  <div class="page plugins-page">
    <div class="head">
      <nav class="nav-tabs" role="tablist" :aria-label="t('plugins.tabInstalled')">
        <button
          type="button"
          role="tab"
          :aria-selected="activeTab === 'installed'"
          :tabindex="activeTab === 'installed' ? 0 : -1"
          data-key="installed"
          class="nav-tab"
          :class="{ active: activeTab === 'installed' }"
          @click="activeTab = 'installed'"
          @keydown.left.prevent="stepTab(-1)"
          @keydown.right.prevent="stepTab(1)"
        >
          {{ t('plugins.tabInstalled') }} <span class="nav-count">{{ plugins.length }}</span>
        </button>
        <button
          v-if="canSeeTab('market')"
          type="button"
          role="tab"
          :aria-selected="activeTab === 'market'"
          :tabindex="activeTab === 'market' ? 0 : -1"
          data-key="market"
          class="nav-tab"
          :class="{ active: activeTab === 'market' }"
          @click="activeTab = 'market'"
          @keydown.left.prevent="stepTab(-1)"
          @keydown.right.prevent="stepTab(1)"
        >
          {{ t('plugins.tabMarket') }}
        </button>
      </nav>
      <div class="head-actions" :class="{ 'market-actions': activeTab === 'market' }">
        <template v-if="activeTab === 'installed'">
          <el-input
            v-model="pluginSearch"
            :placeholder="t('plugins.searchPh')"
            :prefix-icon="Search"
            size="small"
            clearable
            class="head-search"
          />
          <el-select v-model="filter" size="small" class="head-filter">
            <el-option :label="t('cloud.all')" value="all" />
            <el-option :label="t('plugins.fEnabled')" value="enabled" />
            <el-option :label="t('plugins.fAvailable')" value="available" />
          </el-select>
          <el-button :icon="Document" size="small" @click="openLogs">{{ t('plugins.logs') }}</el-button>
          <el-button :icon="Setting" size="small" @click="openTrust">{{ t('plugins.trust') }}</el-button>
          <el-button
            v-if="plugins.length && !batchMode"
            :icon="Checked"
            size="small"
            @click="batchMode = true"
          >
            {{ t('plu.row.selectAll') }}
          </el-button>
        </template>
        <template v-else>
          <el-input
            v-model="marketSearch"
            :aria-label="t('plugins.searchMarketPh')"
            :placeholder="t('plugins.searchMarketPh')"
            :prefix-icon="Search"
            size="small"
            clearable
            class="head-search"
          />
          <el-button :icon="Setting" size="small" @click="openMarketSource">{{ t('plugins.repo') }}</el-button>
          <el-button :icon="Refresh" size="small" :loading="marketLoading" @click="loadMarket">{{
            t('plugins.refreshMarket')
          }}</el-button>
        </template>
        <el-button v-if="activeTab !== 'market'" :icon="Refresh" size="small" :loading="loading" @click="load">{{
          t('common.refresh')
        }}</el-button>
      </div>
    </div>

<div
      v-if="activeTab === 'installed' && batchMode"
      class="list-tools"
      role="region"
      :aria-label="t('subscriptions.batch.button')"
    >
      <el-checkbox
        :model-value="allSelected"
        :indeterminate="selectedIds.length > 0 && !allSelected"
        @change="toggleSelectAll"
        >{{ t('subscriptions.batch.selectAll') }}</el-checkbox
      >
      <span class="batch-count">
        {{ t('subscriptions.batch.selected', { n: selectedIds.length }) }}
      </span>
      <el-button size="small" type="primary" plain @click="batchToggle(true)">
        {{ t('common.enabled') }}
      </el-button>
      <el-button size="small" plain @click="batchToggle(false)">{{ t('common.disabled') }}</el-button>
      <el-button size="small" text @click="exitBatch">{{ t('subscriptions.batch.exit') }}</el-button>
    </div>

    <div
      v-if="activeTab === 'installed'"
      v-loading="loading"
      class="plugin-list solid-card"
      role="list"
      :aria-label="t('plugins.tabInstalled')"
    >
      <template v-if="filteredPlugins.length">
        <PluginRow
          v-for="p in filteredPlugins"
          :key="p.id"
          :plugin="p"
          :selected="selectedIds.includes(p.id)"
          :batch-mode="batchMode"
          @toggle-select="toggleSelect(p.id)"
          @toggle="togglePlugin(p)"
          @config="openConfig(p)"
          @action="openAction(p, $event)"
          @view="handleOpenPluginView(p, $event)"
          @menu="onRowMenu(p, $event)"
        />
      </template>
      <EmptyState
        v-else
        :title="t('plu.row.emptyTitle')"
        :description="pluginSearch || filter !== 'all' ? t('plu.row.emptyFiltered') : t('plu.row.emptyHint')"
      />
    </div>

    <PluginMarketSection
      v-if="activeTab === 'market'"
      :market="market"
      :loading="marketLoading"
      :market-error="marketError"
      :installing="installing"
      :market-sources="marketSources"
      :market-source-visible="marketSourceVisible"
      :market-source-draft="marketSourceDraft"
      :market-source-official="marketSourceOfficial"
      :market-category="marketCategory"
      :market-categories="marketCategories"
      :filtered-market-plugins="filteredMarketPlugins"
      :market-view="marketView"
      :market-charts="marketCharts"
      :favorite-plugins="favoritePlugins"
      :instances-visible="instancesVisible"
      :instance-plugin-id="instancePluginId"
      :instances="instances"
      :single-instance="singleInstance"
      @refresh="loadMarket"
      @install="installMarketPlugin"
      @open-source="openMarketSource"
      @update:market-source-visible="marketSourceVisible = $event"
      @update:market-source-draft="marketSourceDraft = $event"
      @update:market-category="marketCategory = $event"
      @add-source-row="addMarketSourceRow"
      @remove-source-row="removeMarketSourceRow"
      @restore-official="restoreOfficialSource"
      @save-sources="saveMarketSources"
      @update:market-view="marketView = $event"
      @toggle-favorite="toggleFavorite"
      @open-instances="openInstances"
      @update:instances-visible="instancesVisible = $event"
      @create-instance="createInstance"
      @toggle-instance="toggleInstance"
      @remove-instance="removeInstance"
      @move-instance="moveInstance"
    />

<PluginTrustDialog
      :visible="trustVisible"
      :loading="trustLoading"
      :saving="trustSaving"
      :official-key="trustOfficialKey"
      :keys-text="trustKeysText"
      :allow-unsigned="trustAllowUnsigned"
      @update:visible="trustVisible = $event"
      @update:keys-text="trustKeysText = $event"
      @update:allow-unsigned="trustAllowUnsigned = $event"
      @save="saveTrust"
    />

    <PluginLogsDialog
      :visible="logsVisible"
      :plugins="plugins"
      :logs="logs"
      :log-plugin="logPlugin"
      :loading="logsLoading"
      @update:visible="logsVisible = $event"
      @update:log-plugin="logPlugin = $event"
      @refresh="loadLogs"
    />

    <PluginAuditDialog
      :visible="auditVisible"
      :target="auditTarget"
      :logs="auditLogs"
      :releases="auditReleases"
      :loading="auditLoading"
      :rollbacking="rollbacking"
      :notice="auditLogsNotice"
      @update:visible="auditVisible = $event"
      @refresh="auditTarget && openAudit(auditTarget)"
      @rollback="triggerRollback"
    />

    <PluginConfigDialog
      :visible="configVisible"
      :target="configTarget"
      :form="configForm"
      :expanded="configExpanded"
      :titled-groups="configTitledGroups"
      :untitled-fields="configUntitledFields"
      :saving="savingConfig"
      :changed="configChanged"
      @update:visible="configVisible = $event"
      @update:form="configForm = $event"
      @update:expanded="configExpanded = $event"
      @save="saveConfig"
      @reset="resetConfig"
    />

    <PluginActionDialog
      :visible="actionVisible"
      :spec="actionSpec"
      :input-form="actionInputForm"
      :input-text="actionInputText"
      :output="actionOutput"
      :running="actionRunning"
      :has-schema="actionHasSchema"
      @update:visible="actionVisible = $event"
      @update:input-form="actionInputForm = $event"
      @update:input-text="actionInputText = $event"
      @run="runAction"
    />
  </div>
</template>

<style scoped src="./Plugins.css"></style>
