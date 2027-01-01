<!--
  SPDX-License-Identifier: AGPL-3.0-or-later
  Copyright (C) 2026 The PTPatronus Authors
-->

<script setup lang="ts">
import NotificationCenter from '@/components/NotificationCenter.vue'
import TaskIndicator from '@/components/TaskIndicator.vue'
import GlobalNoticeBar from '@/components/GlobalNoticeBar.vue'
import CommandPalette from '@/components/CommandPalette.vue'
import WsStatusDot from '@/components/WsStatusDot.vue'
import ChangePasswordDialog from '@/components/ChangePasswordDialog.vue'
import AppSidebar from '@/layouts/AppSidebar.vue'
import { computed, nextTick, onMounted, onUnmounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useMainLayout } from '@/layouts/useMainLayout'
import {
  Key,
  Fold,
  Expand,
  Moon,
  Search,
  Setting,
  SwitchButton,
} from '@element-plus/icons-vue'
import SptIcon from '@/components/SptIcon.vue'

const { t } = useI18n()

// 命令面板快捷键按平台显示：mac 用 ⌘，其余平台用 Ctrl（不硬编码 ⌘K）。
const isMac = /Mac|iP(hone|ad|od)/.test(
  typeof navigator === 'undefined'
    ? ''
    : navigator.userAgent || navigator.platform,
)
const paletteShortcut = computed(() => (isMac ? '⌘K' : 'Ctrl K'))

const {
  router,
  auth,
  isMobile,
  mobileNavOpen,
  sidebarCollapsed,
  paletteOpen,
  passwordDialogOpen,
  noticeUnread,
  noticeUrgent,
  navBadges,
  current,
  navGroups,
  favoriteItems,
  paletteItems,
  recent,
  collapsedGroups,
  favorites,
  isGroupCollapsed,
  toggleGroup,
  isFav,
  onToggleFav,
  clearFavorites,
  onUserCommand,
  toggleNav,
  closeMobileNav,
  openPalette,
} = useMainLayout()

const menuButton = ref<HTMLButtonElement>()
const navLabel = computed(() =>
  t(
    isMobile.value
      ? 'ml.openNav'
      : sidebarCollapsed.value
        ? 'ml.expandNav'
        : 'ml.collapseNav',
  ),
)
watch(mobileNavOpen, async (open) => {
  if (open || paletteOpen.value) return
  await nextTick()
  menuButton.value?.focus({ preventScroll: true })
})
watch(paletteOpen, (open) => {
  if (open) closeMobileNav()
})

// 升级引导：存量好学账号（无本地密码）在旧会话仍有效时自动弹「首次设置本地密码」，
// 用户点一下即可完成迁移，不用终端 CLI / 改 compose。router guard 只在 !user 时
// 拉 status，这里挂载时强制拉一次，保证 user 已缓存的场景也能判定。
const setupPasswordMode = ref(false)
let leftLayout = false
onUnmounted(() => { leftLayout = true })
onMounted(async () => {
  if (!auth.authenticated) return
  await auth.restoreUser()
  if (!leftLayout && !auth.authenticated && router.currentRoute.value.name !== 'login') {
    void router.replace({ name: 'login', query: { redirect: router.currentRoute.value.fullPath } })
  }
})
watch(
  () => auth.needsPasswordSetup,
  (v) => {
    if (v) {
      setupPasswordMode.value = true
      passwordDialogOpen.value = true
    }
  },
  { immediate: true },
)
function onSetupDone() {
  auth.clearPasswordSetup()
  setupPasswordMode.value = false
}
</script>

