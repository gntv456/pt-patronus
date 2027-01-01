# 全页面体验复测 · 2026-12-26

**75 个 Web 入口 × 两种屏幕，150 组通过。** 本轮主要处理手机上看不见按钮、读取失败却像空列表、设置链接错位，以及浏览器标签难以区分。下方是同一场景的实际截图。完整记录：[75 行逐页表](all-pages/pages.md) · [150 组测量](all-pages/pages.json) · [测试摘录](all-pages/checks.txt) · [镜像核对](all-pages/build.json)。

| 用户能感知的问题 | 优化前 → 复测 | 处理 |
| --- | ---: | --- |
| 正文横向溢出 | 7 组 → 0 | 360 像素下，助手 27、监护室 411、工作流编辑器 276、运维磁盘 90、进程 260、SSH 315、终端 384 像素，复测均为 0。 |
| 正文外的按钮、链接或输入框 | 10 组 → 0 | 云盘、NAS 允许操作换行，保留按钮文字；运维自动滚动到当前标签。 |
| 标签页标题只有产品名 | 98 组 → 0 | 语言包就绪后更新标题，切换语言时同步；同一设置页内的子面板共用设置页标题。 |
| 多个主内容区域 | 16 组 → 0 | 运维子区域改为与选中标签关联的面板，方向键能切换并移动焦点。 |
| 4 个列表首次读取失败 | 0/4 → 4/4 有就地重试 | RSS、工作流、刷流、适配器健康显示原因；仅成功后才显示空数据。插件视图也能从失败重试到内容加载成功。 |
| Flutter 360×800 离线挂载 | 43/46 → 46/46 | 备份标题最多超出 130 像素，辅种 25，监护室 4。改用弹性标题和紧凑徽标，保留语义说明。 |
| 独立插件页面 | 8/9 → 9/9 | 小米路由器插件在 300 像素容器中曾多出 36 像素，修正网格最小宽度、长名称和表单。 |

## 关键用户路径

- 进入设置：`?tab=ocr` 直达连接 → OCR；旧 `?section=about` 与新的 `#about` 定位到扩展下载区；`?section=media&tab=logs` 回到媒体质量。单次导航同步两级标签，刷新可恢复，保留无关参数。Radarr 和 Sonarr 字段改为当前站点的 `/api/v3` 完整地址。普通用户访问受限标签时，回退到可用面板。
- 请求失败：拦截首次读取，返回模拟 503，断言失败说明和重试可见、空状态不出现。点击一次后返回成功数据，校验请求次数和恢复内容。插件另检查内嵌内容确实可见；切换插件时丢弃旧请求结果。[故障与深链现场](all-pages/recovery.json) · [交互测试](../../frontend/e2e/customer-recovery.spec.ts)。
- 单站监护室：上游不可用时允许回退本地目录，过期快照和目录分别标明，支持重试。没有实时数据时，不能据此判断站点健康。
- 触屏：360 像素下助手可输入、发送键完整可见；工作流支持点击添加节点，实测一次点击只添加一个。运维终端直达时标签可见，向左切换后 SSH 标签获得焦点。

## 回归结果

| 运行项 | 验收结果 |
| --- | --- |
| Docker Chromium | 桌面 43/43（6 分钟）；390×844 深色触控 21/21（43.2 秒）。两组均含登录准备，窄屏包含重复用例，其中输入与节点用例进一步缩窄至 360。不相加作为独立场景数。 |
| 独立运行时检查 | [34 条路由 × 2 主题，另 34 次窄屏](all-pages/runtime.json)。已测维度中低对比度、过小目标、无名称控件、未测项目、越界、脚本与接口异常均为 0。该套件与包含离线市场的 75 入口巡检范围不同。 |
| 前端 | Vitest 139 个文件、718 项通过；收起故障空卡片后再验相关 14 项。构建、类型、ESLint 零警告、样式、697 文件 UI 检查、行宽行数和 Git 空白检查通过。 |
| Flutter 与扩展 | Flutter 分析无问题，309 项通过（含 46 项页面矩阵）。扩展 134 项测试及 21 项界面检查通过。 |

首次整套运行时，退出测试使同一账号之前的登录状态全部失效，导致其后的 7 个新增用例回到登录页。已按项目约定将这组测试排到退出之前，新建一次性库后整套通过。逐页脚本也修正了对 iframe 注入本地语言偏好的问题，未修改插件沙箱。

## 截图对照

左右分别为优化前与优化后。截图来自隔离 Chromium；窄屏采用英文深色以检验较长标签，RSS 使用中文模拟接口失败。只添加标题和左右标注；RSS 图裁取正文顶部。

![助手输入与发送](all-pages/assistant.png)
![RSS 失败与重试](all-pages/rss.png)
![工作流编辑器](all-pages/workflow-editor.png)
![运维终端](all-pages/ops-center-terminal.png)
![监护室筛选](all-pages/savept.png)
![NAS 设备](all-pages/nas-server.png)
![云盘操作](all-pages/cloud.png)
![小米路由器插件](all-pages/ptp-miwifi300.png)

