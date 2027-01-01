<!--
  SPDX-License-Identifier: AGPL-3.0-or-later
  Copyright (C) 2026 The PTPatronus Authors
-->

<script setup lang="ts">
import { ref, computed, onMounted, defineAsyncComponent, watch, nextTick } from 'vue'
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
// 设置分区内嵌的 9 个重组件改为按需异步加载：进任意 tab 只下载该 tab 代码，
// 避免首屏一次性解析全部（FileManager/FilterRules 等共 3000+ 行）。
const Cloud = defineAsyncComponent(() => import('@/views/Cloud.vue'))
const Trakt = defineAsyncComponent(() => import('@/views/Trakt.vue'))
const FileManager = defineAsyncComponent(() => import('@/views/FileManager.vue'))
const MediaQuality = defineAsyncComponent(() => import('@/views/MediaQuality.vue'))
const Subtitle = defineAsyncComponent(() => import('@/views/Subtitle.vue'))
const MediaSettings = defineAsyncComponent(() => import('@/views/MediaSettings.vue'))
const FilterRules = defineAsyncComponent(() => import('@/views/FilterRules.vue'))
const Backup = defineAsyncComponent(() => import('@/views/Backup.vue'))
const Doctor = defineAsyncComponent(() => import('@/views/Doctor.vue'))

// —— 各分区配置：抽至组合式函数 + 子组件，父级仅保留路由与懒加载触发 ——
import { useGeneralSettings } from '@/composables/useGeneralSettings'
import { useNotification } from '@/composables/useNotification'
import { useOidc } from '@/composables/useOidc'
import { useLlmGateway } from '@/composables/useLlmGateway'
import { useCookieCloud } from '@/composables/useCookieCloud'
import { useSchedule } from '@/composables/useSchedule'
import { useTgBot } from '@/composables/useTgBot'
import { useLogs } from '@/composables/useLogs'
import { useSettingsDirectory } from '@/layouts/useSettingsDirectory'
import CommandPalette from '@/components/CommandPalette.vue'
const { initThemeVersion } = useGeneralSettings()
const { notifCfg, loadNotif } = useNotification()
const { oidcCfg, loadOIDC } = useOidc()
const { gwCfg, loadLLMGateway } = useLlmGateway()
const { ccCfg, loadCookieCloud } = useCookieCloud()
const { schedCfg, loadSchedule } = useSchedule()
const { tgCfg, loadTgBot } = useTgBot()
const { logs, loadLogs } = useLogs()
const { sections, panel, entries, canSeeTab } = useSettingsDirectory()
const finding = ref(false)

const { t } = useI18n()

// Servarr 兼容：API Key = 服务端 API_KEY env（密钥不在前端回显）。
const apiKeyHint = computed(() => t('settings.servarr.apiKeyHint'))

onMounted(() => {
  initThemeVersion()
})

const servarrUrl = `${window.location.origin}/api/v3`
const settingsRouter = useRouter()
const settingsSection = ref('general')
const connectTab = ref('cloud')
const mediaTab = ref('mediaquality')
const notifyTab = ref('notification')
const maintainTab = ref(canSeeTab('logs') ? 'logs' : 'backup')
const nested: Record<string, typeof connectTab> = {
  connect: connectTab,
  media: mediaTab,
  notify: notifyTab,
  maintain: maintainTab,
}

// 一次导航同时更新两级标签，保留其它参数；读取链接时不触发反向写入。
function selectPanel(section: string, tab = nested[section]?.value ?? sections[section][0]) {
  const { query } = settingsRouter.currentRoute.value
  const next = { ...query, section, tab }
  void settingsRouter.replace({ query: next })
}

watch(
  panel,
  ({ section, name, about }, prev) => {
    settingsSection.value = section
    if (nested[section]) nested[section].value = name
    if (about) void nextTick(() => document.getElementById('about')?.focus())
    if (prev?.name === name) return
    if (name === 'logs' && !logs.value.length) loadLogs()
    if (name === 'notification' && !notifCfg.value) loadNotif()
    if (name === 'oidc' && !oidcCfg.value) loadOIDC()
    if (name === 'llmgateway' && !gwCfg.value) loadLLMGateway()
    if (name === 'cookiecloud' && !ccCfg.value) loadCookieCloud()
    if (name === 'tgbot' && !tgCfg.value) loadTgBot()
    if (name === 'schedule' && !schedCfg.value) loadSchedule()
  },
  { immediate: true },
)
</script>

