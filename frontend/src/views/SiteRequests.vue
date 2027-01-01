<!--
  SPDX-License-Identifier: AGPL-3.0-or-later
  Copyright (C) 2026 The PTPatronus Authors
-->

<template>
  <div class="page site-results">
    <div class="head">
      <div>
        <h2 class="title">{{ t('siterequests.title') }}</h2>
        <span class="text-muted hint">{{ t('siterequests.hint') }}</span>
      </div>
      <div style="display: flex; gap: 8px; align-items: center">
        <el-checkbox
          v-model="filled"
          size="small"
          @change="load">{{ t('siterequests.filledOnly') }}</el-checkbox>
        <el-button
          :loading="loading"
          @click="load">{{ t('common.refresh') }}</el-button>
      </div>
    </div>

    <div v-loading="loading" class="card solid-card list-card">
      <template v-if="groups.length">
        <div v-for="g in groups" :key="g.site_id" class="site-group">
          <div class="site-head">
            <span class="site-name">{{ g.site_name }}</span>
            <el-tag size="small" type="info">
              {{ t('siterequests.count', { n: g.requests.length }) }}
            </el-tag>
            <span
              v-if="g.error"
              class="err small">{{ friendlySiteError(g.error) }}</span>
          </div>
          <el-table
            :data="g.requests"
            size="small"
            :empty-text="
              g.error
                ? t('siterequests.emptyFailed')
                : t('siterequests.emptySite')
            "
          >
            <el-table-column
              :label="t('siterequests.colTitle')"
              min-width="220">
              <template #default="{ row }">
                <a
                  v-if="row.detail_url"
                  :href="absUrl(g, row.detail_url)"
                  target="_blank"
                  rel="noopener"
                  class="req-link"
                  >{{ row.title }}</a
                >
                <span v-else>{{ row.title }}</span>
              </template>
            </el-table-column>
            <el-table-column :label="t('cloud.status')" min-width="90">
              <template #default="{ row }">
                <el-tag
                  size="small"
                  :type="row.filled ? 'success' : 'warning'">{{
                  row.filled ? t('siterequests.filled') : t('siterequests.open')
                }}</el-tag>
              </template>
            </el-table-column>
            <el-table-column
              prop="votes"
              :label="t('siterequests.votes')"
              min-width="70"
              />
            <el-table-column
              prop="time_added"
              :label="t('siterequests.addedAt')"
              min-width="130"
              />
          </el-table>
        </div>
      </template>
      <LoadFailure v-else-if="loadFailed" :title="t('siterequests.loadFailed')"
        @retry="load" />
      <SiteResultsEmpty v-else-if="!loading && !groups.length"
        :title="t('siterequests.emptyTitle')"
        :site-count="siteCount"
      />
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { siteApi, type SiteRequestResult } from '@/api/site'
import SiteResultsEmpty from '@/components/SiteResultsEmpty.vue'
import LoadFailure from '@/components/LoadFailure.vue'
import { friendlySiteError } from '@/utils/siteError'

const { t } = useI18n()

// 站点求种请求：跨站聚合展示。低频查看，无缓存现取。
const loading = ref(true)
const loadFailed = ref(false)
const siteCount = ref<number>()
const filled = ref(false)
const results = ref<SiteRequestResult[]>([])
// 基地址映射：detail_url 是相对路径，跳转时按站点拼绝对地址（从 site.list 取 base_url）。
const baseURLs = ref<Record<number, string>>({})

const groups = computed(() =>
  results.value.filter((g) => g.requests.length || g.error),
)

function absUrl(g: SiteRequestResult, href: string) {
  if (/^https?:\/\//.test(href)) return href
  const base = baseURLs.value[g.site_id]
  return base ? base.replace(/\/$/, '') + '/' + href.replace(/^\//, '') : href
}

async function load() {
  loading.value = true
  loadFailed.value = false
  try {
    const [rs, sites] = await Promise.all([
      siteApi.siteRequests(filled.value),
      siteApi.list().catch(() => undefined),
    ])
    siteCount.value = sites?.length
    for (const s of sites ?? []) baseURLs.value[s.id] = s.base_url
    results.value = rs
  } catch {
    loadFailed.value = true
  } finally {
    loading.value = false
  }
}

onMounted(load)
</script>

<style scoped>
.page {
  display: flex;
  flex-direction: column;
  gap: var(--sp-4);
}
.head {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  gap: var(--sp-3);
  flex-wrap: wrap;
}
.title {
  margin: 4px 0;
  font-size: var(--fs-title);
  font-weight: 700;
}
.hint {
  font-size: var(--fs-body);
}
.list-card {
  padding: 12px 16px;
  display: flex;
  flex-direction: column;
  gap: 16px;
}
.site-head {
  display: flex;
  align-items: center;
  gap: 10px;
  margin-bottom: 6px;
}
.site-name {
  font-weight: 700;
}
.err {
  color: var(--pt-warn-fg);
}
.req-link {
  color: var(--pt-primary);
  text-decoration: none;
}
.req-link:hover {
  text-decoration: underline;
}
</style>
