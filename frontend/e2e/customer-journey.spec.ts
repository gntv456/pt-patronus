// SPDX-License-Identifier: AGPL-3.0-or-later
import { expect, test, type Page } from '@playwright/test'
import { E2E_LOCAL_PASSWORD, E2E_LOCAL_USER } from '../playwright.config'

// 用同一份站点配置分别模拟慢响应、无统计快照和暂时读不到清单。
const site = { id: 105, name: '星河测试站', is_active: true,
  platform: 'nexusphp', base_url: 'https://star.example.org' }
const empty = { site_count: 0, downloader_count: 0, sites: [], totals: {} }
const failure = { status: 503, json: {} }
const media = { title: 'Orion', type: 'movie', source: 'tmdb', source_id: '21' }

test('登录：限流不误报停机，重新检查保留输入', async ({ browser }) => {
  const page = await browser.newPage({ storageState: { cookies: [], origins: [] } })
  try {
    const limit = { status: 429, json: { error: 'rate limit exceeded' } }
    let limited = true
    await page.route('**/api/v1/auth/status', (r) =>
      r.fulfill(limited ? limit : { json: { authenticated: false } }))
    await page.route('**/api/v1/auth/local/login', (r) => r.fulfill(limit))
    await page.goto('/login')
    const panel = page.locator('.boot-panel')
    await expect(panel).toContainText('操作过于频繁')
    await expect(panel).not.toContainText('后端不可用')
    const user = page.getByPlaceholder('用户名')
    await user.fill(E2E_LOCAL_USER)
    limited = false
    await panel.getByRole('button', { name: '重试' }).click()
    await expect(panel.locator('.dot.ok')).toBeVisible()
    await expect(user).toHaveValue(E2E_LOCAL_USER)
    await page.getByPlaceholder('密码', { exact: true }).fill(E2E_LOCAL_PASSWORD)
    await page.getByRole('button', { name: '登录', exact: true }).click()
    await expect(page.locator('.err')).toContainText('操作过于频繁')
  } finally {
    await page.close()
  }
})

async function retry(page: Page, title: string) {
  const alert = page.locator('main').getByRole('alert').filter({ hasText: title })
  await expect(alert).toBeVisible()
  await alert.getByRole('button', { name: '重试' }).click()
  await expect(alert).toHaveCount(0)
}

test('站点首访：无统计快照时清单失败可重试，刷新仍能找到配置', async ({ page }) => {
  let calls = 0
  await page.route('**/api/v1/dashboard', (r) => r.fulfill({ json: empty }))
  await page.route('**/api/v1/sites', (r) =>
    r.fulfill(++calls === 1 ? failure : { json: { sites: [site] } }))
  await page.goto('/sites')
  await expect(page.getByText('站点列表加载失败')).toBeVisible()
  await expect(page.getByText('暂无站点')).toHaveCount(0)
  await retry(page, '站点列表加载失败')
  const name = page.getByText(site.name, { exact: true }).first()
  await expect(name).toBeVisible()
  await page.reload()
  await expect(name).toBeVisible()
  expect(calls).toBe(3)
})

test('空库：总览失败可重试，三个向导入口可直接操作', async ({ page }) => {
  let reads = 0
  const extra: string[] = []
  await page.route('**/api/v1/dashboard', (r) =>
    r.fulfill(++reads === 1 ? failure : { json: empty }))
  page.on('request', (r) => {
    if (/dashboard\/(workbench|trend)/.test(r.url())) extra.push(r.url())
  })
  await page.goto('/dashboard')
  await retry(page, '仪表盘加载失败')
  const welcome = page.locator('.onboarding-wizard')
  for (const [label, path] of [
    ['添加站点', '/sites'], ['添加下载器', '/downloaders'],
  ]) {
    await welcome.getByRole('link', { name: label }).click()
    await expect(page.getByRole('dialog')).toBeVisible()
    await expect(page).toHaveURL(path)
    await page.keyboard.press('Escape')
    await page.reload()
    await expect(page.locator('main')).toContainText(label)
    await expect(page.getByRole('dialog')).toHaveCount(0)
    await page.goBack()
  }
  await welcome.getByRole('link', { name: '去搜索影视' }).click()
  await expect(page.getByPlaceholder(/搜索影视/)).toBeVisible()
  expect(extra).toEqual([])
})

