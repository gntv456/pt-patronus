<!--
  SPDX-License-Identifier: AGPL-3.0-or-later
  Copyright (C) 2026 The PTPatronus Authors

  Telegram Bot「谁可以使用」的选择。
  - 仅白名单用户：名单为空时机器人不响应任何人，所以空名单下直接把这句话说出来。
  - 允许所有人：选它之前就写清后果，而不是等出了事再翻文档。
  - 旧配置（后端 auth_mode=legacy_open）尚未确认过：顶部提示用户做一次选择，保存后消失。
    独立成组件而不是写进 TgBotPanel：那个文件在列宽棘轮上，已经到线。
-->

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  tgModeIsOpen,
  tgShowInvalidNotice,
  tgShowLegacyNotice,
} from '@/composables/tgbotAuth'

const props = defineProps<{
  /** allowlist | open（legacy_open 在表单层已归一成 open，另由 serverMode 标记） */
  modelValue: string
  /** 后端当前存的模式（只读，用来判断是否旧配置） */
  serverMode: unknown
  /** 后端存的鉴权模式无法识别（已按白名单模式处理） */
  invalid?: unknown
  /** 表单是否已被用户改动（改了就不再挡着旧配置提示） */
  dirty: boolean
}>()

const emit = defineEmits<{
  (e: 'update:modelValue', v: string): void
}>()

const { t } = useI18n()

const isOpen = computed(() => tgModeIsOpen(props.modelValue as never))
const allowlistEmpty = computed(() => !isOpen.value)
const badValue = computed(() => tgShowInvalidNotice(props.invalid, props.dirty))
const legacy = computed(
  () => !badValue.value && tgShowLegacyNotice(props.serverMode, props.dirty),
)
const insecure = computed(
  () => isOpen.value && !legacy.value && !badValue.value,
)
</script>

<template>
  <div class="tg-auth">
    <div class="tg-auth-title">{{ t('secTg.modeTitle') }}</div>
    <el-radio-group
      :model-value="modelValue"
      size="small"
      @update:model-value="emit('update:modelValue', String($event))"
    >
      <el-radio value="allowlist">{{ t('secTg.allowlist') }}</el-radio>
      <el-radio value="open">{{ t('secTg.open') }}</el-radio>
    </el-radio-group>

    <el-alert
      v-if="badValue"
      type="error"
      :closable="false"
      show-icon
      class="tg-auth-note"
      :title="t('secTg.invalidTitle')"
      :description="t('secTg.invalidDesc')"
    />
    <el-alert
      v-else-if="legacy"
      type="warning"
      :closable="false"
      show-icon
      class="tg-auth-note"
      :title="t('secTg.legacyTitle')"
      :description="t('secTg.legacyDesc')"
    />
    <el-alert
      v-else-if="insecure"
      type="error"
      :closable="false"
      show-icon
      class="tg-auth-note"
      :title="t('secTg.insecure')"
      :description="t('secTg.openWarn')"
    />
    <p v-else-if="allowlistEmpty" class="text-muted tg-auth-hint">
      {{ t('secTg.allowlistEmpty') }}
    </p>
  </div>
</template>

<style scoped src="./TgBotAuthMode.css"></style>
