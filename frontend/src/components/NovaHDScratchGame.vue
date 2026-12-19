<!--
  SPDX-License-Identifier: AGPL-3.0-or-later
  Copyright (C) 2026 The PTPatronus Authors
-->

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { ref, onMounted, computed } from 'vue'
import { entertainmentApi, type GameStats, type PrizeDef, type GameRecord, type PlayResult } from '@/api/entertainment'
import { entFail } from '@/utils/entFail'

const { t } = useI18n()
// 服务端奖品名占位值（比较用，非文案）
const NOWIN_SENTINEL = '\u672a\u4e2d\u5956'
const props = defineProps<{ siteId: number }>()
const GAME = 'novahd_scratch'

const stats = ref<GameStats | null>(null)
const prizes = ref<PrizeDef[]>([])
const records = ref<GameRecord[]>([])
const scratching = ref(false)
const last = ref<PlayResult | null>(null)

const remaining = computed(() => {
  if (!stats.value) return '—'
  return Math.max(0, stats.value.max_daily - stats.value.today_spins)
})

async function refreshStats() {
  stats.value = await entertainmentApi.stats(props.siteId, GAME).catch(entFail('stats', stats.value))
}
async function refreshHistory() {
  records.value = await entertainmentApi.history(props.siteId, GAME).catch(entFail('history', []))
}

async function scratch() {
  if (scratching.value) return
  scratching.value = true
  try {
    const res = await entertainmentApi.play(props.siteId, GAME)
    last.value = res
    if (res.success) ElMessage.success(res.prize ? t('nsg.won', { prize: res.prize, n: res.amount }) : t('bg.done'))
    else ElMessage.warning(res.message || t('msg1.scratchFailed'))
    await Promise.all([refreshStats(), refreshHistory()])
  } catch (e: unknown) {
    const msg = (e as { response?: { data?: { error?: string } } })?.response?.data?.error
    ElMessage.error(msg || t('common.requestFailed'))
  } finally {
    scratching.value = false
  }
}

onMounted(async () => {
  prizes.value = await entertainmentApi.prizes(props.siteId, GAME).catch(entFail('prizes', [] as PrizeDef[]))
  await Promise.all([refreshStats(), refreshHistory()])
})
</script>

<template>
  <div class="scratch">
    <div class="hero">
      <div class="hero-title"><SptIcon name="bookmark" :size="18" aria-hidden="true" /> {{ t('nsg.title') }}</div>
      <div class="balance">
        {{ t('bj.balance') }} <b>{{ stats?.balance?.toLocaleString() ?? '—' }}</b> {{ t('nsg.magic') }}
      </div>
    </div>

    <section class="solid-card section buy">
      <div class="sec-title">{{ t('nsg.center') }}</div>
      <div class="buy-info">{{ t('nsg.buyInfo') }} {{ remaining }}/{{ stats?.max_daily ?? 5 }}</div>
      <button class="buy-btn" :disabled="scratching" @click="scratch">
        <span v-if="scratching" class="spinner" />
        {{ scratching ? t('nsg.scratching') : t('nsg.buyQual') }}
      </button>
    </section>

    <div v-if="last" class="result" :class="last.success ? 'win' : 'lose'">
      <span class="badge"><SptIcon :name="last.success ? 'party-popper' : 'x'" :size="18" aria-hidden="true" /></span>
      <span class="r-msg">{{ last.success ? t('nsg.got', { prize: last.prize, n: last.amount }) : last.message }}</span>
    </div>

    <section class="solid-card section">
      <div class="sec-title">{{ t('nsg.rules') }}</div>
      <div class="rule-grid">
        <div v-for="p in prizes" :key="p.id" class="rule-card" :class="{ miss: p.type === '99' }">
          {{ p.name }}
        </div>
      </div>
    </section>

    <section v-if="records.length" class="solid-card section">
      <div class="sec-title">{{ t('nsg.myHistory') }}</div>
      <div v-for="(r, i) in records.slice(0, 10)" :key="i" class="rec-row">
        <span :class="{ muted: r.prize_name === NOWIN_SENTINEL }">{{ r.prize_name }}</span>
        <span v-if="r.amount" class="rec-amt">+{{ r.amount }}</span>
        <span class="text-muted rec-time">{{ r.created_at }}</span>
      </div>
    </section>
  </div>
</template>

<style scoped>
.scratch {
  display: flex;
  flex-direction: column;
  gap: var(--sp-4);
  max-width: 640px;
  margin: 0 auto;
}
.hero {
  padding: 18px;
  border-radius: var(--radius-md);
  background: var(--color-surface-2);
  border: 1px solid var(--color-border);
  text-align: center;
}
.hero-title {
  font-size: var(--fs-title);
  font-weight: 800;
  color: var(--color-text);
}
.balance {
  margin-top: 6px;
  font-size: var(--fs-body);
  color: var(--color-text-secondary);
}
.balance b {
  color: var(--color-text);
  font-size: var(--fs-xl);
}

.section {
  padding: 16px;
  border-radius: var(--radius-md);
}
.sec-title {
  font-weight: 700;
  margin-bottom: 12px;
  font-size: var(--fs-lg);
}
.buy {
  text-align: center;
}
.buy-info {
  font-size: var(--fs-body);
  color: var(--color-text-muted);
  margin-bottom: 14px;
}
.buy-btn {
  min-height: 24px;
  padding: 11px 24px;
  border: 0;
  border-radius: var(--radius-sm);
  cursor: pointer;
  font-weight: 700;
  color: var(--color-on-accent);
  background: var(--color-success);
  box-shadow: var(--shadow-card);
  display: inline-flex;
  align-items: center;
  gap: var(--sp-2);
}
.buy-btn:disabled {
  opacity: 0.75;
  cursor: wait;
}
.spinner {
  width: 16px;
  height: 16px;
  border: 2px solid var(--color-border);
  border-top-color: var(--color-on-accent);
  border-radius: 50%;
  animation: sp 0.8s linear infinite;
}
@media (prefers-reduced-motion: reduce) {
  .spinner {
    animation: none;
  }
}
@keyframes sp {
  to {
    transform: rotate(360deg);
  }
}

.rule-grid {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: var(--sp-2);
}
@media (max-width: 520px) {
  .rule-grid {
    grid-template-columns: repeat(2, 1fr);
  }
}
.rule-card {
  padding: 12px 8px;
  border-radius: var(--radius-sm);
  text-align: center;
  font-size: var(--fs-body);
  font-weight: 600;
  background: var(--pt-warn-bg);
  color: var(--pt-warn-fg);
}
.rule-card.miss {
  background: var(--color-surface-2);
  color: var(--color-text-muted);
}

.result {
  padding: 12px;
  border-radius: var(--radius-sm);
  display: flex;
  gap: var(--sp-2);
  align-items: center;
}
.result.win {
  background: var(--pt-success-bg);
}
.result.lose {
  background: var(--pt-danger-bg);
}
.badge {
  font-size: var(--fs-xl);
}
.r-msg {
  font-size: var(--fs-body);
  font-weight: 600;
}

.rec-row {
  display: flex;
  gap: var(--sp-2);
  align-items: center;
  padding: 6px 0;
  font-size: var(--fs-body);
  border-bottom: 1px solid var(--color-border);
}
.rec-row .muted {
  color: var(--color-text-muted);
}
.rec-amt {
  color: var(--pt-success-fg);
  font-weight: 600;
}
.rec-time {
  margin-left: auto;
  font-size: 12px;
}
</style>
