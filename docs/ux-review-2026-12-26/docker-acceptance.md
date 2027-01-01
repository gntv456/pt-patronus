# PTPatronus 本机与 Docker 验收 · 2026-12-26

基准 `a25d8eb8`（1.03.35）。这轮用本地代码构建应用，运行在 Docker Desktop 的 Linux/amd64 容器中。测试环境使用独立数据库、浏览器测试账号和模拟 qBittorrent。未发布镜像。

[第一轮体验对照与八张前后截图](README.md) · [容器实测值](docker-evidence.json) · [逐条测试输出](docker-checks.txt) · [逐页审计](docker-runtime-audit.json) · [性能数据](docker-perf.json)

## 用户实际会遇到什么

| 场景 | 修复及验证 |
| --- | --- |
| 监护源未返回有效页面 | 先保留上次成功快照并提示过期。没有快照时，支持离线模式的网页显示[本地站点目录](offline-final.png)：308 个站点均为未知，无抓取时间、虚假公告或健康缓存。浏览器在该页发出 0 次外站请求。 |
| 娱乐功能默认关闭 | [显示未启用和开启方法](disabled.png)。分别访问娱乐、娱乐总览时，两条业务接口调用次数均为 0。打开测试容器的开关后再访问，两条接口各返回一次 200。只读页面，未执行任何游戏操作。 |
| 重建容器 | 在上一版测试容器通过界面创建站点和模拟下载器，保留 `/app/data` 卷换为 `1226c`，重新登录后两条记录仍可读。另用全新卷验证首登，两条记录均不存在。两次存活和就绪接口均为 200，数据库状态 `ok`。 |
| 工作流执行成功却看不到结果 | 将执行结果和弹窗状态接回编辑器。用模拟返回值验证点击运行后，结果弹窗显示本次任务的文字。 |
| 辅种任务筛选 | 修复单选按钮使用过时参数。实点五种状态，依次观察 `pending → added → skipped → failed → 不传 status → pending`，六次响应均为 200，且选中项与请求一致。 |
| 读取失败与取消操作 | 云盘离线下载、转存等操作区分用户取消和请求失败。站点、订阅、搜索、仪表盘和监护室保留可重试的错误状态；故障注入用例覆盖 429、502、503 和慢响应。 |

监护源现场返回过 HTTP 200，但正文是 `Redirecting...` 中转页（5,096 字节，0 张站点卡、0 条公告）。这里验证的是上游不可用时的行为。新版网页显式请求 `fallback=catalog`，旧客户端未指定降级模式时仍能得到明确的上游错误。目录不能提供实时健康结论。[后端测试](../../backend/internal/savept/service_test.go)另覆盖空页面、缓存过期、无缓存和离线目录被误当作健康数据的情况。

## 最终结果

| 检查 | 实测 |
| --- | --- |
| Docker 桌面 Chromium | 36/36，5.3 分钟。包含建站、刷新、跨站搜索、模拟下载器接单、订阅增删、登录退出、工作流结果和异常恢复。 |
| 窄屏 Chromium | 14/14，18.2 秒。390 × 844，触控、深色、减少动态效果。两批都包括登录准备，流程有重复，不相加。无重试、无跳过。 |
| 页面巡检 | 34 条路由 × 浅深两色，共 68 组。每组至少 51 段文字、82 个交互元素。低对比度、小点击区、无名称控件、未测量、不稳定路由、窄屏横向溢出、减弱动态效果后仍无限循环的动画均为 0。 |
| 网络与控制台 | 第一轮 8 次娱乐 503、4 次监护室 502。中间版离线目录仍触发 203 次图标 404，移除离线图标请求后，最终逐页巡检 HTTP 失败和控制台错误均为 0。此计数不包括刻意模拟错误响应的故障测试。 |
| 前端 | Vitest 139 个文件、718/718；测试挂载的 Vue 提示从 261 条减至 0，补齐内存路由、组件、指令和生命周期。`eslint src --max-warnings 0` 退出 0，原 376 条警告已消除。构建、类型、样式、697 个 UI 文件静态检查和文件长度检查通过。 |
| 后端 | `go test ./... -short -timeout 15m` 76 个包通过，5 个无测试文件，`go vet ./...` 通过。离线图标修复后另复查 savept、API v1 和 API 三个包的单测及 vet。 |

首屏 JS gzip 156.7 KB，主入口 65 KB。最终容器未登录首屏单次 LCP 360 ms，帧间隔 P95 16.7 ms，JS 堆 4.1 MB，冷启动长任务 1 次。宿主机 Go 基准测 20,000 次合并广播，P99 0.9997 ms。项目性能门禁 6 项通过、0 项未达标；未采集 INP P75、WebSocket 高频推送期间的浏览器长任务、Lighthouse、仪表盘接口 P99。冷启动长任务不代替推送压测。没有测量真机、生产 NAS 或真实账号的表现。

## 复测方法

本机保留镜像 `ptp-ux-local:1226c`。以本机已有的 `ghcr.io/gntv456/pt-patronus:1.03.35` 为运行环境，将构建后的 `frontend/dist` 放入后端临时副本 `internal/web/dist`，使用 `GOOS=linux GOARCH=amd64 CGO_ENABLED=0` 编译 `./cmd/ptpatronus`，覆盖镜像中的 `/app/ptpatronus`。未从头重建基础依赖。已比对 835 个非测试 Go 文件和 244 个前端产物，均与打包输入一致。镜像、程序和入口文件的摘要见 [build 记录](docker-evidence.json)。

以下在仓库根目录用 PowerShell 执行，要求本机已安装前端依赖、Chromium，并有上述本地镜像和 `node:22-alpine`。使用空闲端口 18489，独立 Compose 项目和新卷。[复测模板](compose.test.yml)把原先另行启动的模拟下载器放入同一个 Compose 项目；[浏览器配置](docker-e2e.config.cjs)不启动开发服务器。测试提高登录与全局限额以支持连续刷新，代理指向不可用地址以模拟外部数据源离线。

```powershell
$review = Join-Path $PWD 'docs/ux-review-2026-12-26'
$project = 'ptpreview' + [guid]::NewGuid().ToString('N')
$file = Join-Path $review 'compose.test.yml'
$env:E2E_AUDIT_DIR = Join-Path $PWD ".tmp/$project"
$env:UX_ENT = 'false'
docker compose -p $project -f $file up -d --wait
if ($LASTEXITCODE -ne 0) { throw '测试环境未就绪' }
Push-Location frontend
try {
  $env:UX_NARROW = '0'
  npm run e2e -- -c "$review/docker-e2e.config.cjs"
  if ($LASTEXITCODE -ne 0) { throw '桌面回归失败' }
  $env:UX_NARROW = '1'
  npm run e2e -- -c "$review/docker-e2e.config.cjs"
  if ($LASTEXITCODE -ne 0) { throw '窄屏回归失败' }
} finally {
  Pop-Location
  Remove-Item Env:UX_NARROW
}
node scripts/check_perf.mjs --results "$review/docker-perf.json"
```

保留同一项目和数据卷，设置 `$env:UX_ENT = 'true'` 后再执行 `docker compose -p $project -f $file up -d --wait`。登录并检查站点和下载器仍存在，打开 `/entertainment` 和 `/entertainment/overview` 查看响应。完成后执行 `docker compose -p $project -f $file down -v` 清除该临时项目和测试卷。上述性能命令只重新判定已存数据。其余模块的独立检查见[第一轮记录](README.md)。