<template>
  <div class="layout">
    <a href="#main-content" class="skip-link" :inert="mobileNavOpen">{{
      t('ml.skip')
    }}</a>
    <div
      v-if="mobileNavOpen"
      aria-hidden="true"
      class="mobile-nav-backdrop"
      @click="closeMobileNav"
    ></div>
    <AppSidebar
      :is-mobile="isMobile"
      v-model:mobile-nav-open="mobileNavOpen"
      :current="current"
      :nav-groups="navGroups"
      :sidebar-collapsed="sidebarCollapsed"
      :favorite-items="favoriteItems"
      :collapsed-groups="collapsedGroups"
      :favorites="favorites"
      :notice-unread="noticeUnread"
      :notice-urgent="noticeUrgent"
      :nav-badges="navBadges"
      @toggle-group="toggleGroup"
      @on-toggle-fav="onToggleFav"
      @clear-favorites="clearFavorites"
      @close-mobile-nav="closeMobileNav"
    />
    <div class="main" :inert="mobileNavOpen">
      <header class="topbar solid-card">
        <button
          ref="menuButton"
          class="icon-btn"
          type="button"
          aria-controls="app-sidebar"
          :aria-expanded="isMobile ? mobileNavOpen : !sidebarCollapsed"
          :title="navLabel"
          :aria-label="navLabel"
          @click="toggleNav"
        >
          <el-icon
            ><Expand v-if="isMobile || sidebarCollapsed" /><Fold v-else
          /></el-icon>
        </button>
        <button
          class="search-trigger"
          type="button"
          :title="`${t('ml.openPalette')} (${paletteShortcut})`"
          :aria-label="t('ml.openPalette')"
          @click="openPalette"
        >
          <el-icon><Search /></el-icon>
          <span v-if="!isMobile" class="search-placeholder">{{
            t('ml.jumpTo')
          }}</span>
          <kbd v-if="!isMobile" class="search-kbd">{{ paletteShortcut }}</kbd>
        </button>
        <div class="spacer"></div>
        <WsStatusDot />
        <TaskIndicator />
        <NotificationCenter />
        <router-link
          :to="{ name: 'assistant' }"
          class="ai-btn"
          :title="t('ml.aiAssistant')"
          :aria-label="t('ml.aiAssistant')"
          :aria-current="$route.name === 'assistant' ? 'page' : undefined"
        >
          <SptIcon name="bot" :size="18" aria-hidden="true" />
        </router-link>
        <el-dropdown trigger="click" @command="onUserCommand">
          <button
            type="button"
            class="user-trigger"
            :aria-label="`${t('ml.account')} · ${auth.username || '—'}`"
          >
            <SptIcon
              class="user-icon"
              name="user"
              :size="20"
              aria-hidden="true"
            />
            <span class="user-name">{{ auth.username || '—' }}</span>
            <span class="caret" aria-hidden="true">▾</span>
          </button>
          <template #dropdown>
            <el-dropdown-menu class="account-menu">
              <li v-if="isMobile" role="presentation" class="account-identity">
                {{ auth.username }}
              </li>
              <el-dropdown-item command="theme"
                ><el-icon><Moon /></el-icon>&nbsp;{{
                  t('ml.switchTheme')
                }}</el-dropdown-item
              >
              <el-dropdown-item command="settings"
                ><el-icon><Setting /></el-icon>&nbsp;{{
                  t('ml.settings')
                }}</el-dropdown-item
              >
              <el-dropdown-item command="password"
                ><el-icon><Key /></el-icon>&nbsp;{{
                  t('ml.changePassword')
                }}</el-dropdown-item
              >
              <el-dropdown-item command="logout" divided
                ><el-icon><SwitchButton /></el-icon>&nbsp;{{
                  t('ml.logout')
                }}</el-dropdown-item
              >
            </el-dropdown-menu>
          </template>
        </el-dropdown>
      </header>

      <ChangePasswordDialog
        v-model="passwordDialogOpen"
        :setup-mode="setupPasswordMode"
        @setup-done="onSetupDone"
      />

      <GlobalNoticeBar />

      <main id="main-content" tabindex="-1" class="content">
        <!-- 不套 <transition>：Vue 转场靠 rAF 驱动（nextFrame 换 class → 等 transitionend），
             后台标签/失焦/省电模式等场景浏览器会暂停 rAF，转场停在 leave-active 永不完成——
             URL 已变但旧页面卡死，之后所有导航点击都无反应，直到强刷。直接渲染无此依赖。 -->
        <router-view v-slot="{ Component }">
          <component :is="Component" />
        </router-view>
      </main>
    </div>

    <CommandPalette
      v-model="paletteOpen"
      :items="paletteItems"
      :recent="recent"
    />
  </div>
</template>

<style scoped src="./MainLayout.css"></style>
