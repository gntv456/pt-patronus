<!--
  SPDX-License-Identifier: AGPL-3.0-or-later
  Copyright (C) 2026 The PTPatronus Authors
-->

<script setup lang="ts">
/**
 * 搜索页「确认下载」弹窗：信息预览 + 下载器/分类选择 + 高级选项 + 推送成功态。
 * 受控弹窗：v-model 控制显隐，业务状态由父组件/composable 管理。
 */
import { formatTorrentSize } from '@/utils/torrentMeta'
import PushSetup from '@/components/search/PushSetup.vue'
import { useI18n } from 'vue-i18n'
import { dlTypeLabel } from '@/composables/useSearchPush'
import type { Downloader } from '@/api/downloader'

const { t } = useI18n()

const visible = defineModel<boolean>({ required: true })

defineProps<{
  row: {
    title: string
    subtitle?: string
    size?: string
    seeders?: number
    leechers?: number
    free?: boolean
    site_name?: string
  } | null
  subtitle: string
  downloaders: Downloader[]
  categories: string[]
  listFailed: boolean
  loading: boolean
  pushedDlName: string
}>()

// 可写状态用 v-model:xxx 双向绑定到父组件的 ref。
const selectedDl = defineModel<number | null>('selectedDl', { default: null })
const selectedCategory = defineModel<string>('selectedCategory', { default: '' })
const savePath = defineModel<string>('savePath', { default: '' })
const showAdvanced = defineModel<boolean>('showAdvanced', { default: false })
const paused = defineModel<boolean>('paused', { default: false })

const emit = defineEmits<{
  confirm: []
  retry: []
  gotoDownloaderTasks: []
  close: []
}>()
</script>

<template>
  <el-dialog
    v-model="visible"
    :title="t('spd.title')"
    width="min(520px, 94vw)"
    append-to-body
    align-center
    class="search-push-dialog"
    @closed="emit('close')"
  >
    <template #header>
      <div class="sp-header">
        <div class="sp-title-main">{{ t('spd.title') }}</div>
        <div v-if="subtitle" class="sp-title-sub text-muted">{{ subtitle }}</div>
      </div>
    </template>

    <div v-if="pushedDlName" class="sp-ok">
      <p>
        {{ t('spd.pushedTo') }} <b>{{ pushedDlName }}</b>
      </p>
      <div class="text-muted small">{{ t('spd.pushedHint') }}</div>
      <div class="sp-actions">
        <el-button type="primary" @click="emit('gotoDownloaderTasks')">{{ t('spd.viewTasks') }}</el-button>
        <el-button @click="emit('close')">{{ t('common.close') }}</el-button>
      </div>
    </div>

    <div v-else v-loading="loading" :aria-busy="loading" class="sp-body">
      <div v-if="row" class="sp-meta">
        <div class="sp-t-title" :title="row.title">
          {{ row.title }}
          <span class="up">↑{{ row.seeders ?? 0 }}</span>
          <span class="down">↓{{ row.leechers ?? 0 }}</span>
        </div>
        <div v-if="row.subtitle" class="sp-t-sub text-muted" :title="row.subtitle">
          {{ row.subtitle }}
        </div>
        <div class="sp-chips">
          <span v-if="formatTorrentSize(row.size)" class="sp-size">{{ formatTorrentSize(row.size) }}</span>
          <span v-if="row.free" class="sp-free">FREE</span>
          <span v-if="row.site_name" class="sp-site text-muted">{{ row.site_name }}</span>
        </div>
      </div>

      <PushSetup
        v-if="!loading && !downloaders.length"
        :failed="listFailed"
        @retry="emit('retry')"
      />
      <template v-else-if="downloaders.length">
        <div class="sp-fields">
          <div class="sp-field">
            <label>{{ t('spd.downloader') }}</label>
            <el-select
              v-model="selectedDl" :aria-label="t('spd.downloader')"
              :disabled="loading" :placeholder="t('spd.dlPh')"
              style="width: 100%"
            >
              <el-option
                v-for="d in downloaders"
                :key="d.id"
                :label="d.name + (d.is_default ? t('spd.defaultSuffix') : '') + ' · ' + (dlTypeLabel[d.type] ?? d.type)"
                :value="d.id"
              />
            </el-select>
          </div>
          <div class="sp-field">
            <label>{{ t('spd.saveDir') }}</label>
            <el-select
              v-model="selectedCategory"
              :aria-label="t('spd.saveDir')"
              :disabled="loading"
              clearable
              filterable
              allow-create
              default-first-option
              :placeholder="t('spd.autoDir')"
              style="width: 100%"
            >
              <el-option :label="t('spd.autoDir')" value="" />
              <el-option v-for="c in categories" :key="c" :label="c" :value="c" />
            </el-select>
          </div>
        </div>

        <button type="button" class="sp-adv-toggle" :aria-expanded="showAdvanced" :disabled="loading" @click="showAdvanced = !showAdvanced">
          {{ showAdvanced ? t('spd.hideAdv') : t('spd.showAdv') }}
        </button>
        <div v-if="showAdvanced" class="sp-advanced">
          <div class="sp-field">
            <label>{{ t('spd.customPath') }}</label>
            <el-input v-model="savePath" :aria-label="t('spd.customPath')" :disabled="loading" :placeholder="t('spd.pathPh')" clearable />
          </div>
          <div class="sp-field row">
            <label>{{ t('spd.paused') }}</label>
            <el-switch v-model="paused" :aria-label="t('spd.paused')" :disabled="loading" />
          </div>
        </div>

        <el-button
          type="primary"
          size="large"
          class="sp-start"
          :loading="loading"
          :disabled="!downloaders.length || selectedDl == null"
          @click="emit('confirm')"
        >
          ⬇ {{ t('spd.startDownload') }}
        </el-button>
      </template>
    </div>
  </el-dialog>
