<!--
  SPDX-License-Identifier: AGPL-3.0-or-later
  Copyright (C) 2026 The PTPatronus Authors
-->

<script setup lang="ts">
// 通用 schema 字段渲染：field.type → Element Plus 控件。配置/动作 dialog 共用。
// 自包含(label/control/help)，不依赖 el-form-item，便于父级 CSS grid 控制占宽与对齐。
// 所有类型一律「标签在上、控件在下」——此前开关是「开关 + 文字」横排在左，
// 和其它字段的标签位置对不上，一列看下来视线要来回跳。
// multiselect + options_source='sites' 时从站点 API 拉取选项，让用户勾选已配置站点而非手敲 ID。
import { ref, computed } from 'vue'
import type { PluginConfigField, PluginOption } from '@/api/plugin'
import { siteApi } from '@/api/site'
import { useI18n } from 'vue-i18n'

const { t } = useI18n()

const props = defineProps<{
  field: PluginConfigField
  modelValue: unknown
  /** 这个字段当前算不算「改过」。改过的字段标签旁有一个小点。 */
  changed?: boolean
  /** 密码字段已经存过值：输入框显示「已设置」而不是明文圆点，留空即不改。 */
  secretSet?: boolean
}>()

const emit = defineEmits<{ (e: 'update:modelValue', value: unknown): void }>()

const update = (v: unknown) => emit('update:modelValue', v)
const helpId = computed(() => 'pf-' + props.field.key + '-help')

/** 绑到控件上的值与输入事件。所有控件同名，写成对象一次备好。 */
const value = computed(() => ({
  id: inputId.value,
  'aria-describedby': props.field.help ? helpId.value : undefined,
  'onUpdate:modelValue': update,
}))
const textValue = computed(() => String(props.modelValue ?? ''))
const selectValue = computed(() => {
  const v = props.modelValue
  return typeof v === 'string' || typeof v === 'number' || typeof v === 'boolean' ? v : undefined
})
const isSwitch = computed(() => props.field.type === 'switch')
const type = computed(() => props.field.type)
const isWide = computed(() => type.value === 'textarea' || isMulti.value)
const isMulti = computed(() => type.value === 'multiselect')
const cls = computed(() => 'pt-field--' + type.value)
const inputId = computed(() => 'pf-' + props.field.key)
/** 选项的键：值可能是数字，统一转成字符串当键。 */
const optKey = (o: PluginOption) => String(o.value)
const modified = computed(() => t('plu.cfg.modified'))

// 动态选项（当前仅支持 options_source='sites'）。拉取用户已配置站点列表。
const dynOptions = ref<PluginOption[]>([])
const dynLoading = ref(false)
const options = computed<PluginOption[]>(() => {
  if (props.field.options_source === 'sites') return dynOptions.value
  return props.field.options || []
})
if (props.field.options_source === 'sites') {
  dynLoading.value = true
  siteApi
    .list()
    .then((sites) => {
      dynOptions.value = sites.map((s) => ({ label: s.name, value: s.id }))
    })
    .catch(() => {})
    .finally(() => {
      dynLoading.value = false
    })
}

/** 密码框的占位文案：存过值就说「已设置」，没存过就提示「尚未设置」。 */
const secretPh = computed(() => {
  if (!props.secretSet) return t('plu.cfg.secretUnset')
  return props.modelValue ? '' : t('plu.cfg.secretSet')
})
</script>

<template>
  <div class="pt-field" :class="[cls, { 'pt-field--wide': isWide }]">
    <label class="pt-field-label" :for="`pf-${field.key}`">
      {{ field.label }}<span v-if="field.required" class="pt-field-req">*</span>
      <span v-if="changed" class="pt-field-dot" :title="modified" role="status">
        <span class="sr-only">{{ modified }}</span>
      </span>
    </label>
    <div class="pt-field-control">
      <el-switch v-if="isSwitch" v-bind="value" :model-value="Boolean(modelValue)" />
      <el-select
        v-else-if="isMulti"
        :id="inputId"
        :model-value="Array.isArray(modelValue) ? modelValue : []"
        multiple
        collapse-tags
        collapse-tags-tooltip
        filterable
        :loading="dynLoading"
        :placeholder="t('psf.pickSite')"
        @update:model-value="update"
      >
        <el-option v-for="opt in options" :key="optKey(opt)" v-bind="opt" />
      </el-select>
      <el-select
        v-else-if="field.type === 'select'"
        :id="inputId"
        :model-value="selectValue"
        @update:model-value="update"
      >
        <el-option v-for="opt in options" :key="optKey(opt)" v-bind="opt" />
      </el-select>
      <el-input-number
        v-else-if="field.type === 'number'"
        :id="inputId"
        :model-value="typeof modelValue === 'number' ? modelValue : undefined"
        @update:model-value="update"
      />
      <el-input
        v-else-if="field.type === 'password'"
        :id="inputId"
        :model-value="textValue"
        type="password"
        show-password
        autocomplete="new-password"
        :placeholder="secretPh"
        @update:model-value="update"
      />
      <el-input
        v-else-if="field.type === 'textarea'"
        :id="inputId"
        :model-value="textValue"
        type="textarea"
        :rows="4"
        @update:model-value="update"
      />
      <el-input v-else v-bind="value" :model-value="textValue" />
    </div>
    <div v-if="field.help" :id="helpId" class="pt-field-help">{{ field.help }}</div>
  </div>
</template>

<style scoped src="./PluginSchemaField.css"></style>

<style scoped>
/* 「已修改」小点不能只靠一个圆点 + title；补读屏可读文本（复用已有文案 key）。 */
.sr-only {
  position: absolute;
  width: 1px;
  height: 1px;
  padding: 0;
  margin: -1px;
  overflow: hidden;
  clip-path: inset(50%);
  white-space: nowrap;
  border: 0;
}
</style>
