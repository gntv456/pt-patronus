// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

import { createRouter, createWebHistory } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import { isChunkError, showChunkError } from '@/utils/errorOverlay'

const router = createRouter({
  history: createWebHistory(),
  routes: [
    { path: '/login', name: 'login', component: () => import('@/views/Login.vue') },
    {
      path: '/',
      component: () => import('@/layouts/MainLayout.vue'),
      children: [
        { path: '', redirect: '/dashboard' },
        {
          path: 'dashboard',
          name: 'dashboard',
          component: () => import('@/views/Dashboard.vue'),
        },
        {
          path: 'sites',
          name: 'sites',
          component: () => import('@/views/Sites.vue'),
        },
        {
          path: 'sites/:id',
          name: 'site-detail',
          component: () => import('@/views/SiteDetail.vue'),
          props: true,
        },
        {
          path: 'search',
          name: 'search',
          component: () => import('@/views/Search.vue'),
        },
        {
          path: 'subscriptions',
          name: 'subscriptions',
          component: () => import('@/views/Subscriptions.vue'),
        },
        {
          path: 'workflow',
          name: 'workflow',
          component: () => import('@/views/Workflow.vue'),
        },
        {
          path: 'plugins',
          name: 'plugins',
          component: () => import('@/views/Plugins.vue'),
        },
        {
          path: 'plugins/view/:pluginId/:viewId',
          name: 'plugin-view',
          component: () => import('@/views/PluginView.vue'),
        },
        {
          path: 'workflow-editor',
          name: 'workflow-editor',
          component: () => import('@/views/WorkflowEditor.vue'),
        },
        {
          path: 'rss',
          name: 'rss',
          component: () => import('@/views/Rss.vue'),
        },
        {
          path: 'transfer',
          name: 'transfer',
          component: () => import('@/views/Transfer.vue'),
        },
        {
          // C 类迁入设置「媒体」分区
          path: 'filter-rules',
          name: 'filter-rules',
          redirect: { name: 'settings', query: { section: 'media', tab: 'filter-rules' } },
        },
        {
          path: 'assistant',
          name: 'assistant',
          component: () => import('@/views/Assistant.vue'),
        },
        {
          path: 'media-settings',
          name: 'media-settings',
          redirect: { name: 'settings', query: { section: 'media', tab: 'media-settings' } },
        },
        {
          path: 'media-detail',
          name: 'media-detail',
          component: () => import('@/views/MediaDetail.vue'),
        },
        {
          path: 'downloaders',
          name: 'downloaders',
          component: () => import('@/views/Downloaders.vue'),
        },
        {
          path: 'reseed',
          name: 'reseed',
          component: () => import('@/views/Reseed.vue'),
        },
        {
          path: 'nas-server',
          name: 'nas-server',
          component: () => import('@/views/NasServer.vue'),
        },
        {
          path: 'ops-center',
          name: 'ops-center',
          component: () => import('@/views/OpsCenter.vue'),
        },
        {
          path: 'entertainment',
          name: 'entertainment',
          component: () => import('@/views/Entertainment.vue'),
        },
        {
          path: 'entertainment/overview',
          name: 'entertainment-overview',
          component: () => import('@/views/EntertainmentOverview.vue'),
        },
        {
          path: 'freeleech',
          name: 'freeleech',
          component: () => import('@/views/Freeleech.vue'),
        },
        {
          path: 'announcements',
          name: 'announcements',
          component: () => import('@/views/Announcements.vue'),
        },
        {
          path: 'site-requests',
          name: 'site-requests',
          component: () => import('@/views/SiteRequests.vue'),
        },
        {
          path: 'savept',
          name: 'savept',
          component: () => import('@/views/Savept.vue'),
        },
        {
          path: 'adapter-health',
          name: 'adapter-health',
          component: () => import('@/views/AdapterHealth.vue'),
        },
        {
          path: 'brushflow',
          name: 'brushflow',
          component: () => import('@/views/BrushFlow.vue'),
        },
        {
          path: 'contract',
          name: 'contract',
          component: () => import('@/views/Contract.vue'),
        },
        {
          path: 'mediaserver',
          name: 'mediaserver',
          component: () => import('@/views/MediaServer.vue'),
        },
        {
          path: 'cloud',
          name: 'cloud',
          redirect: { name: 'settings', query: { section: 'connect', tab: 'cloud' } },
        },
        {
          path: 'subtitle',
          name: 'subtitle',
          redirect: { name: 'settings', query: { section: 'media', tab: 'subtitle' } },
        },
        {
          path: 'trakt',
          name: 'trakt',
          redirect: { name: 'settings', query: { section: 'connect', tab: 'trakt' } },
        },
        {
          path: 'mediaquality',
          name: 'mediaquality',
          redirect: { name: 'settings', query: { section: 'media', tab: 'mediaquality' } },
        },
        {
          path: 'harem',
          name: 'harem',
          component: () => import('@/views/Harem.vue'),
        },
        {
          path: 'assessment',
          name: 'assessment',
          component: () => import('@/views/Assessment.vue'),
        },
        {
          path: 'medal-wall',
          name: 'medal-wall',
          component: () => import('@/views/MedalWall.vue'),
        },
        {
          path: 'messages',
          name: 'messages',
          component: () => import('@/views/Messages.vue'),
        },
        {
          path: 'notices',
          name: 'notices',
          component: () => import('@/views/Notices.vue'),
        },
        {
          path: 'recommend',
          name: 'recommend',
          component: () => import('@/views/Recommend.vue'),
        },
        {
          path: 'files',
          name: 'files',
          component: () => import('@/views/FileManager.vue'),
        },
        {
          path: 'backup',
          name: 'backup',
          redirect: { name: 'settings', query: { section: 'maintain', tab: 'backup' } },
        },
        {
          path: 'doctor',
          name: 'doctor',
          redirect: { name: 'settings', query: { section: 'maintain', tab: 'doctor' } },
        },
        {
          path: 'settings',
          name: 'settings',
          component: () => import('@/views/Settings.vue'),
        },
      ],
    },
    // 404 兜底：未匹配的路径统一回到仪表盘
    { path: '/:pathMatch(.*)*', redirect: { name: 'dashboard' } },
  ],
})

