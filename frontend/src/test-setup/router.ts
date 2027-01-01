// SPDX-License-Identifier: AGPL-3.0-or-later
import { createMemoryHistory, createRouter } from 'vue-router'

// 每次挂载独立的内存路由，组件和 RouterLink 均可读取当前路径，不访问真实页面。
export function createTestRouter() {
  return createRouter({
    history: createMemoryHistory(),
    routes: [
      { path: '/notices', name: 'notices', component: { render: () => null } },
      { path: '/:pathMatch(.*)*', component: { render: () => null } },
    ],
  })
}
