// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

import { http } from './http'

// === Docker 容器管理（SSH 远程主机）===

export interface DockerContainer {
  ID: string
  Names: string
  Image: string
  Status: string
  Ports: string
  State: string
}

export interface DockerImage {
  Repository: string
  Tag: string
  ID: string
  CreatedAt: string
  Size: string
}

export interface DockerVolume {
  Driver: string
  Name: string
}

export interface DockerNetwork {
  ID: string
  Name: string
  Driver: string
  Scope: string
}

export interface DockerStatsRow {
  Name: string
  CPUPerc: string
  MemUsage: string
  MemPerc: string
  NetIO: string
  BlockIO: string
  PIDs: string
  Container: string
}

export interface DockerListResp {
  containers: DockerContainer[]
  images: DockerImage[]
  volumes: DockerVolume[]
  networks: DockerNetwork[]
}

export interface ComposeProject {
  name: string
  path: string
  dir: string
  file: string
  content: string
  host_dir: string
}

export interface DockerInspect {
  Id: string
  Name: string
  State: Record<string, unknown>
  Config: { Env?: string[]; Cmd?: string[]; Image?: string }
  NetworkSettings: {
    Networks?: Record<string, {
      IPAddress?: string; Gateway?: string; MacAddress?: string
    }>
  }
  Mounts: {
    Type?: string; Source?: string; Destination?: string
    Mode?: string; RW?: boolean
  }[]
  HostConfig: { RestartPolicy?: { Name?: string } }
  Created: string
  [key: string]: unknown
}

// DockerOpsAck 容器操作类端点的统一应答（成功 ok=true；失败由拦截器抛错）。
export interface DockerOpsAck {
  ok: boolean
  error?: string
  output?: string
}

// dockerRemoteActions SSH 模式容器操作映射（显式表取代 (dockerApi as any)[action] 动态调用；
// OpsDocker.vue 与 DockerDetailDrawer.vue 共用，action 名拼错在编译期暴露）。
export const dockerRemoteActions = {
  start: (id: number, name: string) => dockerApi.start(id, name),
  stop: (id: number, name: string) => dockerApi.stop(id, name),
  restart: (id: number, name: string) => dockerApi.restart(id, name),
  pause: (id: number, name: string) => dockerApi.pause(id, name),
  unpause: (id: number, name: string) => dockerApi.unpause(id, name),
} as const
export type DockerRemoteAction = keyof typeof dockerRemoteActions

