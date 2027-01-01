// SPDX-License-Identifier: AGPL-3.0-or-later
import { expect, test, type Page } from '@playwright/test'

const site = { id: 42, name: '北辰', is_active: true }
const torrents = ['Orion A', 'Orion B'].map((title, i) => ({
  id: String(i), title, detail_url: `https://pt.example.org/details/${i}`,
  download_url: `https://pt.example.org/download/${i}`, size: '7 GB',
  seeders: 2, leechers: 1, completed: 4,
}))
const group = { site_id: site.id, site_name: site.name, torrents }
const batch = (data: unknown) => `event: batch\ndata: ${JSON.stringify({ results: [data] })}\n\n`
const done = 'event: done\ndata: {}\n\n'
const stream = (body: string) => ({ contentType: 'text/event-stream', body })
function barrier() {
  let release!: () => void
  const wait = new Promise<void>((resolve) => { release = resolve })
  return { wait, release }
}
async function search(page: Page) {
  await page.route('**/api/v1/sites', r => r.fulfill({ json: { sites: [site] } }))
  await page.route('**/api/v1/search/stream?*', r => r.fulfill(stream(batch(group) + done)))
  await page.goto('/search?q=Orion')
  await expect(page.locator('.t-title').first()).toContainText('Orion A')
}

test('跨站搜索：全部失败、传输中断和确实无结果可以区分，部分命中仍可见', async ({ page }) => {
  await page.route('**/api/v1/sites', r => r.fulfill({ json: { sites: [site] } }))
  const replies = [batch({ ...group, torrents: null, error: '站点超时' }) + done, batch(group), done]
  await page.route('**/api/v1/search/stream?*', r => r.fulfill(stream(replies.shift()!)))
  await page.goto('/search?q=Orion')
  await expect(page.locator('.fail-toggle')).toContainText('1 个站点搜索失败')
  await expect(page.getByText('没有找到相关种子')).toHaveCount(0)
  await page.locator('.fail-toggle').click()
  await expect(page.locator('.fail-list')).toContainText('站点超时')
  await page.locator('main').getByRole('button', { name: '重试' }).click()
  await expect(page.locator('.load-failure')).toContainText('中断')
  await expect(page.locator('.t-title').first()).toContainText('Orion A')
  await page.locator('.load-failure button').click()
  await expect(page.getByText('没有找到相关种子')).toBeVisible()
  await expect(page.locator('.load-failure,.fail-toggle')).toHaveCount(0)
})

test('种子详情：关闭 A 再看 B，A 慢响应不能替换 B 的内容', async ({ page }) => {
  const slow = barrier()
  await page.route('**/api/v1/sites/42/torrent/detail?*', async r => {
    const i = Number(new URL(r.request().url()).searchParams.get('url')!.slice(-1))
    if (!i) await slow.wait
    await r.fulfill({ json: { detail: torrents[i] } })
  })
  await search(page)
  const details = page.locator('main').getByRole('button', { name: '详情', exact: true })
  const first = page.waitForRequest('**/torrent/detail?*')
  await details.first().click()
  const old = await first
  await page.locator('.el-drawer__close-btn').click()
  await details.last().click()
  await expect(page.locator('.dt-title')).toHaveText('Orion B')
  slow.release()
  await (await old.response())?.finished()
  await page.waitForLoadState('networkidle')
  expect(await page.locator('.dt-title').innerText()).toBe('Orion B')
})

test('切换下载器后分类与实际推送目标一致，旧任务成功不能污染下一张确认单', async ({ page }) => {
  const categories = barrier(), added = barrier()
  const calls: unknown[] = []
  await page.route('**/api/v1/downloaders', r => r.fulfill({ json: { downloaders: [
    { id: 1, name: 'Alpha', is_default: true, type: 'qb' }, { id: 2, name: 'Beta', type: 'qb' },
  ] } }))
  await page.route('**/api/v1/downloaders/*/categories', async r => {
    const first = r.request().url().includes('/1/')
    if (first) await categories.wait
    await r.fulfill({ json: { ok: true, categories: [first ? 'Books' : 'TV'] } })
  })
  await page.route('**/api/v1/downloaders/*/torrents', async r => {
    calls.push([new URL(r.request().url()).pathname, r.request().postDataJSON()])
    await added.wait
    await r.fulfill({ json: { ok: true } })
  })
  await search(page)
  const buttons = page.locator('main').getByRole('button', { name: '下载', exact: true })
  const first = page.waitForRequest('**/downloaders/1/categories')
  await buttons.first().click()
  const old = await first
  const dialog = page.locator('.search-push-dialog')
  await dialog.locator('.el-select').first().click()
  const next = page.waitForResponse('**/downloaders/2/categories')
  await page.getByRole('option', { name: /Beta/ }).click()
  await next
  categories.release()
  await (await old.response())?.finished()
  await dialog.locator('.el-select').last().click()
  await expect(page.getByRole('option', { name: 'Books' })).toHaveCount(0)
  await page.getByRole('option', { name: 'TV', exact: true }).click()
  const push = page.waitForRequest('**/downloaders/2/torrents')
  await dialog.locator('.sp-start').click()
  const pending = await push
  await dialog.locator('.el-dialog__headerbtn').click()
  await buttons.last().click()
  await expect(dialog.locator('.sp-t-title')).toContainText('Orion B')
  added.release()
  await (await pending.response())?.finished()
  await page.waitForLoadState('networkidle')
  expect(await dialog.locator('.sp-ok').count()).toBe(0)
  expect(calls).toEqual([['/api/v1/downloaders/2/torrents', { url: torrents[0].download_url, category: 'TV' }]])
})