test('趋势单独失败不影响总览，重试只重载趋势', async ({ page }) => {
  let loads = 0, trends = 0
  await page.route('**/api/v1/dashboard', (r) => {
    loads++
    return r.fulfill({ json: { ...empty, site_count: 1,
      totals: { uploaded: 2048 } } })
  })
  await page.route('**/api/v1/dashboard/trend?*', (r) =>
    r.fulfill(++trends === 1 ? failure : { json: { points: [] } }))
  await page.goto('/dashboard')
  await expect(page.locator('.metric-strip')).toContainText('2.00 KB')
  await retry(page, '趋势数据加载失败')
  await expect(page.locator('.trend-chart')).toBeVisible()
  expect([loads, trends]).toEqual([1, 2])
})

test('站点状态：健康条、环形图和待办共享一次检测结果', async ({ page }) => {
  const sites = [site, { ...site, id: 109, name: '北辰测试站' }]
  await page.route('**/api/v1/dashboard', (r) =>
    r.fulfill({ json: { ...empty, site_count: 2 } }))
  await page.route('**/api/v1/sites', (r) => r.fulfill({ json: { sites } }))
  await page.route('**/api/v1/sites/status', (r) =>
    r.fulfill({ json: { statuses: [] } }))
  let streams = 0
  await page.route('**/api/v1/sites/status/stream', (r) => {
    streams++
    const frames = sites.map((s, i) => {
      const data = { site_id: s.id, site_name: s.name,
        status: i ? 'disconnected' : 'connected', error: i ? '连接超时' : '' }
      return `event: status\ndata: ${JSON.stringify(data)}\n\n`
    })
    return r.fulfill({ contentType: 'text/event-stream',
      body: frames.join('') + 'event: done\ndata: {}\n\n' })
  })
  await page.addInitScript(() => localStorage.removeItem('siteStatusLastCheckedAt'))
  await page.goto('/dashboard')
  await expect(page.locator('.health-main')).toContainText('1 / 2 联通')
  await expect(page.locator('.health-item.is-danger b')).toHaveText('1')
  await expect(page.locator('.zone-3col .zone-card').first()).toContainText('50%')
  await expect(page.locator('.action-row')).toContainText('北辰测试站')
  await expect(page.locator('.action-row')).toContainText('连接超时')
  expect(streams).toBe(1)
})

test('订阅读取失败不伪装空列表；零站点也能搜索影视、区分无结果', async ({ page }) => {
  let calls = 0
  await page.route('**/api/v1/subscriptions', (r) =>
    r.fulfill(++calls === 1 ? failure : { json: { subscriptions: [] } }))
  await page.route('**/api/v1/sites', (r) => r.fulfill({ json: { sites: [] } }))
  await page.route('**/api/v1/media/search?*', (r) => {
    const kw = new URL(r.request().url()).searchParams.get('keyword')
    return r.fulfill({ json: { results: kw === media.title ? [media] : [] } })
  })
  await page.goto('/subscriptions')
  await expect(page.getByText('订阅列表加载失败')).toBeVisible()
  await expect(page.getByText('暂无订阅')).toHaveCount(0)
  await retry(page, '订阅列表加载失败')
  await page.getByRole('button', { name: '去搜索影视' }).click()
  const field = page.getByPlaceholder(/搜索影视/)
  await field.fill('missing')
  await field.press('Enter')
  await expect(page.getByText('没有找到相关影视')).toBeVisible()
  await field.fill(media.title)
  await field.press('Enter')
  await expect(page.locator('.mtitle')).toHaveText(media.title)
})

test('搜索链接：等待慢站点列表，回车覆盖旧词，最终只发一次检索', async ({ page }) => {
  let resume!: () => void
  const hold = new Promise<void>((resolve) => { resume = resolve })
  let calls = 0
  const words: string[] = []
  await page.route('**/api/v1/sites', async (r) => {
    calls++
    await hold
    await r.fulfill({ json: { sites: [site] } })
  })
  await page.route('**/api/v1/search/stream?*', (r) => {
    words.push(new URL(r.request().url()).searchParams.get('keyword')!)
    return r.fulfill({ contentType: 'text/event-stream',
      body: 'event: done\ndata: {}\n\n' })
  })
  await page.goto('/search?keyword=old&mode=torrent')
  const field = page.getByPlaceholder(/跨启用站点搜索/)
  await expect(field).toHaveValue('old')
  await expect(page.getByText(/将搜索 0 个站点|没有可搜索的站点/)).toHaveCount(0)
  await field.fill('new')
  await field.press('Enter')
  resume()
  await expect(page.getByText('没有找到相关种子')).toBeVisible()
  expect(words).toEqual(['new'])
  expect(calls).toBe(1)
})

