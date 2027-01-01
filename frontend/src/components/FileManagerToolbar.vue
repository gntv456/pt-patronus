<!--
  SPDX-License-Identifier: AGPL-3.0-or-later
  Copyright (C) 2026 The PTPatronus Authors
-->

<script setup lang="ts">
// 文件管理器右栏顶部：路径面包屑工具栏 + 上传进度条 + 批量操作条/批量删除进度。
// 从 FileManager.vue 迁出;动作与状态经 props/emits 注入。
import {
  Top,
  FolderAdd,
  Upload,
  Refresh,
  Rank as MoveIcon,
  CopyDocument,
  Delete,
} from '@element-plus/icons-vue'
import { useI18n } from 'vue-i18n'
import type { FileEntry } from '@/api/filemanager'

const { t } = useI18n()

defineProps<{
  path: string
  crumbs: Array<{ name: string; path: string }>
  curReadOnly: boolean
  mkdirVisible: boolean
  uploadProgress: number
  viewMode: 'list' | 'grid'
  selected: FileEntry[]
  batchDelProgress: { done: number; total: number } | null
}>()

// el-upload http-request 要求返回 Promise/XHR;转发给宿主后立即 resolve(上传进度由宿主管理)。
function onUpload(opt: unknown): Promise<unknown> {
  emit('upload', opt as { file: File })
  return Promise.resolve()
}

const emit = defineEmits<{
  (e: 'update:mkdirVisible', v: boolean): void
  (e: 'update:selected', v: FileEntry[]): void
  (e: 'up'): void
  (e: 'jump', path: string): void
  (e: 'upload', opt: { file: File }): void
  (e: 'toggleView'): void
  (e: 'refresh'): void
  (e: 'moveCopy', mode: 'move' | 'copy', entries: FileEntry[]): void
  (e: 'delBatch'): void
  (e: 'cancelBatchDel'): void
}>()
</script>

<template>
  <div class="fm-toolbar">
    <el-button
      size="small"
      :icon="Top"
      :disabled="crumbs.length <= 1"
      @click="emit('up')"
      >{{ t('filemanager.up') }}</el-button
    >
    <nav class="crumbs" aria-label="文件管理器路径">
      <template v-for="(c, i) in crumbs" :key="i">
        <button
          type="button"
          class="crumb"
          :aria-current="i === crumbs.length - 1 ? 'page' : undefined"
          @click="emit('jump', c.path)"
        >
          {{ c.name }}
        </button>
        <span v-if="i < crumbs.length - 1" class="crumb-sep" aria-hidden="true"
          >/</span
        >
      </template>
    </nav>
    <div class="tb-actions">
      <el-button
        v-if="!curReadOnly"
        size="small"
        :icon="FolderAdd"
        @click="emit('update:mkdirVisible', true)"
        >{{ t('filemanager.newFolder') }}</el-button
      >
      <el-upload
        v-if="!curReadOnly"
        :show-file-list="false"
        :http-request="onUpload"
      >
        <el-button
          size="small"
          type="primary"
          :icon="Upload"
          :disabled="uploadProgress >= 0"
          >{{ t('filemanager.upload') }}</el-button
        >
      </el-upload>
      <el-button
        size="small"
        @click="emit('toggleView')"
        :aria-label="
          viewMode === 'list' ? t('filemanager.grid') : t('filemanager.list')
        "
        :title="viewMode === 'list' ? t('filemanager.grid') : t('filemanager.list')"
        ><SptIcon
          :name="viewMode === 'list' ? 'grid' : 'list'"
          :size="16"
          aria-hidden="true"
      /></el-button>
      <!-- HIG icons.md › Best practices：纯图标按钮必须有无障碍名。
                 实测该按钮 aria-label/title 均为空，读屏只念「按钮」。 -->
      <el-button
        size="small"
        :icon="Refresh"
        circle
        :aria-label="t('common.refresh')"
        :title="t('common.refresh')"
        @click="emit('refresh')"
      />
    </div>
  </div>
  <el-progress
    v-if="uploadProgress >= 0"
    :percentage="uploadProgress"
    :stroke-width="6"
    style="margin: 0 12px 8px"
  />

  <transition name="fade">
    <div v-if="selected.length && !curReadOnly" class="batch-bar solid-card">
      <span>{{ t('subscriptions.batch.selected', { n: selected.length }) }}</span>
      <el-button
        size="small"
        :icon="MoveIcon"
        @click="emit('moveCopy', 'move', selected)"
        >{{ t('filemanager.move') }}</el-button
      >
      <el-button
        size="small"
        :icon="CopyDocument"
        @click="emit('moveCopy', 'copy', selected)"
        >{{ t('filemanager.copy') }}</el-button
      >
      <el-button
        size="small"
        type="danger"
        plain
        :icon="Delete"
        @click="emit('delBatch')"
        >{{ t('common.delete') }}</el-button
      >
      <el-button size="small" text @click="emit('update:selected', [])">{{
        t('common.cancel')
      }}</el-button>
    </div>
  </transition>

  <!-- 批量删除进度 -->
  <transition name="fade">
    <div v-if="batchDelProgress" class="batch-del-progress solid-card">
      <span
        >{{ t('filemanager.deleting') }} {{ batchDelProgress.done }}/{{
          batchDelProgress.total
        }}</span
      >
      <el-progress
        :percentage="
          Math.round((batchDelProgress.done / batchDelProgress.total) * 100)
        "
        :stroke-width="14"
        style="flex: 1; margin: 0 12px"
      />
      <el-button size="small" type="warning" plain @click="emit('cancelBatchDel')">{{
        t('assistant.stop')
      }}</el-button>
    </div>
  </transition>