test('刷流：删文件要确认，取消不执行；开关仅改状态，历史加载失败可重试', async ({ page }) => {
  const task = {
    id: 77, name: '测试任务', site_id: site.id, downloader_id: 2,
    enabled: true, delete_files: true, delete_min_up_rate_kb: 5,
    max_total_size_gb: 12, total_added: 1, total_deleted: 0, total_upload: 0,
  }
  const writes: unknown[] = []
  let reads = 0
  await page.route('**/api/v1/brushflow**', r => {
    const req = r.request()
    const path = new URL(req.url()).pathname
    if (req.method() !== 'GET') {
      writes.push([req.method(), path, req.postDataJSON()])
      return r.fulfill({ json: { ok: true } })
    }
    if (path.endsWith('/seeds')) {
      if (!reads++) return r.fulfill({ status: 503, json: { error: '暂时无法读取' } })
      const seed = { title: 'Orion', added_at: '2026-12-01T00:00:00Z', size: 1024 }
      return r.fulfill({ json: { seeds: [seed], total: 1, truncated: false } })
    }
    return r.fulfill({ json: { tasks: [task] } })
  })
  await page.goto('/brushflow')
  const card = page.locator('.card').filter({ hasText: task.name })
  const action = (name: string) => card.locator('.actions').getByRole('button', { name })
  await expect(card).toContainText('同时删除文件')
  await action('编辑').click()
  await expect(page.locator('.bf-adv-summary')).toContainText(/5.*12/)
  await expect(page.locator('.bf-adv-summary')).not.toContainText('永不')
  await expect(page.locator('.bf-files')).toBeVisible()
  await page.locator('.el-dialog:visible').getByRole('button', { name: '取消' }).click()
  await action('扫删').click()
  await expect(page.locator('.el-message-box')).toContainText('下载文件')
  await page.locator('.el-message-box__btns').getByRole('button', { name: '取消' }).click()
  await card.locator('.el-switch').click()
  await expect(card.locator('.el-switch')).not.toHaveClass(/is-checked/)
  await action('历史').click()
  const history = page.locator('.el-dialog:visible')
  await expect(history.locator('.load-failure')).toContainText('暂时无法读取')
  await expect(history).not.toContainText('暂无记录')
  await history.locator('.load-failure button').click()
  await expect(history.locator('.el-table')).toContainText('Orion')
  expect(writes).toEqual([['PUT', '/api/v1/brushflow/77', { enabled: false }]])
})

test('推荐：切换日历时忽略旧响应，加载失败后重试当前日历', async ({ page }) => {
  const slow = barrier()
  let movies = 0
  await page.route('**/api/v1/media/recommend/stream?*', r => r.fulfill(stream(done)))
  await page.route('**/api/v1/media/calendar?*', async r => {
    const tv = new URL(r.request().url()).searchParams.get('kind') === 'tv'
    if (tv) await slow.wait
    else if (!movies++) return r.fulfill({ status: 503, json: { error: '暂时不可用' } })
    const title = tv ? '示例剧集' : '示例电影'
    await r.fulfill({ json: { calendar: { '2026-12-29': [{ title }] } } })
  })
  await page.goto('/recommend')
  const first = page.waitForRequest('**/media/calendar?*')
  await page.getByRole('button', { name: '剧集日历' }).click()
  const old = await first
  await page.getByRole('button', { name: '电影日历' }).click()
  const calendar = page.locator('.calendar-view')
  await expect(calendar.locator('.load-failure')).toContainText('日历加载失败')
  await calendar.locator('.load-failure button').click()
  await expect(calendar.locator('.cal-title')).toHaveText('示例电影')
  slow.release()
  await (await old.response())?.finished()
  await page.waitForLoadState('networkidle')
  expect(await calendar.locator('.cal-title').innerText()).toBe('示例电影')
})

