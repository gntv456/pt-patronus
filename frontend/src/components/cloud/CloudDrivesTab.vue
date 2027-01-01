<!--
  SPDX-License-Identifier: AGPL-3.0-or-later
  Copyright (C) 2026 The PTPatronus Authors
-->

<script setup lang="ts">
// Cloud.vue 的「网盘」tab：驱动卡片列表 + 测试/配额/浏览/整理/修复操作（从 Cloud.vue 拆出）。
import EmptyState from '@/components/EmptyState.vue'
import LoadFailure from '@/components/LoadFailure.vue'
import { useI18n } from 'vue-i18n'
import { TYPE_LABEL, type CloudDrive } from '@/api/cloud'

defineProps<{
  drives: CloudDrive[]
  failed?: boolean
  mode: string
  testing: number | null
  repairing: boolean
  loading: boolean
  quotas: Record<number, { used?: number; total?: number }>
  fmtSize: (n?: number) => string
}>()

const emit = defineEmits<{
  retry: []
  test: [d: CloudDrive]
  quota: [d: CloudDrive]
  browse: [d: CloudDrive]
  create: []
  edit: [d: CloudDrive]
  remove: [d: CloudDrive]
  auth: []
  repair: []
  generate: [d: unknown]
}>()

const { t } = useI18n()
</script>

<template>
      <!-- 网盘 -->
      <el-tab-pane :label="t('cloud.tabDrives')" name="drives">
        <div v-loading="loading" class="grid">
          <div
            v-for="d in drives"
            :key="d.id"
            class="solid-card solid-card-hover card">
            <div class="card-head">
              <GlassIcon name="cloud" :size="34" from="#4cc9f0" to="#4361ee" />
              <div class="card-title">
                <div class="name">
                  {{ d.name }}
                  <el-tag
                    size="small"
                    effect="plain">{{ TYPE_LABEL[d.type] }}</el-tag>
                  <el-tag
                    v-if="d.is_default"
                    size="small"
                    type="success">{{ t('cloud.defaultTag') }}</el-tag>
                </div>
                <div class="meta">
                  {{ t('cloud.rootPath') }}：{{ d.root_path || '/' }}
                </div>
                <div v-if="quotas[d.id]" class="meta">
                  {{ t('cloud.quota') }}：
                  {{ fmtSize(quotas[d.id].used) }} /
                  {{ fmtSize(quotas[d.id].total) }}
                </div>
              </div>
            </div>
            <div class="actions">
              <el-button
                size="small"
                :loading="testing === d.id"
                @click="emit('test', d)">{{
                t('cloud.testConn')
              }}</el-button>
              <el-button
                size="small"
                @click="emit('quota', d)">{{ t('cloud.viewQuota') }}</el-button>
              <el-button
                size="small"
                @click="emit('browse', d)">{{ t('cloud.browse') }}</el-button>
              <el-button
                size="small"
                @click="emit('edit', d)">{{ t('common.edit') }}</el-button>
              <el-button
                size="small"
                type="danger"
                plain
                @click="emit('remove', d)">{{ t('common.delete') }}</el-button>
            </div>
          </div>
          <LoadFailure
            v-if="failed && !loading"
            :title="t('cloud.loadDrivesFailed')"
            @retry="emit('retry')"
          />
          <EmptyState
            v-else-if="!drives.length && !loading"
            :title="t('cloud.emptyTitle')"
            :description="t('cloud.emptyDesc')"
          >
            <el-button
              type="primary"
              @click="emit('create')">{{ t('cloud.addDrive2') }}</el-button>
            <el-button @click="emit('auth')">
              {{ t('cloud.qrAuth115') }}
            </el-button>
          </EmptyState>
          <div v-if="drives.length" class="actions">
            <el-button
              @click="emit('repair')"
              :loading="repairing">{{ t('cloud.strmRepair') }}</el-button>
          </div>
        </div>
      </el-tab-pane>
</template>

<style scoped src="../../views/Cloud.css"></style>
