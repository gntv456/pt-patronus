// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

import { computed, ref, onMounted, onUnmounted, watch } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import { useWs } from '@/composables/useWs'
import {
  loadCollapsedGroups,
  saveCollapsedGroups,
  loadFavorites,
  saveFavorites,
  toggleFavorite,
  loadRecent,
  pushRecent,
} from '@/composables/useNavPrefs'
import type { PaletteItem } from '@/components/CommandPalette.vue'
import { useSettingsDirectory } from './useSettingsDirectory'
import { useTaskDirectory } from './useTaskDirectory'
import { navGroups as groups, paletteOnly, navDesc, navAliases, type NavItem } from '@/layouts/navConfig'
import { useI18n } from 'vue-i18n'
import { useNotices } from '@/composables/useNotices'
import { useNavBadges } from '@/composables/useNavBadges'
import { useUiPrefs, nextThemeMode } from '@/composables/useUiPrefs'
import { useFeedback } from '@/composables/useFeedback'

export function useMainLayout() {
  const { t } = useI18n()
  const router = useRouter()
  const auth = useAuthStore()
  const { connect, disconnect } = useWs()
  const { unread: noticeUnread, urgentUnread: noticeUrgent, load: loadNotices } = useNotices()
  // 侧栏微角标：入口行动计数，60s 轮询（MainLayout 装载期启动/卸载期注销）。
  const { badges: navBadges, stop: stopNavBadges } = useNavBadges()
  const collapsed = ref(false)
  const isMobile = ref(false)
  const mobileNavOpen = ref(false)
  const sidebarCollapsed = computed(() => collapsed.value && !isMobile.value)
  const paletteOpen = ref(false)
  // 修改密码对话框（本地密码主路径，#<issue>）：菜单命令驱动显隐。
  const passwordDialogOpen = ref(false)
  // 侧栏默认态偏好（跨浏览器同步）：服务端偏好到达/变化时应用到 collapsed；
  // 用户手动折叠/展开只改运行态（下次进入仍按默认态），符合「默认态」语义。
  const { prefs: uiPrefs, set: setUiPrefs } = useUiPrefs()
  const feedback = useFeedback()

  function syncCollapsed() {
    const compact = window.innerWidth <= 720
    if (isMobile.value !== compact) mobileNavOpen.value = false
    isMobile.value = compact
    if (compact) return
    if (window.innerWidth < 900 && !collapsed.value) collapsed.value = true
  }
  watch(
    () => (uiPrefs.value as Record<string, unknown> | null)?.sidebarCollapsed,
    (v) => {
      if (typeof v === 'boolean' && !isMobile.value) collapsed.value = v
    },
    { immediate: true },
  )
  onMounted(() => {
    connect()
    loadNotices()
    syncCollapsed()
    window.addEventListener('resize', syncCollapsed)
  })
  onUnmounted(() => {
    disconnect()
    stopNavBadges()
    window.removeEventListener('resize', syncCollapsed)
  })

  const { current, entries, canSeeTab } = useSettingsDirectory()
  const tasks = useTaskDirectory(() => { passwordDialogOpen.value = true })
  const navGroups = computed(() => groups.map(group => ({
    ...group, items: group.items.filter(item => canSeeTab(item.name)),
  })))
  const flatNav = computed(() => [
    ...navGroups.value.flatMap(g => g.items.map(it => ({
      ...it, group: g.title, key: g.key, sidebar: true,
    }))),
    ...paletteOnly.map(it => ({
      ...it, key: navGroups.value.find(g => g.title === it.group)?.key,
      sidebar: false,
    })),
  ])

  const itemByName = computed(() => {
    const m = new Map<string, NavItem & { group: string }>()
    for (const it of flatNav.value) m.set(it.name, it)
    return m
  })

  const collapsedGroups = ref<Record<string, boolean>>(loadCollapsedGroups())
  const favorites = ref<string[]>(loadFavorites())
  const recent = ref<string[]>(loadRecent())

  function isGroupCollapsed(title: string) {
    return !!collapsedGroups.value[title]
  }
  function toggleGroup(title: string) {
    collapsedGroups.value = { ...collapsedGroups.value, [title]: !collapsedGroups.value[title] }
    saveCollapsedGroups(collapsedGroups.value)
  }
  function isFav(name: string) {
    return favorites.value.includes(name)
  }
  function onToggleFav(name: string, e: Event) {
    e.preventDefault()
    e.stopPropagation()
    favorites.value = toggleFavorite(name)
  }
  async function clearFavorites() {
    if (!favorites.value.length) return
    const prev = [...favorites.value]
    const ok = await feedback.confirm({
      title: t('nav.clearFavorites'),
      detail: t('ml.clearConfirm'),
      confirmText: t('nav.clearFavorites'),
      cancelText: t('common.cancel'),
      danger: true,
    })
    if (!ok) return
    favorites.value = []
    saveFavorites([])
    feedback.undo(t('common.removed'), () => {
      favorites.value = prev
      saveFavorites(prev)
    })
  }

  watch(
    () => current.value,
    (name) => {
      if (typeof name === 'string') recent.value = pushRecent(name)
    },
    { immediate: true },
  )

  const favoriteItems = computed(
    () => favorites.value.map((n) => itemByName.value.get(n)).filter(Boolean) as (NavItem & { group: string })[],
  )

  // 只记录范围内的页面名，不把输入过的关键词存入最近访问。
  const paletteItems = computed<PaletteItem[]>(() => {
    // 搜索工作台同时出现在侧栏和快捷入口，只保留一个结果。
    const pages = flatNav.value.filter(it => it.name !== 'search')
    const base: PaletteItem[] = pages.map((it) => ({
      name: it.name,
      label: t('nav.items.' + it.name, it.label),
      icon: it.icon,
      group: it.key ? t('nav.groups.' + it.key) : it.group,
      desc: t('nav.desc.' + it.name, navDesc[it.name] ?? ''),
      aliases: navAliases[it.name],
      sidebar: it.sidebar === true,
    }))
    base.push(
      {
        name: 'search',
        label: t('nav.top.searchWorkspace'),
        icon: 'search',
        group: t('nav.groups.topbar'),
        desc: t('nav.top.searchWorkspaceDesc'),
        aliases: navAliases.search,
      },
      {
        name: 'assistant',
        label: t('nav.top.assistant'),
        icon: 'bot',
        group: t('nav.groups.topbar'),
        desc: t('nav.top.assistantDesc'),
        aliases: navAliases.assistant,
      },
      {
        name: 'settings',
        label: t('nav.top.settings'),
        icon: 'settings',
        group: t('nav.groups.bottom'),
        desc: t('nav.top.settingsDesc'),
        aliases: navAliases.settings,
      },
    )
    for (const entry of entries.value) {
      const page = base.find(item => item.name === entry.name)
      if (page) {
        page.aliases = [
          ...(page.aliases ?? []), entry.label, ...(entry.aliases ?? []),
        ]
      } else base.push({ ...entry, sidebar: true })
    }
    for (const [name, label, icon, alias] of [
      ['sites', 'addSite', 'sites', '添加站点'],
      ['downloaders', 'addDownloader', 'downloaders', '添加下载器'],
    ]) {
      base.push({
        name: `add-${name}`, label: t(`dashboard.${label}`), icon,
        aliases: [alias, alias.replace('添加', '新增'), `add ${name.slice(0, -1)}`],
        action: () => {
          const route = router.currentRoute.value
          const query = route.name === name ? route.query : {}
          void router.push({ name, query: { ...query, create: '1' } })
        },
      })
    }
    return [...base, ...tasks.value]
  })

  function toggleTheme() {
    // 三态循环 auto → light → dark → auto；apply() 依系统外观算实际明暗并同步服务端。
    const mode = uiPrefs.value?.theme
    const theme = mode === 'light' || mode === 'dark' ? mode : 'auto'
    setUiPrefs({ theme: nextThemeMode(theme) })
  }
  async function logout() {
    const ok = await feedback.confirm({
      title: t('ml.logout'),
      detail: t('ml.logoutConfirm'),
      confirmText: t('ml.logout'),
      cancelText: t('common.cancel'),
      danger: true,
    })
    if (!ok) return
    auth.logout()
    router.push({ name: 'login' })
  }
  function onUserCommand(cmd: string) {
    if (cmd === 'theme') toggleTheme()
    else if (cmd === 'settings') router.push({ name: 'settings' })
    else if (cmd === 'password') passwordDialogOpen.value = true
    else if (cmd === 'logout') logout()
  }
  function toggleNav() {
    if (isMobile.value) mobileNavOpen.value = !mobileNavOpen.value
    else collapsed.value = !collapsed.value
  }
  function closeMobileNav() {
    if (isMobile.value) mobileNavOpen.value = false
  }
  function openPalette() {
    paletteOpen.value = true
  }

  return {
    router,
    current,
    auth,
    collapsed,
    isMobile,
    mobileNavOpen,
    sidebarCollapsed,
    paletteOpen,
    passwordDialogOpen,
    navGroups,
    navDesc,
    favoriteItems,
    paletteItems,
    recent: computed(() => recent.value.filter(name => name !== current.value).slice(0, 3)),
    collapsedGroups,
    favorites,
    noticeUnread,
    noticeUrgent,
    navBadges,
    isGroupCollapsed,
    toggleGroup,
    isFav,
    onToggleFav,
    clearFavorites,
    onUserCommand,
    toggleNav,
    closeMobileNav,
    openPalette,
  }
}
