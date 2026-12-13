// useLatestRequest 的契约只有三条：最新调用的结果生效、过期调用的结果与错误被丢弃、
// loading 只跟最新调用走。每条都要有「先发后到」的时序来证明，否则只是顺序执行的假绿。
import { describe, expect, it } from 'vitest'
import { useLatestRequest } from './useLatestRequest'

/** 可手动决定何时返回的假请求。 */
function deferred<T>() {
  let resolve!: (v: T) => void
  let reject!: (e: unknown) => void
  const promise = new Promise<T>((res, rej) => {
    resolve = res
    reject = rej
  })
  return { promise, resolve, reject }
}

const tick = () => new Promise<void>((r) => setTimeout(r, 0))

describe('useLatestRequest', () => {
  it('单次调用：结果原样返回，结束后 loading 关闭', async () => {
    const latest = useLatestRequest()
    expect(latest.running.value).toBe(false)
    const p = latest.run(async () => 'a')
    expect(latest.running.value).toBe(true)
    expect(await p).toBe('a')
    expect(latest.running.value).toBe(false)
  })

  it('先发后到：旧请求的结果被丢弃，新请求的结果生效', async () => {
    const latest = useLatestRequest()
    const a = deferred<string>()
    const b = deferred<string>()
    const pa = latest.run(() => a.promise)
    const pb = latest.run(() => b.promise)

    b.resolve('new')
    expect(await pb).toBe('new')
    a.resolve('old') // 旧请求此时才返回
    expect(await pa).toBeUndefined()
  })

  it('旧请求先返回：不能把新请求的 loading 关掉', async () => {
    const latest = useLatestRequest()
    const a = deferred<string>()
    const b = deferred<string>()
    const pa = latest.run(() => a.promise)
    const pb = latest.run(() => b.promise)

    a.resolve('old')
    await pa
    expect(latest.running.value).toBe(true) // b 还在途
    b.resolve('new')
    await pb
    expect(latest.running.value).toBe(false)
  })

  it('旧请求失败：错误被吞掉，不污染当前这次', async () => {
    const latest = useLatestRequest()
    const a = deferred<string>()
    const b = deferred<string>()
    const pa = latest.run(() => a.promise)
    const pb = latest.run(() => b.promise)

    a.reject(new Error('旧请求的网络错误'))
    await expect(pa).resolves.toBeUndefined()
    expect(latest.running.value).toBe(true)

    b.resolve('new')
    expect(await pb).toBe('new')
  })

  it('最新请求失败：错误照常抛出（不能把真失败也吞了）', async () => {
    const latest = useLatestRequest()
    const a = deferred<string>()
    const pa = latest.run(() => a.promise)
    a.reject(new Error('真的失败了'))
    await expect(pa).rejects.toThrow('真的失败了')
    expect(latest.running.value).toBe(false)
  })

  it('fn 同步抛错（没返回 promise 之前的异常）也按同一规则处理', async () => {
    const latest = useLatestRequest()
    await expect(
      latest.run(async () => {
        throw new Error('同步段失败')
      }),
    ).rejects.toThrow('同步段失败')
    expect(latest.running.value).toBe(false)
  })

  it('invalidate：之后到达的在途结果被丢弃', async () => {
    const latest = useLatestRequest()
    const a = deferred<string>()
    const pa = latest.run(() => a.promise)
    latest.invalidate()
    expect(latest.running.value).toBe(false)
    a.resolve('late')
    expect(await pa).toBeUndefined()
  })

  it('连发三次：只有最后一次生效，中间的全部丢弃', async () => {
    const latest = useLatestRequest()
    const ds = [deferred<string>(), deferred<string>(), deferred<string>()]
    const ps = ds.map((d) => latest.run(() => d.promise))

    ds[2].resolve('third')
    ds[0].resolve('first')
    ds[1].reject(new Error('second failed'))
    await tick()
    expect(await ps[0]).toBeUndefined()
    await expect(ps[1]).resolves.toBeUndefined()
    expect(await ps[2]).toBe('third')
    expect(latest.running.value).toBe(false)
  })
})
