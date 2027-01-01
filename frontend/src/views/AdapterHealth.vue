<!--
  SPDX-License-Identifier: AGPL-3.0-or-later
  Copyright (C) 2026 The PTPatronus Authors
-->
<script setup lang="ts">
import LoadFailure from '@/components/LoadFailure.vue'
import { requestError } from '@/utils/requestError'
import { computed, onBeforeUnmount, ref } from 'vue'
import { siteApi, type SiteConnectivityStatus } from '@/api/site'
import { diagKindKey, diagTarget } from '@/utils/siteDefinitionDiag'
import { useI18n } from 'vue-i18n'
import { useFeedback } from '@/composables/useFeedback'

const { t, locale } = useI18n()
const feedback = useFeedback()
// 本页文案原为全中文硬编码，英文界面下会中英混排（审查 Medium）。
// 按当前语言就地给文案，不新增 i18n key。
const copy = computed(() =>
  locale.value.startsWith('zh')
    ? {
        tip: '适配器健康来自最近一次站点连通性检测；连续失败通常意味着 Cookie 失效或站点改版。',
        diagIntro: (n: number) => '站点定义有 ' + n + ' 条配置没有生效（连通性正常也可能抓空）：',
        moreNotListed: (n: number) => '另有 ' + n + ' 条未列出',
        total: '已配置站点', connected: '连接正常', disconnected: '连接失败', rate: '累计成功率',
        recheck: '重新检测全部站点', refresh: '刷新缓存',
        colSite: '站点', colStatus: '状态', colRate: '成功率', colAvg: '平均耗时',
        colLast: '上次检测', colAdvice: '诊断建议', colRaw: '原始错误',
        ok: '正常', disabled: '停用', failed: '失败', done: '站点检测完成',
        recentOk: '最近一次检测正常',
        cookie: '疑似 Cookie 失效：重新导入 Cookie，或检查浏览器扩展同步',
        selector: '疑似站点改版选择器失配：到站点详情校准或反馈定义维护者',
        network: '网络/连接问题：检查站点可达性与代理设置',
        unknown: '检测失败：查看错误信息并重试',
      }
    : {
        // 文案拆成多段拼接：单行超 80 列会把 80 列门禁顶红。
        tip:
          'Adapter health reflects the latest connectivity check. ' +
          'Repeated failures usually mean an expired cookie ' +
          'or a site redesign.',
        diagIntro: (n: number) =>
          n +
          ' site definitions are not taking effect ' +
          '(a healthy connection can still return nothing):',
        moreNotListed: (n: number) => n + ' more not listed',
        total: 'Sites configured',
        connected: 'Connected',
        disconnected: 'Failed',
        rate: 'Success rate',
        recheck: 'Recheck all sites', refresh: 'Refresh cache',
        colSite: 'Site',
        colStatus: 'Status',
        colRate: 'Success rate',
        colAvg: 'Avg. time',
        colLast: 'Last check', colAdvice: 'Advice', colRaw: 'Raw error',
        ok: 'OK',
        disabled: 'Off',
        failed: 'Failed',
        done: 'Site check finished',
        recentOk: 'Last check was normal',
        cookie:
          'Cookie may have expired: re-import it ' +
          'or check browser extension sync',
        selector:
          'Site selectors may have changed: recalibrate in site ' +
          'details or report it',
        network: 'Network problem: check reachability and proxy settings',
        unknown: 'Check failed: review the error and retry',
      },
)
const items = ref<SiteConnectivityStatus[]>([])
const loadError = ref('')
const loading = ref(false)
const rechecking = ref(false)
const controller = ref<AbortController | null>(null)
// 站点定义诊断（bad_regexp/unknown_key 等静默失效）：连通性「正常」不代表
// 定义健康——选择器坏掉只是抓空不报错。并排展示让用户看到完整真相。
const defDiags = ref<
  Awaited<ReturnType<typeof siteApi.definitionDiagnostics>>
>([])

const stats = computed(() => {
  const all = items.value
  const connected = all.filter((s) => s.status === 'connected').length
  const disconnected = all.filter((s) => s.status === 'disconnected').length
  const disabled = all.filter((s) => s.status === 'disabled').length
  const ok = all.reduce((n, s) => n + (s.success || 0), 0)
  const fail = all.reduce((n, s) => n + (s.fail || 0), 0)
  return {
    total: all.length,
    connected,
    disconnected,
    disabled,
    rate: ok + fail ? Math.round((ok / (ok + fail)) * 100) : 0,
  }
})

// 统计卡片：值 + 文案 + 强调色一处定义，模板不再堆四行内联三元。
const statCards = computed(() => {
  const s = stats.value
  const c = copy.value
  return [
    { value: s.total, label: c.total, cls: "" },
    { value: s.connected, label: c.connected, cls: "ok" },
    { value: s.disconnected, label: c.disconnected, cls: "bad" },
    { value: s.rate + "%", label: c.rate, cls: "" },
  ]
})

// 状态标签的配色与文案一一对应，避免模板里套两层三元。
function statusTagType(
  s: SiteConnectivityStatus,
): "success" | "info" | "danger" {
  if (s.status === "connected") return "success"
  if (s.status === "disabled") return "info"
  return "danger"
}
function statusText(s: SiteConnectivityStatus): string {
  const c = copy.value
  if (s.status === "connected") return c.ok
  if (s.status === "disabled") return c.disabled
  return c.failed
}
function rateText(s: SiteConnectivityStatus): string {
  const ok = s.success || 0
  const fail = s.fail || 0
  if (!ok && !fail) return "—"
  return Math.round((ok / (ok + fail)) * 100) + "%"
}
function avgText(s: SiteConnectivityStatus): string {
  return s.avg_seconds ? s.avg_seconds.toFixed(2) + "s" : "—"
}

