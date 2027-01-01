<!-- SPDX-License-Identifier: AGPL-3.0-or-later -->
<script setup lang="ts">
import { ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { siteApi } from '@/api/site'
import EmptyState from './EmptyState.vue'
import LoadFailure from './LoadFailure.vue'

const { t } = useI18n()
const props = defineProps<{
  title: string
  filtered?: boolean
  siteCount?: number
}>()
defineEmits<{ reset: [] }>()
const state = ref<'loading' | 'failed' | 'new' | 'configured'>('loading')

// 没有结果并不代表没配置站点。仅在缺少清单且没有筛选时补查一次。
async function checkSites() {
  if (props.filtered) return
  state.value = 'loading'
  try {
    const count = props.siteCount ?? (await siteApi.list()).length
    state.value = count ? 'configured' : 'new'
  } catch {
    state.value = 'failed'
  }
}
watch(() => [props.filtered, props.siteCount], checkSites, { immediate: true })
</script>

<template>
  <EmptyState v-if="filtered" :title="t('nextStep.noMatches')">
    <el-button @click="$emit('reset')">{{ t('nextStep.reset') }}</el-button>
  </EmptyState>
  <LoadFailure v-else-if="state === 'failed'"
    :title="t('dashboard.loadSitesFailed')" @retry="checkSites" />
  <div v-else-if="state === 'loading'" role="status">
    {{ t('common.loading') }}
  </div>
  <EmptyState v-else-if="state === 'new'" :title="t('nextStep.siteTitle')"
    :description="t('nextStep.siteHint')">
    <el-button type="primary" @click="$router.push('/sites?create=1')">
      {{ t('dashboard.addSite') }}
    </el-button>
  </EmptyState>
  <EmptyState v-else :title="title" :description="t('nextStep.configured')">
    <router-link to="/sites">{{ t('search.manageSites') }}</router-link>
  </EmptyState>
</template>
