// SPDX-License-Identifier: AGPL-3.0-or-later

// 拦截器、原生 Error 和组件的取消事件可能走同一个 catch。
// 只向界面传文本，避免把整份响应或对象当作消息渲染。
export function requestError(reason: unknown) {
  const text = (value: unknown) => typeof value === 'string' ? value : ''
  const obj = (value: unknown): Record<string, unknown> =>
    value !== null && typeof value === 'object'
      ? value as Record<string, unknown> : {}
  const err = obj(reason)
  const data = obj(obj(err.response).data)
  return {
    name: text(err.name),
    message: text(err.message) || text(reason),
    userMessage: text(err.userMessage),
    output: text(data.output),
    error: text(data.error),
  }
}
