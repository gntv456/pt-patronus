<!--
  SPDX-License-Identifier: AGPL-3.0-or-later
  Copyright (C) 2026 The PTPatronus Authors
-->

<script setup lang="ts">
// 表单对象经 props 传入并双向编辑(宿主 ref 直改深层字段),整文件豁免。
/* eslint-disable vue/no-mutating-props */
// Subscriptions 的「全局默认设置」对话框（从 Subscriptions.vue 拆出；行为不变）。
import { useI18n } from 'vue-i18n'
import SiteFilterDialog from '@/components/SiteFilterDialog.vue'
import type { GlobalDefaults } from '@/api/subscribe'

defineModel<boolean>('open', { default: false })

defineProps<{
  form: GlobalDefaults
  saving: boolean
  allSites: { id: number; name: string }[]
}>()

const emit = defineEmits<{
  'update:open': [v: boolean]
  save: []
}>()

const PROMO_OPTIONS = [
  { value: 'free', label: 'Free' },
  { value: '2xfree', label: '2xFree' },
  { value: '2x', label: '2x' },
  { value: 'discount', label: 'Discount' },
  { value: '2xdiscount', label: '2xDiscount' },
]

const { t } = useI18n()
</script>

<template>
        <el-dialog
          :model-value="open"
          @update:model-value="emit('update:open', $event)"
          :title="t('subscriptions.globalTitle')"
          width="540px"
          append-to-body
          top="6vh"
          class="global-subscribe-dialog"
        >
          <div class="text-muted small" style="margin-bottom: 12px">
            {{ t('subscriptions.globalDesc') }}
          </div>
          <div class="gd-row">
            <span class="small gd-label">{{ t('subscriptions.resolution') }}</span>
            <el-input
              v-model="form.resolution"
              :aria-label="t('subscriptions.resolution')"
              size="small"
              style="width: 160px"
              :placeholder="t('subscriptions.unlimited')"
            />
            <span class="small text-muted">{{ t('subscriptions.globalResHint') }}</span>
          </div>
          <div class="gd-row">
            <span class="small gd-label">{{ t('subscriptions.ratingGuard') }}</span>
            <el-switch v-model="form.enable_rating_guard"
              :aria-label="t('subscriptions.ratingGuard')" size="small" />
            <span class="small text-muted">{{ t('subscriptions.globalRatingHint') }}</span>
          </div>
          <div class="gd-row">
            <span class="small gd-label">{{ t('subscriptions.bestVersion') }}</span>
            <el-switch v-model="form.best_version"
              :aria-label="t('subscriptions.bestVersion')" size="small" />
            <span class="small text-muted">{{ t('subscriptions.globalBestHint') }}</span>
          </div>
          <div class="gd-row">
            <span class="small gd-label">{{ t('subscriptions.officialOnly') }}</span>
            <el-switch v-model="form.official_only"
              :aria-label="t('subscriptions.officialOnly')" size="small" />
            <span class="small text-muted">{{ t('subscriptions.globalOfficialHint') }}</span>
          </div>
          <div class="gd-row">
            <span class="small gd-label">{{ t('subscriptions.promoTypes') }}</span>
            <el-select
              v-model="form.promo_types"
              :aria-label="t('subscriptions.promoTypes')"
              multiple
              collapse-tags
              collapse-tags-tooltip
              size="small"
              style="width: 240px"
              :placeholder="t('subscriptions.unlimited')"
            >
              <el-option v-for="o in PROMO_OPTIONS" :key="o.value" :label="o.label" :value="o.value" />
            </el-select>
            <span class="small text-muted">{{ t('subscriptions.emptyUnlimited') }}</span>
          </div>
          <div class="gd-row">
            <span class="small gd-label">{{ t('subscriptions.sites') }}</span>
            <SiteFilterDialog
              :model-value="form.site_ids"
              :sites="allSites"
              :title="t('subscriptions.globalSitesTitle')"
              @update:model-value="(ids: number[]) => (form.site_ids = ids)"
            >
              <span class="small">{{
                form.site_ids.length
                  ? t('subscriptions.nSites', { n: form.site_ids.length })
                  : t('subscriptions.allSites')
              }}</span>
            </SiteFilterDialog>
            <span class="small text-muted">{{ t('subscriptions.sitesEmptyHint') }}</span>
          </div>
          <template #footer>
            <el-button @click="emit('update:open', false)">{{ t('common.cancel') }}</el-button>
            <el-button type="primary" :loading="saving" @click="emit('save')">{{ t('common.save') }}</el-button>
          </template>
        </el-dialog>
</template>

<style scoped>
.gd-row {
  display: grid;
  grid-template-columns: minmax(0, 1fr) auto;
  gap: 4px 12px;
  align-items: center;
  border-top: 1px solid var(--color-border);
  padding: 10px 0;
  line-height: 1.5;
  overflow-wrap: anywhere;
}
.gd-label {
  font-weight: 600;
}
.gd-row .text-muted {
  grid-column: 1 / -1;
  font-size: var(--fs-sm);
}
.gd-row :deep(.scope-filter-btn) {
  margin: 0;
  min-width: 44px;
}
.gd-row .el-switch {
  min-width: 44px;
  min-height: 44px;
  justify-content: center;
}
@media (max-width: 520px) {
  .gd-row :is(.el-input, .el-select) {
    grid-column: 1 / -1;
    width: 100% !important;
  }
}
</style>
