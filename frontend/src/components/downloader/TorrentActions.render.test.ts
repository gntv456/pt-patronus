// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

// @vitest-environment jsdom
import { createApp, h, nextTick, ref, type VNode } from 'vue'
import { createI18n } from 'vue-i18n'
import { afterEach, expect, it, vi } from 'vitest'
import ElementPlus from 'element-plus'
import zhCN from '@/i18n/locales/zh-CN'
import TorrentDetail from './TorrentDetail.vue'
import TorrentTable from './TorrentTable.vue'
import FilesDialog from './FilesDialog.vue'
import AddTorrentPanel from './AddTorrentPanel.vue'

const api = vi.hoisted(() => ({
  pause: vi.fn(async () => ({ ok: true })),
  resume: vi.fn(async () => ({ ok: true })),
  files: vi.fn(async () => ({ ok: false, error: '文件列表不可读' })),
  trackers: vi.fn(async () => ({ ok: false, error: 'Tracker 不可读' })),
  peers: vi.fn(async () => ({ ok: false, error: '连接列表不可读' })),
  categories: vi.fn(async () => ({})),
  tags: vi.fn(async () => ({})),
  upload: vi.fn(),
}))
vi.mock('@/api/downloader', () => ({ downloaderApi: api }))

let app: ReturnType<typeof createApp>
async function flush() {
  await nextTick()
  await new Promise((resolve) => setTimeout(resolve, 5))
}
async function mount(render: () => VNode) {
  const root = document.createElement('div')
  document.body.appendChild(root)
  app = createApp({ render })
  app.use(createI18n({
    legacy: false, locale: 'zh-CN', messages: { 'zh-CN': zhCN },
  }))
  app.use(ElementPlus)
  app.component('SptIcon', { render: () => null })
  app.component('PtSkeleton', { render: () => null })
  app.mount(root)
  await flush()
}
afterEach(() => {
  app?.unmount()
  document.body.innerHTML = ''
  vi.clearAllMocks()
})

const torrent = {
  hash: 'task-id', info_hash: 'real-hash', name: 'alpha', state: 'pausedDL',
  size: 1024, ratio: 1, progress: 0.5, dl_rate: 0, up_rate: 0,
}
function el(selector: string) {
  const node = document.querySelector<HTMLElement>(selector)
  if (!node) throw new Error(`未找到 ${selector}`)
  return node
}

it('恢复发送任务 ID；文件、Tracker 和 Peer 读失败显示具体原因', async () => {
  await mount(() => h(TorrentDetail as never, {
    downloaderId: 7, torrent, type: 'tr', visible: true,
  }))
  el('.detail-head button').click()
  await flush()
  expect(api.resume).toHaveBeenCalledWith(7, ['task-id'])
  expect(api.pause).not.toHaveBeenCalled()
  expect(el('.files').textContent).toContain('文件列表不可读')
  expect(el('.trackers').textContent).toContain('Tracker 不可读')
  el('#tab-peers').click()
  await flush()
  expect(el('#pane-peers').textContent).toContain('连接列表不可读')
})

it('切换下载器后，旧文件请求晚返回也不能覆盖当前结果', async () => {
  const id = ref(1)
  let resolve!: (value: { ok: boolean; error: string }) => void
  api.files.mockImplementationOnce(() => new Promise((r) => { resolve = r }))
  await mount(() => h(FilesDialog, {
    downloaderId: id.value, hash: torrent.hash, type: 'tr',
  }))
  id.value = 2
  await flush()
  resolve({ ok: false, error: '旧下载器的错误' })
  await flush()
  expect(el('.files').textContent).toContain('文件列表不可读')
  expect(el('.files').textContent).not.toContain('旧下载器的错误')
})

it('勾选任务后搜索另一项，原任务不能继续参与批量删除', async () => {
  await mount(() => h(TorrentTable as never, {
    downloaderId: 7, type: 'tr', categories: [],
    torrents: [torrent, { ...torrent, name: 'beta', hash: 'other-id' }],
  }))
  el('tbody input[type=checkbox]').click()
  await flush()
  expect(el('.batchbar')).toBeTruthy()
  const input = el('.search-wrap input') as HTMLInputElement
  input.value = 'beta'
  input.dispatchEvent(new Event('input', { bubbles: true }))
  await flush()
  expect(document.querySelector('.batchbar')).toBeNull()
  expect(el('tbody').textContent).toContain('beta')
})

it('批量添加中途被拒，重试时仅提交失败和待传的文件', async () => {
  const added = vi.fn()
  api.upload.mockResolvedValueOnce({ ok: true })
    .mockResolvedValueOnce({ ok: false, error: '磁盘不足' })
    .mockResolvedValue({ ok: true })
  await mount(() => h(AddTorrentPanel as never, {
    downloader: { id: 7 }, onAdded: added,
  }))
  el('input[value=file]').click()
  await flush()
  const input = el('input[type=file]')
  const names = ['a.torrent', 'b.torrent', 'c.torrent']
  const files = names.map((name) => new File(['data'], name))
  Object.defineProperty(input, 'files', { value: files })
  input.dispatchEvent(new Event('change', { bubbles: true }))
  await flush()
  el('.filerow > button').click()
  await flush()
  expect(added).toHaveBeenCalledTimes(1)
  expect(el('.filelist').textContent).not.toContain('a.torrent')
  expect(el('.filelist').textContent).toContain('b.torrent')
  el('.filerow > button').click()
  await flush()
  const sent = api.upload.mock.calls.map(([, form]) => form.get('file').name)
  expect(sent).toEqual(['a.torrent', 'b.torrent', 'b.torrent', 'c.torrent'])
  expect(document.querySelector('.filelist')).toBeNull()
})
