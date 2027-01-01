<!--
  SPDX-License-Identifier: AGPL-3.0-or-later
  Copyright (C) 2026 The PTPatronus Authors
-->

<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { ElMessage, ElMessageBox } from 'element-plus'
import { medalWallApi, type Medal } from '@/api/medal-wall'
import SiteResultsEmpty from '@/components/SiteResultsEmpty.vue'
import LoadFailure from '@/components/LoadFailure.vue'
import SiteFilterDialog from '@/components/SiteFilterDialog.vue'
import SptIcon from '@/components/SptIcon.vue'
import { friendlySiteError } from '@/utils/siteError'

const { t } = useI18n()
const medals = ref<Medal[]>([])
const loading = ref(true)
const loadFailed = ref(false)
const filter = ref<string>('all') // all/owned/available/out_of_stock/wearing
const detail = ref<Medal | null>(null)
const drawer = ref(false)
const acting = ref(false)

let abortCtrl: AbortController | null = null
async function load(refresh = false) {
  abortCtrl?.abort()
  const ctrl = new AbortController()
  abortCtrl = ctrl
  loading.value = true
  loadFailed.value = false
  medals.value = []
  try {
    await medalWallApi.allStream(
      refresh,
      (cards) => {
        medals.value.push(...cards)
      },
      ctrl.signal,
    )
  } catch (e: unknown) {
    if (!ctrl.signal.aborted && (e as Error).name !== 'AbortError') {
      loadFailed.value = true
    }
  } finally {
    if (abortCtrl === ctrl) {
      loading.value = false
      abortCtrl = null
    }
  }
}

// 站点筛选：空=全部，非空=仅选中站点（多选，按 site_id，纯前端筛选）。
const selectedSiteIds = ref<number[]>([])
const sites = computed(() => {
  const map = new Map<number, string>()
  for (const m of medals.value) if (!map.has(m.site_id)) map.set(m.site_id, m.site_name)
  return Array.from(map, ([id, name]) => ({ id, name }))
})
const siteFiltered = computed(() =>
  selectedSiteIds.value.length ? medals.value.filter((m) => selectedSiteIds.value.includes(m.site_id)) : medals.value,
)

const siteIssues = computed(() => siteFiltered.value.filter((m) => Boolean(m.error)))

const filtered = computed(() => {
  const list = siteFiltered.value.filter((m) => !m.error)
  if (filter.value === 'all') return list
  if (filter.value === 'wearing') return list.filter((m) => m.wear_status)
  return list.filter((m) => m.purchase_status.toLowerCase() === filter.value)
})

const counts = computed(() => {
  const cards = siteFiltered.value.filter((m) => !m.error)
  const c = { total: cards.length, owned: 0, available: 0, out_of_stock: 0, wearing: 0 }
  for (const m of cards) {
    if (m.is_owned) c.owned++
    if (m.purchase_status === 'AVAILABLE') c.available++
    if (m.purchase_status === 'OUT_OF_STOCK') c.out_of_stock++
    if (m.wear_status) c.wearing++
  }
  return c
})

const statusLabel = computed<Record<string, string>>(() => ({
  OWNED: t('medalwall.status.owned'),
  AVAILABLE: t('medalwall.status.available'),
  OUT_OF_STOCK: t('medalwall.status.outOfStock'),
  NOT_ON_SALE: t('medalwall.status.notOnSale'),
  GRANT_ONLY: t('medalwall.status.grantOnly'),
  SYNTHESIS: t('medalwall.status.synthesis'),
  DISCONTINUED: t('medalwall.status.discontinued'),
  UNKNOWN: t('medalwall.status.unknown'),
}))
const statusColor: Record<string, string> = {
  OWNED: 'var(--pt-success-fg)',
  AVAILABLE: 'var(--color-primary)',
  OUT_OF_STOCK: 'var(--pt-danger-fg)',
  NOT_ON_SALE: 'var(--color-text-muted)',
  GRANT_ONLY: 'var(--color-text-muted)',
  SYNTHESIS: 'var(--color-primary-hover)',
  DISCONTINUED: 'var(--color-text-muted)',
  UNKNOWN: 'var(--color-text-muted)',
}

function fmtDate(ms?: number) {
  if (!ms) return ''
  return new Date(ms).toLocaleDateString()
}

function openDetail(m: Medal) {
  detail.value = m
  drawer.value = true
}

