<!-- SPDX-License-Identifier: AGPL-3.0-or-later -->
<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import SptIcon from '@/components/SptIcon.vue'

defineProps<{ title: string; detail?: string }>()
defineEmits<{ retry: [] }>()
const { t } = useI18n()
</script>

<template>
  <div class="load-failure solid-card" role="alert">
    <SptIcon name="alert-triangle" :size="20" aria-hidden="true" />
    <div class="message">
      <strong>{{ title }}</strong>
      <div v-if="detail && detail !== title" class="text-muted">
        {{ detail }}
      </div>
    </div>
    <el-button @click="$emit('retry')">{{ t('common.retry') }}</el-button>
  </div>
</template>

<style scoped>
.load-failure {
  display: flex;
  align-items: center;
  gap: var(--sp-3);
  padding: var(--sp-4);
}
.load-failure > svg {
  flex: none;
  color: var(--pt-danger);
}
.message {
  flex: 1;
  min-width: 0;
  overflow-wrap: anywhere;
  line-height: 1.6;
}
.message .text-muted {
  font-size: var(--fs-sm);
}
</style>
