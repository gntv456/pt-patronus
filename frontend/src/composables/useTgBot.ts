// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

// Telegram bot（入站 chat-ops）。
// 从 Settings.vue 抽出：管理 bot 开关、token、白名单与保存。
import { computed, ref } from 'vue'
import { trackForm, markSaved } from '@/composables/useUnsavedGuard'
import * as auth from '@/composables/tgbotAuth'
import { i18n } from '@/i18n'
import { ElMessage } from 'element-plus'
import { tgBotApi, type TgBotConfig } from '@/api/tgbot'

const tgCfg = ref<TgBotConfig | null>(null)
const tgForm = ref<{
  enabled: boolean
  bot_token: string
  allowed_ids: string
  /** 鉴权模式：allowlist / open。旧配置在后端是 legacy_open，这里归一成 open。 */
  auth_mode: string
  allow_group_chat: boolean
  api_url: string
}>({
  enabled: false,
  bot_token: '',
  allowed_ids: '',
  auth_mode: 'allowlist',
  allow_group_chat: false,
  api_url: '',
})
const tgLoading = ref(false)
const tgSaving = ref(false)

const __tgFormGuard = trackForm(tgForm)
/** 后端当前存的模式原值（只读）：判断「旧配置待确认」要用它，不能用表单里的归一值。 */
const tgServerMode = ref<unknown>(undefined)
const tgDirty = computed(() => {
  const d = tgForm.value
  const base = auth.tgAuthFromConfig({
    auth_mode: tgServerMode.value,
    allowed_user_ids: tgCfg.value?.allowed_user_ids ?? [],
  })
  return d.auth_mode !== base.mode || d.allowed_ids !== base.allowIds
})
/** 存储的鉴权模式无法识别（后端已按白名单模式处理）：界面要提示用户重新选择。 */
const tgModeInvalid = computed(() => tgCfg.value?.auth_mode_invalid === true)

async function loadTgBot() {
  tgLoading.value = true
  try {
    tgCfg.value = await tgBotApi.getConfig()
    const draft = auth.tgAuthFromConfig(tgCfg.value)
    tgServerMode.value = tgCfg.value.auth_mode
    tgForm.value = {
      enabled: tgCfg.value.enabled,
      bot_token: '',
      allowed_ids: draft.allowIds,
      auth_mode: draft.mode,
      allow_group_chat: tgCfg.value.allow_group_chat,
      api_url: tgCfg.value.api_url || '',
    }
    markSaved(__tgFormGuard, tgForm)
  } catch {
    ElMessage.error(t('opusetgbot.k1'))
  } finally {
    tgLoading.value = false
  }
}

async function saveTgBot() {
  tgSaving.value = true
  try {
    const payload = auth.tgAuthToPayload({
      mode: tgForm.value.auth_mode as never,
      allowIds: tgForm.value.allowed_ids,
    })
    await tgBotApi.setConfig({
      enabled: tgForm.value.enabled,
      bot_token: tgForm.value.bot_token,
      ...payload,
      allow_group_chat: tgForm.value.allow_group_chat,
      api_url: tgForm.value.api_url,
    })
    ElMessage.success(t('opusetgbot.k2'))
    await loadTgBot()
  } catch {
    ElMessage.error(t('opusetgbot.k3'))
  } finally {
    tgSaving.value = false
  }
}

const t = (k: string) => i18n.global.t(k)

export function useTgBot() {
  return {
    tgCfg,
    tgForm,
    tgLoading,
    tgSaving,
    loadTgBot,
    saveTgBot,
    tgServerMode,
    tgDirty,
    tgModeInvalid,
    guardKey: __tgFormGuard,
  }
}
