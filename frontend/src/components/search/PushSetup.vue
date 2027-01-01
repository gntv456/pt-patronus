<!-- SPDX-License-Identifier: AGPL-3.0-or-later -->
<script setup lang="ts">
import { useI18n } from 'vue-i18n'
const { t } = useI18n()
defineProps<{ failed: boolean }>()
const emit = defineEmits<{ retry: [] }>()
</script>

<template>
  <div class="push-setup">
    <span role="status">{{
      t(failed ? 'downloaders.loadFailed' : 'spd.noDlHint')
    }}</span>
    <el-button v-if="failed" @click="emit('retry')">{{
      t('downloaders.retry')
    }}</el-button>
    <router-link
      v-else
      class="el-button el-button--primary"
      to="/downloaders?create=1"
    >
      {{ t('dashboard.addDownloader') }}
    </router-link>
  </div>
</template>

<style scoped>
.push-setup {
  display: grid;
  justify-items: center;
  text-align: center;
  gap: var(--sp-3);
}
.push-setup .el-button { min-height: 44px; }
</style>
