<!-- SPDX-License-Identifier: AGPL-3.0-or-later -->
<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import EmptyState from '@/components/EmptyState.vue'
import LoadFailure from '@/components/LoadFailure.vue'

const { t } = useI18n()
defineProps<{ state: 'loading' | 'failed' | 'empty' | 'ready' }>()
defineEmits<{ retry: [] }>()
</script>

<template>
  <LoadFailure v-if="state === 'failed'"
    :title="t('nextStep.hostFailed')" @retry="$emit('retry')" />
  <EmptyState v-else-if="state === 'empty'" class="solid-card"
    :title="t('nextStep.hostTitle')"
    :description="t('nextStep.hostHint')">
    <el-button type="primary" @click="$router.push('/nas-server?create=1')">
      {{ t('nextStep.addHost') }}
    </el-button>
  </EmptyState>
  <div v-else-if="state === 'loading'" role="status" class="text-muted">
    {{ t('common.loading') }}
  </div>
</template>
