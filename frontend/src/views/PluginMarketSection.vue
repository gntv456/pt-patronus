<!--
  SPDX-License-Identifier: AGPL-3.0-or-later
  Copyright (C) 2026 The PTPatronus Authors
-->

<script setup lang="ts">
import { Delete, Plus, Top, Bottom } from '@element-plus/icons-vue'
import { computed, watch } from 'vue'
import { useQueryState } from '@/composables/useUrlState'
import { useI18n } from 'vue-i18n'
import type { PluginMarketIndex, PluginMarketItem, ChartRow, PluginInstance } from '@/api/plugin'
import PluginMarketCard from './PluginMarketCard.vue'
import EmptyState from '@/components/EmptyState.vue'
import { marketSourceIssues } from './pluginsHelpers'
const { t } = useI18n()

const props = defineProps<{
  market: PluginMarketIndex | null
  loading: boolean
  installing: string
  marketSources: string[]
  marketSourceVisible: boolean
  marketSourceDraft: string[]
  marketSourceOfficial: string
  marketCategory: string
  marketCategories: string[]
  filteredMarketPlugins: PluginMarketIndex['plugins']
  /** 市场读取失败的原因；空串 = 没失败。空态据此区分「读不出来」和「真的没有」。 */
  marketError: string
  // 市场视图（榜单 / 收藏 / 分身）
  marketView: 'all' | 'favorites' | 'charts'
  marketCharts: { disciples: ChartRow[]; newcomers: ChartRow[] } | null
  favoritePlugins: PluginMarketItem[] | null
  instancesVisible: boolean
  instancePluginId: string
  instances: PluginInstance[]
  singleInstance: boolean
}>()

const emit = defineEmits<{
  (e: 'refresh'): void
  (e: 'install', id: string): void
  (e: 'openSource'): void
  (e: 'update:marketSourceVisible', v: boolean): void
  (e: 'update:marketSourceDraft', v: string[]): void
  (e: 'update:marketCategory', v: string): void
  (e: 'addSourceRow'): void
  (e: 'removeSourceRow', index: number): void
  (e: 'restoreOfficial'): void
  (e: 'saveSources'): void
  (e: 'update:marketView', v: 'all' | 'favorites' | 'charts'): void
  (e: 'toggleFavorite', item: PluginMarketItem): void
  (e: 'openInstances', id: string): void
  (e: 'update:instancesVisible', v: boolean): void
  (e: 'createInstance', key: string): void
  (e: 'toggleInstance', inst: PluginInstance): void
  (e: 'removeInstance', inst: PluginInstance): void
  (e: 'moveInstance', index: number, delta: -1 | 1): void
}>()

const newInstanceKey = defineModel<string>('newInstanceKey', { default: '' })

function createInstance() {
  emit('createInstance', newInstanceKey.value)
  newInstanceKey.value = ''
}

const sourceIssues = computed(() => marketSourceIssues(props.market))

/** 「全部」视图的空态：读不出来要说读不出来，不能说成市场里没有插件。 */
const emptyTitle = computed(() => {
  if (props.marketError) return t('plu.mk.readFail')
  return props.market?.plugins?.length ? t('plu.row.emptyFiltered') : t('pms.noMarket')
})

// 视图模式写回 URL query：刷新 / 分享 / 后退可恢复（skill: deep-linking）。
const viewQuery = useQueryState('view', 'all')
const validViews = ['all', 'favorites', 'charts']
watch(
  viewQuery,
  (v) => {
    if (validViews.includes(v) && v !== props.marketView)
      emit('update:marketView', v as 'all' | 'favorites' | 'charts')
  },
  { immediate: true },
)
watch(
  () => props.marketView,
  (v) => {
    if (v !== viewQuery.value) viewQuery.value = v
  },
)
</script>

