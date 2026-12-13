// @vitest-environment jsdom
// 插件行状态推导：一张行只给一个有优先级的结论，读者不用再从一堆徽章里拼。
import { describe, expect, it } from 'vitest'
import { rowStatus } from './pluginRowStatus'
import type { PluginInfo } from '@/api/plugin'

const t = (k: string) => k

/** 几种进程状态的外壳，避免每个用例都写一遍。 */
const RUNNING = { runtime_status: { state: 'running', managed: true } }
const EXITED = { runtime_status: { state: 'exited', managed: true } }
const STOPPED = { runtime_status: { state: 'stopped', managed: true } }
/** 内置插件没有进程，runtime_status.state 固定为 builtin。 */
const BUILTIN = {
  built_in: true,
  runtime_status: { state: 'builtin', managed: true },
}
/** 一条 cron 取自配置、而配置为空的调度。 */
const NO_CRON = {
  schedule: [{ id: 's', action: 'run', cron: '', cron_config_key: 'cron' }],
  config: {},
}

function plugin(over: Partial<PluginInfo> = {}): PluginInfo {
  return {
    id: 'p',
    name: 'P',
    version: '1.0.0',
    author: 'a',
    description: '',
    runtime: 'external-http',
    built_in: false,
    permissions: [],
    events: [],
    actions: [],
    config_schema: [],
    can_enable: true,
    enabled: true,
    installed: true,
    config: {},
    created_at: '',
    updated_at: '',
    ...over,
  }
}

describe('rowStatus', () => {
  it('正常启用 → ok / 运行中', () => {
    const s = rowStatus(plugin(RUNNING), t)
    expect(s).toEqual({ tone: 'ok', label: 'plu.status.on' })
  })

  it('未启用 → off，不带任何提示', () => {
    const s = rowStatus(plugin({ enabled: false }), t)
    expect(s).toEqual({ tone: 'off', label: 'plu.status.off' })
  })

  it('依赖阻塞优先于一切 → bad，并带后端给的原因', () => {
    const s = rowStatus(
      plugin({
        can_enable: false,
        can_enable_reason: '缺少宿主能力 host.runtime.mcp',
        last_error: 'x',
      }),
      t,
    )
    expect(s.tone).toBe('bad')
    expect(s.label).toBe('plu.status.blocked')
    expect(s.reason).toBe('缺少宿主能力 host.runtime.mcp')
  })

  it('启用但报错 → warn，错误原文作为提示', () => {
    const s = rowStatus(plugin({ last_error: '站点返回 403' }), t)
    expect(s).toEqual({
      tone: 'warn',
      label: 'plu.status.error',
      hint: '站点返回 403',
      hintKey: 'lastError',
    })
  })

  it('未启用的插件带着旧错误 → 只算未启用（错误不是当前状态）', () => {
    const s = rowStatus(plugin({ enabled: false, last_error: '上次运行出错' }), t)
    expect(s.tone).toBe('off')
    expect(s.hint).toBeUndefined()
  })

  it('启用了但进程退出 → bad', () => {
    const s = rowStatus(plugin(EXITED), t)
    expect(s.tone).toBe('bad')
    expect(s.label).toBe('plu.status.exited')
  })

  it('启用了但进程停止（等重启）→ warn', () => {
    const s = rowStatus(plugin(STOPPED), t)
    expect(s).toEqual({ tone: 'warn', label: 'plu.status.stopped' })
  })

  it('启用了、进程还没拉起（无 runtime_status）→ 不算停止，仍是运行中', () => {
    const s = rowStatus(plugin(), t)
    expect(s.tone).toBe('ok')
  })

  it('启用了但定时全空 → warn，提示可点进配置', () => {
    const s = rowStatus(
      plugin({
        runtime_status: { state: 'running', managed: true },
        ...NO_CRON,
      }),
      t,
    )
    expect(s.tone).toBe('warn')
    expect(s.label).toBe('plu.status.on')
    expect(s.hintKey).toBe('scheduleUnset')
  })

  it('报错优先于没配定时（一次只说最重的那件）', () => {
    const s = rowStatus(
      plugin({
        last_error: '崩了',
        ...NO_CRON,
      }),
      t,
    )
    expect(s.hintKey).toBe('lastError')
  })

  it('内置插件正常启用 → 就是运行中，「内置」不占状态位', () => {
    const s = rowStatus(plugin(BUILTIN), t)
    expect(s).toEqual({ tone: 'ok', label: 'plu.status.on' })
  })
})