router.beforeEach(async (to) => {
  // Old cloud links reused the parent settings tab for the child pane.
  if (to.name === 'settings' && to.query.section === 'connect' &&
      typeof to.query.tab === 'string' &&
      ['drives', 'rules', 'records', 'tasks'].includes(to.query.tab)) {
    const query = { ...to.query, tab: 'cloud', cloudTab: to.query.tab }
    return { path: to.path, query, hash: to.hash, replace: true }
  }
  const auth = useAuthStore()
  // 刷新后内存 user 丢失（只 token 在 localStorage）：token 有效则拉 status 恢复 user，
  // 否则顶栏会回退到 fallback 用户名、VIP 徽标也会失真。
  if (auth.authenticated && !auth.user) {
    await auth.restoreUser()
  }
  if (to.name !== 'login' && !auth.authenticated) {
    return { name: 'login', query: { redirect: to.fullPath } }
  }
})

// 部署后旧资源可能失效。重试标记需跨整页刷新保留，成功导航后才允许再试。
const reloadKey = 'ptp_route_reload'
router.afterEach((_to, _from, failure) => {
  if (failure) return
  try {
    sessionStorage.removeItem(reloadKey)
  } catch {
    // 禁用会话存储时不自动刷新。
  }
})
router.onError((error, to) => {
  if (!isChunkError(error)) return
  try {
    const target = new URL(to.fullPath, location.origin)
    if (
      target.origin === location.origin &&
      sessionStorage.getItem(reloadKey) !== target.pathname
    ) {
      sessionStorage.setItem(reloadKey, target.pathname)
      // 同一 URL 含锚点时 replace 只滚动到锚点，不会重新请求页面。
      if (target.href === location.href) location.reload()
      else location.replace(target.href)
      return
    }
  } catch {
    // 无法记录重试次数时直接提供手动恢复入口，避免死循环。
  }
  showChunkError(error)
})

export default router
