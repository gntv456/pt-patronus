// SPDX-License-Identifier: AGPL-3.0-or-later
// 只用于同目录说明中的一次性测试库。直接访问容器，不启动 Vite 或宿主机后端。
const path = require('node:path')
const testDir = path.resolve(__dirname, '../../frontend/e2e')
const narrow = process.env.UX_NARROW === '1'

module.exports = {
  testDir,
  outputDir: path.resolve(__dirname, '../../.tmp/ux-docker-results'),
  workers: 1,
  retries: 0,
  timeout: 75000,
  expect: { timeout: 10000 },
  reporter: 'list',
  use: {
    baseURL: process.env.UX_SECONDARY === '1' ? 'http://127.0.0.1:18490' : 'http://127.0.0.1:18489',
    screenshot: 'only-on-failure',
    ...(narrow ? {
      viewport: { width: 390, height: 844 },
      colorScheme: 'dark',
      reducedMotion: 'reduce',
      hasTouch: true,
    } : {}),
  },
  projects: [
    { name: 'setup', testMatch: /auth\.setup\.ts/ },
    {
      name: 'chromium',
      dependencies: ['setup'],
      testMatch: narrow ? /(customer-journey|customer-recovery)\.spec\.ts/ : /.*\.spec\.ts/,
      use: { browserName: 'chromium', storageState: process.env.E2E_AUDIT_STATE || path.join(testDir, '.auth/state.json') },
    },
  ],
}
