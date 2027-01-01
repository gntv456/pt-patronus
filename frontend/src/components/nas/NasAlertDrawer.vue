<!--
  SPDX-License-Identifier: AGPL-3.0-or-later
  Copyright (C) 2026 The PTPatronus Authors
-->

<script setup lang="ts">
// 告警历史抽屉：标题栏 + 清空按钮 + AlertList。
// 从 NasServer.vue 迁出；动作经 emits 回传宿主。
import { useI18n } from 'vue-i18n'
import AlertList from '@/components/monitor/AlertList.vue'
import type { MonitorAlert } from '@/api/monitor'

const { t } = useI18n()

defineProps<{
  visible: boolean
  alerts: MonitorAlert[]
}>()

const emit = defineEmits<{
  (e: 'update:visible', v: boolean): void
  (e: 'read', alert: MonitorAlert): void
  (e: 'ack', alert: MonitorAlert): void
  (e: 'silence', alert: MonitorAlert): void
  (e: 'del', alert: MonitorAlert): void
  (e: 'clear'): void
}>()
</script>

<template>
  <el-drawer
    :model-value="visible"
    :title="t('nas.alertHistory')"
    size="420px"
    :body-style="{ padding: '0', display: 'flex', flexDirection: 'column' }"
    @update:model-value="emit('update:visible', $event)"
  >
    <div class="alert-drawer">
      <div v-if="alerts.length" class="alert-drawer-head">
        <el-button
          size="small"
          type="danger"
          plain
          @click="emit('clear')">{{
          t('nas.clearHistory')
        }}</el-button>
      </div>
      <div class="alert-drawer-body">
        <AlertList
          :alerts="alerts"
          @read="emit('read', $event)"
          @ack="emit('ack', $event)"
          @silence="emit('silence', $event)"
          @del="emit('del', $event)"
          />
      </div>
    </div>
  </el-drawer>
</template>

<style scoped>
.alert-drawer {
  display: flex;
  flex-direction: column;
  height: 100%;
}
.alert-drawer-head {
  display: flex;
  justify-content: flex-end;
  padding: 0 20px 12px;
  border-bottom: 1px solid var(--color-border);
}
.alert-drawer-body {
  flex: 1;
  min-height: 0;
  padding: 12px 20px;
  overflow-y: auto;
}
</style>
