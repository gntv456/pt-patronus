// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

// 订阅的「已获取集」在前端的解读：把后端存的原始 JSON 变成结构化进度。
//
// 后端字段 got_episodes 形如 {"S01":[1,2,5],"S02":"pack"}：
//   数字 = 明确已有的集号；"pack" = 推过整季包（视为该季全部已有）。
//
// 能确定的只有「已见过的集号范围里有没有空洞」。一部剧一共多少集系统并不知道
// （元数据源不提供），所以这里算的是相对缺集——「已有 E01、E02、E05，中间缺 E03、E04」。
// 本模块只产出数据，不产出文案：句子由界面按当前语言拼（见 Subscriptions 的文案）。

/** 某一季的已获取情况。 */
export interface SeasonProgress {
  season: number
  /** 明确已有的集号（升序、去重）。 */
  have: number[]
  /** 推过整季包：该季视为全部已有。 */
  pack: boolean
}

/** 缺集概览：给界面拼句子用的全部数字。 */
export interface ProgressSummary {
  /** 明确已有的集数（不含整季包）。 */
  episodes: number
  /** 推过整季包的季数。 */
  packs: number
  /** 相对缺集，形如 S01E03（按季、集排序）。 */
  gaps: string[]
}

type Raw = Record<string, unknown>

/** 解析后端的 got_episodes；空串/脏数据返回空数组（不抛错）。 */
export function parseGotEpisodes(raw: unknown): SeasonProgress[] {
  if (typeof raw !== 'string' || !raw.trim()) return []
  let obj: Raw
  try {
    obj = JSON.parse(raw) as Raw
  } catch {
    return []
  }
  if (!obj || typeof obj !== 'object' || Array.isArray(obj)) return []
  const out: SeasonProgress[] = []
  for (const [key, val] of Object.entries(obj)) {
    const season = /^S(\d{1,3})$/i.exec(key)
    if (!season) continue
    const n = Number(season[1])
    if (n <= 0) continue
    if (val === 'pack') {
      out.push({ season: n, have: [], pack: true })
      continue
    }
    if (!Array.isArray(val)) continue
    const have = [...new Set(val.filter(isPosInt))].sort((a, b) => a - b)
    if (have.length) out.push({ season: n, have, pack: false })
  }
  return out.sort((a, b) => a.season - b.season)
}

function isPosInt(e: unknown): e is number {
  return typeof e === 'number' && Number.isInteger(e) && e > 0
}

/** 某一季的相对缺集：1..最大已有集号 之间没有的集号。整季包的季不报缺。 */
export function gapsOf(p: SeasonProgress): number[] {
  if (p.pack || !p.have.length) return []
  const max = p.have[p.have.length - 1]
  const owned = new Set(p.have)
  const gaps: number[] = []
  for (let e = 1; e < max; e++) if (!owned.has(e)) gaps.push(e)
  return gaps
}

/** 把解析结果汇总成界面要用的数字。 */
export function summarize(progress: SeasonProgress[]): ProgressSummary {
  const gaps: string[] = []
  let episodes = 0
  let packs = 0
  for (const p of progress) {
    if (p.pack) packs++
    else episodes += p.have.length
    for (const e of gapsOf(p)) gaps.push(`S${pad(p.season)}E${pad(e)}`)
  }
  return { episodes, packs, gaps }
}

/** 是否有任何记录（没有则卡片不显示进度行）。 */
export function hasProgress(progress: SeasonProgress[]): boolean {
  return progress.length > 0
}

type Translate = (key: string, named?: Record<string, unknown>) => string

/** 缺集标签最多直接列出几个，超出折成「等 N 集」。 */
const MAX_GAP_LABELS = 6

/**
 * 拼出进度文案，如「15 集 · 1 季整季 · 缺 S01E03、S01E04」。
 * 由界面传入翻译函数（本模块不依赖 i18n 实例，便于测试）。没有记录时返回空串。
 */
export function progressText(progress: SeasonProgress[], t: Translate): string {
  if (!progress.length) return ''
  const s = summarize(progress)
  const packs = s.packs ? t('subEp.packs', { n: s.packs }) : ''
  let head: string
  if (!s.episodes && !s.packs) head = t('subEp.none')
  else if (!s.episodes) head = packs.replace(/^ · /, '')
  else head = t('subEp.progress', { eps: s.episodes, packs })
  if (!s.gaps.length) return head
  const shown = s.gaps.slice(0, MAX_GAP_LABELS).join('、')
  const extra = s.gaps.length - MAX_GAP_LABELS
  const more = extra > 0 ? t('subEp.more', { n: extra }) : ''
  return `${head}${t('subEp.gaps', { gaps: shown + more })}`
}

function pad(n: number): string {
  return n < 10 ? `0${n}` : String(n)
}
