// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

// 插件配置表单的纯逻辑：脏检测、密码回填、必填校验、默认展开。
import { describe, expect, it } from 'vitest'
import {
  changedFields,
  configToSubmit,
  defaultExpanded,
  missingMessage,
  missingRequired,
  sameValue,
} from './pluginConfigForm'
import type { PluginConfigField } from '@/api/plugin'

type Over = Partial<PluginConfigField>
type Bag = Record<string, unknown>

const field = (over: Over): PluginConfigField => ({
  key: 'k',
  label: '字段',
  type: 'text',
  ...over,
})

/** 一份「当前值 + 原始值」的编辑态。 */
function ed(form: Bag, baseline: Bag = {}) {
  return { form, baseline }
}

const t = (k: string, args?: Bag) => (args ? `${k}:${String(args.names)}` : k)

const SECRET = { type: 'password', required: true } as const
const MULTI = { type: 'multiselect' } as const
const KEY = field({ key: 'api_key', label: 'API 密钥', ...SECRET })
const URL = field({ key: 'base_url', label: '地址' })
const SITES = field({ key: 'sites', label: '站点', ...MULTI })
/** 已保存过一次的配置：密码有值。 */
const SAVED = { api_key: 's' }

describe('configToSubmit：密码留空 = 不改', () => {
  it('密码框空着提交 → 带回原值，而不是把已保存的密码抹成空', () => {
    const saved = ed({ api_key: '' }, { api_key: 'saved-secret' })
    expect(configToSubmit([KEY], saved).api_key).toBe('saved-secret')
  })

  it('用户输入了新密码 → 用新值', () => {
    const next = ed({ api_key: 'new-one' }, { api_key: 'old' })
    expect(configToSubmit([KEY], next).api_key).toBe('new-one')
  })

  it('从来没设过密码、也没填 → 仍是空串（必填校验会拦下）', () => {
    expect(configToSubmit([KEY], ed({ api_key: '' })).api_key).toBe('')
  })

  it('普通字段原样带出去，不被密码逻辑波及', () => {
    const form = { api_key: '', base_url: 'x' }
    const out = configToSubmit([KEY, URL], ed(form, SAVED))
    expect(out).toEqual({ api_key: 's', base_url: 'x' })
  })
})

describe('changedFields', () => {
  const fields = [KEY, URL, SITES]
  const base = { api_key: 'secret', base_url: 'a', sites: [1, 2] }
  const changedOf = (form: Bag) => changedFields(fields, ed(form, base))

  it('什么都没动 → 空', () => {
    expect(changedOf({ ...base })).toEqual([])
  })

  it('密码框留空 → 不算改动', () => {
    expect(changedOf({ ...base, api_key: '' })).toEqual([])
  })

  it('改了密码 → 算改动', () => {
    expect(changedOf({ ...base, api_key: 'next' })).toEqual([KEY])
  })

  it('multiselect 内容相同的新数组 → 不算改动', () => {
    expect(changedOf({ ...base, sites: [1, 2] })).toEqual([])
  })

  it('multiselect 真的增删了 → 算改动', () => {
    expect(changedOf({ ...base, sites: [1] })).toEqual([SITES])
  })
})

describe('missingRequired', () => {
  const NAME = field({ key: 'name', label: '名称', required: true })
  const fields = [KEY, NAME]

  it('必填项都填了 → 空', () => {
    expect(missingRequired(fields, ed({ api_key: 'x', name: 'n' }))).toEqual([])
  })

  it('密码没动但原本就有值 → 不算缺失', () => {
    const saved = ed({ api_key: '', name: 'n' }, { api_key: 'saved' })
    expect(missingRequired(fields, saved)).toEqual([])
  })

  it('必填项为空 / 纯空白 → 报出字段名（口径同后端：空白也算没填）', () => {
    const blank = ed({ api_key: '', name: '  ' })
    expect(missingRequired(fields, blank)).toEqual(['API 密钥', '名称'])
  })

  it('必填的 multiselect 选了空数组 → 报出字段名', () => {
    const m = field({ key: 's', label: '站点', ...MULTI, required: true })
    expect(missingRequired([m], ed({ s: [] }))).toEqual(['站点'])
  })

  it('提示语带上字段名；没有缺失时是空串', () => {
    expect(missingMessage(['甲', '乙'], t)).toBe('plu.cfg.requiredMissing:甲、乙')
    expect(missingMessage([], t)).toBe('')
  })
})

describe('defaultExpanded', () => {
  it('只展开第一个分组；没有分组时为空', () => {
    const groups = [{ name: '基础' }, { name: '高级' }, { name: '定时' }]
    expect(defaultExpanded(groups)).toEqual(['基础'])
    expect(defaultExpanded([])).toEqual([])
  })
})

describe('sameValue', () => {
  it('标量按值比；数组按内容比；类型不同不相等', () => {
    expect(sameValue(1, 1)).toBe(true)
    expect(sameValue('1', 1)).toBe(false)
    expect(sameValue([1, [2]], [1, [2]])).toBe(true)
    expect(sameValue(null, undefined)).toBe(false)
  })
})
