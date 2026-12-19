// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

// Workflow.vue 的进站 Webhook 管理（列表 / 复制 URL / 重置 / 删除 / 新建表单）。
// 从 Workflow.vue 拆出以满足单文件 400 行门禁，逻辑与文案保持不变。

import { ref } from 'vue'
import { ElMessage } from 'element-plus'
import { webhookApi, type Webhook } from '@/api/webhook'
import { copyText } from '@/utils/clipboard'
import type { useFeedback } from '@/composables/useFeedback'

type T = (key: string, params?: Record<string, unknown>) => string

export function useWorkflowWebhooks(
  t: T,
  feedback: ReturnType<typeof useFeedback>,
) {
  const showWebhooks = ref(false)
  const webhooks = ref<Webhook[]>([])
  // token 不再随 List 回传（后端脱敏）：仅创建/rotate 时一次性下发，本地暂存供拼 URL/复制。
  const webhookTokens = ref<Record<number, string>>({})
  function webhookUrl(w: Webhook) {
    const tk = w.token || webhookTokens.value[w.id]
    const base = `${window.location.origin}/api/v1/webhooks/in`
    if (!tk) return `${base}/<${t('workflow.rotateToReveal')}>`
    return `${base}/${tk}`
  }
  async function openWebhooks() {
    try {
      webhooks.value = await webhookApi.list()
      showWebhooks.value = true
    } catch (e: unknown) {
      ElMessage.error((e as Error).message || t('common.loadFailed'))
    }
  }
  async function copyUrl(w: Webhook) {
    // token 未揭示时 URL 里是占位符，复制出去只会给一个坏链接（审查 Medium）。
    if (!w.token && !webhookTokens.value[w.id]) {
      feedback.toast(t('workflow.rotateToReveal'), 'warning')
      return
    }
    const url = webhookUrl(w)
    await copyText(url, t('workflow.urlCopied'), url)
  }
  async function whDelete(w: Webhook) {
    const ok = await feedback.confirm({
      title: t('common.delete'),
      detail: t('workflow.confirmDeleteWh', { name: w.name }),
      danger: true,
    })
    if (!ok) return
    try {
      await webhookApi.remove(w.id)
      webhooks.value = await webhookApi.list()
    } catch (e: unknown) {
      ElMessage.error((e as Error).message || t('common.actionFailed'))
    }
  }
  async function whRotate(w: Webhook) {
    const ok = await feedback.confirm({
      title: t('workflow.rotate'),
      detail: t('workflow.confirmRotate'),
      danger: true,
    })
    if (!ok) return
    try {
      const r = await webhookApi.rotate(w.id)
      webhookTokens.value[w.id] = r.token // rotate 响应一次性下发新 token
      webhooks.value = await webhookApi.list()
      ElMessage.success(t('workflow.rotated'))
    } catch (e: unknown) {
      ElMessage.error((e as Error).message || t('common.actionFailed'))
    }
  }

  // webhook 新建表单
  const showWhForm = ref(false)
  const backToWebhooks = ref(false)
  const whError = ref('')
  const whForm = ref({ name: '', target_workflow_id: 0, secret: '' })
  function openWhForm() {
    whForm.value = { name: '', target_workflow_id: 0, secret: '' }
    whError.value = ''
    // 先关掉 Webhook 管理弹窗再开新建表单，避免弹窗叠加（审查 H1）。
    showWebhooks.value = false
    backToWebhooks.value = true
    showWhForm.value = true
  }
  /** 关闭新建表单；从管理弹窗进来的，给出返回路径并带上最新列表。 */
  function closeWhForm(reloadList = true) {
    showWhForm.value = false
    if (backToWebhooks.value) {
      backToWebhooks.value = false
      if (reloadList) void openWebhooks()
      else showWebhooks.value = true
    }
  }
  async function whSave() {
    if (!whForm.value.name.trim()) {
      whError.value = t('workflow.nameRequired')
      return
    }
    whError.value = ''
    try {
      const created = await webhookApi.create(whForm.value)
      if (created.token) webhookTokens.value[created.id] = created.token
      webhooks.value = await webhookApi.list()
      closeWhForm(false)
      ElMessage.success(t('common.created'))
    } catch (e: unknown) {
      ElMessage.error((e as Error).message || t('common.actionFailed'))
    }
  }

  return {
    showWebhooks,
    webhooks,
    webhookTokens,
    webhookUrl,
    openWebhooks,
    copyUrl,
    whDelete,
    whRotate,
    showWhForm,
    backToWebhooks,
    whError,
    whForm,
    openWhForm,
    closeWhForm,
    whSave,
  }
}
