<!--
  SPDX-License-Identifier: AGPL-3.0-or-later
  Copyright (C) 2026 The PTPatronus Authors
-->

<script setup lang="ts">
// 只根据实际缺少的配置给建议；今日无下载、无订阅命中并不代表尚未接入。
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import type { Workbench } from '@/api/dashboard'
import SptIcon from '@/components/SptIcon.vue'

const props = defineProps<{
  wb: Workbench | null
  siteCount?: number
  downloaderCount?: number
}>()
const { t } = useI18n()
const router = useRouter()

const DISMISS_KEY = 'pt.nextAction.dismissed'

const dismissed = ref(localStorage.getItem(DISMISS_KEY) === '1')

const current = computed(() => {
  const wb = props.wb
  if (!wb || dismissed.value) return null
  if (props.siteCount === 0) return { key: 'sites', route: '/sites?create=1' }
  if (props.siteCount && wb.summary.sites_active === 0) {
    return { key: 'enable', route: '/sites' }
  }
  if (wb.summary.sites_active && props.downloaderCount === 0) {
    return { key: 'downloaders', route: '/downloaders?create=1' }
  }
  return null
})

function dismiss() {
  dismissed.value = true
  localStorage.setItem(DISMISS_KEY, '1')
}
</script>

<template>
  <div
    v-if="current"
    class="next-action"
    role="region"
    :aria-label="t('wb.next.title')"
  >
    <SptIcon name="arrow-right" :size="16" class="na-ico" aria-hidden="true" />
    <div class="na-body">
      <span class="na-title">{{ t('wb.next.title') }}</span>
      <span class="na-desc">{{ t('wb.next.' + current.key) }}</span>
    </div>
    <el-button
      class="na-go"
      type="primary"
      plain
      @click="router.push(current.route)"
    >
      {{ t('wb.next.go') }}
    </el-button>
    <button
      type="button"
      class="na-close"
      :aria-label="t('wb.next.dismiss')"
      @click="dismiss"
    >
      <SptIcon name="x" :size="14" aria-hidden="true" />
    </button>
  </div>
</template>

<style scoped>
.next-action {
  display: flex;
  align-items: center;
  gap: var(--space-3);
  padding: var(--space-2) var(--space-3);
  margin-bottom: var(--space-3);
  background: var(--color-primary-soft);
  border: 1px solid var(--color-border);
  border-radius: var(--radius-card);
}
.na-ico {
  color: var(--color-primary);
  flex: none;
}
.na-body {
  display: flex;
  flex-wrap: wrap;
  align-items: baseline;
  gap: var(--space-2);
  min-width: 0;
  flex: 1;
}
.na-title {
  font-size: var(--fs-sm);
  font-weight: 600;
  color: var(--color-text);
  flex: none;
}
.na-desc {
  font-size: var(--fs-xs);
  color: var(--color-text-secondary);
  overflow-wrap: anywhere;
}
.na-go { min-height: 44px; }
.na-close {
  border: 0;
  background: transparent;
  color: var(--color-text-muted);
  cursor: pointer;
  min-width: 44px;
  min-height: 44px;
  padding: 2px 6px;
  border-radius: var(--radius-control);
  font-size: var(--fs-xs);
}
.na-close:hover {
  background: var(--color-surface-hover);
}
</style>
