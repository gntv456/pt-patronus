// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

// 「只有最后一次请求的结果生效」的统一实现。
//
// 同一个 ref 被多次可重入请求写入时（连按回车、快速切筛选），先发的请求可能后到：
// 旧结果覆盖新结果、旧请求的 finally 关掉新请求的 loading、旧请求的报错挂在新搜索上。
// 仓库里已有 5 处各自手写这份守卫（seq 计数 / AbortController），而搜索页的
// 影视分支正是因为没有现成的东西可复用而漏掉——与种子分支同一个函数、两种行为。
//
// 用法：
//   const latest = useLatestRequest()
//   async function search() {
//     error.value = ''
//     try {
//       const r = await latest.run(() => api.search(kw))
//       if (r === undefined) return        // 已被更新的请求取代，什么都不用做
//       results.value = r
//     } catch (e) {
//       error.value = (e as Error).message // 能走到这里说明是最新请求的失败
//     }
//   }
// 被取代的调用：返回值丢弃、错误吞掉（run 正常返回 undefined）、不碰 loading。
import { ref } from 'vue'

export function useLatestRequest() {
  // running：最新那次请求是否在途。过期请求结束不会把它关掉。
  const running = ref(false)
  let seq = 0

  /**
   * 执行一次请求，返回 fn 的结果。
   * 执行期间若有新的调用发起，本次的结果与错误都被丢弃，返回 undefined。
   */
  async function run<T>(fn: () => Promise<T>): Promise<T | undefined> {
    const token = ++seq
    running.value = true
    const stale = () => token !== seq
    try {
      const out = await fn()
      if (stale()) return undefined
      return out
    } catch (e) {
      // 过期请求的失败不属于当前这次搜索：吞掉，否则调用方的 catch 会把它
      // 写成新搜索的报错。最新请求的失败照常抛出。
      if (stale()) return undefined
      throw e
    } finally {
      if (!stale()) running.value = false
    }
  }

  /** 作废所有在途调用：它们的结果与错误都会被丢弃。离开页面时调用。 */
  function invalidate() {
    seq++
    running.value = false
  }

  return { running, run, invalidate }
}
