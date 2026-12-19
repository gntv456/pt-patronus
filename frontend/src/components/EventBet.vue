<!--
  SPDX-License-Identifier: AGPL-3.0-or-later
  Copyright (C) 2026 The PTPatronus Authors
-->

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { ref, computed, onMounted } from 'vue'
import { entertainmentApi, type BetEvent, type BetEventDetail, type PlayResult } from '@/api/entertainment'
import { entFail } from '@/utils/entFail'
import { useFeedback } from '@/composables/useFeedback'

// OurBits 赛事押注（菠菜）：列表 → 盘口（选项+赔率）→ 下单 → 结果。
const props = defineProps<{ siteId: number; game?: string }>()
const game = props.game ?? 'ourbits_bet'

const balance = ref<number | null>(null)
const events = ref<BetEvent[]>([])
const loading = ref(false)
const { t } = useI18n()
const detail = ref<BetEventDetail | null>(null) // 非 null = 详情视图
const detailLoading = ref(false)
const selectedOpt = ref<string>('')
const amount = ref(100)
const playing = ref(false)
const last = ref<PlayResult | null>(null)
const betError = ref('') // 行内错误：就近显示在金额输入下方
const { confirm } = useFeedback()

// 选项按赔率升序（热门在前，更直观）。
const sortedOptions = computed(() =>
  detail.value ? [...(detail.value.options || [])].sort((a, b) => a.odds - b.odds) : [],
)

async function refresh() {
  loading.value = true
  try {
    const [evs, st] = await Promise.all([
      entertainmentApi.events(props.siteId, game).catch(entFail('events', [] as BetEvent[])),
      entertainmentApi.stats(props.siteId, game).catch(entFail('stats', null)),
    ])
    events.value = evs
    if (st) balance.value = st.balance
  } finally {
    loading.value = false
  }
}

async function openEvent(ev: BetEvent) {
  detail.value = null
  detailLoading.value = true
  selectedOpt.value = ''
  last.value = null
  betError.value = ''
  try {
    detail.value = await entertainmentApi.eventDetail(props.siteId, game, ev.id)
    if (detail.value.my_option) selectedOpt.value = ''
  } catch (e: unknown) {
    // 后端已把「这场赛事读不出来」的原因写在信封里（如赛事已下线 / 站点没读到）：
    // 只报本地固定文案等于把线索丢掉。
    ElMessage.error((e as Error).message || t('eb.loadFailed'))
  } finally {
    detailLoading.value = false
  }
}

function backToList() {
  detail.value = null
  selectedOpt.value = ''
  last.value = null
  betError.value = ''
}

async function doBet() {
  betError.value = ''
  if (!selectedOpt.value) {
    betError.value = t('eb.needInput')
    return
  }
  // 金额就近校验：空/非数/非整数/≤0 一律行内拦截，不发请求
  const amt = Math.floor(Number(amount.value))
  if (!Number.isFinite(amt) || amt < 1) {
    betError.value = t('eb.amountInvalid')
    return
  }
  amount.value = amt
  if (playing.value) return
  // 下注不可撤销：先确认对象（赛事+选项+金额+赔率）再下单
  const opt = sortedOptions.value.find((o) => o.id === selectedOpt.value)
  const ok = await confirm({
    title: t('eb.betGo'),
    detail: t('eb.betConfirmDetail', {
      event: detail.value?.event.title ?? '',
      opt: opt?.name ?? selectedOpt.value,
      amt,
      unit: t('eb.magic'),
      odds: opt?.odds ?? '',
    }),
    confirmText: t('eb.betGo'),
  })
  if (!ok) return
  playing.value = true
  try {
    const res = await entertainmentApi.bet(props.siteId, game, { selection: selectedOpt.value, amount: amt })
    last.value = res
    if (res.success) {
      ElMessage.success(res.message || t('eb.betOk'))
      if (res.balance) balance.value = res.balance
    } else {
      betError.value = res.message || t('eb.betFailed')
    }
    await refresh()
    if (detail.value) {
      const d = await entertainmentApi.eventDetail(props.siteId, game, detail.value.event.id).catch(entFail('eventDetail', null))
      if (d) detail.value = d
    }
  } catch (e: unknown) {
    const msg = (e as { response?: { data?: { error?: string } } })?.response?.data?.error
    betError.value = msg || t('common.requestFailed')
  } finally {
    playing.value = false
  }
}

const fmt = (n: number) => n.toLocaleString()

onMounted(refresh)
</script>

