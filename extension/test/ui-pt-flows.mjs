// SPDX-License-Identifier: AGPL-3.0-or-later
// Runs in the offline contexts from ui-findings-verify.mjs. All writes stay in memory.
export async function verifyPtFlows(popup, options, check) {
  for (const page of [popup, options]) {
    page.setDefaultTimeout(5000)
    await page.evaluate(async () => {
      window.pushes = []
      chrome.runtime.sendMessage = async (msg) => {
        if (msg.type === 'ptp-push-download') pushes.push(msg.url)
        return { ok: true }
      }
      await chrome.storage.local.set({
        ptp_favorites: [
          { title: '删除测试', url: 'https://site.invalid/delete' },
          { title: '同种测试', url: 'https://site.invalid/find' },
        ],
      })
      const orig = window.fetch
      window.fetch = async (url, init) => {
        const u = new URL(url)
        const keyword = u.searchParams.get('keyword')
        if (u.pathname.endsWith('/search/stream')) {
          if (keyword === '旧请求') await new Promise(r => { window.releaseSearch = r })
          if (keyword === '空清单') return new Response('event: done\ndata: {"list_error":"读取失败"}\n\n')
          const torrents = [{ title: keyword, detail_url: 'https://site.invalid/details', download_url: 'https://site.invalid/download' }]
          const data = JSON.stringify({ results: [{ site_name: '示例站点', torrents }] })
          return new Response(`event: batch\r\ndata: ${data}\r\n\r\nevent: done\r\ndata: {}\r\n\r\n`)
        }
        if (u.pathname.endsWith('/media/search')) {
          return Response.json({ results: [{ title: keyword, source: 'tmdb', source_id: '31', type: 'tv', year: 2026 }] })
        }
        if (u.pathname.endsWith('/subscriptions')) {
          window.subscription = JSON.parse(init.body)
          return Response.json({ ok: true })
        }
        if (u.pathname.endsWith('/keepseed/find')) {
          return Response.json({ candidates: window.candidates || [] })
        }
        if (u.pathname.endsWith('/sites/checkin')) {
          return Response.json({ list_error: '站点读取失败', results: [] })
        }
        return orig(url, init)
      }
    })
  }
  const search = async value => {
    await popup.fill('#keyword', value)
    await popup.press('#keyword', 'Enter')
  }
  await search('旧请求')
  await popup.waitForFunction(() => !!window.releaseSearch)
  await search('新请求')
  await popup.locator('#results .item').waitFor()
  await popup.evaluate(() => window.releaseSearch())
  check('搜索：旧请求迟到不污染新结果', (await popup.locator('#results .title').allTextContents()).join() === '新请求')
  await popup.locator('#results').getByRole('button', { name: '推送', exact: true }).click()
  await popup.locator('#results').getByRole('button', { name: '详情' }).click()
  await popup.getByRole('dialog').getByRole('button', { name: '推送下载' }).click()
  await popup.keyboard.press('Escape')
  await popup.getByRole('dialog').waitFor({ state: 'hidden' })
  const pushes = await popup.evaluate(() => window.pushes)
  check('推送：列表和详情都使用种子链接，Esc 可关闭详情',
    pushes.length === 2 && pushes.every(url => url.endsWith('/download')), pushes.join())
  await search('空清单')
  await popup.waitForFunction(() => document.getElementById('status').innerText.includes('读取失败'))
  check('搜索：清单读取失败不留骨架或旧结果', await popup.locator('#results > *').count() === 0)
  await popup.click('#modeMedia')
  await search('影视条目')
  await popup.locator('#results .media button').click()
  check('订阅：带入所选影视标题、类型和来源', await popup.evaluate(() =>
    subscription.title === '影视条目' && subscription.type === 'tv' && subscription.source_id === '31' &&
      subscription.source === 'tmdb' && subscription.year === 2026))
  await popup.click('#checkin')
  await popup.waitForFunction(() => document.getElementById('checkinTxt').textContent.includes('读取失败'))

  await options.click('#sideNav [data-page="collection"]')
  await options.click('#tabFav')
  await options.locator('#colList [data-delfav]').first().click()
  await options.waitForFunction(() => document.querySelectorAll('#colList [data-delfav]').length === 1)
  check('删除收藏：仅删除选中项，绝不触发下载', await options.evaluate(async () => {
    const { ptp_favorites } = await chrome.storage.local.get('ptp_favorites')
    return pushes.length === 0 && ptp_favorites.length === 1 && ptp_favorites[0].title === '同种测试'
  }))
  await options.click('#colList [data-name]')
  await options.getByText(/未找到同种候选/).waitFor()
  await options.click('#reseedClose')
  check('找同种：空结果可关闭', !await options.locator('#reseedLayer').isVisible())
  await options.evaluate(() => {
    window.candidates = [{ score: 90, torrent: { title: '候选', download_url: 'https://site.invalid/reseed' } }]
  })
  await options.click('#colList [data-name]')
  await options.click('#reseedLayer button[data-url]')
  check('找同种：候选层可推送', await options.evaluate(() => pushes.length === 1 && pushes[0].endsWith('/reseed')))
  await popup.waitForFunction(() => !document.getElementById('checkin').classList.contains('busy'))
  check('签到：清单读取失败后恢复可点击状态', await popup.innerText('#checkinTxt') === '签到')
}
