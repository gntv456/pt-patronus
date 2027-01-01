<!-- SPDX-License-Identifier: AGPL-3.0-or-later -->
<script setup lang="ts">
import { ArrowDown } from '@element-plus/icons-vue'
import { useI18n } from 'vue-i18n'
import type { FileEntry } from '@/api/filemanager'
const { t } = useI18n()
defineProps<{
  e: FileEntry
  href: string
  archive: boolean
  local: boolean
}>()
const emit = defineEmits<{ command: [name: string] }>()
</script>
<template>
  <el-dropdown
    trigger="click"
    placement="bottom-end"
    @command="emit('command', $event)"
  >
    <el-button
      class="file-more"
      text
      :aria-label="`${t('filemanager.more')} · ${e.name}`"
    >
      {{ t('filemanager.more') }}<el-icon><ArrowDown /></el-icon>
    </el-button>
    <template #dropdown>
      <el-dropdown-menu class="file-menu">
        <el-dropdown-item v-if="!e.is_dir" command="preview">{{
          t('filemanager.preview')
        }}</el-dropdown-item>
        <el-dropdown-item v-if="!e.is_dir" command="edit">{{
          t('common.edit')
        }}</el-dropdown-item>
        <el-dropdown-item v-if="!e.is_dir" class="file-download">
          <a :href="href" target="_blank" rel="noopener">{{
            t('harem.down')
          }}</a>
        </el-dropdown-item>
        <el-dropdown-item command="rename">{{
          t('filemanager.rename')
        }}</el-dropdown-item>
        <el-dropdown-item command="move">{{
          t('filemanager.move')
        }}</el-dropdown-item>
        <el-dropdown-item command="copy">{{
          t('filemanager.copy')
        }}</el-dropdown-item>
        <el-dropdown-item v-if="local" command="archive">{{
          t('filemanager.archive')
        }}</el-dropdown-item>
        <el-dropdown-item v-if="local && archive" command="extract">{{
          t('filemanager.extract')
        }}</el-dropdown-item>
        <el-dropdown-item v-if="local" command="chmod">{{
          t('harem.permission')
        }}</el-dropdown-item>
        <el-dropdown-item v-if="e.is_dir" command="dirsize">{{
          t('filemanager.calcSize')
        }}</el-dropdown-item>
        <el-dropdown-item command="delete" divided class="file-delete">{{
          t('common.delete')
        }}</el-dropdown-item>
      </el-dropdown-menu>
    </template>
  </el-dropdown>
</template>
<style scoped>
.file-more.el-button {
  padding: 6px;
  color: var(--pt-info-fg);
  min-height: 44px;
}
</style>
