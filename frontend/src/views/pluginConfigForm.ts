// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

// 插件配置表单的两段纯逻辑：哪些字段改过、提交时怎么处理密码。
//
// 密码字段的处理要说明白：后端对 password 类型没有任何特殊照顾——保存是整份覆盖，
// 空字符串就是空字符串。所以「留空 = 不改」必须由前端兑现：用户没在密码框里输入新值时，
// 把打开弹窗时的原值原样带回去，而不是把已保存的密码抹成空。
import type { PluginConfigField } from '@/api/plugin'

/** 一份配置表单的值。 */
export type ConfigForm = Record<string, unknown>

/** 一组配置字段（来自插件的 config_schema）。 */
export type Fields = PluginConfigField[]

/** 一份正在编辑的表单：当前值 + 打开弹窗时的原始值。 */
export interface Editing {
  form: ConfigForm
  baseline: ConfigForm
}

/** 取文案的函数（就是 vue-i18n 的 t）。 */
type Translate = (key: string, args?: Record<string, unknown>) => string

/** 比较两个值是否相同。数组按内容比（multiselect 每次改动都会产出新数组）。 */
export function sameValue(a: unknown, b: unknown): boolean {
  if (Array.isArray(a) && Array.isArray(b)) {
    return a.length === b.length && a.every((v, i) => sameValue(v, b[i]))
  }
  return a === b
}

const isBlank = (v: unknown) => v === undefined || v === null || v === ''

/** 改动过的字段。密码框留空不算改动——那正是「不改」的意思。 */
export function changedFields(fields: Fields, ed: Editing) {
  return fields.filter((f) => {
    const now = ed.form[f.key]
    if (f.type === 'password' && isBlank(now)) return false
    return !sameValue(now, ed.baseline[f.key])
  })
}

/** 要提交给后端的整份配置：表单值 + 未改动的密码原值。 */
export function configToSubmit(fields: Fields, ed: Editing): ConfigForm {
  const out: ConfigForm = { ...ed.form }
  for (const f of fields) {
    if (f.type === 'password' && isBlank(out[f.key])) {
      out[f.key] = ed.baseline[f.key] ?? ''
    }
  }
  return out
}

/** 是否算「没填」。空白口径与后端 validateConfig 一致：纯空白也算没填。 */
function missing(v: unknown): boolean {
  if (v === undefined || v === null) return true
  if (Array.isArray(v)) return !v.length
  return typeof v === 'string' ? v.trim() === '' : false
}

/** 缺失的必填项名称。密码字段有原值时不算缺（用户没动它）。 */
export function missingRequired(fields: Fields, ed: Editing): string[] {
  return fields
    .filter((f) => f.required)
    .filter((f) => missing(configToSubmit([f], ed)[f.key]))
    .map((f) => f.label)
}

/** 必填项缺失时的提示语。没有缺失返回空串。 */
export function missingMessage(names: string[], t: Translate): string {
  if (!names.length) return ''
  return t('plu.cfg.requiredMissing', { names: names.join('、') })
}

/**
 * 分组默认展开策略：只展开第一个分组，其余收起。
 * 此前默认全展开，十几个字段一次糊在脸上，用户得自己找；收起后先看到的是分组名，
 * 想改哪块再点开。返回的是分组名数组（直接喂给 el-collapse 的 model-value）。
 */
export function defaultExpanded(groups: Array<{ name: string }>): string[] {
  return groups.length ? [groups[0].name] : []
}
