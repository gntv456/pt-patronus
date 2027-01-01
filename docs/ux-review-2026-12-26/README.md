# PTPatronus 用户体验验收 · 2026-12-26

**最新结果：[PT 导航、搜种与下载体验](apple-navigation.md) · [入口距离实测](apple-navigation/navigation.md) · [75 个入口双引擎复测](apple-navigation/pages.md)**。

**交互专项：[搜索与表单交互复审](apple-interactions.md) · [逐场景对照](apple-interactions/matrix.md) · [75 个入口双引擎复测](apple-interactions/pages.md)**。

**全局导航与移动端：[Apple 界面复审与前后对照](apple-design.md) · [75 个入口双引擎验收表](apple-design/pages.md)**。

**上一轮：[全页面体验复测](all-pages.md) · [75 个入口逐页表](all-pages/pages.md)**。

第二轮：[本机与 Docker 验收](docker-acceptance.md)。已在隔离的 Docker 容器中验证首登、重建保留数据和娱乐开关，ESLint 警告从 376 条降至 0。外部监护源未返回有效监护数据时，页面优先保留快照，无快照则显示明确标注的本地目录。

以下是第一轮实测记录，保留当时的失败项、截图与原始计数，便于对照第二轮修复。

## 第一轮：用户体验对照

本轮优先修复会让用户误判数据、漏掉告警或无法继续操作的问题。最严重的两处是：一个站点连接超时时，仪表盘仍说“当前运行正常”；新站点还没产生统计记录时，刷新列表看起来像配置丢失。两处都已在本地构建里复测通过。

基准：`a25d8eb8`（1.03.35）。优化后：本次工作区源码，本地编译，未发布。测试使用独立数据库和测试数据。

[浏览器前后观察值](evidence.json) · [逐项测试输出摘录](checks.txt) · [逐页巡检记录](runtime-audit.json) · [构建体积](bundle-size.json)

## 用户能看到的差异

| 场景与输入 | 优化前实测 | 优化后实测 |
| --- | --- | --- |
| [两个站点，一通一断](health.png) | 图表显示 50% 在线，但健康条显示 0/2、异常 0，待办报正常 | 1/2 联通，异常 1，待办点名超时站点。另用实时推送验证三个区域只发起一次检测 |
| [刷新已配置、还没有统计的站点](return-sites.png) | 未请求站点清单，页面显示“暂无站点” | 请求清单 1 次，显示测试站。新增已启用站点只触发该站的统计请求 |
| [种子直达链接，站点响应延迟 450 ms](torrent.png) | 关键词已填入，检索请求 0 次 | 发出 1 次检索并明确显示无匹配。等待期间重新提交关键词，只检索新词 |
| [零站点打开影视链接](media.png) | 检索请求 0 次，仍要求输入关键词 | 请求 1 次，展示模拟结果 Orion。未登录时先登录，仍回到带关键词的原地址 |
| [仪表盘](dashboard.png)、[订阅](subscriptions.png)、[搜索范围](load-sites.png)读取失败 | 各页重试按钮均为 0，部分页面显示为零或空列表 | 各页均有 1 个重试入口。趋势单独失败时总览仍可读，重试后总览共请求 1 次、趋势 2 次 |
| [首次使用的空库](onboarding.png) | 仍请求工作台 1 次，第三步是刷新空数据 | 工作台、趋势请求均为 0。可直接打开站点表单、下载器表单或影视搜索；关闭表单刷新不会再弹 |

截图来自 Chromium，按对应区域裁剪并加前后标题。健康对照图把同一页面的健康条、图表和待办放在一起，便于核对。截图使用缓存状态，自动化用例另测实时更新。`evidence.json` 中 `observed.rows` 的 `hits` 只计检索请求，`retry` 是可见重试按钮数，`failures` 是命中故障模拟的次数。旧版站点页未请求清单，所以该项为 0。

另修复了登录限流误报停机、下载器加载失败显示零值、娱乐与监护室读取失败后缺少持续提示的问题。登录检查遇到 429 时可保留输入重试，未改变服务端限额。部署文档改为先将模板保存为 `docker-compose.yml`，修改管理员密码后再启动。版本检查会拒绝与更新清单不一致的镜像；隔离副本中的 `1.03.34` 被拒绝，同步至 `1.03.35` 后通过。

## 验收批次和覆盖边界

