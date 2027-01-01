<!--
  SPDX-License-Identifier: AGPL-3.0-or-later
  Copyright (C) 2026 The PTPatronus Authors
-->

<script setup lang="ts">
import TransferConfigDialog from '@/components/transfer/TransferConfigDialog.vue'
import TransferMoreDialogs from '@/components/transfer/TransferMoreDialogs.vue'
import { useI18n } from 'vue-i18n'
import MediaPoster from '@/components/MediaPoster.vue'
import LoadFailure from '@/components/LoadFailure.vue'
import EmptyState from '@/components/EmptyState.vue'
import { Delete, Plus } from '@element-plus/icons-vue'
import { useTransfer } from './useTransfer'
import type { TransferHistory, TransferPendingItem, DirSyncTask } from '@/api/transfer'

const { t } = useI18n()

const {
  list,
  loading,
  listFailed,
  statusFilter,
  viewMode,
  pendingItems,
  pendingTotal,
  pendingEnabled,
  organizing,
  redoing,
  downloaders,
  filtered,
  load,
  setView,
  organizePending,
  sweep,
  redoRow,
  deleteRow,
  selectedRows,
  handleSelectionChange,
  batchDeleteRows,
  clearFailed,
  showConfig,
  cfg,
  cloudDrives,
  cfgLoadFailed,
  showDirwatch,
  dwSaving,
  dwForm,
  openDirwatch,
  saveDirwatch,
  catsStr,
  skipStr,
  savingCfg,
  openConfig,
  saveConfig,
  addPathMapping,
  removePathMapping,
  showCategories,
  catMovieText,
  catTVText,
  catSaving,
  openCategories,
  saveCategories,
  showIdentify,
  identifyWords,
  identifySaving,
  identifyTestName,
  identifyTestResult,
  openIdentify,
  saveIdentify,
  addIdentifyWord,
  removeIdentifyWord,
  testIdentify,
  testRecognize,
  recognizeTesting,
  sharedRepos,
  shareImporting,
  sharePreview,
  loadSharedRepos,
  addSharedRepo,
  removeSharedRepo,
  saveSharedRepos,
  importSharedRepo,
  showTags,
  dirTags,
  sortRules,
  tagsSaving,
  openTags,
  saveTagsAndRules,
  showDirSync,
  syncTasks,
  syncSaving,
  syncingName,
  openDirSync,
  saveSyncTasks,
  addSyncTask,
  runSync,
  showOrganize,
  selDl,
  torrents,
  selHash,
  loadingTorrents,
  openOrganize,
  loadTorrents,
  completedTorrents,
  doOrganize,
  modeLabel,
  renameVars,
  insertVar,
  previewRename,
} = useTransfer()