<template>
  <div class="market-section">
    <div v-if="market" class="market-meta-bar">
      <span>{{
        t('pms.meta', {
          app: market.app_version || '-',
          api: market.api_version || '-',
          n: (market.host_capabilities || []).length,
        })
      }}</span>
      <span v-if="marketSources.length" class="market-src-count">{{
        t('pms.srcCount', { n: marketSources.length })
      }}</span>
    </div>

    <!-- 部分市场源没取到：这份清单是残缺的，不能显示成「仓库里就这些插件」 -->
    <div v-if="sourceIssues.length" class="market-src-warn">
      {{ t('pms.srcPartial', { n: sourceIssues.length, ok: market?.sources_ok ?? 0 }) }}
      <ul>
        <li v-for="issue in sourceIssues" :key="issue.source">{{ issue.source }} — {{ issue.reason }}</li>
      </ul>
    </div>

    <!-- 视图切换：全部 / 收藏 / 榜单 -->
    <div class="cat-bar">
      <button
        class="cat-pill"
        :aria-pressed="marketView === 'all'"
        :class="{ active: marketView === 'all' }"
        @click="emit('update:marketView', 'all')"
      >
        {{ t('pms.viewAll') }}
      </button>
      <button
        class="cat-pill"
        :aria-pressed="marketView === 'favorites'"
        :class="{ active: marketView === 'favorites' }"
        @click="emit('update:marketView', 'favorites')"
      >
        <SptIcon name="star" :size="14" /> {{ t('pms.viewFav') }}
      </button>
      <button
        class="cat-pill"
        :aria-pressed="marketView === 'charts'"
        :class="{ active: marketView === 'charts' }"
        @click="emit('update:marketView', 'charts')"
      >
        <SptIcon name="flame" :size="14" /> {{ t('pms.viewCharts') }}
      </button>
    </div>

    <!-- 榜单视图 -->
    <div v-if="marketView === 'charts'" class="charts-wrap">
      <div class="chart-col solid-card">
        <div class="chart-title"><SptIcon name="trophy" :size="16" /> {{ t('pms.chartOld') }}</div>
        <div v-for="(row, i) in marketCharts?.disciples ?? []" :key="row.plugin_id" class="chart-row">
          <span class="chart-rank" :class="['gold', 'silver', 'bronze'][i] ?? ''">{{ i + 1 }}</span>
          <span class="chart-name">{{ row.plugin_id }}</span>
          <span class="chart-num">{{ t('pms.installs', { n: row.installs }) }}</span>
        </div>
        <el-empty
          v-if="!marketCharts || !(marketCharts.disciples ?? []).length"
          :description="marketCharts ? t('pms.noInstallData') : t('pms.chartsReadFail')"
          :image-size="60"
        />
      </div>
      <div class="chart-col solid-card">
        <div class="chart-title"><SptIcon name="seed" :size="16" /> {{ t('pms.chartNew') }}</div>
        <div v-for="(row, i) in marketCharts?.newcomers ?? []" :key="row.plugin_id" class="chart-row">
          <span class="chart-rank">{{ i + 1 }}</span>
          <span class="chart-name">{{ row.plugin_id }}</span>
          <span class="chart-num">{{ t('pms.installs', { n: row.installs }) }}</span>
        </div>
        <el-empty
          v-if="!marketCharts || !(marketCharts.newcomers ?? []).length"
          :description="marketCharts ? t('pms.noData') : t('pms.chartsReadFail')"
          :image-size="60"
        />
      </div>
    </div>

    <!-- 收藏视图 -->
    <div v-else-if="marketView === 'favorites'" v-loading="loading" class="market-grid">
      <PluginMarketCard
        v-for="item in favoritePlugins"
        :key="item.id"
        :item="item"
        :installing="installing"
        @install="emit('install', $event)"
        @toggle-favorite="emit('toggleFavorite', $event)"
        @open-instances="emit('openInstances', $event)"
      />
      <el-empty
        v-if="!loading && !favoritePlugins?.length"
        :description="favoritePlugins ? t('pms.favEmpty') : t('pms.favoritesReadFail')"
      />
    </div>

    <!-- 全部视图 -->
    <template v-else>
      <div v-if="marketCategories.length" class="cat-bar">
        <button
          class="cat-pill"
          :aria-pressed="marketCategory === ''"
          :class="{ active: marketCategory === '' }"
          @click="emit('update:marketCategory', '')"
        >
          {{ t('pms.viewAll') }} {{ (market?.plugins || []).length }}
        </button>
        <button
          v-for="c in marketCategories"
          :key="c"
          class="cat-pill"
          :aria-pressed="marketCategory === c"
          :class="{ active: marketCategory === c }"
          @click="emit('update:marketCategory', c)"
        >
          {{ c }}
        </button>
      </div>

      <div v-if="marketError && filteredMarketPlugins.length" class="market-src-warn market-stale" role="status">
        <span>{{ t('plu.mk.stale', { reason: marketError }) }}</span>
        <el-button :loading="loading" @click="emit('refresh')">{{ t('plu.mk.retry') }}</el-button>
      </div>
      <div v-loading="loading" class="market-grid">
        <PluginMarketCard
          v-for="item in filteredMarketPlugins"
          :key="item.id"
          :item="item"
          :installing="installing"
          @install="emit('install', $event)"
          @toggle-favorite="emit('toggleFavorite', $event)"
          @open-instances="emit('openInstances', $event)"
        />
        <EmptyState v-if="!loading && !filteredMarketPlugins.length" :title="emptyTitle" :description="marketError">
          <el-button v-if="marketError" size="small" @click="emit('refresh')">
            {{ t('plu.mk.retry') }}
          </el-button>
        </EmptyState>
      </div>
    </template>
  </div>

  <!-- 分身实例管理（顺序持久化到服务端跨端同步） -->
  <el-dialog
    :model-value="instancesVisible"
    :title="t('pms.instTitle', { id: instancePluginId })"
    width="560px"
    @update:model-value="emit('update:instancesVisible', $event)"
  >
    <el-alert
      v-if="singleInstance"
      type="info"
      :closable="false"
      show-icon
      :title="t('pms.singleTitle')"
      :description="t('pms.singleDesc')"
      class="inst-alert"
    />
    <template v-else>
      <div class="inst-new">
        <el-input v-model="newInstanceKey" :placeholder="t('pms.newInstPh')" size="small" />
        <el-button size="small" type="primary" @click="createInstance()">{{ t('pms.fork') }}</el-button>
      </div>
      <div class="table-scroll">
        <el-table
          class="pt-table-dense"
          :data="instances"
          size="small"
          :empty-text="t('pms.noInst')"
          max-height="320"
        >
        <el-table-column :label="t('pms.colInst')" min-width="120">
          <template #default="{ row }">{{ (row as PluginInstance).instance_key }}</template>
        </el-table-column>
        <el-table-column :label="t('pms.colOnOff')" width="70">
          <template #default="{ row }">
            <el-switch
              size="small"
              :model-value="(row as PluginInstance).enabled"
              @change="emit('toggleInstance', row as PluginInstance)"
            />
          </template>
        </el-table-column>
        <el-table-column :label="t('pms.colOrder')" width="110">
          <template #default="{ $index }">
            <el-button
              size="small"
              :icon="Top"
              circle
              plain
              :aria-label="t('pms.colOrder')"
              :disabled="$index === 0"
              @click="emit('moveInstance', $index, -1)"
            />
            <el-button
              size="small"
              :icon="Bottom"
              circle
              plain
              :aria-label="t('pms.colOrder')"
              :disabled="$index === instances.length - 1"
              @click="emit('moveInstance', $index, 1)"
            />
          </template>
        </el-table-column>
        <el-table-column :label="t('common.action')" width="70">
          <template #default="{ row }">
            <el-button size="small" link type="danger" @click="emit('removeInstance', row as PluginInstance)">{{
              t('pms.removeInst')
            }}</el-button>
          </template>
        </el-table-column>
        </el-table>
      </div>
    </template>
  </el-dialog>

  <el-dialog
    :model-value="marketSourceVisible"
    :title="t('pms.srcTitle')"
    width="560px"
    @update:model-value="emit('update:marketSourceVisible', $event)"
  >
    <div class="market-source-tip">{{ t('pms.srcTip') }}</div>
    <div class="market-source-list">
      <div v-for="(_, i) in marketSourceDraft" :key="i" class="market-source-row">
        <el-tag v-if="marketSourceDraft[i] === marketSourceOfficial" type="warning" size="small" effect="light">{{
          t('pms.official')
        }}</el-tag>
        <el-input
          :model-value="marketSourceDraft[i]"
          clearable
          :placeholder="i === 0 ? 'https://github.com/owner/repo' : 'https://github.com/owner/repo'"
          @update:model-value="
            emit(
              'update:marketSourceDraft',
              marketSourceDraft.map((s, idx) => (idx === i ? $event : s)),
            )
          "
        />
        <el-button :icon="Delete" circle plain :aria-label="t('common.delete')" @click="emit('removeSourceRow', i)" />
      </div>
    </div>
    <div class="market-source-add">
      <el-button :icon="Plus" plain @click="emit('addSourceRow')">{{ t('pms.addSource') }}</el-button>
      <el-button
        v-if="marketSourceOfficial && !marketSourceDraft.includes(marketSourceOfficial)"
        plain
        @click="emit('restoreOfficial')"
        >{{ t('pms.restoreOfficial') }}</el-button
      >
    </div>
    <template #footer>
      <el-button @click="emit('update:marketSourceVisible', false)">{{ t('common.cancel') }}</el-button>
      <el-button type="primary" @click="emit('saveSources')">{{ t('common.save') }}</el-button>
    </template>
  </el-dialog>
</template>

<style src="./Plugins.css"></style>