## 范围与判断方法

- 本轮基于 `a25d8eb8`（1.03.35）及此前工作区优化。浏览器基线为前一轮本机镜像 `ptp-ux-local:1226c`，最终为 `ptp-ux-local:pages1226-final`。用同一基础镜像的运行环境，临时副本中嵌入新构建的前端后重新编译 Go 程序，详见[前一轮打包方法](docker-acceptance.md)。本轮核对 835 个 Go 源文件与 244 个构建产物，差异均为零。
- Web：36 个有组件的命名路由、8 个兼容重定向，另加 18 个设置面板、7 个运维面板、5 个站点面板及插件市场。每个入口在 1360×900 中文浅色、360×800 英文深色触控下独立打开，均开启减少动效。检查正文、标题、目的地址、面板选中状态、脚本异常和 HTTP 错误。检查外层文档与主滚动区，另测正文控件右边界，排除特意可滚动的表格、控件内部滚动容器、标签轨道和画布。列出的“0”只针对这些量测，不能推断所有弹窗、设备和数据组合均已验证。
- 离线场景：插件市场在两个视口均返回预期 502，必须有重试入口才通过。样本站点通过本地响应提供，基线虚构网址导致 12 次图标 404，最终改用无网址的样本。这是测试数据变化。插件视图基线模拟 503，最终验证本地示例成功加载；失败恢复由独立交互用例验证。两种样本差异均不计作线上服务恢复。单站监护室两次 502 则通过本地目录回退解决。
- 独立插件：CloudDrive2、小米路由器、External Demo 在 300、360、1024 像素下运行，使用本地模拟宿主接口，验证卡片渲染、刷新或计数器交互以及横向溢出。[9 组插件数据](all-pages/plugins.json)。扩展弹窗和选项页用模拟浏览器接口验证，含 200% 字号、可访问名称及显隐切换。未对真实路由器、云盘或 NAS 下发命令。
- Flutter：[页面矩阵](../../mobile/test/page_matrix_test.dart) 使用测试绑定阻止真实网络，挂载 46 个普通页面并检查渲染异常。本机曾残留指向旧 Git 缓存的 Windows WebView 依赖索引，已按锁文件离线恢复并复测，插件警告消失。项目另有 2 个原生页面 `inapp_webview_page.dart`、`webview_login_page.dart`，按照本机和 Docker 范围，未做真机内嵌浏览器、登录回跳或系统权限验证。

## 复测命令

根目录 PowerShell，要求已安装前端依赖、Chromium、Flutter、Docker Desktop，已有上述本机镜像与 `node:22-alpine`，端口 18489 空闲。只使用下面新建的隔离测试库，测试会增删样本站点、订阅和模拟下载器。先做页面巡检，再执行业务套件，退出登录会让先前保存的测试会话失效。

```powershell
$review = Join-Path $PWD 'docs/ux-review-2026-12-26'
$project = 'ptppages' + [guid]::NewGuid().ToString('N')
$file = Join-Path $review 'compose.test.yml'
$env:UX_IMAGE = 'ptp-ux-local:pages1226-final'
$env:E2E_AUDIT_DIR = Join-Path $PWD ".tmp/$project/hig"
$env:UX_ENT = 'false'
$env:UX_NARROW = '0'
docker compose -p $project -f $file up -d --wait --wait-timeout 100
if ($LASTEXITCODE) { throw '未能启动测试容器' }
try {
  npm --prefix frontend run e2e -- -c "$review/docker-e2e.config.cjs" --project=setup
  if ($LASTEXITCODE) { throw '测试登录失败' }
  node frontend/e2e/audit-pages.mjs ".tmp/$project/pages"
  if ($LASTEXITCODE) { throw '逐页检查失败' }
  npm --prefix frontend run e2e -- -c "$review/docker-e2e.config.cjs"
  if ($LASTEXITCODE) { throw '桌面套件失败' }
  $env:UX_NARROW = '1'
  npm --prefix frontend run e2e -- -c "$review/docker-e2e.config.cjs"
  if ($LASTEXITCODE) { throw '窄屏套件失败' }
} finally {
  docker compose -p $project -f $file down -v
  Remove-Item Env:UX_NARROW, Env:UX_IMAGE, Env:UX_ENT, Env:E2E_AUDIT_DIR
}
node frontend/e2e/audit-plugin-views.mjs ".tmp/$project/plugins"
node --test --test-concurrency=3 'extension/test/*.test.mjs'
node extension/test/ui-findings-verify.mjs
npm --prefix frontend test -- --maxWorkers=3 --minWorkers=1
Push-Location mobile
try {
  flutter pub get --enforce-lockfile
  flutter analyze --no-pub
  flutter test --no-pub -r expanded
} finally { Pop-Location }
```
