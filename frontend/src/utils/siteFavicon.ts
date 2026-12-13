// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

/**
 * Site favicon URL candidates.
 *
 * 首选同源的服务端代理（/api/v1/sites/icon-by-url）：由后端代取并缓存，浏览器
 * 不直接连站点，也不再连任何第三方图标解析服务——此前每次打开站点页都会向
 * 两家第三方报告「这个 IP 在用哪些 PT 站」。代理不可用（旧后端、未装配、取不到）
 * 时回落到站点自己的常见图标位置。
 */

// 与 api/http.ts 的 axios baseURL 一致（那里是内联字面量，未导出）。
const API_BASE = '/api/v1'

export function faviconCandidates(baseUrl: string): string[] {
  const raw = (baseUrl || '').trim()
  if (!raw) return []

  let parsed: URL
  try {
    parsed = new URL(raw)
  } catch {
    return []
  }
  if (parsed.protocol !== 'http:' && parsed.protocol !== 'https:') return []

  const origin = parsed.origin
  const base = raw.replace(/\/+$/, '')
  const out: string[] = []
  const push = (u: string) => {
    if (u && !out.includes(u)) out.push(u)
  }

  push(`${API_BASE}/sites/icon-by-url?url=${encodeURIComponent(raw)}`)

  // Common local locations (base may include a subpath like /pt)
  push(`${base}/favicon.ico`)
  push(`${origin}/favicon.ico`)
  push(`${base}/favicon.png`)
  push(`${origin}/favicon.png`)
  push(`${origin}/apple-touch-icon.png`)

  return out
}

/** First candidate only (legacy single-URL callers). */
export function primaryFaviconUrl(baseUrl: string): string {
  return faviconCandidates(baseUrl)[0] || ''
}
