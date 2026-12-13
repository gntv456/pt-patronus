<!--
  SPDX-License-Identifier: AGPL-3.0-or-later
  Copyright (C) 2026 The PTPatronus Authors

  已安装插件的一行。
  - 状态只给一个有优先级的结论（见 pluginRowStatus.ts）：左侧一个语义色状态点 + 文字，
    不再把五个等权重徽章平铺在名称行。
  - 插件贡献的页面与操作直接露在行上——此前它们全收在「…」菜单里，用户看不到插件能做什么。
  - 选择框平时不占位：鼠标移上来才出现；进入批量模式后常驻，避免「框还在但点不到」。
-->

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { MoreFilled } from '@element-plus/icons-vue'
import type { PluginActionSpec, PluginInfo } from '@/api/plugin'
import SptIcon from '@/components/SptIcon.vue'
import { rowStatus } from './pluginRowStatus'

const { t } = useI18n()

type Contributes = NonNullable<PluginInfo['contributes']>
type ViewSpec = NonNullable<Contributes['views']>[number]
type MenuCmd = 'reload' | 'audit' | 'uninstall'

const props = defineProps<{
  plugin: PluginInfo
  selected: boolean
  batchMode: boolean
}>()

const emit = defineEmits<{
  (e: 'toggle-select'): void
  (e: 'toggle'): void
  (e: 'config'): void
  (e: 'action', spec: PluginActionSpec): void
  (e: 'view', view: ViewSpec): void
  (e: 'menu', command: MenuCmd): void
}>()

const status = computed(() => rowStatus(props.plugin, t))

/** 行上露出的操作最多这么多，其余收进「更多」。 */
const MAX_SHOWN = 2

const actions = computed(() => props.plugin.actions ?? [])
const isExternal = computed(() => !props.plugin.built_in)

/** 行上的入口：插件贡献的页面 + 前几个操作。合成一组同形数据，模板只渲染一种按钮。 */
const links = computed(() => [
  ...(props.plugin.contributes?.views ?? []).map((v) => ({
    key: `v-${v.id}`,
    icon: 'grid',
    label: v.title,
    run: () => emit('view', v),
  })),
  ...actions.value.slice(0, MAX_SHOWN).map((a) => ({
    key: `a-${a.name}`,
    icon: 'play',
    label: a.label,
    run: () => emit('action', a),
  })),
])

/** 「更多」菜单里的一项。attrs 整条绑到 el-dropdown-item 上（字段与其 prop 同名）。 */
interface MenuItem {
  id: string
  label: string
  danger?: boolean
  attrs: { command: string; divided?: boolean }
}

/** 菜单的全部条目。做成数据而不是模板里一串 v-if：顺序与分组集中在一处。
 * 条目的字段与 el-dropdown-item 的 prop 同名，模板整条 v-bind 上去即可。 */
const menu = computed(() => {
  const items: MenuItem[] = []
  const add = (id: string, label: string, danger = false, divided = false) => {
    const attrs = { command: id, divided: divided || undefined }
    const item: MenuItem = { id, label, attrs, danger: danger || undefined }
    items.push(item)
  }
  for (const a of actions.value.slice(MAX_SHOWN)) {
    add('action:' + a.name, a.label)
  }
  if (isExternal.value) add('reload', t('plugins.reload'))
  add('audit', t('plugins.audit'))
  if (isExternal.value) {
    add('uninstall', t('plugins.uninstall'), true, true)
  }
  return items
})

const desc = computed(() => props.plugin.description || '')
const note = computed(() => status.value.reason || status.value.hint || '')
const meta = computed(() => {
  const parts = [`v${props.plugin.version}`]
  if (props.plugin.author) parts.push(props.plugin.author)
  return parts.join(' · ')
})
const rowCls = computed(() => {
  const picked = { 'is-selected': props.selected }
  return ['prow--' + status.value.tone, picked]
})
const builtIn = computed(() => t('plugins.builtIn'))
const configLabel = computed(() => t('plugins.config'))
const moreLabel = computed(() => t('plu.row.more'))
const checkAlways = computed(() => props.batchMode || props.selected)

function onMenu(command: string | number | object) {
  if (typeof command !== 'string') return
  if (command.startsWith('action:')) {
    const spec = actions.value.find((a) => a.name === command.slice(7))
    if (spec) emit('action', spec)
    return
  }
  emit('menu', command as MenuCmd)
}
</script>

<template>
  <div class="prow" :class="rowCls" role="listitem">
    <el-checkbox
      class="prow-check"
      :class="{ 'is-always': checkAlways }"
      :model-value="selected"
      :aria-label="plugin.name"
      @change="emit('toggle-select')"
    />

    <div class="prow-main">
      <div class="prow-head">
        <span class="prow-dot" :title="status.label" aria-hidden="true" />
        <span class="prow-name" :title="plugin.name">{{ plugin.name }}</span>
        <span class="prow-state">{{ status.label }}</span>
        <span v-if="plugin.built_in" class="prow-tag">{{ builtIn }}</span>
        <span class="prow-meta">{{ meta }}</span>
      </div>
      <p v-if="desc" class="prow-desc" :title="desc">{{ desc }}</p>
      <p v-if="note" class="prow-note" :title="note">
        <SptIcon name="alert-triangle" :size="13" aria-hidden="true" />
        <span>{{ note }}</span>
      </p>
    </div>

    <div v-if="links.length" class="prow-links">
      <button
        v-for="l in links"
        :key="l.key"
        v-bind="{ type: 'button', title: l.label }"
        class="prow-link"
        @click="l.run()"
      >
        <SptIcon :name="l.icon" :size="13" aria-hidden="true" />
        <span>{{ l.label }}</span>
      </button>
    </div>

    <div class="prow-end">
      <el-button size="small" class="prow-config" @click="emit('config')">
        {{ configLabel }}
      </el-button>
      <el-switch
        :model-value="plugin.enabled"
        :disabled="!plugin.can_enable"
        size="small"
        :aria-label="plugin.name"
        @change="emit('toggle')"
      />
      <el-dropdown v-if="menu.length" trigger="click" @command="onMenu">
        <el-button size="small" text class="prow-more" :aria-label="moreLabel">
          <el-icon><MoreFilled /></el-icon>
        </el-button>
        <template #dropdown>
          <el-dropdown-menu>
            <el-dropdown-item v-for="m in menu" :key="m.id" v-bind="m.attrs">
              <span v-if="m.danger" class="prow-danger">{{ m.label }}</span>
              <template v-else>{{ m.label }}</template>
            </el-dropdown-item>
          </el-dropdown-menu>
        </template>
      </el-dropdown>
    </div>
  </div>
</template>

<style scoped src="./PluginRow.css"></style>