</template>

<style scoped>
/* 搜索页确认下载弹窗 */
.sp-header {
  min-width: 0;
}
.sp-title-main {
  font-size: var(--fs-lg);
  font-weight: 700;
  line-height: 1.3;
}
.sp-title-sub {
  margin-top: 2px;
  font-size: var(--fs-xs);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.sp-body {
  display: flex;
  flex-direction: column;
  gap: var(--sp-3);
}
.sp-meta {
  display: flex;
  flex-direction: column;
  gap: var(--sp-1);
}
.sp-t-title {
  font-size: var(--fs-body);
  font-weight: 600;
  line-height: 1.45;
  word-break: break-word;
}
.sp-t-title .up {
  color: var(--pt-success-fg);
  margin-left: 8px;
  font-size: var(--fs-xs);
  font-weight: 700;
}
.sp-t-title .down {
  color: var(--pt-warn);
  margin-left: 6px;
  font-size: var(--fs-xs);
  font-weight: 700;
}
.sp-t-sub {
  font-size: var(--fs-xs);
  line-height: 1.45;
  color: var(--text-muted);
  display: -webkit-box;
  -webkit-line-clamp: 3;
  -webkit-box-orient: vertical;
  overflow: hidden;
  word-break: break-word;
}
.sp-chips {
  display: flex;
  flex-wrap: wrap;
  gap: var(--sp-2);
  align-items: center;
}
.sp-size {
  display: inline-block;
  padding: 1px 8px;
  border-radius: var(--radius-2xs);
  background: var(--pt-primary-bg);
  color: var(--pt-info-fg);
  font-size: var(--fs-2xs);
  font-weight: 700;
}
.sp-free {
  display: inline-block;
  padding: 1px 8px;
  border-radius: var(--radius-pill);
  background: var(--pt-success-bg);
  color: var(--pt-success-fg);
  font-size: var(--fs-2xs);
  font-weight: 700;
}
.sp-site {
  font-size: var(--fs-xs);
}
.sp-fields {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: var(--sp-2);
}
@media (max-width: 520px) {
  .sp-fields {
    grid-template-columns: 1fr;
  }
}
.sp-field label {
  display: block;
  font-size: var(--fs-xs);
  color: var(--text-muted);
  margin-bottom: 4px;
}
.sp-field.row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--sp-3);
}
.sp-field.row label {
  margin: 0;
}
.sp-adv-toggle {
  align-self: flex-start;
  background: transparent;
  border: 0;
  color: var(--pt-primary);
  font-size: var(--fs-xs);
  font-weight: 600;
  cursor: pointer;
  padding: 0;
}
.sp-advanced {
  display: flex;
  flex-direction: column;
  gap: var(--sp-2);
  padding: 10px 12px;
  border-radius: var(--radius-sm);
  background: var(--surface-muted, rgba(0, 0, 0, 0.03));
}
.sp-start {
  width: 100%;
  font-weight: 700;
}
.sp-ok p {
  margin: 0 0 8px;
}
.sp-actions {
  display: flex;
  justify-content: flex-end;
  gap: var(--sp-2);
  margin-top: 14px;
}
</style>
