<script setup lang="ts">
import { computed, defineComponent, h, type PropType } from 'vue'
import { useI18n } from 'vue-i18n'
import { Tickets } from '@element-plus/icons-vue'
import { useFeedback } from '@/composables/useFeedback'
import PluginSchemaField from '@/components/PluginSchemaField.vue'
import type { PluginInfo, PluginConfigField } from '@/api/plugin'

const props = defineProps<{
  visible: boolean
  target: PluginInfo | null
  form: Record<string, unknown>
  expanded: string[]
  titledGroups: Array<{ name: string; fields: PluginConfigField[] }>
  untitledFields: PluginConfigField[]
  saving: boolean
  /** 改动的字段。不传表示调用方不提供脏状态（按「没有改动」处理）。 */
  changed?: PluginConfigField[]
}>()

const emit = defineEmits<{
  (e: 'update:visible', v: boolean): void
  (e: 'update:form', v: Record<string, unknown>): void
  (e: 'update:expanded', v: string[]): void
  (e: 'save'): void
  (e: 'reset'): void
}>()

const { t } = useI18n()
const feedback = useFeedback()

/** 有标题的分组。起个短名只是为了让模板行放得下 80 列，含义不变。 */
const sections = computed(() => props.titledGroups)

/** 改动数。调用方不提供 changed 时为 0——此时不做脏状态提示，保存照常可点。 */
const changedCount = computed(() => props.changed?.length ?? 0)
function isChanged(f: PluginConfigField): boolean {
  return (props.changed ?? []).some((c) => c.key === f.key)
}

function setField(key: string, v: unknown) {
  emit('update:form', { ...props.form, [key]: v })
}

/** 存过值的密码：输入框显示「已设置」。 */
function secretSet(f: PluginConfigField): boolean {
  return f.type === 'password' && !!props.target?.config?.[f.key]
}

/** 一个字段的渲染：值、改动标记、密码占位、写回。模板里只写 <CfgField :f="f" />。 */
const CfgField = defineComponent({
  props: { f: { type: Object as PropType<PluginConfigField>, required: true } },
  setup(p) {
    return () =>
      h(PluginSchemaField, {
        field: p.f,
        modelValue: props.form[p.f.key],
        changed: isChanged(p.f),
        secretSet: secretSet(p.f),
        'onUpdate:modelValue': (v: unknown) => setField(p.f.key, v),
      })
  },
})

/** 分组标题右侧的「N 项 · 改了 M」；这个组没改动时为空。 */
function groupCount(fields: PluginConfigField[]): string {
  const n = fields.filter(isChanged).length
  return n ? `${t('plu.cfg.groupCount', { n: fields.length })} · ${n}` : ''
}

/** 真正把弹窗关掉（通知父级把 visible 置为 false）。 */
function hide() {
  emit('update:visible', false)
}

/** 关弹窗前的守卫：有改动先问一句。确认 = 放弃改动并关闭；取消/ESC = 回去继续编辑。
 *  el-dialog 的 before-close 不会自己关，必须调用它给的 done；取消按钮也走同一个守卫。 */
async function guardClose(done: () => void) {
  if (changedCount.value) {
    const drop = await feedback.confirm({
      title: t('plu.cfg.closeTitle'),
      detail: t('plu.cfg.closeDetail'),
      confirmText: t('plu.cfg.discard'),
      cancelText: t('plu.cfg.keepEditing'),
      danger: true,
    })
    if (!drop) return
  }
  done()
}

const name = computed(() => props.target?.name || '')
const dialogTitle = computed(() => t('pcd.title', { name: name.value }))
const discardLabel = computed(() => t('plu.cfg.discard'))
const dirtyLabel = computed(() => {
  return t('plu.cfg.modifiedCount', { n: changedCount.value })
})
/** 保存按钮的外观：类型、图标、加载态写在一处。 */
const saveBtn = computed(() => ({
  type: 'primary' as const,
  icon: Tickets,
  loading: props.saving,
}))
</script>

<template>
  <el-dialog
    :model-value="visible"
    :title="dialogTitle"
    width="min(680px, 94vw)"
    class="plugin-cfg-dialog"
    :before-close="guardClose"
  >
    <div class="config-body">
      <div v-if="untitledFields.length" class="config-group-grid">
        <CfgField v-for="f in untitledFields" :key="f.key" :f="f" />
      </div>
      <el-collapse
        v-if="titledGroups.length"
        :model-value="expanded"
        class="config-collapse"
        @update:model-value="emit('update:expanded', $event as string[])"
      >
        <el-collapse-item v-for="g in sections" :key="g.name" :name="g.name">
          <template #title>
            <span class="config-collapse-title">{{ g.name }}</span>
            <span v-if="groupCount(g.fields)" class="config-group-count">
              {{ groupCount(g.fields) }}
            </span>
          </template>
          <div class="config-group-grid">
            <CfgField v-for="f in g.fields" :key="f.key" :f="f" />
          </div>
        </el-collapse-item>
      </el-collapse>
    </div>

    <div v-if="changedCount" class="config-dirty" role="status">
      <span>{{ dirtyLabel }}</span>
      <el-button text size="small" @click="emit('reset')">
        {{ discardLabel }}
      </el-button>
    </div>

    <template #footer>
      <el-button @click="guardClose(hide)">{{ t('common.cancel') }}</el-button>
      <el-button v-bind="saveBtn" @click="emit('save')">
        {{ t('common.save') }}
      </el-button>
    </template>
  </el-dialog>
</template>

<style src="./Plugins.css"></style>