export const dockerApi = {
  list: (targetId: number) => http.get<DockerListResp>(`/ops/docker/${targetId}/list`).then((r) => r.data),
  stats: (targetId: number) =>
    http.get<{ stats: DockerStatsRow[] }>(`/ops/docker/${targetId}/stats`).then((r) => r.data),
  inspect: (targetId: number, name: string) =>
    http.get<DockerInspect>(`/ops/docker/${targetId}/containers/${name}/inspect`).then((r) => r.data),
  logs: (targetId: number, name: string, tail = 100) =>
    http
      .get<{ logs: string }>(`/ops/docker/${targetId}/containers/${name}/logs`, { params: { tail } })
      .then((r) => r.data),
  start: (targetId: number, name: string) =>
    http.post<DockerOpsAck>(`/ops/docker/${targetId}/containers/${name}/start`).then((r) => r.data),
  stop: (targetId: number, name: string) =>
    http.post<DockerOpsAck>(`/ops/docker/${targetId}/containers/${name}/stop`).then((r) => r.data),
  restart: (targetId: number, name: string) =>
    http.post<DockerOpsAck>(`/ops/docker/${targetId}/containers/${name}/restart`).then((r) => r.data),
  pause: (targetId: number, name: string) =>
    http.post<DockerOpsAck>(`/ops/docker/${targetId}/containers/${name}/pause`).then((r) => r.data),
  unpause: (targetId: number, name: string) =>
    http.post<DockerOpsAck>(`/ops/docker/${targetId}/containers/${name}/unpause`).then((r) => r.data),
  remove: (targetId: number, name: string, force = false, confirmRisk = false) =>
    http
      .post<DockerOpsAck>(
        `/ops/docker/${targetId}/containers/${name}/remove`,
        { confirm_risk: confirmRisk },
        { params: { force: force ? 1 : 0 } },
      )
      .then((r) => r.data),
  removeImage: (targetId: number, ref: string, confirmRisk = false) =>
    http
      .post<DockerOpsAck>(`/ops/docker/${targetId}/images/remove`, { confirm_risk: confirmRisk }, { params: { ref } })
      .then((r) => r.data),
  // compose 启动/停止是分钟级动作（拉镜像），且服务端已把执行上下文与客户端断开解绑
  // （detachedAction：客户端断了命令照样跑完）。默认 15s 超时会在成功前就先报「请求超时」，
  // 所以按本仓长动作惯例关掉客户端上限，让界面等到真实结果。
  composeUp: (targetId: number, path: string) =>
    http
      .post<{ ok: boolean; output: string }>(`/ops/docker/${targetId}/compose/up`, { path }, { timeout: 0 })
      .then((r) => r.data),
  composeDown: (targetId: number, path: string, confirmRisk = false) =>
    http
      .post<{ ok: boolean; output: string }>(
        `/ops/docker/${targetId}/compose/down`,
        {
          path,
          confirm_risk: confirmRisk,
        },
        { timeout: 0 },
      )
      .then((r) => r.data),

  // === 本机模式（Docker Engine API / docker.sock，无需 SSH）===
  localStatus: () =>
    http.get<{ available: boolean; endpoint?: string; error?: string }>('/ops/docker/local/status').then((r) => r.data),
  localList: () => http.get<DockerListResp>('/ops/docker/local/list').then((r) => r.data),
  localStats: () => http.get<{ stats: DockerStatsRow[] }>('/ops/docker/local/stats').then((r) => r.data),
  localInspect: (name: string) =>
    http.get<DockerInspect>(`/ops/docker/local/containers/${name}/inspect`).then((r) => r.data),
  localLogs: (name: string, tail = 100) =>
    http.get<{ logs: string }>(`/ops/docker/local/containers/${name}/logs`, { params: { tail } }).then((r) => r.data),
  localAction: (name: string, action: string) =>
    http.post<DockerOpsAck>(`/ops/docker/local/containers/${name}/${action}`).then((r) => r.data),
  localRemove: (name: string, force = false, confirmRisk = false) =>
    http
      .post<DockerOpsAck>(
        `/ops/docker/local/containers/${name}/remove`,
        { confirm_risk: confirmRisk },
        { params: { force: force ? 1 : 0 } },
      )
      .then((r) => r.data),
  localRemoveImage: (ref: string, confirmRisk = false) =>
    http
      .delete<DockerOpsAck>('/ops/docker/local/images', {
        data: { confirm_risk: confirmRisk },
        params: { ref },
      })
      .then((r) => r.data),

  // === 本机扩展：拉取镜像 / 清理 / 卷网络管理 ===
  // pull/prune 是分钟级动作，且服务端已把执行与客户端断开解绑（detachedAction）；
  // 默认 15s 超时会在成功之前先报「请求超时」，按本仓长动作惯例关掉上限。
  localPull: (ref: string) =>
    http
      .post<{ ok: boolean; progress?: string; error?: string }>('/ops/docker/local/images/pull', null, {
        params: { ref },
        timeout: 0,
      })
      .then((r) => r.data),
  localPrune: (type: 'container' | 'image' | 'volume' | 'network') =>
    http
      .post<{ ok: boolean; result?: Record<string, unknown> }>(
        '/ops/docker/local/prune',
        { confirm_risk: true },
        { params: { type }, timeout: 0 },
      )
      .then((r) => r.data),
  localVolumeCreate: (name: string, driver?: string) =>
    http.post<DockerOpsAck>('/ops/docker/local/volumes', { name, driver }).then((r) => r.data),
  localVolumeRemove: (name: string) =>
    http
      .delete<DockerOpsAck>(`/ops/docker/local/volumes/${name}`, { data: { confirm_risk: true } })
      .then((r) => r.data),
  localNetworkCreate: (name: string, driver?: string) =>
    http.post<DockerOpsAck>('/ops/docker/local/networks', { name, driver }).then((r) => r.data),
  localNetworkRemove: (name: string) =>
    http
      .delete<DockerOpsAck>(`/ops/docker/local/networks/${name}`, { data: { confirm_risk: true } })
      .then((r) => r.data),

  // === 本机 Compose（容器内 CLI + socket）===
  localComposeCheck: () =>
    http.get<{ available: boolean; version?: string }>('/ops/docker/local/compose/check').then((r) => r.data),
  localComposeUp: (content: string, name?: string) =>
    http
      .post<{ ok: boolean; output?: string }>('/ops/docker/local/compose/up', { content, name }, { timeout: 0 })
      .then((r) => r.data),
  localComposeDown: (content: string, name?: string) =>
    http
      .post<{ ok: boolean; output?: string }>(
        '/ops/docker/local/compose/down',
        { content, name, confirm_risk: true },
        { timeout: 0 },
      )
      .then((r) => r.data),
  // validate 的服务端预算是 30s，客户端不该在 15s 就先报超时。
  localComposeValidate: (content: string, name?: string) =>
    http
      .post<{ ok: boolean; output?: string }>(
        '/ops/docker/local/compose/validate',
        { content, name },
        { timeout: 30000 },
      )
      .then((r) => r.data),

  // === Compose 项目扫描（挂载宿主目录）===
  localProjects: () =>
    http
      .get<{ projects: ComposeProject[]; scan_dir: string; available: boolean; scan_error?: string }>(
        '/ops/docker/local/compose/projects',
      )
      .then((r) => r.data),
  localProjectDetail: (dir: string) =>
    http
      .get<{ content: string; file: string; dir: string }>('/ops/docker/local/compose/project', { params: { dir } })
      .then((r) => r.data),
  localProjectSave: (dir: string, content: string) =>
    http
      .post<{ ok: boolean; error?: string; output?: string }>('/ops/docker/local/compose/project/save', {
        dir,
        content,
      })
      .then((r) => r.data),
  localProjectAction: (dir: string, action: 'up' | 'down' | 'restart' | 'pull') =>
    http
      .post<{ ok: boolean; output?: string }>(
        '/ops/docker/local/compose/project/action',
        {
          dir,
          action,
          confirm_risk: true,
        },
        { timeout: 0 },
      )
      .then((r) => r.data),

  // === 创建容器 + exec 终端 ===
  localCreate: (data: {
    image: string
    name?: string
    cmd?: string[]
    env?: Record<string, string>
    ports?: { container: number; host: number; protocol?: string }[]
    binds?: string[]
    restart_policy?: string
    auto_start?: boolean
    cpu_limit?: number
    memory_limit_mb?: number
    privileged?: boolean
    network_mode?: string
  }) =>
    http
      // started/start_error 只在勾了 auto_start 时出现：容器建好但没起来，
      // 过去后端把 start 的错误丢掉，界面一律报「创建成功」。
      .post<{ ok: boolean; id?: string; error?: string; started?: boolean; start_error?: string }>(
        '/ops/docker/local/containers/create',
        data,
      )
      .then((r) => r.data),
  // exec 终端的 WebSocket URL（前端自行 new WebSocket）
  localExecURL: (name: string, cmd = '/bin/sh') => {
    const proto = location.protocol === 'https:' ? 'wss' : 'ws'
    return `${proto}://${location.host}/api/v1/ops/docker/local/containers/${name}/exec/ws?cmd=${encodeURIComponent(cmd)}&cols=120&rows=32`
  },
}
