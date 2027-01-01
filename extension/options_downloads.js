// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

// 下载任务页（从 options.js 拆出，行为不变）：任务列表 + 快捷推送 + 拖放链接。
import { esc, fmtBytes } from './util.js'
import { getConfig, isConfigured } from './api.js'
import {
  listDownloaders, listTorrents, listAllTorrents, pauseTorrent, resumeTorrent, removeTorrent, addByUrl, globalStats,
} from './downloads.js'

export function initDownloadsPage($, feedback) {
  let dlTimer = null
  let dlCurId = 0
  let revision = 0
  let loading = false

  function reset() {
    clearInterval(dlTimer)
    revision++
    dlCurId = 0
    loading = false
    $('dl').innerHTML = ''
    $('dlRows').innerHTML = ''
    $('dlStats').textContent = ''
    for (const id of ['dl', 'pauseAll', 'resumeAll', 'add']) $(id).disabled = true
  }

  async function renderDownloads() {
    if (!dlCurId) return
    const id = dlCurId
    const request = ++revision
    let data
    let cfg
    try {
      cfg = await getConfig()
      if (request !== revision) return
      data = await listTorrents(cfg, id)
    } catch (e) {
      if (request !== revision) return
      $('dlRows').innerHTML = ''
      $('dlStats').innerHTML = `<span class="err">${esc(e.message)}</span>`
      return
    }
    if (request !== revision) return
    if (data.error) {
      $('dlRows').innerHTML = `<tr><td colspan="8" class="empty">${esc(data.error)}（下载器不可达？）</td></tr>`
      $('dlStats').textContent = ''
      return
    }
    const ts = data.torrents || []
    const dlSum = ts.reduce((a, t) => a + (t.dl_rate || 0), 0)
    const upSum = ts.reduce((a, t) => a + (t.up_rate || 0), 0)
    const active = ts.filter((t) => /downloading|uploading/.test(t.state || '')).length
    $('dlStats').innerHTML = `<b style="color:var(--ink)">${data.total}</b> 任务 · ${active} 活动 · ↓ <b style="color:var(--accent-strong)">${fmtSpeedLocal(dlSum)}</b> · ↑ <b style="color:var(--ok)">${fmtSpeedLocal(upSum)}</b> <span id="freespace" style="color:var(--ink-3)"></span>`
    const space = document.getElementById('freespace')
    globalStats(cfg, id).then((st) => {
      if (space && request === revision) space.textContent = st.free_space > 0 ? `· 余 ${fmtBytes(st.free_space)}` : ''
    }).catch(() => {})
    if (!ts.length) {
      $('dlRows').innerHTML = '<tr><td colspan="8" class="empty">无任务</td></tr>'
      return
    }
    $('dlRows').innerHTML = ts.map((t) => {
      const pct = Math.round((t.progress || 0) * 100)
      const st = t.state || 'unknown'
      return `<tr>
        <td style="max-width:280px; overflow:hidden; text-overflow:ellipsis; white-space:nowrap; font-weight:600" title="${esc(t.name)}">${esc(t.name)}</td>
        <td class="num">${fmtBytes(t.size)}</td>
        <td><div style="display:flex; align-items:center; gap:6px"><div style="width:80px; height:4px; border-radius:2px; background:var(--bg); overflow:hidden"><i style="display:block; height:100%; width:${pct}%; background:${pct >= 100 ? 'var(--ok)' : 'var(--accent)'}"></i></div><span class="num" style="color:var(--ink-3); font-size:12px">${pct}%</span></div></td>
        <td class="num" style="color:${/error|missingFiles/.test(st) ? 'var(--danger)' : /downloading/.test(st) ? 'var(--accent-strong)' : /upload|UP/.test(st) ? 'var(--ok)' : 'var(--ink-3)'}">${esc(st)}</td>
        <td class="num">${fmtSpeedLocal(t.dl_rate)}</td>
        <td class="num">${fmtSpeedLocal(t.up_rate)}</td>
        <td class="num">${t.ratio != null ? t.ratio.toFixed(2) : '—'}</td>
        <td style="white-space:nowrap">
          <button class="subtle warn" data-dlop="pause" data-h="${esc(t.hash)}" ${/paused|stopped/.test(st) ? 'disabled' : ''} title="暂停任务" aria-label="暂停任务"><svg viewBox="0 0 24 24" aria-hidden="true" fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round"><rect x="6" y="4" width="4" height="16" rx="1"/><rect x="14" y="4" width="4" height="16" rx="1"/></svg></button>
          <button class="subtle ok" data-dlop="resume" data-h="${esc(t.hash)}" ${/paused|stopped/.test(st) ? '' : 'disabled'} title="继续任务" aria-label="继续任务"><svg viewBox="0 0 24 24" aria-hidden="true" fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round"><path d="M6 3l14 9-14 9z"/></svg></button>
          <button class="subtle danger" data-dlop="remove" data-h="${esc(t.hash)}" data-n="${esc(t.name)}" aria-label="删除任务">删除</button>
        </td>
      </tr>`
    }).join('')
  }

  function fmtSpeedLocal(n) {
    return `${fmtBytes(n)}/s`
  }

  async function refreshDownloads() {
    try { await renderDownloads() } catch (e) { $('dlStats').innerHTML = `<span class="err">${esc(e.message)}</span>` }
  }

  document.addEventListener('click', async (ev) => {
    const btn = ev.target.closest('#page-downloads button[data-dlop]')
    if (!btn) return
    const id = dlCurId
    if (!id || btn.disabled) return
    const h = btn.dataset.h
    btn.disabled = true
    try {
      const cfgDl = await getConfig()
      if (id !== dlCurId || !btn.isConnected) return
      if (btn.dataset.dlop === 'remove') {
        if (!confirm(`删除任务「${btn.dataset.n}」？（不删除文件）`)) { btn.disabled = false; return }
        await removeTorrent(cfgDl, id, h)
      } else if (btn.dataset.dlop === 'pause') {
        await pauseTorrent(cfgDl, id, h)
      } else {
        await resumeTorrent(cfgDl, id, h)
      }
    } catch (e) {
      btn.disabled = false
      feedback(`操作失败：${e.message}`, 'err')
      return
    }
    if (id === dlCurId) await refreshDownloads()
  })

  async function loadDownloads() {
    reset()
    const request = revision
    $('refreshDl').onclick = loadDownloads
    $('dlRows').innerHTML = '<tr><td colspan="8" class="empty">加载中…</td></tr>'
    const cfgDl = await getConfig()
    if (request !== revision) return
    if (!isConfigured(cfgDl)) {
      $('dlRows').innerHTML = '<tr><td colspan="8" class="empty err">请先在「账号与登录」页登录</td></tr>'
      $('dlStats').textContent = ''
      return
    }
    let dls
    try {
      dls = await listDownloaders(cfgDl)
    } catch (e) {
      if (request !== revision) return
      $('dlRows').innerHTML = ''
      $('dlStats').innerHTML = `<span class="err">${esc(e.message)}</span>`
      return
    }
    if (request !== revision) return
    if (!dls.length) {
      $('dl').innerHTML = ''
      $('dlRows').innerHTML = '<tr><td colspan="8" class="empty">服务器未配置下载器</td></tr>'
      $('dlStats').textContent = ''
      return
    }
    $('dl').innerHTML = dls.map((d) => `<option value="${d.id}">${esc(d.name)}${d.is_default ? '（默认）' : ''}</option>`).join('')
    const saved = Number(cfgDl.downloaderId)
    dlCurId = dls.some((d) => d.id === saved) ? saved : (dls.find((d) => d.is_default) || dls[0]).id
    $('dl').value = dlCurId
    for (const id of ['dl', 'pauseAll', 'resumeAll', 'add']) $(id).disabled = false

    $('dl').onchange = async () => {
      dlCurId = Number($('dl').value)
      $('dlRows').innerHTML = '<tr><td colspan="8" class="empty">加载中…</td></tr>'
      $('dlStats').textContent = ''
      chrome.storage.sync.set({ downloaderId: dlCurId }).catch(() => feedback('无法记住选中的下载器', 'err'))
      await refreshDownloads()
    }
    $('refreshDl').onclick = refreshDownloads
    $('pauseAll').onclick = async () => {
      const id = dlCurId
      const cfg = await getConfig()
      const { torrents, error: listErr } = await listAllTorrents(cfg, id)
      if (id !== dlCurId) return
      if (listErr) {
        feedback(`读不到任务清单：${listErr}`, 'err')
        return
      }
      const hs = torrents.filter((t) => !/paused|stopped/.test(t.state || '')).map((t) => t.hash)
      if (!hs.length) return feedback('没有需要暂停的任务', 'info')
      try {
        await pauseTorrent(cfg, id, hs)
      } catch (e) {
        feedback(`全部暂停失败：${e.message}`, 'err')
      }
      if (id === dlCurId) await refreshDownloads()
    }
    $('resumeAll').onclick = async () => {
      const id = dlCurId
      const cfg = await getConfig()
      const { torrents, error: listErr } = await listAllTorrents(cfg, id)
      if (id !== dlCurId) return
      if (listErr) {
        feedback(`读不到任务清单：${listErr}`, 'err')
        return
      }
      const hs = torrents.filter((t) => /paused|stopped/.test(t.state || '')).map((t) => t.hash)
      if (!hs.length) return feedback('没有需要继续的任务', 'info')
      try {
        await resumeTorrent(cfg, id, hs)
      } catch (e) {
        feedback(`全部继续失败：${e.message}`, 'err')
      }
      if (id === dlCurId) await refreshDownloads()
    }
    $('add').onclick = async () => {
      const id = dlCurId
      const url = $('addurl').value.trim()
      if (!url) return feedback('请先输入下载链接', 'info')
      $('add').disabled = true
      try {
        await addByUrl(await getConfig(), id, url)
        if ($('addurl').value.trim() === url) $('addurl').value = ''
        feedback('已添加下载任务')
      } catch (e) {
        feedback(`添加失败：${e.message}`, 'err')
      }
      $('add').disabled = !dlCurId
      if (id === dlCurId) await refreshDownloads()
    }
    async function poll() {
      if (loading) return
      loading = true
      try { await refreshDownloads() } finally { loading = false }
    }
    dlTimer = setInterval(() => {
      if (!document.hidden && $('page-downloads').classList.contains('on')) poll()
    }, 5000)
    await poll()
  }

  // 首次导航进入时的加载入口（对齐原 loadOnce 懒加载语义）。
  window.addEventListener('beforeunload', () => clearInterval(dlTimer))
  return { initDownloadsPage: loadDownloads, reset }
}
