<!--
  SPDX-License-Identifier: AGPL-3.0-or-later
  Copyright (C) 2026 The PTPatronus Authors
-->

<script setup lang="ts">
// 文件管理器左栏：存储挂载列表（本地 fs / 云盘）、状态点、右键菜单与新增入口。
// 从 FileManager.vue 迁出；选中/测试/菜单动作经 emits 回传宿主。
import { Refresh, Plus } from '@element-plus/icons-vue'
import { useI18n } from 'vue-i18n'
import EmptyState from '@/components/EmptyState.vue'
import LoadFailure from '@/components/LoadFailure.vue'
import type { StorageItem } from '@/composables/useFileManager'

const { t } = useI18n()

defineProps<{
  list: StorageItem[]
  loading: boolean
  drivesFailed?: boolean
  fsFailed?: boolean
  fsForbidden?: boolean
  current: StorageItem | null
  itemKey: (it: StorageItem) => string
  itemIcon: (it: StorageItem) => string
  itemLabel: (it: StorageItem) => string
  statusOf: (it: StorageItem) => string
}>()

const emit = defineEmits<{
  (e: 'select', it: StorageItem): void
  (e: 'test', it: StorageItem): void
  (e: 'menu', command: string, it: StorageItem): void
  (e: 'refresh'): void
  (e: 'create'): void
}>()
</script>

<template>
  <aside class="fm-sidebar">
    <div class="sb-head">
      <span>{{ t('filemanager.storages') }}</span>
      <!-- HIG icons.md › Best practices：纯图标按钮必须有无障碍名，否则读屏只念「按钮」。 -->
      <el-button
        size="small"
        :icon="Refresh"
        circle
        :loading="loading"
        :aria-label="t('common.refresh')"
        :title="t('common.refresh')"
        @click="emit('refresh')"
      />
    </div>
    <div v-if="list.length || loading" v-loading="loading" class="sb-list">
      <div
        v-for="it in list"
        :key="itemKey(it)"
        class="sb-item"
        :class="{ active: current && itemKey(current) === itemKey(it) }"
      >
        <button
          type="button"
          class="sb-select"
          :aria-pressed="!!current && itemKey(current) === itemKey(it)"
          @click="emit('select', it)"
        >
          <SptIcon :name="itemIcon(it)" :size="22" aria-hidden="true" />
          <span class="sb-main">
            <span class="sb-name">{{
              it.kind === 'fs' ? it.fs.name : it.drive.name
            }}</span>
            <span class="sb-type">
              {{ itemLabel(it)
              }}<span v-if="it.kind === 'cloud'" class="ro"
                >·{{ t('filemanager.readonly') }}</span
              >
            </span>
          </span>
          <span
            class="dot"
            :class="statusOf(it)"
            :title="
              statusOf(it) === 'fail'
                ? t('mediaserver.connFailed')
                : statusOf(it) === 'ok'
                  ? t('mediaserver.connOk')
                  : t('filemanager.checking')
            "
            role="img"
            :aria-label="
              statusOf(it) === 'ok'
                ? t('mediaserver.connOk')
                : statusOf(it) === 'fail'
                  ? t('mediaserver.connFailed')
                  : t('filemanager.checking')
            "
            ><SptIcon
              :name="
                statusOf(it) === 'ok'
                  ? 'check'
                  : statusOf(it) === 'fail'
                    ? 'alert-triangle'
                    : 'clock'
              "
              :size="16"
              aria-hidden="true"
          /></span>
        </button>
        <el-dropdown
          trigger="click"
          placement="bottom-end"
          @command="(c: string) => emit('menu', c, it)"
        >
          <button
            type="button"
            class="sb-more"
            :aria-label="`${t('filemanager.more')} · ${it.kind === 'fs' ? it.fs.name : it.drive.name}`"
          >
            ⋯
          </button>
          <template #dropdown>
            <el-dropdown-menu>
              <el-dropdown-item command="test">{{
                t('mediaserver.testConn')
              }}</el-dropdown-item>
              <template v-if="it.kind === 'fs'">
                <el-dropdown-item command="edit">{{
                  t('common.edit')
                }}</el-dropdown-item>
                <el-dropdown-item command="delete" divided>{{
                  t('filemanager.deleteStorage')
                }}</el-dropdown-item>
              </template>
              <el-dropdown-item v-else disabled>{{
                t('filemanager.manageInCloudPage')
              }}</el-dropdown-item>
            </el-dropdown-menu>
          </template>
        </el-dropdown>
      </div>
      <div v-if="fsForbidden" class="sb-fail">
        {{ t('filemanager.storagesAdminOnly') }}
      </div>
      <div v-else-if="fsFailed" class="sb-fail">{{ t('common.loadFailed') }}</div>
      <div v-if="drivesFailed" class="sb-fail">{{ t('common.loadFailed') }}</div>
    </div>
    <LoadFailure v-else-if="drivesFailed || fsFailed"
      :title="t('common.loadFailed')" @retry="emit('refresh')" />
    <EmptyState v-else-if="fsForbidden" class="solid-card"
      :title="t('filemanager.storagesAdminOnly')" />
    <EmptyState v-else class="solid-card"
      :title="t('filemanager.noStorageTitle')"
      :description="t('filemanager.noStorageDesc')">
      <el-button type="primary" :icon="Plus" @click="emit('create')">
        {{ t('filemanager.addStorage') }}
      </el-button>
    </EmptyState>
    <div v-if="list.length && !fsForbidden" class="sb-actions">
      <el-button :icon="Plus" @click="emit('create')">{{
        t('filemanager.addStorage')
      }}</el-button>
    </div>
  </aside>
