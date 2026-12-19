<!-- SPDX-License-Identifier: AGPL-3.0-or-later -->
<!-- Copyright (C) 2026 The PTPatronus Authors -->

<!--
  通知外发状态条：挂在通知中心页头下方。
  - 外发队列有积压 / 有终态失败 / 静默生效中 → 显示；一切正常时不占位。
  - 积压是「告警没发出去」唯一能被看见的地方：渠道挂了时收件箱照常进通知，
    用户不会察觉推送其实全堵在队列里。
  - 静默与立即投递是管理操作（改的是「告警能不能发出去」），仅管理员可见。
-->
<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { ElMessage } from 'element-plus'
import { noticeApi } from '@/api/notice'
import type { NoticeOutboxStatus, NoticeSilence } from '@/api/notice'
import { noticeFailReason } from '@/composables/useNotices'
import { useRelTime } from '@/composables/useRelTime'
import { useAuthStore } from '@/stores/auth'
import SptIcon from '@/components/SptIcon.vue'

const { t } = useI18n()
const { relSeconds } = useRelTime()
const auth = useAuthStore()

const status = ref<NoticeOutboxStatus | null>(null)
const busy = ref(false)
const silenceOpen = ref(false)

/** 预设时长（分钟）：1 分钟用于「先别响，我马上看」，8 小时对应一夜。 */
const presets = [
  { minutes: 1, label: 'notices.outbox.minute' },
  { minutes: 60, label: 'notices.outbox.hour' },
  { minutes: 480, label: 'notices.outbox.hours8' },
  { minutes: 1440, label: 'notices.outbox.day' },
]

const visible = computed(() => {
  const s = status.value
  if (!s) return false
  return s.pending > 0 || s.failed > 0 || silenced(s).length > 0
})

/**
 * 静默列表的读取入口。
 * 后端空库时曾把 nil 切片序列化成 "silenced": null，直接 .length 会抛
 * 「Cannot read properties of null」把整个通知中心渲染打断——这里统一兜成数组，
 * 后端已改为始终返回 []，前端仍按不可信输入处理。
 */
function silenced(s: NoticeOutboxStatus | null): NoticeSilence[] {
  return Array.isArray(s?.silenced) ? s.silenced : []
}

const PENDING_ONE = 'notices.outbox.pendingOne'
const PENDING_MANY = 'notices.outbox.pendingMany'

const pendingText = computed(() => {
  const n = status.value?.pending ?? 0
  // 单复数只在英文里有区别；中文两条文案同义。
  const one = n === 1
  return t(one ? PENDING_ONE : PENDING_MANY, { n })
})

/** 按钮属性的形状：type 必须是字面量类型，否则 v-bind 不认。 */
type BtnAttrs = { class: string; type: 'button'; disabled: boolean }

/**
 * 所有操作按钮共用的属性：同一套样式，任一操作进行中全部禁用。
 * type="button"：这些按钮不在表单里，但显式声明可避免被放进表单后变成提交按钮。
 */
const btn = computed<BtnAttrs>(() => ({
  class: 'ob-btn',
  type: 'button',
  disabled: busy.value,
}))

type Preset = { minutes: number; label: string }

/** 给按钮挂上点击行为（通用属性 + onClick）。 */
const withClick = (fn: () => unknown) => ({ ...btn.value, onClick: fn })

/** 预设时长按钮：点下去就静默对应分钟数。 */
const presetBtn = (p: Preset) => withClick(() => silence(p.minutes))

/** 一个操作按钮：key 供 v-for 用，attrs 是 v-bind 的全部属性。 */
interface Action {
  key: string
  attrs: ReturnType<typeof withClick> & { title?: string }
  label: string
}

/** 按钮的标识与文案（attrs 由 action 组装）。 */
type Spec = Pick<Action, 'key' | 'label'>

/** 操作按钮用到的文案键。 */
const K = {
  flush: 'notices.outbox.flushNow',
  unsilence: 'notices.outbox.unsilence',
  silence: 'notices.outbox.silenceAll',
  hint: 'notices.outbox.silenceHint',
}

/** 组装一个操作按钮。 */
function action(spec: Spec, run: () => unknown, title?: string) {
  const attrs = withClick(run)
  return { ...spec, attrs: title ? { ...attrs, title } : attrs }
}

/**
 * 静默面板收起时显示的操作：有积压→立即投递；每条静默→对应的解除；没有任何静默→全部静默。
 * 做成数据而不是模板里三个结构各异的按钮：规则集中在这一处，模板只剩一个 v-for。
 */