test('搜索：站点读取失败可恢复原关键词，区分已停用和未添加', async ({ page }) => {
  let calls = 0
  await page.route('**/api/v1/sites', (r) =>
    r.fulfill(++calls === 1 ? failure : { json: { sites: [site] } }))
  await page.route('**/api/v1/search/stream?*', (r) =>
    r.fulfill({ contentType: 'text/event-stream',
      body: 'event: done\ndata: {}\n\n' }))
  await page.goto('/search?q=Orion')
  const request = page.waitForRequest('**/api/v1/search/stream?keyword=Orion')
  await retry(page, '站点列表加载失败')
  await request
  await expect(page.getByText('没有找到相关种子')).toBeVisible()
  await page.route('**/api/v1/sites', (r) =>
    r.fulfill({ json: { sites: [{ ...site, is_active: false }] } }))
  await page.reload()
  await expect(page.getByText(/没有可搜索的站点/)).toBeVisible()
  await expect(page.getByRole('link', { name: '管理站点' })).toHaveAttribute('href', '/sites')
  await page.route('**/api/v1/sites', r => r.fulfill({ json: { sites: [] } }))
  await page.reload()
  await page.getByRole('link', { name: '添加站点' }).click()
  await expect(page.locator('.el-dialog:visible')).toBeVisible()
  await expect(page).toHaveURL(/\/sites$/)
})

test('未登录访问带关键词的影视链接，登录后回原页并直接检索', async ({ browser }) => {
  const page = await browser.newPage({ storageState: { cookies: [], origins: [] } })
  try {
    await page.route('**/api/v1/media/search?*', (r) =>
      r.fulfill({ json: { results: [media] } }))
    const target = '/search?mode=media&keyword=Orion'
    await page.goto(target)
    await page.getByPlaceholder('用户名').fill(E2E_LOCAL_USER)
    await page.getByPlaceholder('密码', { exact: true }).fill(E2E_LOCAL_PASSWORD)
    await page.getByRole('button', { name: '登录', exact: true }).click()
    await expect(page).toHaveURL(target)
    await expect(page.locator('.mtitle')).toHaveText(media.title)
  } finally {
    await page.close()
  }
})

for (const [path, title, emptyText, result] of [
  ['entertainment', '加载站点失败', '请先选择站点', { sites: [] }],
  ['entertainment/overview', '加载站点失败', '该分类暂无站点',
    { sites: [], categories: {}, total_games: 0, game_sites: 0, total_sites: 0 }],
  ['savept', '加载监护室失败', '暂无监护数据',
    { cards: [], alerts: [], fetched_at: '2026-12-26T00:00:00Z' }],
] as const) {
  test(`${path}：失败保留原因，重试成功后才允许出现空态`, async ({ page }) => {
    let calls = 0
    await page.route('**/api/v1/system/features', (r) => r.fulfill({ json: { entertainment: true } }))
    await page.route(url => url.pathname === `/api/v1/${path}`, (r) => r.fulfill(
      ++calls === 1
        ? { status: path === 'savept' ? 502 : 503, json: { message: '暂时无法读取' } }
        : { json: result },
    ))
    await page.goto(`/${path}`)
    await expect(page.locator('main').getByRole('alert')).toContainText('暂时无法读取')
    await expect(page.getByText(emptyText, { exact: true })).toHaveCount(0)
    await retry(page, title)
    await expect(page.getByText(emptyText, { exact: true })).toBeVisible()
    expect(calls).toBe(2)
  })
}

test('工作流运行成功后显示本次执行结果', async ({ page }) => {
  await page.route('**/api/v1/workflows/42', r => r.fulfill({
    json: { id: 42, name: '结果回归', trigger_type: 'manual', nodes: [], edges: [] },
  }))
  await page.route('**/api/v1/workflows/42/run', r => r.fulfill({
    json: { ok: true, run: { state: 'success', duration_ms: 37, result: '验收任务已完成' } },
  }))
  await page.goto('/workflow-editor?id=42')
  await page.getByRole('button', { name: '运行', exact: true }).click()
  await expect(page.getByRole('dialog', { name: '执行结果' })).toContainText('验收任务已完成')
})
