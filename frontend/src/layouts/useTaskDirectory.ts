// SPDX-License-Identifier: AGPL-3.0-or-later
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'
import type { PaletteItem } from '@/components/CommandPalette.vue'
import { useAdminTabs } from '@/composables/useAdminTabs'

// Reuse the destination's URL state. Only show these shortcuts while searching.
const ops = {
  monitor: ['系统监控', 'system monitor'],
  docker: ['容器', '容器管理', 'containers'],
  database: ['数据库', 'database'],
  disk: ['磁盘', '磁盘管理', 'disk'],
  process: ['进程', '进程管理', 'processes'],
  ssh: ['远程连接', 'SSH'],
  terminal: ['终端', 'terminal'],
}

export function useTaskDirectory(changePassword: () => void) {
  const router = useRouter()
  const route = useRoute()
  const { t } = useI18n()
  const { canSeeTab } = useAdminTabs(['market'])
  return computed(() => {
    function destination(
      name: string, label: string, icon: string, aliases: string[],
      query: Record<string, string>,
    ): PaletteItem {
      return {
        name: `${name}-${query.tab ?? query.view}`, label, icon, aliases,
        desc: t('nav.items.' + name), sidebar: true,
        action: () => {
          const current = route.name === name ? route.query : {}
          void router.push({ name, query: { ...current, ...query } })
        },
      }
    }
    const items: PaletteItem[] = Object.entries(ops).map(([tab, aliases]) =>
      destination('ops-center', t('ops.tab.' + tab), 'ops', aliases, { tab }),
    )
    if (canSeeTab('market')) {
      items.push(destination('plugins', t('cpa.market'), 'plugin',
        ['插件市场', 'plugin market', 'plugin store'], { tab: 'market' }))
    }
    items.push(
      destination('transfer', t('transfer.view.pending'), 'organize',
        ['待整理', '待入库', 'pending transfers'], { view: 'pending' }),
      destination('subscriptions', t('cpa.rss'), 'rss',
        ['RSS 订阅', 'RSS订阅', 'RSS subscriptions'], { tab: 'rss' }),
      {
        name: 'entertainment-overview',
        label: t('nav.items.entertainment-overview'),
        aliases: ['娱乐总览', 'entertainment overview'], icon: 'entertainment',
        sidebar: true,
      },
      {
        name: 'change-password', label: t('ml.changePassword'),
        desc: t('ml.account'),
        aliases: ['修改密码', '改密码', '更改密码', 'change password'], icon: 'user',
        sidebar: true, action: changePassword,
      },
    )
    // Reusing an already open editor with another ID would bypass
    // its unsaved-changes guard.
    if (route.name !== 'workflow-editor') {
      items.push({
        name: 'workflow-editor', label: t('wfe.newWf'),
        desc: t('nav.items.workflow'),
        aliases: ['新建工作流', '创建工作流', 'new workflow', 'create workflow'],
        icon: 'workflow', sidebar: true,
      })
    }
    return items
  })
}
