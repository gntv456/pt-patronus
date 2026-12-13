// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

// @vitest-environment jsdom
// 站点批量删除的两步确认：先预览拿令牌，再带令牌执行。
// 守三件事：执行请求带的是预览签发的令牌（不是旧的 confirm_risk）；预览的数量与
// 用户选的不一致时要说出来；预览失败时不弹确认框、也不发执行请求。
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { ref } from 'vue'
import { i18n, loadLocale } from '@/i18n'

const state = vi.hoisted(() => ({
  preview: { count: 0, fingerprint: '', token: '' },
  previewFails: false,
  confirmed: true,
  confirmText: '',
  batchArgs: [] as unknown[],
}))

vi.mock('@/api/site', () => ({
  siteApi: {
    batchDeletePreview: vi.fn(async () => {
      if (state.previewFails) throw new Error('preview boom')
      return state.preview
    }),
    batchDelete: vi.fn(async (...args: unknown[]) => {
      state.batchArgs.push(args)
      return { deleted: 1, failed: [] }
    }),
  },
}))

vi.mock('element-plus', async () => {
  const mk = () => vi.fn()
  const ElMessage = { success: mk(), error: mk(), warning: mk(), info: mk() }
  return {
    ElMessage,
    ElMessageBox: {
      // 与真实 Element Plus 一致：确认 resolve('confirm')，取消/关闭 reject('cancel')。
      confirm: vi.fn(async (text: string) => {
        state.confirmText = text
        if (!state.confirmed) throw 'cancel' // 与真实一致：取消是 reject
        return 'confirm'
      }),
    },
  }
})

const { useSitesActions } = await import('@/composables/useSitesActions')

function sites(n: number) {
  return Array.from({ length: n }, (_, i) => ({ id: i + 1, name: `s${i + 1}` }))
}

function actions() {
  const none = vi.fn() as never
  return useSitesActions(ref([]) as never, ref([]) as never, none, none)
}

describe('站点批量删除的两步确认', () => {
// 与生产一致地载入语言包（主表 + 全部附加模块）。预载文件只挂主表，而 drift 文案在
// 附加模块里：不显式加载的话 t() 返回键名还是译文，取决于同进程别的测试文件有没有
// 加载过语言包——单文件跑通过、全量跑失败。显式加载后两种跑法结论一致。
// loadLocale 幂等，别的文件加载过也不会重复挂载。
beforeEach(async () => {
  await loadLocale('zh-CN')
  // locale 是 WritableComputedRef：与 setLocale 同款写法，经 .value 写入。
  ;(i18n.global.locale as unknown as { value: 'zh-CN' }).value = 'zh-CN'
  state.previewFails = false
  state.confirmed = true
  state.confirmText = ''
  state.batchArgs = []
  state.preview = { count: 2, fingerprint: 'fp', token: 'tok' }
})

  it('先预览，再带预览签发的令牌执行', async () => {
    await actions().batchRemoveSites(sites(2) as never)
    expect(state.batchArgs).toHaveLength(1)
    const [ids, token] = state.batchArgs[0] as [number[], string]
    expect(ids).toEqual([1, 2])
    expect(token).toBe('tok')
  })

  it('数量与选中的不一致时，确认框里说明差异', async () => {
    state.preview = { count: 1, fingerprint: 'fp', token: 'tok' }
    await actions().batchRemoveSites(sites(3) as never)
    expect(state.confirmText).toContain('1 个站点')
    // 断言译文本身而不是键名：顺带守住插值参数真的被替换（{} 是 vue-i18n 的保留语法）。
    expect(state.confirmText).toContain('注意：选中 3 个，现在只会删 1 个（其余已不存在）。')
  })

  it('数量一致时不提差异', async () => {
    await actions().batchRemoveSites(sites(2) as never)
    expect(state.confirmText).not.toContain('注意：')
  })

  it('预览失败：不弹确认框、不发执行请求', async () => {
    state.previewFails = true
    await actions().batchRemoveSites(sites(2) as never)
    expect(state.confirmText).toBe('')
    expect(state.batchArgs).toHaveLength(0)
  })

  it('用户取消：不发执行请求', async () => {
    state.confirmed = false
    await actions().batchRemoveSites(sites(2) as never)
    expect(state.batchArgs).toHaveLength(0)
  })
})
