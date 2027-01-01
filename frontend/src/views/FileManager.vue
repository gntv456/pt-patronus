<!--
  SPDX-License-Identifier: AGPL-3.0-or-later
  Copyright (C) 2026 The PTPatronus Authors
-->

<script setup lang="ts">
import { onMounted, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import type { FileEntry } from '@/api/filemanager'
import FileItemMenu from '@/components/FileItemMenu.vue'
import LoadFailure from '@/components/LoadFailure.vue'
import EmptyState from '@/components/EmptyState.vue'
import FileManagerSidebar from '@/components/FileManagerSidebar.vue'
import FileManagerToolbar from '@/components/FileManagerToolbar.vue'
import FileManagerDialogs from '@/components/FileManagerDialogs.vue'
import FileManagerExtraDialogs from '@/components/FileManagerExtraDialogs.vue'
import { useFileManager, type StorageItem } from '@/composables/useFileManager'
import { useFileOps } from '@/composables/useFileOps'
import { useFileExtraOps } from '@/composables/useFileExtraOps'

const { t } = useI18n()
const props = withDefaults(defineProps<{ embedded?: boolean }>(), {
  embedded: false,
})

const fm = useFileManager()
const ops = useFileOps(fm)

// Re-expose for template
const {
  list,
  loading,
  drivesFailed,
  fsFailed,
  fsForbidden,
  current,
  statusMap,
  testing,
  path,
  entries,
  bloading,
  browseError,
  viewMode,
  selected,
  uploadProgress,
  storageDialog,
  editingId,
  form,
  agents,
  agentsError,
  mkdirVisible,
  mkdirName,
  renameVisible,
  renameNewName,
  moveCopyVisible,
  moveCopyMode,
  moveCopyPath,
  moveCopyEntries,
  moveCopyLoading,
  strmVisible,
  strmDir,
  strmForm,
  strmLoading,
  submitting,
  editVisible,
  editTarget,
  editContent,
  editLoading,
  archiveVisible,
  archiveTarget,
  archiveName,
  archiveFmt,
  archiveLoading,
  chmodVisible,
  chmodTarget,
  chmodMode,
  chmodRecursive,
  chmodLoading,
  dirSizeMap,
  dirSizeLoading,
  previewVisible,
  previewTarget,
  previewContent,
  previewLoading,
  curFs,
  curReadOnly,
  crumbs,
  batchDelProgress,
  itemKey,
  loadStorages,
  testOne,
  statusOf,
  selectStorage,
  refresh,
  onSelectionChange,
  enter,
  jump,
  up,
  dlUrl,
} = fm
const extra = useFileExtraOps(fm, refresh)
const {
  onStorageMenu,
  openCreate,
  openEdit,
  submit,
  delEditingStorage,
  doMkdir,
  handleUpload,
  openRename,
  doRename,
  delOne,
  delBatch,
  cancelBatchDel,
  openMoveCopy,
  moveCopyUp,
  moveCopyEnter,
  doMoveCopy,
  openStrm,
  doStrm,
  toggleView,
  toggleSelect,
  isSelected,
  fmtBytes,
  itemIcon,
  itemLabel,
} = ops
const {
  openEditFile,
  doSaveFile,
  openArchive,
  doArchive,
  doExtract,
  openChmod,
  doChmod,
  calcDirSize,
  openPreview,
} = extra

function onFileExtra(cmd: string, e: FileEntry) {
  if (cmd === 'rename') openRename(e)
  else if (cmd === 'move' || cmd === 'copy') openMoveCopy(cmd, [e])
  else if (cmd === 'delete') delOne(e)
  else if (cmd === 'edit') openEditFile(e)
  else if (cmd === 'archive') openArchive(e)
  else if (cmd === 'extract') doExtract(e)
  else if (cmd === 'chmod') openChmod(e)
  else if (cmd === 'dirsize') calcDirSize(e)
  else if (cmd === 'preview') openPreview(e)
}
function supportsFsCmds(): boolean {
  const fs = curFs.value
  return !!fs && (fs.type === 'local' || fs.type === 'agent')
}
function isArchive(e: FileEntry): boolean {
  return /\.(zip|tar\.gz|tgz)$/i.test(e.name)
}

onMounted(async () => {
  await Promise.all([fm.loadStorages(), fm.loadAgents()])
})
watch(
  () => storageDialog.value,
  (v) => {
    if (v) fm.loadAgents()
  },
)
</script>

<template>
  <div class="fm-page" :class="{ embedded: props.embedded, unconfigured: !list.length }">
    <!-- 左栏 -->
    <FileManagerSidebar
      :list="list"
      :loading="loading"
      :drives-failed="drivesFailed"
      :fs-failed="fsFailed"
      :fs-forbidden="fsForbidden"
      :current="current"
      :item-key="itemKey"
      :item-icon="itemIcon"
      :item-label="itemLabel"
      :status-of="statusOf"
      @select="selectStorage"
      @test="testOne"
      @menu="onStorageMenu"
      @refresh="loadStorages"
      @create="openCreate"
    />

    <!-- 右栏 -->
    <section v-if="list.length" class="fm-main">
      <template v-if="current">
        <FileManagerToolbar
          :path="path"
          :crumbs="crumbs"
          :cur-read-only="curReadOnly"
          :mkdir-visible="mkdirVisible"
          :upload-progress="uploadProgress"
          :view-mode="viewMode"
          :selected="selected"
          :batch-del-progress="batchDelProgress"
          @update:mkdir-visible="mkdirVisible = $event"
          @update:selected="selected = $event"
          @up="up"
          @jump="jump"
          @upload="handleUpload"
          @toggle-view="toggleView"
          @refresh="refresh"
          @move-copy="openMoveCopy"
          @del-batch="delBatch"
          @cancel-batch-del="cancelBatchDel"
        />

        <div v-loading="bloading" class="fm-files">
          <LoadFailure
            v-if="browseError"
            :title="t('common.loadFailed')"
            :detail="browseError"
            @retry="refresh"
          />
          <template v-else-if="entries.length">
            <div class="file-head">
              <el-checkbox
                v-if="!curReadOnly"
                :model-value="selected.length === entries.length"
                :indeterminate="
                  !!selected.length && selected.length < entries.length
                "
                @change="onSelectionChange($event ? [...entries] : [])"
                >{{ t('filemanager.selectAll') }}</el-checkbox
              >
              <span>{{ t('filemanager.col.name') }} · {{ entries.length }}</span>
            </div>
            <ul class="file-items" :class="{ grid: viewMode === 'grid' }">
              <li
                v-for="e in entries"
                :key="e.path"
                class="file-item"
                :class="{ selected: isSelected(e) }"
              >
                <el-checkbox
                  v-if="!curReadOnly"
                  :model-value="isSelected(e)"
                  :aria-label="e.name"
                  @change="toggleSelect(e)"
                />
                <component
                  :is="e.is_dir || !curReadOnly ? 'button' : 'div'"
                  class="file-main"
                  :title="e.name"
                  @click="e.is_dir ? enter(e) : !curReadOnly && openPreview(e)"
                >
                  <SptIcon
                    :name="e.is_dir ? 'folder' : 'file'"
                    :size="viewMode === 'grid' ? 32 : 21"
                    aria-hidden="true"
                  />
                  <span class="file-info">
                    <strong>{{ e.name }}</strong>
                    <span>{{
                      e.is_dir
                        ? dirSizeMap[e.path] || t('filemanager.folder')
                        : fmtBytes(e.size)
                    }}</span>
                  </span>
                </component>
                <el-button
                  v-if="e.is_dir && curReadOnly"
                  link
                  @click="openStrm(e)"
                  >{{ t('filemanager.genStrm') }}</el-button
                >
                <template v-if="!curReadOnly">
                  <div class="file-shortcuts">
                    <el-button
                      v-if="!e.is_dir"
                      link
                      tag="a"
                      :href="dlUrl(e)"
                      target="_blank"
                      rel="noopener"
                    >
                      {{ t('harem.down') }}
                    </el-button>
                    <el-button link @click="openRename(e)">{{
                      t('filemanager.rename')
                    }}</el-button>
                    <el-button link @click="openMoveCopy('move', [e])">{{
                      t('filemanager.move')
                    }}</el-button>
                    <el-button link @click="openMoveCopy('copy', [e])">{{
                      t('filemanager.copy')
                    }}</el-button>
                  </div>
                  <FileItemMenu
                    :e="e"
                    :href="dlUrl(e)"
                    :archive="isArchive(e)"
                    :local="supportsFsCmds()"
                    @command="onFileExtra($event, e)"
                  />
                </template>
              </li>
            </ul>
          </template>
          <div v-else-if="!bloading" class="grid-empty">
            {{ t('filemanager.dirEmpty') }}
          </div>
        </div>
      </template>

      <div v-else class="fm-empty">
        <LoadFailure
          v-if="fsFailed || drivesFailed"
          :title="t('common.loadFailed')"
          @retry="loadStorages"
        />
        <EmptyState v-else-if="!loading"
          :title="t('filemanager.selectStorageTitle')"
          :description="t('filemanager.selectStorageDesc')" />
      </div>
    </section>

    <!-- 对话框组 -->
    <FileManagerDialogs
      v-model:storage-dialog="storageDialog"
      v-model:editing-id="editingId"
      v-model:form="form"
      v-model:agents="agents"
      v-model:agents-error="agentsError"
      v-model:submitting="submitting"
      v-model:mkdir-visible="mkdirVisible"
      v-model:mkdir-name="mkdirName"
      v-model:rename-visible="renameVisible"
      v-model:rename-new-name="renameNewName"
      v-model:move-copy-visible="moveCopyVisible"
      v-model:move-copy-mode="moveCopyMode"
      v-model:move-copy-path="moveCopyPath"
      v-model:move-copy-loading="moveCopyLoading"
      v-model:move-copy-entries="moveCopyEntries"
      v-model:strm-visible="strmVisible"
      v-model:strm-dir="strmDir"
      v-model:strm-form="strmForm"
      v-model:strm-loading="strmLoading"
      @submit="submit"
      @del-editing-storage="delEditingStorage"
      @do-mkdir="doMkdir"
      @do-rename="doRename"
      @move-copy-up="moveCopyUp"
      @move-copy-enter="moveCopyEnter"
      @do-move-copy="doMoveCopy"
      @do-strm="doStrm"
    />
    <FileManagerExtraDialogs
      v-model:edit-visible="editVisible"
      v-model:edit-content="editContent"
      :edit-target="editTarget"
      :edit-loading="editLoading"
      v-model:archive-visible="archiveVisible"
      v-model:archive-name="archiveName"
      v-model:archive-fmt="archiveFmt"
      :archive-target="archiveTarget"
      :archive-loading="archiveLoading"
      v-model:chmod-visible="chmodVisible"
      v-model:chmod-mode="chmodMode"
      v-model:chmod-recursive="chmodRecursive"
      :chmod-target="chmodTarget"
      :chmod-loading="chmodLoading"
      v-model:preview-visible="previewVisible"
      :preview-target="previewTarget"
      :preview-content="previewContent"
      :preview-loading="previewLoading"
      :storage-id="curFs?.id ?? 0"
      @save="doSaveFile"
      @archive="doArchive"
      @chmod="doChmod"
    />
  </div>
</template>

<style scoped src="./filemanager.css"></style>