<template>
  <div class="page">
    <div class="settings-title">
      <h2 class="title">{{ t('settings.title') }}</h2>
      <button type="button" class="find-settings" @click="finding = true">
        <SptIcon name="search" :size="18" aria-hidden="true" />
        {{ t('cpa.findSettings') }}
      </button>
    </div>
    <CommandPalette v-model="finding" :items="entries" settings-only />

    <el-tabs
      :model-value="settingsSection"
      @update:model-value="selectPanel(String($event))"
      class="solid-card tabs settings-sections"
    >
      <el-tab-pane :label="t('settings.sections.general')" name="general">
        <GeneralPanel />
      </el-tab-pane>

      <el-tab-pane :label="t('settings.sections.connect')" name="connect">
        <el-tabs
          :model-value="connectTab"
          @update:model-value="selectPanel('connect', String($event))"
          class="nested-tabs"
        >
          <el-tab-pane :label="t('settings.connect.cloud')" name="cloud" lazy>
            <Cloud :embedded="true" />
          </el-tab-pane>
          <el-tab-pane :label="t('settings.connect.trakt')" name="trakt" lazy>
            <Trakt :embedded="true" />
          </el-tab-pane>
          <el-tab-pane :label="t('settings.connect.files')" name="files" lazy>
            <FileManager :embedded="true" />
          </el-tab-pane>
          <el-tab-pane v-if="canSeeTab('oidc')" :label="t('settings.connect.oidc')" name="oidc">
            <OidcPanel />
          </el-tab-pane>
          <el-tab-pane v-if="canSeeTab('llmgateway')" :label="t('settings.connect.llmgateway')" name="llmgateway">
            <LlmGatewayPanel />
          </el-tab-pane>
          <el-tab-pane :label="t('settings.connect.cookiecloud')" name="cookiecloud">
            <CookieCloudPanel />
          </el-tab-pane>
          <el-tab-pane :label="t('settings.connect.ocr')" name="ocr" lazy>
            <OcrPanel />
          </el-tab-pane>
          <el-tab-pane :label="t('settings.connect.servarr')" name="servarr">
            <div class="oidc-wrap">
              <p class="text-muted oidc-help">
                {{ t('settings.servarr.help', { code: 'API_KEY' }) }}
              </p>
              <div class="card solid-card">
                <div class="ch-head">
                  <div class="row-title">{{ t('settings.servarr.accessInfo') }}</div>
                </div>
                <el-input class="mt8" readonly :model-value="servarrUrl"
                  ><template #prepend>Radarr URL</template></el-input
                >
                <el-input class="mt8" readonly :model-value="servarrUrl"
                  ><template #prepend>Sonarr URL</template></el-input
                >
                <el-input class="mt8" readonly :model-value="apiKeyHint"
                  ><template #prepend>API Key</template></el-input
                >
                <p class="text-muted small mt8">
                  {{ t('settings.servarr.mapping', { code2: 'hasFile' }) }}<br />
                  {{ t('settings.servarr.endpoints')
                  }}<code>/system/status</code
                  >、<code>/movie</code>(GET/POST/DELETE)、<code>/series</code>(GET/POST/PUT/DELETE)、<code>/*/lookup</code>、<code>/rootfolder</code>、<code>/qualityProfile</code>、<code>/tag</code>。
                </p>
              </div>
            </div>
          </el-tab-pane>
        </el-tabs>
      </el-tab-pane>
      <el-tab-pane :label="t('settings.sections.media')" name="media">
        <el-tabs :model-value="mediaTab" @update:model-value="selectPanel('media', String($event))" class="nested-tabs">
          <el-tab-pane :label="t('settings.media.mediaquality')" name="mediaquality" lazy>
            <MediaQuality :embedded="true" />
          </el-tab-pane>
          <el-tab-pane :label="t('settings.media.subtitle')" name="subtitle" lazy>
            <Subtitle :embedded="true" />
          </el-tab-pane>
          <el-tab-pane :label="t('settings.media.mediaSettings')" name="media-settings" lazy>
            <MediaSettings :embedded="true" />
          </el-tab-pane>
          <el-tab-pane :label="t('settings.media.filterRules')" name="filter-rules" lazy>
            <FilterRules :embedded="true" />
          </el-tab-pane>
        </el-tabs>
      </el-tab-pane>

      <el-tab-pane :label="t('settings.sections.automation')" name="automation">
        <SchedulePanel />
        <!-- 任务运行状态：只读，回答「哪个任务没在跑、为什么」。
             与上方的频率配置是两件事。 -->
        <JobStatusPanel class="automation-jobs" />
      </el-tab-pane>

      <el-tab-pane :label="t('settings.sections.notify')" name="notify">
        <el-tabs
          :model-value="notifyTab"
          @update:model-value="selectPanel('notify', String($event))"
          class="nested-tabs"
        >
          <el-tab-pane :label="t('settings.notify.channels')" name="notification">
            <NotificationPanel />
          </el-tab-pane>
          <el-tab-pane v-if="canSeeTab('tgbot')" :label="t('settings.notify.tgbot')" name="tgbot">
            <TgBotPanel />
          </el-tab-pane>
        </el-tabs>
      </el-tab-pane>

      <el-tab-pane :label="t('settings.sections.maintain')" name="maintain">
        <el-tabs
          :model-value="maintainTab"
          @update:model-value="selectPanel('maintain', String($event))"
          class="nested-tabs"
        >
          <el-tab-pane v-if="canSeeTab('logs')" :label="t('settings.maintain.logs')" name="logs">
            <LogsPanel />
          </el-tab-pane>
          <el-tab-pane :label="t('settings.maintain.backup')" name="backup" lazy>
            <Backup :embedded="true" />
          </el-tab-pane>
          <el-tab-pane v-if="canSeeTab('doctor')" :label="t('settings.maintain.doctor')" name="doctor" lazy>
            <Doctor :embedded="true" />
          </el-tab-pane>
        </el-tabs>
      </el-tab-pane>
    </el-tabs>
  </div>
</template>

<style scoped>
.page {
  display: flex;
  flex-direction: column;
  gap: var(--space-4);
}
.settings-title,
.find-settings {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: var(--sp-2);
}
.settings-title {
  justify-content: space-between;
}
.find-settings {
  border: 1px solid var(--color-border);
  border-radius: var(--radius-control);
  font: inherit;
  min-height: 44px;
  padding: 6px 12px;
  background: var(--color-surface);
  color: var(--pt-info-fg);
  cursor: pointer;
}
.find-settings:hover {
  background: var(--color-primary-soft);
}
.title {
  margin: 4px 0;
  font-size: var(--fs-title);
  font-weight: 700;
}
.tabs {
  padding: var(--space-2) var(--space-3);
}
.card {
  padding: var(--space-4);
  margin-bottom: var(--space-3);
}
.row-title {
  font-weight: 600;
}
.oidc-wrap {
  display: flex;
  flex-direction: column;
  gap: var(--space-3);
  max-width: 640px;
}
.oidc-help {
  font-size: var(--fs-body);
  line-height: 1.6;
}
.oidc-help code {
  background: var(--color-surface-2);
  padding: 2px 6px;
  border-radius: var(--radius-control);
}
.oidc-save {
  display: flex;
  justify-content: flex-end;
}
.ch-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 10px;
}
.mt8 {
  margin-top: 8px;
}
.nested-tabs {
  margin-top: var(--space-2);
}
/* Settings only: wrap the two levels without changing embedded pages' own tabs. */
:is(.settings-sections, .nested-tabs) > :deep(.el-tabs__header) {
  .el-tabs__nav-wrap {
    padding: 0;
  }
  .el-tabs__nav-prev,
  .el-tabs__nav-next,
  .el-tabs__active-bar {
    display: none;
  }
  .el-tabs__nav {
    width: 100%;
    flex-wrap: wrap;
    gap: 2px;
    transform: none !important;
  }
  .el-tabs__item {
    min-width: 44px;
    max-width: 100%;
    padding: 6px 12px;
    height: auto;
    min-height: 44px;
    white-space: normal;
    overflow-wrap: anywhere;
    line-height: 1.4;
    border-radius: var(--radius-control);
  }
  .el-tabs__item.is-active {
    background: var(--color-primary-soft);
    color: var(--pt-info-fg);
    box-shadow: inset 0 -2px var(--color-primary);
    font-weight: 600;
  }
}
@media (max-width: 600px) {
  .settings-sections > :deep(.el-tabs__header .el-tabs__nav) {
    display: grid;
    grid-template-columns: repeat(3, minmax(0, 1fr));
  }
  .settings-sections > :deep(.el-tabs__header .el-tabs__item) {
    padding-inline: 4px;
    text-align: center;
  }
  .nested-tabs > :deep(.el-tabs__header .el-tabs__nav) {
    justify-content: space-evenly;
  }
  .nested-tabs > :deep(.el-tabs__header .el-tabs__item) {
    padding-inline: 8px;
  }
}
</style>
