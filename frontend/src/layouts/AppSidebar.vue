<!--
  SPDX-License-Identifier: AGPL-3.0-or-later
  Copyright (C) 2026 The PTPatronus Authors
-->

<script setup lang="ts">
import { nextTick, ref, watch, onMounted } from 'vue'
import { Star, StarFilled, ArrowRight, Close } from '@element-plus/icons-vue'
import GlassIcon from '@/components/GlassIcon.vue'
import { navDesc, type NavItem, type NavGroup } from '@/layouts/navConfig'
import type { NavBadge } from '@/api/navBadge'
import { useI18n } from 'vue-i18n'

const { t } = useI18n()

const props = defineProps<{
  current: string
  isMobile: boolean
  navGroups: NavGroup[]
  sidebarCollapsed: boolean
  favoriteItems: (NavItem & { group: string })[]
  collapsedGroups: Record<string, boolean>
  favorites: string[]
  noticeUnread?: number
  noticeUrgent?: number
  /** 侧栏微角标：入口行动计数（key 对齐 nav item name；无数据不渲染） */
  navBadges?: Record<string, NavBadge>
}>()

const mobileNavOpen = defineModel<boolean>('mobileNavOpen', { required: true })

const emit = defineEmits<{
  (e: 'toggleGroup', title: string): void
  (e: 'onToggleFav', name: string, ev: Event): void
  (e: 'clearFavorites'): void
  (e: 'closeMobileNav'): void
}>()

const drawer = ref<HTMLElement>()
const closeButton = ref<HTMLButtonElement>()
watch(mobileNavOpen, async (open) => {
  if (!open) return
  await nextTick()
  closeButton.value?.focus({ preventScroll: true })
  revealCurrent()
})
function revealCurrent() {
  if (props.isMobile && !mobileNavOpen.value) return
  drawer.value
    ?.querySelector('[aria-current="page"]')
    ?.scrollIntoView({ block: 'nearest' })
}
onMounted(revealCurrent)
watch(() => props.current, revealCurrent, { flush: 'post' })
function cycleFocus(event: KeyboardEvent) {
  if (!mobileNavOpen.value || !drawer.value) return
  const controls = drawer.value.querySelectorAll<HTMLElement>(
    'button:not(:disabled),a[href]',
  )
  const first = controls[0]
  const last = controls[controls.length - 1]
  if (event.target === (event.shiftKey ? first : last)) {
    event.preventDefault()
    ;(event.shiftKey ? last : first)?.focus()
  }
}
function isGroupCollapsed(title: string) {
  return !!props.collapsedGroups[title]
}
// 分组显示文案：key 查 locale，缺失回落配置里的原始标题（同时是折叠状态的持久化键）
function groupTitle(group: NavGroup): string {
  return t('nav.groups.' + group.key, group.title)
}
function isFav(name: string) {
  return props.favorites.includes(name)
}
// 通知中心项的未读计数（用于红点 / 角标）
function noticeBadge(name: string): number {
  if (name === 'notices') return props.noticeUnread ?? 0
  return 0
}
// 微角标（行动计数）：通知未读与微角标同占一格时未读优先（通知是最直接的行动召唤）。
function actionBadge(name: string): NavBadge | undefined {
  if (name === 'notices') return undefined
  return props.navBadges?.[name]
}
// 角标文本：999 封顶显示 999+（等宽数字由 .nav-badge 的 tabular-nums 保证）。
function badgeText(b?: NavBadge): string {
  if (!b) return ''
  return b.count > 999 ? '999+' : String(b.count)
}
// 角标悬浮提示：说明计数的行动含义（利益点：点进去有 N 件事等我）。
function badgeTitle(b?: NavBadge): string {
  return b ? t('nav.badgeTip', { n: b.count }) : ''
}
</script>