test.describe('登录异常', () => {
  test.use({ storageState: { cookies: [], origins: [] } })
  test('失效会话不显示为离线，登录被拒绝时不续期或重放密码', async ({ page }) => {
    const attempts: string[] = []
    await page.route('**/api/v1/auth/status', r => r.fulfill({
      status: 401, json: { code: 'token_version_mismatch' },
    }))
    await page.route('**/api/v1/auth/refresh', r => {
      attempts.push('refresh')
      return r.fulfill({ status: 401, json: {} })
    })
    await page.route('**/api/v1/auth/local/login', r => {
      attempts.push(r.request().postDataJSON().username)
      return r.fulfill({ status: 401, json: { error: '登录信息不正确' } })
    })
    await page.goto('/login')
    await expect(page.locator('.boot-panel')).toContainText('登录已失效')
    await expect(page.locator('.boot-panel')).not.toContainText('后端不可用')
    await page.locator('#login-username').fill('  orion  ')
    await page.locator('#login-password').fill('sample-password')
    await page.locator('form .submit').click()
    await expect(page.locator('form [role=alert]')).toHaveText('登录信息不正确')
    expect(attempts).toEqual(['orion'])
  })
})

test('缓存会话已失效时返回登录，保留原页面参数和锚点', async ({ page }) => {
  await page.route('**/api/v1/auth/status', r => r.fulfill({ json: { authenticated: false } }))
  const path = '/brushflow?site_id=42#history'
  await page.goto(path)
  await expect(page.locator('#login-username')).toBeVisible()
  expect(new URL(page.url()).searchParams.get('redirect')).toBe(path)
  expect(await page.evaluate(() => [
    localStorage.getItem('token'), localStorage.getItem('user'),
    sessionStorage.getItem('ptp_cookie_session'),
  ])).toEqual([null, null, null])
})

test('页面资源不可用时最多自动重试一次，恢复后手动刷新保留原地址', async ({ page }) => {
  const chunk = /\/(?:assets\/BrushFlow-[^/]+\.js|src\/views\/BrushFlow\.vue)(?:\?.*)?$/
  let requests = 0
  await page.route(chunk, r => {
    requests++
    // 第三次放行，避免缺陷重现时测试本身无限刷新。
    return requests < 3 ? r.abort() : r.continue()
  })
  const path = '/brushflow?site_id=42#history'
  await page.goto(path, { waitUntil: 'commit' })
  await expect.poll(() => requests).toBe(2)
  const retry = page.locator('.pt-err-reload')
  await expect(page.locator('.pt-err-ctx')).toContainText('页面资源加载失败')
  await expect(retry).toBeVisible()
  expect(requests).toBe(2)
  await retry.click()
  await expect(page.locator('main h2.title')).toContainText('刷流')
  await expect(page).toHaveURL(path)
  await expect(retry).toHaveCount(0)
})

test('刷流：体积和人数范围填反时不能提交，上限 0 表示不限', async ({ page }) => {
  const task = {
    id: 88, name: '检查范围', site_id: 42, downloader_id: 2,
    min_size_mb: 500, max_size_mb: 100, min_seeders: 10, max_seeders: 2,
  }
  const writes: unknown[] = []
  await page.route('**/api/v1/brushflow**', r => {
    if (r.request().method() !== 'GET') writes.push(r.request().postDataJSON())
    return r.fulfill({ json: { tasks: [task] } })
  })
  await page.goto('/brushflow')
  await page.locator('.card .actions').getByRole('button', { name: '编辑' }).click()
  const form = page.locator('.el-dialog:visible')
  const save = form.getByRole('button', { name: '保存' })
  await save.click()
  await expect(form).toContainText('最大体积不能小于最小体积')
  await expect(form).toContainText('最大做种人数不能小于最小值')
  expect(writes).toEqual([])
  const max = form.locator('.range').getByRole('spinbutton', { name: '最大' })
  await expect(max).toHaveCount(2)
  for (const field of await max.all()) {
    await field.fill('0')
    await field.blur()
  }
  await save.click()
  await expect(form).toHaveCount(0)
  expect(writes).toEqual([expect.objectContaining({ ...task, max_size_mb: 0, max_seeders: 0 })])
})