const actions = computed<Action[]>(() => {
  const out: Action[] = []
  if (status.value?.pending) {
    out.push(action({ key: 'flush', label: K.flush }, flush))
  }
  for (const s of silenced(status.value)) {
    const key = 'unsilence-' + s.source
    out.push(action({ key, label: K.unsilence }, () => unsilence(s.source)))
  }
  if (!silenced(status.value).length) {
    const open = () => (silenceOpen.value = true)
    out.push(action({ key: 'silence', label: K.silence }, open, t(K.hint)))
  }
  return out
})

/** 静默条目那一行的 class。 */
const mutedLine = 'ob-line ob-line--muted'

/** 积压了多久：刚入队（摘要窗口内）不必报，超过 10 分钟才算「发不出去」。 */
const staleText = computed(() => {
  const since = status.value?.oldest_pending
  if (!since) return ''
  const mins = Math.round((Date.now() - new Date(since).getTime()) / 60000)
  if (mins < 10) return ''
  return t('notices.outbox.pendingSince', { t: relSeconds(mins * 60) })
})

function untilText(iso: string): string {
  const d = new Date(iso)
  return Number.isNaN(d.getTime()) ? iso : d.toLocaleString()
}

/** 「已静默至 <时刻>」。 */
function silencedText(s: NoticeSilence): string {
  return t('notices.outbox.silencedUntil', { t: untilText(s.until) })
}

/** 静默范围的展示名：全局静默显示「全部来源」，否则显示来源标识。 */
function silenceScope(s: NoticeSilence): string {
  return s.source === '*' ? t('notices.outbox.silencedAll') : s.source
}

const FALLBACK = 'notices.outbox.silenceFailed'
const failReason = (e: unknown) => noticeFailReason(e, t(FALLBACK))

// 读不到账面就当没有：状态条是增益信息，不该因为一次读失败挡住通知列表。
async function load() {
  try {
    status.value = await noticeApi.outbox()
  } catch {
    status.value = null
  }
}

/** 执行一个管理操作：成功后收起面板并刷新账面。返回是否成功。 */
async function run(action: () => Promise<unknown>): Promise<boolean> {
  busy.value = true
  try {
    await action()
    silenceOpen.value = false
    await load()
    return true
  } catch (e) {
    ElMessage.error(failReason(e))
    return false
  } finally {
    busy.value = false
  }
}

const silence = (minutes: number) => run(() => noticeApi.silence(minutes))

const unsilence = async (source: string) => {
  if (await run(() => noticeApi.unsilence(source))) {
    ElMessage.success(t('notices.outbox.silenceLifted'))
  }
}

/** 投递了 0 条也如实说「已投递 0 条」：用户点了按钮却毫无反馈会以为没生效。 */
const flush = async () => {
  let sent = 0
  const ok = await run(async () => {
    const r = await noticeApi.flush()
    sent = r.sent ?? 0
  })
  if (ok) ElMessage.success(t('notices.outbox.flushed', { n: sent }))
}

onMounted(load)
</script>

<template>
  <div v-if="status && visible" class="outbox solid-card">
    <span class="ob-ic"><SptIcon name="alert-circle" :size="18" /></span>

    <div class="ob-body">
      <div v-if="status.pending" class="ob-line">
        <span>{{ pendingText }}</span>
        <small v-if="staleText">{{ staleText }}</small>
      </div>
      <div v-if="status.failed" class="ob-line ob-line--bad">
        {{ t('notices.outbox.failed', { n: status.failed }) }}
      </div>
      <div v-for="s in silenced(status)" :key="s.source" :class="mutedLine">
        <span>{{ silencedText(s) }}</span>
        <small>{{ silenceScope(s) }}</small>
        <small v-if="s.reason">{{ s.reason }}</small>
      </div>
    </div>

    <div v-if="auth.isAdmin" class="ob-actions">
      <template v-if="silenceOpen">
        <button v-for="p in presets" :key="p.minutes" v-bind="presetBtn(p)">
          {{ t(p.label) }}
        </button>
        <button v-bind="btn" @click="silenceOpen = false">
          {{ t('common.cancel') }}
        </button>
      </template>
      <template v-else>
        <button v-for="a in actions" :key="a.key" v-bind="a.attrs">
          {{ t(a.label) }}
        </button>
      </template>
    </div>
  </div>
</template>

<style scoped src="./NoticeOutboxBar.css"></style>
