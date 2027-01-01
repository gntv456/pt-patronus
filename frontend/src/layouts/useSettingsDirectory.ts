// SPDX-License-Identifier: AGPL-3.0-or-later
import { computed, nextTick } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { useAdminTabs } from '@/composables/useAdminTabs'
import type { PaletteItem } from '@/components/CommandPalette.vue'

const sections: Record<string, string[]> = {
  general: ['general'],
  connect: [
    'cloud', 'trakt', 'files', 'oidc', 'llmgateway',
    'cookiecloud', 'ocr', 'servarr',
  ],
  media: ['mediaquality', 'subtitle', 'media-settings', 'filter-rules'],
  automation: ['schedule'],
  notify: ['notification', 'tgbot'],
  maintain: ['logs', 'backup', 'doctor'],
}
const labels: Record<string, string> = {
  general: 'settings.sections.general',
  schedule: 'cpa.schedule',
  'media-settings': 'settings.media.mediaSettings',
  'filter-rules': 'settings.media.filterRules',
  notification: 'settings.notify.channels',
}
const aliases: Record<string, string[]> = {
  general: ['外观', '主题', 'theme', 'appearance', '语言', 'language'],
  llmgateway: ['LLM', 'AI gateway'],
  cookiecloud: ['Cookie Cloud', '同步 Cookie'],
  ocr: ['验证码', 'captcha'],
  servarr: ['Sonarr', 'Radarr'],
  'media-settings': ['媒体源', '媒体源设置', 'TMDB', '豆瓣', 'media sources'],
  notification: ['通知渠道', '通知设置', '推送通知', 'notification channels'],
  tgbot: ['TG Bot', 'Telegram'],
  schedule: ['定时', '计划任务', '自动化', 'cron', 'jobs'],
  logs: ['日志', 'logs'],
}
// 旧版独立地址重定向到设置。/files 仍是独立页面，不在这里合并。
const redirects = new Set([
  'cloud', 'trakt', 'mediaquality', 'subtitle',
  'filter-rules', 'backup', 'doctor',
])
const parent: Record<string, string> = {
  'site-detail': 'sites', 'workflow-editor': 'workflow',
  'plugin-view': 'plugins', 'entertainment-overview': 'entertainment',
}

export function useSettingsDirectory() {
  const { t } = useI18n()
  const route = useRoute()
  const router = useRouter()
  const { canSeeTab } = useAdminTabs()
  const panel = computed(() => {
    const { query, hash } = route
    const tab = typeof query.tab === 'string' ? query.tab : ''
    const about = query.section === 'about' || hash === '#about'
    const keys = Object.keys(sections)
    const section = about ? 'general' : (keys.find(key => key === query.section)
      ?? keys.find(key => sections[key].includes(tab)) ?? 'general')
    const visible = sections[section].filter(canSeeTab)
    return { section, name: visible.includes(tab) ? tab : visible[0], about }
  })
  const current = computed(() => {
    const name = String(route.name)
    if (name !== 'settings') return parent[name] ?? name
    return redirects.has(panel.value.name) ? panel.value.name : 'settings'
  })
  const subpanels = [
    ['connect', 'cloud', 'cloudTab', 'rules', 'cloud.tabRules'],
    ['connect', 'cloud', 'cloudTab', 'records', 'cloud.tabRecords'],
    ['connect', 'cloud', 'cloudTab', 'tasks', 'cloud.tabTasks'],
    ['media', 'filter-rules', 'rulesTab', 'custom', 'filterrules.tab.custom'],
    ['media', 'filter-rules', 'rulesTab', 'group', 'filterrules.tab.group'],
  ]
  const entries = computed<PaletteItem[]>(() => [
    ...Object.entries(sections).flatMap(([section, tabs]) =>
      tabs.filter(canSeeTab).map(tab => ({
        name: redirects.has(tab) ? tab : `settings-${tab}`,
        label: t(labels[tab] ?? `settings.${section}.${tab}`),
        icon: 'settings',
        desc: [
          t('settings.title'), t(`settings.sections.${section}`),
        ].join(' · '),
        aliases: [tab, ...(aliases[tab] ?? [])],
        action: () => {
          const query = route.name === 'settings' ? route.query : {}
          void router.push({
            name: 'settings', query: { ...query, section, tab },
          })
        },
      })),
    ),
    {
      name: 'settings-about', label: t('cpa.about'), icon: 'settings',
      aliases: [
        '关于', '版本', '浏览器扩展', '下载扩展',
        'about', 'version', 'browser extension',
      ],
      desc: `${t('settings.title')} · ${t('settings.sections.general')}`,
      action: () => {
        if (route.name === 'settings' && panel.value.about) {
          void nextTick(() => document.getElementById('about')?.focus())
          return
        }
        const query = route.name === 'settings' ? route.query : {}
        void router.push({
          name: 'settings',
          query: { ...query, section: 'general', tab: 'general' },
          hash: '#about',
        })
      },
    },
    ...subpanels.filter(([, tab]) => canSeeTab(tab)).map(
      ([section, tab, key, value, label]) => ({
        name: `settings-${tab}-${value}`,
        label: t(label),
        desc: t(labels[tab] ?? `settings.${section}.${tab}`),
        icon: 'settings',
        aliases: [`${tab} ${value}`],
        action: () => {
          const query = route.name === 'settings' ? route.query : {}
          void router.push({
            name: 'settings',
            query: { ...query, section, tab, [key]: value },
          })
        },
      }),
    ),
  ])
  return { sections, panel, current, entries, canSeeTab }
}