<template>
  <div class="eventbet" v-loading="loading">
    <div class="hero">
      <div class="hero-title"><SptIcon name="trophy" :size="16" aria-hidden="true" /> {{ t('eb.title') }}</div>
      <div class="balance">
        {{ t('bs.balance') }} <b>{{ balance != null ? fmt(Math.floor(balance)) : '—' }}</b> {{ t('eb.magic') }}
      </div>
    </div>

    <!-- 盘口详情视图 -->
    <template v-if="detail">
      <div class="solid-card section">
        <div class="ev-head">
          <span class="ev-title">{{ detail.event.title }}</span>
          <button class="link-btn" @click="backToList"><SptIcon name="arrow-left" :size="16" aria-hidden="true" /> {{ t('eb.backList') }}</button>
        </div>
        <div class="ev-meta">
          <span>{{ t('eb.deadline', { v: detail.event.end_time }) }}</span>
          <span v-if="detail.event.remain" class="remain">{{ t('eb.remain', { v: detail.event.remain }) }}</span>
        </div>
        <p v-if="detail.my_option" class="my-bet">{{ t('eb.myBet', { v: detail.my_option }) }}</p>
      </div>

      <div class="solid-card section" v-loading="detailLoading">
        <div class="sec-title">{{ t('eb.options') }}</div>
        <div class="opts">
          <label
            v-for="o in sortedOptions"
            :key="o.id"
            class="opt"
            :class="{ sel: selectedOpt === o.id, mine: detail.my_option === o.name }"
          >
            <input type="radio" :value="o.id" v-model="selectedOpt" :disabled="!!detail.my_option" />
            <span class="opt-name">{{ o.name }}</span>
            <span class="opt-odds">×{{ o.odds }}</span>
          </label>
        </div>

        <template v-if="!detail.my_option">
          <div class="bet-row">
            <span class="lbl">{{ t('eb.stakeMagic') }}</span>
            <input v-model.number="amount" type="number" class="amt" min="1" step="1" :aria-invalid="!!betError" />
            <button class="op primary" :disabled="playing || !selectedOpt" @click="doBet">
              {{ playing ? t('eb.submitting') : t('eb.betGo') }}
            </button>
          </div>
          <p v-if="betError" class="bet-error" role="alert">{{ betError }}</p>
          <p class="hint">{{ t('eb.payoutHint') }}</p>
        </template>
      </div>
    </template>

    <!-- 列表视图 -->
    <template v-else>
      <div v-if="!events.length && !loading" class="solid-card empty">{{ t('eb.noEvents') }}</div>
      <div v-a11y-button v-for="ev in events" :key="ev.id" class="solid-card ev-card" @click="openEvent(ev)">
        <div class="ev-card-title">
          <span>{{ ev.title }}</span>
          <span class="status" :class="ev.status">{{ ev.status === 'open' ? t('eb.open') : ev.status }}</span>
        </div>
        <div class="ev-card-meta">
          <span>{{ t('eb.deadline', { v: ev.end_time }) }}</span>
          <span v-if="ev.remain" class="remain">{{ t('eb.remain', { v: ev.remain }) }}</span>
        </div>
        <div class="ev-card-stats">
          <span>{{ t('eb.bookmaker', { v: ev.bookmaker || '—' }) }}</span>
          <span>{{ t('eb.bettors', { n: ev.bet_count }) }}</span>
          <span>{{ t('eb.totalStake', { v: fmt(Math.floor(ev.total_stake)) }) }}</span>
          <span :class="{ mine: ev.my_stake !== '-' && ev.my_stake !== '' }">{{ t('eb.me', { v: ev.my_stake }) }}</span>
        </div>
        <div class="ev-card-go">{{ t('eb.viewOdds') }} <SptIcon name="chevron-right" :size="16" aria-hidden="true" /></div>
      </div>
    </template>

    <div v-if="last" class="result" :class="last.success ? 'win' : 'lose'">
      <span class="badge"><SptIcon :name="last.success ? 'check' : 'x'" :size="16" aria-hidden="true" />{{ last.success ? '成功' : '失败' }}</span>
      <div class="r-body">
        <span v-if="last.prize" class="r-prize">{{ last.prize }}</span>
        <span v-if="last.balance" class="r-bal">{{ t('bs.balance') }} {{ fmt(Math.floor(last.balance)) }}</span>
        <div v-if="last.message" class="r-msg text-muted">{{ last.message }}</div>
      </div>
    </div>
  </div>
</template>

<style scoped src="./EventBet.css"></style>
