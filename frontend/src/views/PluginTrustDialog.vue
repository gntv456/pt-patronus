<!--
  SPDX-License-Identifier: AGPL-3.0-or-later
  Copyright (C) 2026 The PTPatronus Authors

  插件签名信任配置弹窗。
  字段排布与插件配置表单同一套：标签在上、控件在中、说明在下。
  开关行用 label 包住——原来只有开关本身可点，点旁边的文字没反应。
-->

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'

const props = defineProps<{
  visible: boolean
  loading: boolean
  saving: boolean
  officialKey: string
  keysText: string
  allowUnsigned: boolean
}>()

const emit = defineEmits<{
  (e: 'update:visible', v: boolean): void
  (e: 'update:keysText', v: string): void
  (e: 'update:allowUnsigned', v: boolean): void
  (e: 'save'): void
}>()

const { t } = useI18n()

const labels = computed(() => ({
  title: t('plugins.trustTitle'),
  official: t('plugins.officialKey'),
  extra: t('plugins.extraKeys'),
  allow: t('plugins.allowUnsigned'),
  tip: t('plugins.trustTip'),
}))

/** 两个文本框的外观写在一处，模板里只 v-bind。 */
const box = (rows: number, placeholder = '') => ({
  type: 'textarea' as const,
  rows,
  placeholder,
})
const officialBox = { ...box(2), readonly: true }
const keysBox = computed(() => box(4, t('plugins.keysPh')))

const emitKeys = (v: string) => emit('update:keysText', v)
const emitUnsigned = (v: unknown) => emit('update:allowUnsigned', !!v)
const emitClose = () => emit('update:visible', false)

/** 追加公钥框、未签名开关：值与写回事件都绑在对象上，模板行才放得下。 */
const keysInput = computed(() => ({
  ...keysBox.value,
  modelValue: props.keysText,
  'onUpdate:modelValue': emitKeys,
}))
const unsignedSwitch = computed(() => ({
  modelValue: props.allowUnsigned,
  'onUpdate:modelValue': emitUnsigned,
}))
</script>

<template>
  <el-dialog
    :model-value="visible"
    :title="labels.title"
    width="560px"
    @update:model-value="emit('update:visible', $event)"
  >
    <div v-loading="loading" class="trust-body">
      <div class="trust-field">
        <label
          class="trust-label"
          for="trust-official">{{ labels.official }}</label>
        <el-input
          id="trust-official"
          :model-value="officialKey"
          v-bind="officialBox"
          />
      </div>

      <div class="trust-field">
        <label class="trust-label" for="trust-extra">{{ labels.extra }}</label>
        <el-input id="trust-extra" v-bind="keysInput" />
      </div>

      <label class="trust-switch">
        <el-switch v-bind="unsignedSwitch" />
        <span>{{ labels.allow }}</span>
      </label>

      <p class="trust-tip">{{ labels.tip }}</p>
    </div>

    <template #footer>
      <el-button @click="emitClose">{{ t('common.cancel') }}</el-button>
      <el-button type="primary" :loading="saving" @click="emit('save')">
        {{ t('common.save') }}
      </el-button>
    </template>
  </el-dialog>
</template>

<style scoped src="./PluginTrustDialog.css"></style>