</template>

<style scoped>
.fm-sidebar {
  flex: 0 0 220px;
  display: flex;
  flex-direction: column;
  gap: 10px;
}
.sb-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  font-weight: 700;
  font-size: 14px;
  padding: 0 4px;
}
.sb-list {
  flex: 1;
  overflow-y: auto;
  display: flex;
  flex-direction: column;
  gap: 4px;
  padding: 6px;
  border: 1px solid var(--glass-border);
  border-radius: 10px;
  background: var(--color-surface);
}
.sb-item {
  display: flex;
  align-items: center;
  gap: 0;
  padding: 2px 4px;
  border-radius: 8px;

  transition: background var(--dur-fast) var(--ease-out-smooth);
}
.sb-item:hover {
  background: var(--color-primary-soft);
}
.sb-item.active {
  background: var(--color-primary-soft);
  color: var(--pt-info-fg);
}
.sb-icon {
  font-size: 20px;
}
.sb-main {
  flex: 1;
  min-width: 0;
}
.sb-name {
  font-weight: 600;
  font-size: 13px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.sb-type {
  font-size: 12px;
  color: var(--color-text-muted);
  text-transform: uppercase;
}
.sb-type .ro {
  color: var(--pt-warn-fg);
  text-transform: none;
  margin-left: 3px;
}
.sb-fail {
  font-size: 12px;
  color: var(--pt-warn-fg);
  padding: 6px 8px 0;
}
.sb-actions {
  display: flex;
  flex-direction: column;
  gap: 6px;
}
.sb-actions .el-button {
  width: 100%;
}

.sb-select,
.sb-more {
  background: transparent;
  color: inherit;
  font: inherit;
  cursor: pointer;
  border: none;
  border-radius: var(--radius-control);
  min-height: 44px;
}
.sb-select {
  display: flex;
  align-items: center;
  gap: 8px;
  text-align: start;
  flex: 1;
  min-width: 0;
}
.sb-select svg {
  flex: none;
}
.sb-main {
  display: grid;
}
.sb-more {
  min-width: 44px;
  font-size: 20px;
}
.sb-more:hover {
  background: var(--color-primary-soft);
}
.dot {
  font-weight: bold;
  color: var(--color-text-muted);
}
.dot.ok {
  color: var(--pt-success-fg);
}
.dot.fail {
  color: var(--pt-danger-fg);
}
@media (max-width: 760px) {
  .fm-sidebar {
    flex: none;
    gap: 6px;
  }
  .sb-list {
    max-height: 160px;
  }
  .sb-head .el-button,
  .sb-actions .el-button {
    min-height: 44px;
    min-width: 44px;
  }
}
</style>
