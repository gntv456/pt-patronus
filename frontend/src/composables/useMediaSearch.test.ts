// useMediaSearch 的行为：正常检索写入结果；连发时只有最后一次生效。
// 竞态用例必须用「可手动决定返回时机」的假请求来构造先发后到，顺序 await 测不出问题。
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { ref } from 'vue'

// vi.mock 的工厂会被提升到文件顶部，被它引用的东西必须同样经 vi.hoisted 定义。
const { search, mediaApi } = vi.hoisted(() => {
  const search = vi.fn()
  return { search, mediaApi: { search: (...a: unknown[]) => search(...a) } }
})
vi.mock('@/api/media', () => ({ mediaApi }))

import { useMediaSearch } from './useMediaSearch'

function deferred<T>() {
  let resolve!: (v: T) => void
  let reject!: (e: unknown) => void
  const promise = new Promise<T>((res, rej) => {
    resolve = res
    reject = rej
  })
  return { promise, resolve, reject }
}

function setup() {
  const state = {
    results: ref<unknown[]>([]),
    loading: ref(false),
    error: ref(''),
    searched: ref(false),
  }
  const m = useMediaSearch(state as never, '搜索失败')
  return { state, m }
}

describe('useMediaSearch', () => {
  // 用块体而不是表达式箭头函数：表达式形式会把 mock 函数本身作为返回值交给
  // vitest，被当成清理回调，后续用例里被拒绝的 promise 就没人 await 了。
  beforeEach(() => {
    search.mockReset()
  })

  it('正常检索：结果写入、loading 关闭、标记已搜过', async () => {
    const { state, m } = setup()
    search.mockResolvedValue([{ id: 1 }])
    const p = m.search('Arrival', 2016)
    expect(state.loading.value).toBe(true)
    await p
    expect(search).toHaveBeenCalledWith('Arrival', 2016)
    expect(state.results.value).toEqual([{ id: 1 }])
    expect(state.loading.value).toBe(false)
    expect(state.searched.value).toBe(true)
    expect(state.error.value).toBe('')
  })

  it('失败：写入报错，loading 关闭，结果不动', async () => {
    const { state, m } = setup()
    state.results.value = [{ id: 'old' }]
    search.mockRejectedValue(new Error('TMDB 超时'))
    await m.search('x', 0)
    expect(state.error.value).toBe('TMDB 超时')
    expect(state.loading.value).toBe(false)
    expect(state.results.value).toEqual([{ id: 'old' }])
  })

  it('失败且异常没有 message：用兜底文案', async () => {
    const { state, m } = setup()
    search.mockRejectedValue(new Error(''))
    await m.search('x', 0)
    expect(state.error.value).toBe('搜索失败')
  })

  it('先发后到：旧请求的结果不覆盖新请求的结果', async () => {
    const { state, m } = setup()
    const a = deferred<unknown[]>()
    const b = deferred<unknown[]>()
    search.mockReturnValueOnce(a.promise).mockReturnValueOnce(b.promise)

    const pa = m.search('first', 0)
    const pb = m.search('second', 0)
    b.resolve([{ id: 'second' }])
    await pb
    expect(state.results.value).toEqual([{ id: 'second' }])

    a.resolve([{ id: 'first' }]) // 旧请求此时才返回
    await pa
    expect(state.results.value).toEqual([{ id: 'second' }])
  })

  it('旧请求先返回：不关掉新请求的 loading', async () => {
    const { state, m } = setup()
    const a = deferred<unknown[]>()
    const b = deferred<unknown[]>()
    search.mockReturnValueOnce(a.promise).mockReturnValueOnce(b.promise)

    const pa = m.search('first', 0)
    const pb = m.search('second', 0)
    a.resolve([{ id: 'first' }])
    await pa
    expect(state.loading.value).toBe(true) // second 还在途
    b.resolve([{ id: 'second' }])
    await pb
    expect(state.loading.value).toBe(false)
  })

  it('旧请求失败：不把报错挂到新搜索上', async () => {
    const { state, m } = setup()
    const a = deferred<unknown[]>()
    const b = deferred<unknown[]>()
    search.mockReturnValueOnce(a.promise).mockReturnValueOnce(b.promise)

    const pa = m.search('first', 0)
    const pb = m.search('second', 0)
    a.reject(new Error('first 的网络错误'))
    await expect(pa).resolves.toBeUndefined()
    expect(state.error.value).toBe('')
    expect(state.loading.value).toBe(true)

    b.resolve([{ id: 'second' }])
    await pb
    expect(state.error.value).toBe('')
    expect(state.results.value).toEqual([{ id: 'second' }])
  })

  it('dispose 后到达的在途结果不再应用', async () => {
    const { state, m } = setup()
    const a = deferred<unknown[]>()
    search.mockReturnValueOnce(a.promise)
    const pa = m.search('x', 0)
    m.dispose()
    a.resolve([{ id: 'late' }])
    await pa
    expect(state.results.value).toEqual([])
    expect(state.searched.value).toBe(false)
  })
})
