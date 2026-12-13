// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

import { http } from './http'

// Telegram bot 配置（脱敏：bot_token 仅 _configured）。
export interface TgBotConfig {
  enabled: boolean
  bot_token_configured: boolean
  allowed_user_ids: number[]
  /** 鉴权模式：allowlist / open / legacy_open（旧配置待确认），见 tgbotAuth.ts */
  auth_mode?: string
  /** 存储的鉴权模式无法识别：后端已按白名单模式处理，界面须提示重新选择 */
  auth_mode_invalid?: boolean
  allow_group_chat: boolean
  api_url: string
}

export const tgBotApi = {
  getConfig: () => http.get<TgBotConfig>('/tgbot/config').then((r) => r.data),
  setConfig: (cfg: {
    enabled: boolean
    bot_token?: string
    allowed_user_ids: number[]
    auth_mode?: string
    allow_group_chat: boolean
    api_url: string
  }) => http.put('/tgbot/config', cfg).then((r) => r.data),
}
