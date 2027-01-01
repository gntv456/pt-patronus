// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

// 插件配置弹窗的状态与操作（从 usePlugins.ts 抽出）。
//
// 相比原来的三处变化：
//   1. 密码留空 = 不改：提交时把未改动的密码原值带回去（原因见 pluginConfigForm.ts）。
//   2. 脏状态：按「当前值 vs 打开时的值」对比得出，有未保存修改时弹窗有提示，
//      关之前会问一句。
//   3. 分组默认只展开第一个：不再十几个字段一次全摊开。
import { computed, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { i18n } from '@/i18n'
import { pluginApi, type PluginInfo } from '@/api/plugin'
import { configGroups } from './pluginsHelpers'
import { defaultsFromSchema, schemaFields } from './pluginsHelpers'
import * as cfg from './pluginConfigForm'

type Form = Record<string, unknown>
type Args = Record<string, unknown>

function t(k: string, args?: Args) {
  return i18n.global.t(k, args ?? {})
}

export function usePluginConfig(reload: () => Promise<unknown>) {
  const visible = ref(false)
  const target = ref<PluginInfo | null>(null)
  const form = ref<Form>({})
  /** 打开弹窗那一刻的值：脏检测与密码回填都拿它当基准。 */
  const baseline = ref<Form>({})
  const expanded = ref<string[]>([])
  const saving = ref(false)

  const schema = computed(() => target.value?.config_schema)
  const fields = computed(() => schemaFields(schema.value))
  const groups = computed(() => configGroups(schema.value))
  const titledGroups = computed(() => groups.value.filter((g) => g.name))
  const untitled = computed(() => groups.value.find((g) => !g.name))
  const untitledFields = computed(() => untitled.value?.fields ?? [])

  const editing = computed(() => ({
    form: form.value,
    baseline: baseline.value,
  }))
  const changed = computed(() => cfg.changedFields(fields.value, editing.value))
  const dirty = computed(() => changed.value.length > 0)

  /** 表单回到「刚打开」的样子：基准值 + 密码框留空。
   *  打开弹窗和「放弃修改」都走这里——两处曾各写一遍，结果只有打开时清了密码，
   *  放弃修改会把已存密码的明文还原进输入框。 */
  function restore() {
    form.value = { ...baseline.value }
    // 密码框留空：已存的密码不回显（不然点一下眼睛就看见了）。原值留在 baseline，
    // 用户没输入新值时提交会自动带回——所以「留空」对用户就是「不改」。
    for (const f of fields.value) {
      if (f.type === 'password') form.value[f.key] = ''
    }
    expanded.value = cfg.defaultExpanded(titledGroups.value)
  }

  function open(p: PluginInfo) {
    target.value = p
    const defaults = defaultsFromSchema(p.config_schema)
    baseline.value = { ...defaults, ...(p.config || {}) }
    restore()
    visible.value = true
  }

  /** 放弃这次修改，回到打开时的样子（弹窗不关）。 */
  function reset() {
    restore()
  }

  async function save() {
    if (!target.value) return
    const missing = cfg.missingRequired(fields.value, editing.value)
    if (missing.length) {
      ElMessage.warning(cfg.missingMessage(missing, t))
      return
    }
    saving.value = true
    try {
      const toSubmit = cfg.configToSubmit(fields.value, editing.value)
      await pluginApi.saveConfig(target.value.id, toSubmit)
      visible.value = false
      ElMessage.success(t('opuseplugins.k4'))
      await reload()
    } catch (e: unknown) {
      ElMessage.error((e as Error).message || t('common.saveFailed'))
    } finally {
      saving.value = false
    }
  }

  return {
    visible,
    target,
    form,
    expanded,
    saving,
    titledGroups,
    untitledFields,
    changed,
    dirty,
    open,
    reset,
    save,
  }
}