</template>

<style scoped>
/* 面包屑从裸 span 改为真按钮：保留视觉样式，补键盘可达与 current 语义。 */
.crumbs button.crumb {
  appearance: none;
  border: 0;
  background: none;
  padding: 2px 4px;
  min-height: 32px;
  font: inherit;
  color: var(--color-primary);
  cursor: pointer;
}
.crumbs button.crumb[aria-current='page'] {
  color: var(--color-text);
  font-weight: 600;
}
.crumbs button.crumb:focus-visible {
  outline: 2px solid var(--color-primary);
  outline-offset: -2px;
}
</style>

<style scoped>
.fm-toolbar {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 10px 12px;
  border-bottom: 1px solid var(--glass-border);
  flex-wrap: wrap;
}
.crumbs {
  flex: 1;
  min-width: 0;
  display: flex;
  align-items: center;
  gap: 4px;
  overflow-x: auto;
  padding: 2px 0;
}
.crumbs::-webkit-scrollbar {
  height: 4px;
}
.crumb {
  color: var(--color-primary);
  cursor: pointer;
  white-space: nowrap;
  font-size: 13px;
}
.crumb:hover {
  text-decoration: underline;
}
.crumb-sep {
  color: var(--color-text-muted);
}
.tb-actions {
  display: flex;
  align-items: center;
  gap: 6px;
  flex-shrink: 0;
}
.batch-bar {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 8px 14px;
  margin: 10px 12px 0;
  border-radius: 8px;
  font-size: 13px;
}
.batch-del-progress {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 10px 14px;
  margin: 10px 12px 0;
  border-radius: 8px;
  font-size: 13px;
}
.fade-enter-active,
.fade-leave-active {
  transition: opacity var(--dur-base) var(--ease-out-smooth);
}
.fade-enter-from,
.fade-leave-to {
  opacity: 0;
}

.tb-actions,
.batch-bar,
.batch-del-progress {
  flex-wrap: wrap;
  max-width: 100%;
}
.tb-actions .el-button,
.batch-bar .el-button {
  margin: 0;
}
@media (pointer: coarse), (max-width: 760px) {
  .fm-toolbar {
    padding: 6px;
    gap: 6px;
  }
  .fm-toolbar .el-button,
  .batch-bar .el-button,
  .crumbs .crumb {
    min-height: 44px;
    min-width: 44px;
    height: auto;
  }
  .tb-actions {
    flex-basis: 100%;
    gap: 4px;
  }
  .tb-actions .el-button:not(.is-circle) {
    padding: 6px 8px;
  }
  .batch-bar {
    margin: 4px;
    padding: 6px;
    gap: 4px;
  }
}
</style>