// 写操作成功后后端已 evict+重抓该站内存缓存，前端 load()（不带 refresh）即命中最新缓存。
async function doAction(action: 'buy' | 'wear' | 'takeOff') {
  if (!detail.value) return
  // 购买消耗站内货币，需二次确认
  if (action === 'buy') {
    const d = detail.value
    try {
      await ElMessageBox.confirm(
        t('medalwall.confirmBuy', { price: d.price, currency: d.currency, name: d.name }),
        t('medalwall.buyTitle'),
        {
          type: 'warning',
          confirmButtonText: t('medalwall.buy'),
          cancelButtonText: t('common.cancel'),
        },
      )
    } catch {
      return // 用户取消
    }
  }
  acting.value = true
  try {
    const res = await medalWallApi[action](detail.value.site_id, detail.value.medal_id)
    if (res.success) {
      ElMessage.success(res.message || t('common.actionOk'))
      drawer.value = false
      await load()
    } else {
      ElMessage.warning(res.message || t('common.actionFailed'))
    }
  } catch (e: unknown) {
    ElMessage.error((e as Error).message || t('common.requestFailed'))
  } finally {
    acting.value = false
  }
}

onMounted(() => load())
onUnmounted(() => abortCtrl?.abort())
</script>

<template>
  <div class="page site-results">
    <div class="head">
      <h2 class="title">{{ t('medalwall.title') }}</h2>
      <el-button :loading="loading" @click="load(true)">{{ t('common.refresh') }}</el-button>
    </div>

    <div v-if="sites.length" class="filter-bar solid-card">
      <SiteFilterDialog v-if="sites.length || selectedSiteIds.length"
          v-model="selectedSiteIds" :sites="sites" :title="t('medalwall.siteFilterTitle')" />
      <button class="filter-chip" :class="{ on: filter === 'all' }" :aria-pressed="filter === 'all'" @click="filter = 'all'">
        {{ t('assessment.filter.all') }} ({{ counts.total }})
      </button>
      <button
        class="filter-chip"
        :class="{ on: filter === 'owned' }"
        :aria-pressed="filter === 'owned'"
        @click="filter = 'owned'"
        style="color: var(--pt-success)"
      >
        {{ t('medalwall.status.owned') }} ({{ counts.owned }})
      </button>
      <button
        class="filter-chip"
        :class="{ on: filter === 'available' }"
        :aria-pressed="filter === 'available'"
        @click="filter = 'available'"
        style="color: var(--pt-primary-2)"
      >
        {{ t('medalwall.status.available') }} ({{ counts.available }})
      </button>
      <button
        class="filter-chip"
        :class="{ on: filter === 'out_of_stock' }"
        :aria-pressed="filter === 'out_of_stock'"
        @click="filter = 'out_of_stock'"
        style="color: var(--pt-danger)"
      >
        {{ t('medalwall.status.outOfStock') }} ({{ counts.out_of_stock }})
      </button>
      <button
        class="filter-chip"
        :class="{ on: filter === 'wearing' }"
        :aria-pressed="filter === 'wearing'"
        @click="filter = 'wearing'"
        style="color: var(--pt-warn)"
      >
        {{ t('medalwall.wearing') }} ({{ counts.wearing }})
      </button>
    </div>

    <details v-if="siteIssues.length" class="site-issues solid-card" :open="counts.total === 0">
      <summary class="issues-head">
        <strong>{{ t('medalwall.siteCheck') }}</strong>
        <span>{{ t('medalwall.issuesCount', { n: siteIssues.length }) }}</span>
      </summary>
      <div class="issue-list">
        <div v-for="issue in siteIssues" :key="`issue-${issue.site_id}`" class="issue-row">
          <span class="issue-site">{{ issue.site_name }}</span>
          <span class="issue-message">{{ friendlySiteError(issue.error) }}</span>
        </div>
      </div>
    </details>

    <el-skeleton v-if="loading && !medals.length" :rows="6" animated />

    <div class="cards">
      <div
        v-a11y-button
        v-for="(m, i) in filtered"
        :key="m.site_id + '-' + m.medal_id + '-' + i"
        class="medal-card solid-card"
        @click="openDetail(m)"
      >
        <div class="img-wrap">
          <img v-if="m.image_small" :src="m.image_small" :alt="m.name" referrerpolicy="no-referrer" />
          <span v-else class="placeholder">{{ m.name?.slice(0, 1) || '?' }}</span>
          <span v-if="m.is_owned" class="badge owned" role="img"
            :aria-label="t('medalwall.status.owned')">
            <SptIcon name="check" :size="14" aria-hidden="true" /></span>
          <span v-else-if="m.purchase_status === 'OUT_OF_STOCK'" class="badge stock">{{
            t('medalwall.shortStockMark')
          }}</span>
        </div>
        <div class="m-name" :title="m.name">{{ m.name || t('medalwall.unnamed') }}</div>
        <div class="m-meta">
          <span v-if="m.price > 0" class="price"
            ><SptIcon name="medal" :size="14" aria-hidden="true" /><span v-if="m.original_price && m.original_price < m.price" class="price-orig">{{
              m.original_price
            }}</span
            ><span :class="m.original_price && m.original_price < m.price ? 'price-premium' : ''">{{ m.price }}</span>
            {{ m.currency }}</span
          >
          <span v-if="m.bonus_rate" class="bonus">{{ m.bonus_rate }}</span>
        </div>
        <div class="m-site text-muted">{{ m.site_name }}</div>
        <div v-if="m.error" class="m-err">{{ friendlySiteError(m.error) }}</div>
      </div>
    </div>
    <LoadFailure v-if="loadFailed"
      :title="t('medalwall.loadFailed')"
      @retry="load(true)" />
    <SiteResultsEmpty
      v-else-if="!loading && !filtered.length && !siteIssues.length"
      :title="t('medalwall.emptyTitle')"
      :filtered="!!selectedSiteIds.length || filter !== 'all'"
      @reset="selectedSiteIds = []; filter = 'all'"
    />

    <el-drawer v-model="drawer" :title="detail?.name || t('medalwall.detailTitle')" size="min(380px, 92vw)" direction="rtl">
      <template v-if="detail">
        <div class="detail-img">
          <img
            v-if="detail.original_image_url || detail.image_small"
            :src="detail.original_image_url || detail.image_small"
            :alt="detail.name"
            referrerpolicy="no-referrer"
          />
          <span v-else class="placeholder lg">{{ detail.name?.slice(0, 1) || '?' }}</span>
        </div>
        <div class="detail-name">{{ detail.name }}</div>
        <div class="detail-status" :style="{ color: statusColor[detail.purchase_status] }">
          {{ statusLabel[detail.purchase_status] || detail.purchase_status }}
          <span v-if="detail.wear_status"> · {{ t('medalwall.wearing') }}</span>
        </div>
        <p v-if="detail.description" class="detail-desc">{{ detail.description }}</p>
        <div class="info-rows">
          <div v-if="detail.price > 0" class="row">
            <span>{{ t('medalwall.price') }}</span>
            <span v-if="detail.original_price && detail.original_price < detail.price">
              <span class="price-orig">{{ detail.original_price }}</span
              ><span class="price-premium">
                → {{ detail.price }} {{ detail.currency }}{{ t('medalwall.premium') }}</span
              >
            </span>
            <span v-else>{{ detail.price }} {{ detail.currency }}</span>
          </div>
          <div v-if="detail.bonus_rate" class="row">
            <span>{{ t('medalwall.bonus') }}</span
            ><span>{{ detail.bonus_rate }}</span>
          </div>
          <div v-if="detail.validity" class="row">
            <span>{{ t('medalwall.validity') }}</span
            ><span>{{ detail.validity }}</span>
          </div>
          <div v-if="detail.stock >= 0" class="row">
            <span>{{ t('medalwall.stock') }}</span
            ><span>{{ detail.stock === 0 ? t('medalwall.status.outOfStock') : detail.stock }}</span>
          </div>
          <div v-if="detail.group" class="row">
            <span>{{ t('medalwall.group') }}</span
            ><span>{{ detail.group }}</span>
          </div>
          <div v-if="fmtDate(detail.sale_begin_time)" class="row">
            <span>{{ t('medalwall.saleBegin') }}</span
            ><span>{{ fmtDate(detail.sale_begin_time) }}</span>
          </div>
          <div v-if="fmtDate(detail.sale_end_time)" class="row">
            <span>{{ t('medalwall.saleEnd') }}</span
            ><span>{{ fmtDate(detail.sale_end_time) }}</span>
          </div>
          <div class="row">
            <span>{{ t('medalwall.sourceSite') }}</span
            ><span>{{ detail.site_name }}</span>
          </div>
        </div>
      </template>
      <template #footer>
        <div class="drawer-actions">
          <el-button
            v-if="detail?.actionable !== false && !detail?.is_owned && detail?.purchase_status === 'AVAILABLE'"
            type="primary"
            :loading="acting"
            @click="doAction('buy')"
            >{{ t('medalwall.buy') }}</el-button
          >
          <el-button
            v-if="detail?.actionable !== false && detail?.is_owned && !detail?.wear_status"
            :loading="acting"
            @click="doAction('wear')"
            >{{ t('medalwall.wear') }}</el-button
          >
          <el-button
            v-if="detail?.actionable !== false && detail?.wear_status"
            :loading="acting"
            @click="doAction('takeOff')"
            >{{ t('medalwall.takeOff') }}</el-button
          >
        </div>
      </template>
    </el-drawer>
  </div>
</template>

<style scoped src="./MedalWall.css"></style>