// 全站时间统一为 YYYY-MM-DD HH:mm:ss，避免 toLocaleString() 随系统 locale 漂移
function fmtTime(v?: string | number) {
  if (v == null || v === '') return '—'
  const d = new Date(v)
  if (Number.isNaN(d.getTime())) return '—'
  const p = (n: number) => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${p(d.getMonth() + 1)}-${p(d.getDate())} ${p(d.getHours())}:${p(d.getMinutes())}:${p(d.getSeconds())}`
}
</script>

<template>
  <div class="page">
    <header class="header">
      <div>
        <h1>{{ t('transfer.title') }}</h1>
        <p class="sub">{{ t('transfer.subtitle') }}</p>
      </div>
      <div class="actions">
        <el-button type="primary" @click="openOrganize">{{
          t('transfer.organize')
        }}</el-button>
        <el-button size="small" @click="sweep">{{ t('transfer.sweep') }}</el-button>
        <el-button size="small" @click="openConfig">{{ t('transfer.config') }}</el-button>
        <el-button size="small" @click="openDirwatch">{{ t('transfer.dirwatch') }}</el-button>
      </div>
    </header>

    <div class="card solid-card">
      <div class="actions list-actions">
        <el-radio-group v-model="viewMode">
          <el-radio-button
            value="history">{{ t('transfer.view.history') }}</el-radio-button>
          <el-radio-button
            value="pending">{{ t('transfer.view.pending') }}</el-radio-button>
        </el-radio-group>
        <el-select v-if="viewMode === 'history'" v-model="statusFilter"
          :aria-label="t('cloud.status')" :placeholder="t('assessment.filter.all')"
          class="status-filter">
          <el-option :label="t('assessment.filter.all')" value="" />
          <el-option :label="t('transfer.st.success')" value="success" />
          <el-option :label="t('transfer.st.failed')" value="failed" />
          <el-option :label="t('transfer.st.skipped')" value="skipped" />
        </el-select>
        <el-button @click="load"
          :loading="loading">{{ t('common.refresh') }}</el-button>
        <el-button v-if="viewMode === 'history' && selectedRows.length && !listFailed"
          type="danger" plain @click="batchDeleteRows">
          {{ t('transfer.batchDelete') }}{{ selectedRows.length ? `(${selectedRows.length})` : '' }}
        </el-button>
        <el-button v-if="viewMode === 'history' && !listFailed && (list.length || statusFilter === 'failed')"
          type="danger" plain @click="clearFailed">
          {{ t('transfer.clearFailed') }}</el-button>
      </div>
      <LoadFailure v-if="listFailed"
        :title="t('common.loadFailed')" @retry="load" />
      <div v-else-if="viewMode === 'pending'" v-loading="loading" :aria-busy="loading" class="pending-panel">
        <el-alert
          v-if="!pendingEnabled"
          type="warning"
          :closable="false"
          show-icon
          :title="t('transfer.notEnabledTitle')"
          :description="t('transfer.notEnabledDesc')"
          style="margin-bottom: 12px"
        />
        <p class="text-muted" style="margin: 0 0 10px">
          {{ t('transfer.pendingCount', { n: pendingTotal }) }}
        </p>
        <el-table :data="pendingItems" stripe :empty-text="t('transfer.noPending')">
          <el-table-column prop="name" :label="t('transfer.col.torrent')" min-width="220" show-overflow-tooltip />
          <el-table-column prop="downloader_name" :label="t('downloaders.title')" width="120" />
          <el-table-column prop="category" :label="t('rss.f.category')" width="100" />
          <el-table-column prop="save_path" :label="t('mediaserver.col.path')"
            min-width="160" show-overflow-tooltip/>
          <el-table-column :label="t('reseed.col.actions')" width="100" fixed="right">
            <template #default="{ row }">
              <el-button
                size="small"
                type="primary"
                link
                :loading="organizing"
                @click="organizePending(row as TransferPendingItem)"
                >{{ t('transfer.organizeAction') }}</el-button
              >
            </template>
          </el-table-column>
        </el-table>
      </div>

      <div v-else-if="loading || list.length">
        <el-table
          :key="statusFilter"
          :data="filtered"
          v-loading="loading"
          :aria-busy="loading"
          size="small"
          row-key="id"
          @selection-change="handleSelectionChange"
        >
          <el-table-column type="selection" width="36" fixed="left" />
          <el-table-column :label="t('transfer.col.media')" min-width="220">
            <template #default="{ row }">
              <div class="media-cell">
                <div class="poster"><MediaPoster :url="row.poster_url" /></div>
                <div>
                  <div class="title">
                    {{ row.title }}<span v-if="row.year" class="year"> ({{ row.year }})</span>
                  </div>
                  <div class="meta">
                    <el-tag size="small" :type="row.type === 'tv' ? 'warning' : 'info'" effect="plain">
                      {{ row.type === 'tv' ? t('search.catTv') : t('search.catMovie') }}
                    </el-tag>
                    <span v-if="row.episodes" class="ep">{{ row.episodes }}</span>
                    <span class="src">{{ row.source }}:{{ row.source_id }}</span>
                  </div>
                </div>
              </div>
            </template>
          </el-table-column>
          <el-table-column :label="t('transfer.col.mode')" width="80">
            <template #default="{ row }">{{ modeLabel[row.mode] || row.mode }}</template>
          </el-table-column>
          <el-table-column :label="t('transfer.col.dest')" prop="dest" min-width="200" show-overflow-tooltip />
          <el-table-column :label="t('transfer.col.error')" min-width="280" show-overflow-tooltip>
            <template #default="{ row }">
              <span v-if="row.status === 'failed'" class="error-msg">{{
                row.error_msg || t('transfer.unknownError')
              }}</span>
              <span v-else class="text-muted">-</span>
            </template>
          </el-table-column>
          <el-table-column :label="t('reseed.col.status')" width="90">
            <template #default="{ row }">
              <el-tag
                size="small"
                :type="row.status === 'success' ? 'success' : row.status === 'skipped' ? 'info' : 'danger'"
              >
                {{
                  row.status === 'success'
                    ? t('transfer.st.success')
                    : row.status === 'skipped'
                      ? t('transfer.st.skipped')
                      : t('transfer.st.failed')
                }}
              </el-tag>
            </template>
          </el-table-column>
          <el-table-column :label="t('transfer.col.time')" width="150">
            <template #default="{ row }">{{ fmtTime(row.created_at) }}</template>
          </el-table-column>
          <el-table-column :label="t('reseed.col.actions')" width="130" fixed="right">
            <template #default="{ row }">
              <el-button size="small" link @click="redoRow(row as TransferHistory)" :loading="redoing === row.id">{{
                t('transfer.redo')
              }}</el-button>
              <el-button size="small" link type="danger" @click="deleteRow(row as TransferHistory)">{{
                t('common.delete')
              }}</el-button>
            </template>
          </el-table-column>
          <template #empty>
            <EmptyState :title="t('transfer.noRecords')" :description="t('transfer.noRecordsSub')" />
          </template>
        </el-table>
      </div>
      <EmptyState v-else
        :title="t('transfer.noRecords')" :description="t('transfer.noRecordsSub')" />
    </div>

    <TransferConfigDialog
      v-model:show-config="showConfig"
      v-model:cfg="cfg"
      v-model:cats-str="catsStr"
      v-model:skip-str="skipStr"
      :cloud-drives="cloudDrives"
      :downloaders="downloaders"
      :load-failed="cfgLoadFailed"
      :saving-cfg="savingCfg"
      :rename-vars="renameVars"
      :preview-rename="previewRename"
      @open-categories="openCategories"
      @open-identify="openIdentify"
      @open-tags="openTags"
      @open-dir-sync="openDirSync"
      @insert-var="(f: string, k: string) => insertVar(f as any, k)"
      @add-path-mapping="addPathMapping"
      @remove-path-mapping="removePathMapping"
      @save-config="saveConfig"
    />

    <TransferMoreDialogs
      v-model:show-dir-sync="showDirSync"
      v-model:show-tags="showTags"
      v-model:show-identify="showIdentify"
      v-model:show-categories="showCategories"
      v-model:show-dirwatch="showDirwatch"
      v-model:show-organize="showOrganize"
      v-model:sync-tasks="syncTasks"
      v-model:dir-tags="dirTags"
      v-model:sort-rules="sortRules"
      v-model:identify-words="identifyWords"
      v-model:dw-form="dwForm"
      v-model:shared-repos="sharedRepos"
      v-model:cat-movie-text="catMovieText"
      v-model:cat-tv-text="catTVText"
      v-model:sel-dl="selDl"
      v-model:sel-hash="selHash"
      :completed-torrents="completedTorrents"
      :downloaders="downloaders"
      :loading="loading"
      :syncing-name="syncingName"
      :sync-saving="syncSaving"
      :tags-saving="tagsSaving"
      :identify-saving="identifySaving"
      :recognize-testing="recognizeTesting"
      :identify-test-name="identifyTestName"
      :identify-test-result="identifyTestResult"
      :cat-saving="catSaving"
      :dw-saving="dwSaving"
      :organizing="organizing"
      :loading-torrents="loadingTorrents"
      :share-importing="shareImporting"
      :share-preview="sharePreview"
      :list="list"
      @run-sync="(r: any) => runSync(r)"
      @add-sync-task="addSyncTask"
      @save-sync-tasks="saveSyncTasks"
      @save-tags-and-rules="saveTagsAndRules"
      @add-identify-word="addIdentifyWord"
      @remove-identify-word="removeIdentifyWord"
      @test-identify="testIdentify"
      @test-recognize="testRecognize"
      @save-identify="saveIdentify"
      @save-categories="saveCategories"
      @save-dirwatch="saveDirwatch"
      @add-shared-repo="addSharedRepo"
      @remove-shared-repo="removeSharedRepo"
      @import-shared-repo="(...a: unknown[]) => importSharedRepo(a[0] as string)"
      @save-shared-repos="saveSharedRepos"
      @do-organize="doOrganize"
      @load-torrents="loadTorrents"
    />
  </div>
</template>

<style scoped src="./Transfer.css"></style>
