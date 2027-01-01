// SPDX-License-Identifier: AGPL-3.0-or-later
import { test, expect } from '@playwright/test'

for (const [url, api, success, restored] of [
  ['rss', 'rss', { subscriptions: [] }, '.empty-state'],
  ['workflow', 'workflows', { workflows: [] }, '.empty-state'],
  ['brushflow', 'brushflow', { tasks: [] }, '.empty-state'],
  ['adapter-health', 'sites/status', { statuses: [] }, '.cards'],
] as const) {
  test(`${url}：读取失败后原地重试，成功后才显示空数据`, async ({ page }) => {
    let calls = 0
    await page.route(`**/api/v1/${api}`, (r) =>
      r.fulfill(++calls === 1 ? { status: 503, json: { message: '验收：暂时无法读取' } } : { json: success }),
    )
    await page.goto(`/${url}`)
    const root = page.locator('#main-content')
    const error = root.locator('.load-failure')
    await expect(error).toContainText('暂时无法读取')
    await expect(root.locator(restored)).toHaveCount(0)
    if (url === 'rss' || url === 'workflow') await expect(root.locator('.page > .card:empty')).toHaveCount(0)
    await error.getByRole('button').click()
    await expect(root.locator(restored)).toBeVisible()
    await expect(error).toHaveCount(0)
    expect(calls).toBe(2)
  })
}

test('插件：载入失败可重试并显示实际视图', async ({ page }) => {
  let calls = 0
  await page.route('**/api/v1/plugins/review', (r) =>
    r.fulfill(
      ++calls === 1
        ? { status: 503, json: { message: '稍后再试' } }
        : { json: { id: 'review', contributes: { views: [{ id: 'summary', title: '验收', path: 'index.html' }] } } },
    ),
  )
  await page.route('**/api/v1/plugins/review/assets/ticket', (r) => r.fulfill({ json: {} }))
  await page.route('**/api/v1/plugins/review/assets/index.html', (r) =>
    r.fulfill({ contentType: 'text/html', body: '<p>已恢复</p>' }),
  )
  await page.goto('/plugins/view/review/summary')
  const error = page.locator('#main-content .load-failure')
  await expect(error).toContainText('稍后再试')
  await expect(page.locator('.frame-shell .el-empty')).toHaveCount(0)
  await error.getByRole('button').click()
  await expect(page.frameLocator('iframe.plugin-frame').getByText('已恢复')).toBeVisible()
  await expect(error).toHaveCount(0)
  expect(calls).toBe(2)
})

test('设置：旧链接、冲突参数、切换与刷新都显示正确面板', async ({ page }) => {
  await page.goto('/settings?section=about')
  const download = page.locator('#about a[download]')
  await expect(download).toBeInViewport()
  await page.goto('/settings?section=media&tab=logs')
  await expect(page.locator('#pane-mediaquality')).toBeVisible()
  await page.goto('/settings?tab=ocr&keep=yes')
  await expect(page.locator('#pane-ocr')).toBeVisible()
  await page.locator('#tab-servarr').click()
  await expect(page).toHaveURL(/tab=servarr/)
  expect(new URL(page.url()).searchParams.get('keep')).toBe('yes')
  await page.reload()
  const inputs = page.locator('#pane-servarr input')
  for (const i of [0, 1]) await expect(inputs.nth(i)).toHaveValue(`${new URL(page.url()).origin}/api/v3`)
  await page.locator('#tab-maintain').click()
  await expect(page.locator('#pane-logs')).toBeVisible()
  await expect.poll(() => new URL(page.url()).searchParams.get('section')).toBe('maintain')
  await expect.poll(() => new URL(page.url()).searchParams.get('tab')).toBe('logs')
})

test('窄屏：对话可输入、当前运维标签可见、单击添加一个工作流节点', async ({ page }) => {
  await page.setViewportSize({ width: 360, height: 800 })
  await page.addInitScript(() => localStorage.setItem('locale', 'en-US'))
  await page.goto('/assistant')
  const input = page.locator('.composer textarea')
  await input.fill('Local preview')
  await expect(input).toHaveValue('Local preview')
  expect((await input.boundingBox())!.width).toBeGreaterThan(150)
  await expect(page.locator('.composer button')).toBeInViewport({ ratio: 0.99 })
  await page.goto('/ops-center?tab=terminal')
  await expect(page.locator('#ops-terminal')).toBeInViewport({ ratio: 0.99 })
  await page.locator('#ops-terminal').press('ArrowLeft')
  await expect(page.locator('#ops-ssh')).toHaveAttribute('aria-selected', 'true')
  await expect(page.locator('#ops-ssh')).toBeFocused()
  await page.goto('/workflow-editor')
  await page.locator('.cat-item').first().click()
  await expect(page.locator('.vue-flow__node')).toHaveCount(1)
})