<template>
  <aside
    id="app-sidebar"
    ref="drawer"
    class="sidebar solid-card"
    :class="{ collapsed: sidebarCollapsed, 'mobile-open': mobileNavOpen }"
    :inert="isMobile && !mobileNavOpen"
    :role="mobileNavOpen ? 'dialog' : undefined"
    :aria-modal="mobileNavOpen || undefined"
    :aria-label="t('ml.navigation')"
    @keydown.tab="cycleFocus"
    @keydown.esc="mobileNavOpen && emit('closeMobileNav')"
  >
    <div class="brand">
      <img
        src="/logo-mark.svg"
        :alt="sidebarCollapsed ? 'PTPatronus' : ''"
        class="logo"
      />
      <span v-if="!sidebarCollapsed" class="brand-name">PTPatronus</span>
      <button
        v-if="isMobile"
        ref="closeButton"
        type="button"
        class="close-drawer"
        :aria-label="t('ml.closeNav')"
        @click="emit('closeMobileNav')"
      >
        <el-icon><Close /></el-icon>
      </button>
    </div>
    <nav class="nav" :aria-label="t('ml.navigation')">
      <div
        v-if="!sidebarCollapsed && favoriteItems.length"
        class="nav-group fav-group"
      >
        <div class="nav-group-title-row">
          <span class="nav-group-title">{{ t('nav.favorites') }}</span>
          <button
            type="button"
            class="group-action"
            :title="t('nav.clearFavorites')"
            :aria-label="t('nav.clearFavorites')"
            @click="emit('clearFavorites')"
          >
            {{ t('common.clear') }}
          </button>
        </div>
        <div
          v-for="item in favoriteItems"
          :key="'fav-' + item.name"
          class="nav-row"
        >
          <router-link
            :to="{ name: item.name }"
            class="nav-item"
            :aria-label="
              sidebarCollapsed
                ? t('nav.items.' + item.name, item.label)
                : undefined
            "
            :title="
              t('nav.desc.' + item.name, navDesc[item.name] || item.label)
            "
            :aria-current="current === item.name ? 'page' : undefined"
            @click="emit('closeMobileNav')"
          >
            <GlassIcon
              :name="item.icon"
              :size="30"
              class="nav-icon"
              aria-hidden="true"
            />
            <span class="nav-label">{{
              t('nav.items.' + item.name, item.label)
            }}</span>
          </router-link>
          <button
            type="button"
            class="fav-btn on"
            :title="t('nav.unfavorite')"
            :aria-label="
              t('nav.unfavorite') +
              ' · ' +
              t('nav.items.' + item.name, item.label)
            "
            @click="emit('onToggleFav', item.name, $event)"
          >
            <el-icon><StarFilled /></el-icon>
          </button>
        </div>
      </div>
      <!-- 收藏空态提示（W3）：此前收藏为空时整组不渲染，新用户不知道有收藏功能。
           展示一次性的功能发现提示（有收藏后自动消失）。 -->
      <div
        v-else-if="!sidebarCollapsed"
        class="nav-group fav-group fav-empty-hint"
      >
        <span class="fav-hint-text">{{ t('nav.favHint') }}</span>
      </div>

      <div v-for="group in navGroups" :key="group.title" class="nav-group">
        <button
          v-if="!sidebarCollapsed"
          type="button"
          class="nav-group-title-row clickable"
          :aria-expanded="!isGroupCollapsed(group.title)"
          @click="emit('toggleGroup', group.title)"
        >
          <span class="nav-group-title">{{ groupTitle(group) }}</span>
          <el-icon
            class="group-chevron"
            :class="{ collapsed: isGroupCollapsed(group.title) }"
            ><ArrowRight
          /></el-icon>
        </button>
        <template v-if="sidebarCollapsed || !isGroupCollapsed(group.title)">
          <div v-for="item in group.items" :key="item.name" class="nav-row">
            <router-link
              :to="{ name: item.name }"
              class="nav-item"
              :aria-label="
                sidebarCollapsed
                  ? t('nav.items.' + item.name, item.label)
                  : undefined
              "
              :title="
                t('nav.desc.' + item.name, navDesc[item.name] || item.label)
              "
              :aria-current="current === item.name ? 'page' : undefined"
              @click="emit('closeMobileNav')"
            >
              <GlassIcon
                :name="item.icon"
                :size="30"
                class="nav-icon"
                aria-hidden="true"
              />
              <span
                v-if="noticeBadge(item.name) > 0"
                class="nav-badge"
                :class="{ 'nav-badge--urgent': noticeUnread && noticeUrgent }"
                >{{
                  noticeBadge(item.name) > 999 ? '999+' : noticeBadge(item.name)
                }}</span
              >
              <span
                v-else-if="actionBadge(item.name)"
                class="nav-badge"
                :class="`nav-badge--${actionBadge(item.name)!.tone}`"
                :title="badgeTitle(actionBadge(item.name))"
                >{{ badgeText(actionBadge(item.name)) }}</span
              >
              <span v-if="!sidebarCollapsed" class="nav-label">{{
                t('nav.items.' + item.name, item.label)
              }}</span>
            </router-link>
            <button
              v-if="!sidebarCollapsed"
              type="button"
              class="fav-btn"
              :class="{ on: isFav(item.name) }"
              :title="
                isFav(item.name) ? t('nav.unfavorite') : t('nav.favorite')
              "
              :aria-label="
                (isFav(item.name) ? t('nav.unfavorite') : t('nav.favorite')) +
                ' · ' +
                t('nav.items.' + item.name, item.label)
              "
              @click="emit('onToggleFav', item.name, $event)"
            >
              <el-icon>
                <StarFilled v-if="isFav(item.name)" />
                <Star v-else />
              </el-icon>
            </button>
          </div>
        </template>
      </div>
    </nav>
    <div class="settings-dock">
      <router-link
        class="nav-item"
        :to="{ name: 'settings' }"
        :title="t('nav.top.settings')"
        :aria-label="t('nav.top.settings')"
        :aria-current="current === 'settings' ? 'page' : undefined"
        @click="emit('closeMobileNav')"
      >
        <GlassIcon name="settings" :size="30" aria-hidden="true" />
        <span v-if="!sidebarCollapsed" class="nav-label">
          {{ t('nav.top.settings') }}
        </span>
      </router-link>
    </div>
  </aside>
</template>

<style scoped src="./AppSidebar.css"></style>
