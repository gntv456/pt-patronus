// SPDX-License-Identifier: AGPL-3.0-or-later
import test from 'node:test'
import assert from 'node:assert/strict'
import { addByUrl, listAllTorrents, pauseTorrent, resumeTorrent, removeTorrent } from '../downloads.js'
import { pushServerAccent } from '../accent.js'

const cfg = { server: 'http://test.invalid', token: 'test' }

test('下载器对写操作回 HTTP 200 / ok:false 也必须报告失败', async t => {
  t.mock.method(globalThis, 'fetch', async () => Response.json({ ok: false, error: '连接中断' }))
  for (const action of [addByUrl, pauseTorrent, resumeTorrent, removeTorrent]) {
    await assert.rejects(action(cfg, 7, 'sample'), /连接中断/)
  }
})

test('任务超过 500 条：全部读取后再一次发往选中的下载器', async t => {
  const tasks = Array.from({ length: 501 }, (_, i) => ({ hash: `id${i}` }))
  const writes = []
  t.mock.method(globalThis, 'fetch', async (url, options) => {
    if (options.method === 'POST') {
      writes.push({ url, ...JSON.parse(options.body) })
      return Response.json({ ok: true })
    }
    const offset = Number(new URL(url).searchParams.get('offset'))
    return Response.json({ torrents: tasks.slice(offset, offset + 500), total: tasks.length })
  })
  const list = await listAllTorrents(cfg, 7)
  await pauseTorrent(cfg, 7, list.torrents.map(task => task.hash))
  assert.deepEqual(writes, [{ url: `${cfg.server}/api/v1/downloaders/7/pause`, hashes: tasks.map(task => task.hash) }])
})

test('后续页失败、重复或清单发生变化时，不返回可操作的部分任务', async t => {
  const first = { torrents: [{ hash: 'same' }], total: 2 }
  let page2
  t.mock.method(globalThis, 'fetch', async url => Response.json(url.includes('offset=') ? page2 : first))
  for (page2 of [first, { error: '读取失败' }, { torrents: [], total: 1 }, { torrents: [], total: 2 }]) {
    const result = await listAllTorrents(cfg, 7)
    assert.ok(result.error)
    assert.deepEqual(result.torrents, [])
  }
})

test('主题色同步遵循整域写入契约，获取原偏好失败时不覆盖其他设备设置', async () => {
  const writes = []
  const put = async (path, options) => writes.push({ path, ...options })
  await pushServerAccent(put, async () => { throw new Error('offline') }, 'sky')
  await pushServerAccent(put, async () => ({ value: 'invalid' }), 'gold')
  assert.equal(writes.length, 0)
  await pushServerAccent(put, async () => ({ value: '{"sidebar":"compact"}' }), 'teal')
  assert.equal(writes.length, 1)
  assert.equal(writes[0].method, 'PUT')
  assert.equal(writes[0].path, '/api/v1/auth/preferences/ui')
  assert.deepEqual(JSON.parse(JSON.parse(writes[0].body).value), { sidebar: 'compact', accent: 'teal' })
})