| 批次 | 结果 | 实际验证 |
| --- | --- | --- |
| A · 开发服务上的完整浏览器套件 | 30/30，含登录准备，无跳过 | 覆盖站点创建与刷新、跨站搜索结束、模拟 qBittorrent 创建/测连/推送/任务出现、订阅增删、语言、会话和界面巡检。这批在最后补充健康状态、外部接口与限流修复之前完成 |
| B · 最终 Go 程序内嵌构建，桌面 | 13/13 | 登录准备及 [12 条用户流程](../../frontend/e2e/customer-journey.spec.ts)，包括 429、502、503、慢响应、异常恢复和检测一致性 |
| C · 同一程序，390 × 844 | 13/13 | 同一组流程，启用触控、深色偏好、减少动态效果。Chromium 模拟视口 |
| D · 重新启动，默认登录限额 | 2/2 | 登录准备及未登录访问影视链接，验证正常回跳和自动检索 |

各批存在重复用例，不相加。A、B、C 为避免高频刷新干扰，使用仓库测试设置 `LOGIN_RATE_PER_MIN=1000`。早期连续刷新曾触发默认限流，故将正常登录单独复测，错误提示用可重复的 429 响应验证。

- **界面巡检**：34 条路由各测浅、深色，共 68 组，每组至少 51 段文本和 83 个交互元素。脚本记录的低对比度、小点击区、无名称控件、未测量和不稳定路由均为 0。390 px 下 34 页横向溢出均为 0；开启减少动态效果后未检出无限循环动画。此次加强了[巡检脚本](../../frontend/e2e/apple-audit-all.spec.ts)，正文或控件没加载出来不能再按通过处理。
- **实际服务失败**：A 批记录了 12 次 HTTP 失败。娱乐与娱乐总览各 4 次 503，监护室 4 次 502，对应的控制台记录也保留在 JSON 中。B、C 验证了失败时显示原因、点击重试后恢复、成功返回空数据才显示空态。外部服务恢复情况仍未验证。
- **前端**：最终 Vitest 139 个文件、717 项通过。构建、类型检查、样式检查及 695 个 UI 文件的静态检查通过。ESLint 全量 0 错误、376 警告；本轮变更的 23 个 `src` 下 Vue/TS 文件单独按零警告要求通过。
- **其他模块**：Go 短测 76 个包通过，另 5 个无测试文件，`go vet` 通过。Flutter 263 项通过，静态分析无问题。浏览器扩展 19 项、插件 18 项、Python SDK 14 项、TypeScript SDK 3 项通过。扩展内嵌副本 42 个文件一致。
- **体积与性能**：首屏 JS gzip 156.6 KB，仓库基线 154.3 KB，预算 300 KB；主入口 65 KB，预算 150 KB。仅采集静态体积，未采集 LCP、交互延迟、内存等其余 8 项，不能据此判断真实设备上的加载速度。

## 如何复测

在已安装依赖和 Playwright Chromium 的环境中运行。以下为 PowerShell，起点是仓库根目录。使用独立数据目录，要求测试端口 5173、8089、8099 空闲，避免复用现有服务。

```powershell
$runDir = Join-Path ([IO.Path]::GetTempPath()) ("ptp-review-" + [guid]::NewGuid())
$env:E2E_DATA_DIR = Join-Path $runDir 'data'
$env:E2E_AUDIT_DIR = Join-Path $runDir 'audit'
$env:CI = '1'
Set-Location frontend
npm run typecheck
npm test -- --maxWorkers=4 --minWorkers=1
npm run build
npm run e2e -- --retries=0
```

单独验证新增流程可在 `frontend` 执行 `npm run e2e -- customer-journey.spec.ts --retries=0`。当前文件已包含最后新增的用例，因此重新执行全套时项目数会多于 A 批。A 批的下载器模拟见 [core-flow.spec.ts](../../frontend/e2e/core-flow.spec.ts)。

B、C、D 使用后端源码临时副本，将 `frontend/dist` 复制到副本的 `internal/web/dist`，在副本运行 `go build -o PTPatronus-review.exe ./cmd/ptpatronus`。Playwright 使用此程序代替 Vite，设置 `APP_ENV=release`、独立 `DATA_DIR`，连接本机 `127.0.0.1:18489`，串行运行登录准备和上述用户流程。D 批移除登录限额覆盖，只选“未登录访问”用例。

其他检查可从仓库根目录运行：

```powershell
node scripts/check-version-sync.mjs
python scripts/check-user-facing-links.py
docker compose -f docker-compose.example.yml config --images
node scripts/check_perf.mjs --results docs/ux-review-2026-12-26/bundle-size.json
Set-Location backend
go test ./... -short -timeout 15m
go vet ./...
Set-Location ../mobile
flutter analyze
flutter test
```

第一轮未连接真实 PT 账号、生产 NAS、实际下载器或移动真机。当时仅检查 Docker 配置解析与镜像版本，容器启动与持久化已在[第二轮](docker-acceptance.md)验证。
