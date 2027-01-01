// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

// 下载任务面板数据层：
// 多下载器切换、任务列表（hash/name/progress/state/速度）、暂停/继续/删除、多来源添加。
// 后端已有完整代理端点：GET /downloaders、GET /downloaders/:id/torrents、
// POST /downloaders/:id/{pause,resume,remove}、POST /downloaders/:id/torrents。
// 请求统一走 api.js 的 api()（鉴权 + 非 2xx 抛错），URL 归一化走 util.js 的 baseUrl。
import { api } from './api.js'

export async function listDownloaders(cfg) {
  const body = await api(cfg, '/api/v1/downloaders')
  return body.downloaders || []
}

export async function listTorrents(cfg, dlId, offset = 0) {
  const query = offset ? `&offset=${offset}` : ''
  const body = await api(cfg, `/api/v1/downloaders/${dlId}/torrents?limit=500${query}`).catch((e) => ({ error: e.message }))
  const torrents = body.torrents || []
  return { torrents, total: body.total ?? torrents.length, error: body.error || '' }
}

// 「全部」需先读完所有页。若读取中断或任务集合发生变化，不对部分清单执行写操作。
export async function listAllTorrents(cfg, dlId) {
  const first = await listTorrents(cfg, dlId)
  if (first.error) return first
  const items = [...first.torrents]
  while (items.length < first.total) {
    const next = await listTorrents(cfg, dlId, items.length)
    if (next.error) return next
    if (!next.torrents.length || next.total !== first.total) break
    items.push(...next.torrents)
  }
  if (items.length !== first.total || new Set(items.map(t => t.hash)).size !== items.length || items.some(t => !t.hash)) {
    return { torrents: [], error: '任务清单有变化，请刷新后重试' }
  }
  return { torrents: items, total: items.length, error: '' }
}

// globalStats 下载器全局统计（含 free_space 剩余空间；协议不暴露时为 0）。
export async function globalStats(cfg, dlId) {
  return api(cfg, `/api/v1/downloaders/${dlId}/stats`)
}

async function op(cfg, dlId, action, payload) {
  const result = await api(cfg, `/api/v1/downloaders/${dlId}/${action}`, {
    method: 'POST',
    body: JSON.stringify(payload),
  })
  // 下载器协议错误也会返回 HTTP 200；只有 ok 才能记入下载历史、清空输入框。
  if (result?.ok !== true) throw new Error(result?.error || result?.message || '下载器未确认操作成功')
  return result
}

// 批量和单条都使用服务端的 hashes 数组，不逐条发请求。
export const pauseTorrent = (cfg, dlId, hash) => op(cfg, dlId, 'pause', { hashes: [].concat(hash) })
export const resumeTorrent = (cfg, dlId, hash) => op(cfg, dlId, 'resume', { hashes: [].concat(hash) })
export const removeTorrent = (cfg, dlId, hash) => op(cfg, dlId, 'remove', { hashes: [hash] })

// addByUrl 添加下载（种子链接/磁力；服务端按 URL 注册域反查站点凭据取 .torrent）。
export function addByUrl(cfg, dlId, url) {
  return op(cfg, dlId, 'torrents', { url, tags: ['ptpatronus-extension'] })
}

// findReseed 跨站找同种（辅种最小版）：POST /keepseed/find {name,size}。
// 服务端跨站搜索 + 评分（名称/大小/TMDB/IMDb 指纹），score≥60 的候选即「同种」。
export async function findReseed(cfg, name, size = 0) {
  const body = await api(cfg, '/api/v1/keepseed/find', {
    method: 'POST',
    body: JSON.stringify({ name: String(name).slice(0, 512), size }),
  })
  return body.candidates || []
}