function diagnose(s: SiteConnectivityStatus): string {
  const e = (s.error || '').toLowerCase()
  const c = copy.value
  if (!e) return c.recentOk
  if (/cookie|login|登录|未登录|失效/.test(e)) return c.cookie
  if (/selector|parse|解析|字段/.test(e)) return c.selector
  if (/timeout|dial|connection|网络/.test(e)) return c.network
  return c.unknown
}

async function load() {
  loading.value = true
  try {
    items.value = await siteApi.statuses()
    defDiags.value = await siteApi.definitionDiagnostics()
    loadError.value = ''
  } catch (reason: unknown) {
    const err = requestError(reason)
    loadError.value = err.userMessage || err.message || t('common.loadFailed')
  } finally {
    loading.value = false
  }
}

async function recheck() {
  controller.value?.abort()
  const ac = new AbortController()
  controller.value = ac
  rechecking.value = true
  // 检测中不在本地伪造 status='disabled'（回归：SSE 中断后全部残留「停用」）——
  // 保留原状态，表格 v-loading + 按钮 loading 已表达进行中；每帧回来原位替换。
  try {
    await siteApi.statusesStream(
      (s) => {
        const idx = items.value.findIndex((x) => x.site_id === s.site_id)
        if (idx >= 0) items.value.splice(idx, 1, s)
        else items.value.push(s)
      },
      () => feedback.toast(copy.value.done, 'success'),
      ac.signal,
    )
  } catch (e) {
    feedback.error(String(e))
    // 流断掉后拉一次缓存兜底，避免界面停留在半新半旧的混合态
    siteApi.statuses().then((st) => (items.value = st)).catch(() => {})
  } finally {
    rechecking.value = false
    controller.value = null
  }
}

onBeforeUnmount(() => controller.value?.abort())
load()
</script>

<template>
  <div class="adapter-health" v-loading="loading">
    <LoadFailure v-if="loadError && !loading" :title="t('common.loadFailed')" :detail="loadError" @retry="load" />
    <el-alert type="info" :closable="false" show-icon class="tip">
      {{ copy.tip }}
    </el-alert>
    <el-alert
      v-if="defDiags.length"
      type="warning"
      :closable="false"
      show-icon
      class="tip"
    >
      {{ copy.diagIntro(defDiags.length) }}
      <ul class="diag-list">
        <li v-for="(d, i) in defDiags.slice(0, 5)" :key="i">
          {{ diagTarget(d) || '—' }}：{{ t(diagKindKey(d.kind)) }}
          — {{ d.detail }}
        </li>
      </ul>
      <span v-if="defDiags.length > 5">
        {{ copy.moreNotListed(defDiags.length - 5) }}
      </span>
    </el-alert>
    <div v-if="items.length || (!loadError && !loading)" class="cards">
      <el-card v-for="c in statCards" :key="c.label" shadow="never">
        <div class="num" :class="c.cls">{{ c.value }}</div>
        <div class="lab">{{ c.label }}</div>
      </el-card>
    </div>
    <div class="bar">
      <el-button
        type="primary"
        :loading="rechecking"
        @click="recheck"
      >{{ copy.recheck }}</el-button>
      <el-button @click="load">{{ copy.refresh }}</el-button>
    </div>
    <el-table v-if="items.length || (!loadError && !loading)" :data="items" stripe v-loading="rechecking" row-key="site_id">
      <el-table-column prop="site_name" :label="copy.colSite" min-width="140" />
      <el-table-column :label="copy.colStatus" width="110">
        <template #default="{ row }">
          <el-tag :type="statusTagType(row as SiteConnectivityStatus)">
            {{ statusText(row as SiteConnectivityStatus) }}
          </el-tag>
        </template>
      </el-table-column>
      <el-table-column :label="copy.colRate" width="110">
        <template #default="{ row }">
          {{ rateText(row as SiteConnectivityStatus) }}
        </template>
      </el-table-column>
      <el-table-column :label="copy.colAvg" width="110">
        <template #default="{ row }">
          {{ avgText(row as SiteConnectivityStatus) }}
        </template>
      </el-table-column>
      <el-table-column :label="copy.colLast" width="170">
        <template #default="{ row }">{{ row.checked_at || '—' }}</template>
      </el-table-column>
      <el-table-column :label="copy.colAdvice" min-width="220">
        <template #default="{ row }">
          {{ diagnose(row as SiteConnectivityStatus) }}
        </template>
      </el-table-column>
      <el-table-column
        :label="copy.colRaw"
        min-width="220"
        show-overflow-tooltip
      >
        <template #default="{ row }">{{ row.error || '—' }}</template>
      </el-table-column>
    </el-table>
  </div>
</template>

<style scoped>
.adapter-health { padding: 16px; }
.tip { margin-bottom: 12px; }
.diag-list { margin: 4px 0 0; padding-left: 18px; }
.cards {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(150px, 1fr));
  gap: 12px;
  margin-bottom: 12px;
}
.num { font-size: 24px; font-weight: 700; font-variant-numeric: tabular-nums; }
.num.ok { color: var(--color-success); }
.num.bad { color: var(--pt-danger-fg); }
.lab { font-size: 12px; color: var(--el-text-color-secondary); }
.bar { display: flex; gap: 8px; margin-bottom: 12px; }
</style>
