<!--
  SPDX-License-Identifier: AGPL-3.0-or-later
  Copyright (C) 2026 The PTPatronus Authors
-->

<script setup lang="ts">
import { VueFlow, useVueFlow } from '@vue-flow/core'
import { Background } from '@vue-flow/background'
import { Controls } from '@vue-flow/controls'
import { MiniMap } from '@vue-flow/minimap'
import '@vue-flow/core/dist/style.css'
import '@vue-flow/core/dist/theme-default.css'
import '@vue-flow/controls/dist/style.css'
import '@vue-flow/minimap/dist/style.css'
import type { WorkflowRun } from '@/api/workflow'
import WorkflowNode from '@/components/workflow/WorkflowNode.vue'
import NodeParamForm from '@/components/workflow/NodeParamForm.vue'
import { useWorkflowEditor } from '@/composables/useWorkflowEditor'
import { useFeedback } from '@/composables/useFeedback'
import type { NodeInfo } from '@/api/workflow'
import { resolveEditorShortcut } from './workflowEditorKeys'
import { useFlowControlsA11y } from '@/composables/useFlowControlsA11y'

const FLOW_ID = 'wf-editor'
const { t } = useI18n()
const feedback = useFeedback()
const fileRef = ref<HTMLInputElement | null>(null)
// 画布容器：给 Vue Flow 的缩放/适配/锁定按钮补可访问名（上游无 aria 入口）
const canvasRef = ref<HTMLElement | null>(null)
useFlowControlsA11y(canvasRef, () => [
  t('wfe.zoomIn'),
  t('wfe.zoomOut'),
  t('wfe.fitView'),
  t('wfe.lockView'),
])
const { addNodes } = useVueFlow(FLOW_ID)
import { onMounted, onUnmounted, ref, computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { onBeforeRouteLeave } from 'vue-router'
import { ElMessageBox } from 'element-plus'

const {
  router,
  wfId,
  categories,
  name,
  description,
  triggerType,
  timer,
  eventType,
  enabled,
  saving,
  running,
  selected,
  selectedEdge,
  loadError,
  load,
  onDragStart,
  onDrop,
  onDragOver,
  save,
  run,
  runResult,
  showResult,
  history,
  historyWindow,
  showHistory,
  openHistory,
  viewRun,
  deleteSelected,
  deleteSelectedEdge,
  dirty,
  templates,
  showTemplates,
  openTemplates,
  applyTemplate,
  exportJSON,
  onImportFile,
} = useWorkflowEditor(FLOW_ID)

// P3: 节点库搜索
const paletteSearch = ref('')
const filteredCategories = computed(() => {
  const q = paletteSearch.value.trim().toLowerCase()
  if (!q) return categories.value
  const m: Record<string, NodeInfo[]> = {}
  for (const [cat, items] of Object.entries(categories.value)) {
    const f = items.filter(
      (a) =>
        a.name.toLowerCase().includes(q) ||
        a.type.toLowerCase().includes(q) ||
        (a.description || '').toLowerCase().includes(q),
    )
    if (f.length) m[cat] = f
  }
  return m
})

// P3: cron 表达式可读预览
const cronDesc = computed(() => {
  if (triggerType.value !== 'timer') return ''
  const parts = timer.value.trim().split(/\s+/)
  if (parts.length !== 5) return t('wfe.cronBad')
  const [min, hour, dom, mon, dow] = parts
  const every = (v: string) => v === '*'
  if (every(min) && every(hour)) return t('wfe.cronEveryMin')
  if (min.startsWith('*/')) return t('wfe.cronEveryNMin', { n: min.slice(2) })
  if (every(hour) && !min.includes('*')) return t('wfe.cronHourlyAt', { min })
  if (hour.startsWith('*/')) return t('wfe.cronEveryNHourAt', { h: hour.slice(2), min: min || 0 })
  if (every(dom) && every(mon) && every(dow) && !min.includes('*') && !hour.includes('*'))
    return t('wfe.cronDailyAt', { time: `${hour.padStart(2, '0')}:${min.padStart(2, '0')}` })
  if (dow !== '*' && !dow.includes('*')) {
    const time = `${hour.padStart(2, '0')}:${min.padStart(2, '0')}`
    return `${t(`wfe.dow.${+dow >= 0 && +dow <= 6 ? +dow : 'n'}`)} ${time} ${t('wfe.cronAtSuffix')}`
  }
  return t('wfe.cronCustom', { expr: timer.value })
})

onMounted(load)

// P1: 键盘快捷键
function onKeydown(e: KeyboardEvent) {
  // 统一判定：焦点在 input/textarea/contenteditable 时不接管删除键（审查 C1）。
  const action = resolveEditorShortcut(e, !!selected.value, !!selectedEdge.value)
  if (action === 'save') {
    e.preventDefault()
    save()
  } else if (action === 'delete-node') {
    e.preventDefault()
    confirmDeleteSelected()
  } else if (action === 'delete-edge') {
    e.preventDefault()
    deleteSelectedEdge()
  } else if (action === 'deselect') {
    selected.value = null
    selectedEdge.value = null
  }
}
onMounted(() => window.addEventListener('keydown', onKeydown))
onUnmounted(() => window.removeEventListener('keydown', onKeydown))

// 破坏性操作：删除节点确认 + 8s 撤销（快照恢复到画布）。
async function confirmDeleteSelected() {
  const node = selected.value
  if (!node) return
  const label = (node.data as any)?.name || node.id
  const ok = await feedback.confirm({ title: t('common.confirm'), detail: t('wfe.deleteNode') + '：' + label, danger: true })
  if (!ok) return
  const snapshot = JSON.parse(JSON.stringify(node))
  deleteSelected()
  feedback.undo(t('common.deleted'), () => {
    addNodes([snapshot])
    selected.value = snapshot
  })
}

// 拖拽替代：键盘 Enter/Space 直接把节点加入画布。
function addNodeFromPalette(a: NodeInfo) {
  const id = a.type + '-' + Date.now()
  addNodes([{
    id,
    type: 'wf',
    position: { x: 80 + Math.round(Math.random() * 120), y: 80 + Math.round(Math.random() * 120) },
    data: { type: a.type, name: a.name, params: { ...((a as any).default_params || {}) }, info: a, branch: a.type === 'condition' },
  }])
  dirty.value = true
}

// P0: 未保存拦截
onBeforeRouteLeave(async (_to, _from, next) => {
  if (!dirty.value) return next()
  try {
    await ElMessageBox.confirm(t('wfe.dirtyLeaveMsg'), t('wfe.dirtyLeaveTitle'), {
      confirmButtonText: t('wfe.leave'),
      cancelButtonText: t('wfe.keepEditing'),
      type: 'warning',
    })
    next()
  } catch {
    next(false)
  }
})
</script>

<template>
  <div class="editor">
    <!-- 顶栏 -->
    <div class="toolbar solid-card">
      <el-button size="small" @click="router.push({ name: 'workflow' })">
        <SptIcon name="arrow-left" :size="14" /> {{ t('wfe.back') }}</el-button>
      <span class="t-title">{{ wfId ? t('wfe.editWf') : t('wfe.newWf') }}</span>
      <div class="spacer"></div>
      <el-button size="small" @click="openTemplates"><SptIcon name="layers" :size="14" /> {{ t('wfe.templates') }}</el-button>
      <el-button size="small" @click="exportJSON"><SptIcon name="upload" :size="14" /> {{ t('wfe.export') }}</el-button>
      <el-button size="small" @click="fileRef?.click()">
        <SptIcon name="download" :size="14" /> {{ t('wfe.import') }}</el-button>
      <input ref="fileRef" type="file" accept="application/json" hidden @change="onImportFile" />
      <el-button size="small" :loading="running" type="primary" @click="run">
        <SptIcon name="play" :size="14" /> {{ t('wfe.run') }}</el-button>
      <el-button v-if="wfId" size="small" @click="openHistory">{{ t('wfe.history') }}</el-button>
      <el-button size="small" type="success" :loading="saving" @click="save">
        <SptIcon name="save" :size="14" /> {{ t('common.save') }}</el-button>
    </div>

    <div class="body">
      <!-- 左：节点库 -->
      <aside class="palette solid-card">
        <div class="p-title">{{ t('wfe.palette') }}</div>
        <el-input
          v-model="paletteSearch"
          size="small"
          :placeholder="t('wfe.searchNode')"
          clearable
          style="margin-bottom: 8px"
        />
        <div v-if="loadError" class="load-err">{{ loadError }}</div>
        <div v-else-if="Object.keys(filteredCategories).length" class="cats">
          <div v-for="(items, cat) in filteredCategories" :key="cat" class="cat">
            <div class="cat-name">{{ cat }}</div>
            <div
              v-for="a in items"
              :key="a.type"
              class="cat-item"
              draggable="true"
              tabindex="0"
              role="button"
              :aria-label="t('common.add') + ' ' + a.name"
              @dragstart="onDragStart($event, a)"
              @keydown.enter="addNodeFromPalette(a)"
              @keydown.space.prevent="addNodeFromPalette(a)"
              :title="a.description"
            >
              {{ a.name }}
            </div>
          </div>
        </div>
        <div v-else-if="!loadError" class="text-muted small" style="padding: 12px; text-align: center">
          {{ t('wfe.noNodeMatch') }}
        </div>
      </aside>

      <!-- 中：画布 -->
      <div ref="canvasRef" class="canvas-wrap solid-card" @drop="onDrop" @dragover="onDragOver">
        <VueFlow :id="FLOW_ID" :default-edge-options="{ animated: false }" fit-view-on-init>
          <Background pattern-color="var(--color-border)" :gap="16" />
          <Controls />
          <MiniMap />
          <template #node-wf="props">
            <WorkflowNode v-bind="props" />
          </template>
        </VueFlow>
      </div>

      <!-- 右：配置面板 -->
      <aside class="config solid-card">
        <div class="p-title">{{ t('wfe.wfSettings') }}</div>
        <div class="wf-form">
          <div class="field">
            <label for="wfe-name">{{ t('common.name') }}</label>
            <el-input id="wfe-name" v-model="name" size="small" :placeholder="t('wfe.namePh')" />
          </div>
          <div class="field">
            <label for="wfe-desc">{{ t('wfe.desc') }}</label>
            <el-input id="wfe-desc" v-model="description" size="small" />
          </div>
          <div class="field">
            <label for="wfe-trigger">{{ t('wfe.trigger') }}</label>
            <el-select id="wfe-trigger" v-model="triggerType" size="small" style="width: 100%">
              <el-option :label="t('wfe.trigManual')" value="manual" />
              <el-option :label="t('wfe.trigTimer')" value="timer" />
              <el-option :label="t('wfe.trigEvent')" value="event" />
            </el-select>
          </div>
          <div v-if="triggerType === 'timer'" class="field">
            <label for="wfe-cron">{{ t('wfe.cronExpr') }}</label>
            <el-input id="wfe-cron" v-model="timer" size="small" placeholder="*/30 * * * *" />
            <div class="text-muted small">
              {{ t('wfe.cron5') }} · <b>{{ cronDesc }}</b>
            </div>
          </div>
          <div v-if="triggerType === 'event'" class="field">
            <label for="wfe-event">{{ t('wfe.eventType') }}</label>
            <el-input id="wfe-event" v-model="eventType" size="small" :placeholder="t('wfe.eventPh')" />
          </div>
          <div class="field row">
            <el-switch v-model="enabled" />
            <span class="small">{{ t('wfe.enableReg') }}</span>
          </div>
        </div>

        <div class="divider"></div>

        <div v-if="selected" class="node-cfg">
          <div class="p-title">{{ t('wfe.nodeCfg') }}</div>
          <div class="field">
            <label for="wfe-node-name">{{ t('wfe.nodeName') }}</label>
            <el-input id="wfe-node-name" v-model="(selected.data as any).name" size="small" />
          </div>
          <NodeParamForm
            v-if="(selected.data as any).info"
            :schema="(selected.data as any).info.param_schema"
            v-model:params="(selected.data as any).params"
          />
          <el-button size="small" type="danger" plain style="margin-top: 12px" @click="confirmDeleteSelected">{{
            t('wfe.deleteNode')
          }}</el-button>
        </div>
        <div v-else class="text-muted small pad">{{ t('wfe.selectNodeHint') }}</div>
      </aside>
    </div>

    <!-- 运行结果 / 历史详情 -->
    <el-dialog v-model="showResult" :title="t('wfe.resultTitle')" width="640px">
      <div v-if="runResult">
        <div class="text-muted small" style="margin-bottom: 8px">
          {{ t('wfe.resultMeta', { state: runResult.state, ms: runResult.duration_ms, result: runResult.result }) }}
        </div>
        <el-timeline>
          <el-timeline-item
            v-for="(log, i) in runResult.node_executions || []"
            :key="i"
            :type="log.status === 'success' ? 'success' : log.status === 'failed' ? 'danger' : 'info'"
            :timestamp="log.at"
          >
            <strong>{{ log.node_name }}</strong>
            <span class="text-muted small"> · {{ log.duration_ms }}ms</span>
            <div v-if="log.message" class="small">{{ log.message }}</div>
          </el-timeline-item>
        </el-timeline>
      </div>
    </el-dialog>

    <!-- 历史 -->
    <el-dialog v-model="showHistory" :title="t('wfe.historyTitle')" width="560px">
      <div v-if="historyWindow.truncated" class="hist-note">
        {{
          historyWindow.total == null
            ? t('wfe.historyTruncatedUnknown', { n: historyWindow.shown })
            : t('wfe.historyTruncated', { n: historyWindow.shown, total: historyWindow.total })
        }}
      </div>
      <el-table :data="history" size="small" @row-click="(r: WorkflowRun) => viewRun(r.id)">
        <el-table-column prop="id" label="#" width="60" />
        <el-table-column prop="state" :label="t('cloud.status')" width="90" />
        <el-table-column prop="trigger" :label="t('wfe.triggerCol')" width="90" />
        <el-table-column :label="t('wfe.time')">
          <template #default="{ row }">{{
            new Date(row.started_at).toLocaleString('zh-CN', { hour12: false })
          }}</template>
        </el-table-column>
      </el-table>
    </el-dialog>

    <!-- 模板 -->
    <el-dialog v-model="showTemplates" :title="t('wfe.tplTitle')" width="560px">
      <div class="tpl-list">
        <button type="button" v-for="t in templates" :key="t.key"
          class="tpl-item" :aria-label="t.name" @click="applyTemplate(t)">
          <div class="tpl-name">
            {{ t.name }} <span class="tpl-cat">{{ t.category }}</span>
          </div>
          <div class="text-muted small">{{ t.description }}</div>
        </button>
      </div>
    </el-dialog>
  </div>
</template>

<style scoped src="./WorkflowEditor.css"></style>
