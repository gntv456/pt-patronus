# PTPatronus · 视觉与交互验收 · 2026-12-26

这轮围绕一个具体目标：第一次来，能看出当前缺什么、下一步点哪里；有数据后，能找到操作并从筛选或失败中恢复。

**验收结论：** 83 个 Web 地址在两种宽度、两种浏览器上共 332 个组合，逐项复核后均通过。Chromium 一次通过 166 项；WebKit 首轮通过 105 项，单页复测通过 58 项，最后 3 项单独复测通过。高负载下存在过超时，结果不代表所有环境中的加载速度。另有 166 张修改前基线截图。

[逐页对照图库](apple-visual/index.html)　·　[83 个地址的任务与结论](apple-visual/review.md)　·　[截图清单](apple-visual/pages.md)　·　[面板与标签清单](apple-visual/coverage.md)　·　[移动端清单](apple-visual/mobile.md)

![文件接入与勋章筛选前后对照](apple-visual/images/comparison.png)

## 从用户路径复现的问题

| 位置 | 复现场景 | 这次改动与检查 |
|---|---|---|
| 站免、考核 | 从站点详情带条件进入；目标站点无数据时，“显示全部”清了活动状态，仍受站点限制。 | [修改前](apple-visual/images/old-freeleech.png) → [一次清除后](apple-visual/images/new-freeleech.png)。清掉站点和状态，保留无关查询参数；刷新仍显示结果。 |
| 勋章墙 | 有 1 枚可购买勋章，切到“佩戴中 (0)”后下方留白。 | [修改前](apple-visual/images/old-medal.png) → [修改后](apple-visual/images/new-medal.png)。给出原因和清除按钮，实点后恢复 Aurora 卡片。 |
| 公告、站免、考核、消息、勋章墙、求种、后宫 | 空库只说明要先添加，用户需要自己寻找站点管理。 | [首次使用](apple-visual/images/new-assessment.png)。7 页各自实点到添加表单；另测已有站点时打开管理页，清单读取失败时原地重试。 |
| 站点筛选 | 长名称被截断；关闭搜索后，重开仍受上次关键词限制。 | [长名称卡片](apple-visual/images/new-long.png) · [选择器](apple-visual/images/new-picker.png)。窄屏单列换行，标出已选数量，搜索无匹配可清空；关闭重开保留选择、清掉搜索词。 |
| 运维中心 → 磁盘、进程、SSH、终端 | 原来窄屏横向隐藏部分入口。无主机时仍显示 `0` 和无法使用的操作。 | [八个入口](apple-visual/images/new-ssh.png) → [预选 SSH 的表单](apple-visual/images/new-host.png)。四页分别模拟读取失败、重试、只有本机设备；点击后确认服务器表单已选 SSH，关闭再从 NAS 正常添加时不沿用。 |
| 文件、运维文件、设置中的文件连接 | [原提示](apple-visual/images/old-files.png)重复，360 像素宽时内层内容比可视区域多 90 像素。 | [统一入口](apple-visual/images/new-files.png)。三处实点打开添加表单并取消；空库、无权限、列表失败分别处理。 |
| 媒体详情、站点详情、工作流编辑器、Compose | 图标和翻译同时带箭头；直接访问媒体详情后，返回可能退回空白页。 | 去掉文案中的重复箭头；有站内历史则返回来源，没有则回到影视搜索。工作流窄屏按钮与节点最小高度从 40 调整到 44 CSS 像素。 |

[修改前复现记录](apple-visual/repro.json) · [本轮改动文件摘要](apple-visual/changes.json) · [新增浏览器验收脚本](../../frontend/e2e/audit-next-step.mjs)

## 手动复查入口

下列链接打开验收截图。要自己操作，可在测试环境按对应路径复查；表单打开后取消即可。

1. 在没有站点的测试库打开[公告](apple-visual/index.html#24)，点击“添加站点”，应直接看到表单。已有站点但尚无公告时，应该能进入站点管理。
2. 从站点详情进入[站免](apple-visual/index.html#23)或[考核](apple-visual/index.html#36)，选择无结果的状态，清除筛选再刷新。站点和状态限制都应解除，其他参数保留。
3. 在[勋章墙](apple-visual/index.html#37)选一个计数为零的分类，点击“清除筛选”。应重新看到已有勋章。
4. 将浏览器缩窄至 360 像素，进入[运维 → SSH](apple-visual/index.html#68)。八个入口应同屏可见；没有 SSH 主机时，点击“添加 SSH 主机”应直接进入预选 SSH 的表单。取消后从 [NAS](apple-visual/index.html#19) 普通添加，表单应恢复默认。
5. 在没有存储的环境打开[文件](apple-visual/index.html#41)，应只有一处说明和添加入口，说明完整显示。点击添加并取消后，不应产生新存储。
6. 在新标签页直接打开[媒体详情](apple-visual/index.html#16)，使用页面内的返回按钮，应进入影视搜索；从站内列表打开时，应回到来源页。

## 设计取舍

参考 Apple Design 技能中的 HIG 对应原文，将原则用于跨平台界面；以下数值是本项目的 Web 验收口径，不等于原生 iOS 认证。

- `layout.md › Visual hierarchy`：“Order content by relative importance.” 暂无站点时，把下一步放在空态说明旁；有结果时才提供相应筛选。
- `toolbars.md › Best practices`：“Choose items deliberately to avoid overcrowding.” 运维中心是八个同级目的地。窄屏分两行固定展示，让最后一个入口也可直接点击。
- `buttons.md › Best practices`：“Make buttons easy for people to use.” 窄屏关键入口按 44 × 44 CSS 像素测量，桌面按 28 × 28 测量，避免只放大图标。
- `typography.md › Ensuring legibility`：“Test legibility in different contexts.” 用中文、英文、长站名、深浅外观和放大文字复测；长站名在选择前即可辨认。
- `writing.md › Best practices`：“Be clear.” 分开写无配置、无结果、读取失败和权限不足；不要用空列表替错误作解释。

## 证据如何理解

- 盘点覆盖 230 个 Vue 文件和 47 条路由声明，包含 36 个命名页面、8 个命名重定向、布局和两个未命名重定向。根地址与未知地址由跳转专项检查。
- 面板按源码声明计数。207 处中有 103 处关联到页面流程，其余 104 处由组件样本、文件页实点、运维向导等覆盖。关联页面不等同于逐一触发所有内部按钮。旧组件与动态生成的标签也不重复记为页面。
- 新增任务用 360 中文、320 英文、1360 英文，Chromium 和 WebKit 每组 56 项。每组记录 15 个目标的坐标及八个运维标签的边界。另有键盘、焦点、表单、退出与 2 倍文本专项，2 倍文本并非全部页面全元素。见 [Chromium](apple-visual/next-step-chromium.json) / [WebKit](apple-visual/next-step-webkit.json)。
- 图库按地址计数，同一页面不同分区、直达链接和兼容跳转会分别出现。1360 × 900 是桌面中文浅色，360 × 800 是窄屏英文深色。图中不含真实账号或真实站点数据。修改前只取 Chromium；新旧页面对比请选相同尺寸和浏览器。切换到 WebKit 可核对引擎差异。
- 测试使用隔离数据，站点、种子、设备、插件和失败场景使用本地样本或拦截响应。插件市场离线时允许 502 的前提是市场页展示重试动作；市场加载成功、失败后保留旧列表等另用可控响应验证。英文模式下，插件、工作流节点或诊断信息中的部分内容可能保留来源语言。
- Flutter 为离线界面测试，内嵌 WebView 只验外壳。未连接手机实机、真实 PT 站点、远程主机和云盘；未对每个业务按钮执行真实写入。以下结论只适用于已列明的页面、样本与步骤。

## 验收记录

| 本轮检查 | 已核实结果 | 查看证据 |
|---|---|---|
| 前端 | 139 个测试文件，718/718 通过；类型、ESLint、CSS、UI 基线、长度检查通过 | [单测](apple-visual/frontend.log) · [UI 基线](apple-visual/ui.log) · [退出记录](apple-visual/checks.log) |
| Docker 业务流程 | Chromium 桌面 43/43，窄屏 21/21 | [桌面](apple-visual/desktop.log) · [窄屏](apple-visual/narrow.log) |
| 视觉和可访问性 | 34 页 × 浅深色，68 组，共 7,704 个文字候选、7,876 个交互元素。脚本未报告低对比、过小、无名称、无法测量和横向溢出；另查 34 个窄屏布局 | [运行记录](apple-visual/runtime-audit.json) |
| 新增路径与键盘 | 新增 336 项；键盘、输入与焦点每种浏览器各 497 项 | [键盘 Chromium](apple-visual/interactions-chromium.json) · [WebKit](apple-visual/interactions-webkit.json) |
| Flutter | 65 页 × 4 规格，含清单校验共 261/261；减少动态效果 3/3 | [离线矩阵](apple-visual/matrix.log) · [减少动效](apple-visual/motion.log) |
| 其他入口 | 浏览器扩展单测 134/134、界面 55/55；3 个独立插件 × 3 个尺寸均通过 | [扩展单测](apple-visual/extension-tests.log) · [界面](apple-visual/extension.log) · [插件](apple-visual/plugins.json) |
| 侧栏 | 两个浏览器各两组，36 个入口逐个打开，验证当前标记、收起、置顶和偏好保留 | [Chromium](apple-visual/links-chromium.json) · [WebKit](apple-visual/links-webkit.json) |
| 文件和向导 | 每种引擎分别在两种宽度完成文件操作 20 项，包含取消不写入、失败可重试、陈旧响应不覆盖列表；另走完 6 步向导并取消 | [文件](apple-visual/files-webkit.json) · [向导](apple-visual/wizard-webkit.json) |
| 导航与恢复 | 每个浏览器 54 项导航，另有 29 项恢复检查，验证限定下载器、缺失目标反馈、部分成功和重试 | [导航](apple-visual/navigation-webkit.json) · [恢复](apple-visual/recovery-webkit.json) |
| 详情切换 | 两种浏览器、两种宽度各检查 14 个标签，包含种子和容器详情 | [Chromium](apple-visual/detail-chromium.json) · [WebKit](apple-visual/detail-webkit.json) |
| PT 用户路径 | 管理员与普通用户，两种宽度；每个浏览器 99 项，包含添加站点、绑定下载器、云盘规则和权限对应入口 | [Chromium](apple-visual/flows-chromium.json) · [WebKit](apple-visual/flows-webkit.json) |
| 娱乐分区内的独立视图 | 44 个视图 × 320、360、1360 像素 × 两种浏览器共 264 次；检查入口、内容、选中状态、点击尺寸和溢出，未逐局验证游戏逻辑 | [Chromium](apple-visual/views-chromium.json) · [WebKit](apple-visual/views-webkit.json) |
| 搜索入口 | 两种浏览器、两种宽度下，中文输入法确认前无查询，确认后仅查一次；未接入站点时可直达添加表单 | [Chromium](apple-visual/search-entry-chromium.json) · [WebKit](apple-visual/search-entry-webkit.json) |
| 全局导航 | 两种浏览器各 16 组。Chromium 210 项，WebKit 204 项；Chromium 额外模拟了提高对比度和降低透明度 | [Chromium](apple-visual/shell-chromium.json) · [WebKit](apple-visual/shell-webkit.json) |
| 跨页任务 | 两种浏览器中英文、桌面与窄屏共 104 次指定目标直达，核对分区与焦点；另测普通用户隐藏插件市场 | [Chromium](apple-visual/tasks-chromium.json) · [WebKit](apple-visual/tasks-webkit.json) |

## 镜像与证据

最终本机镜像 `ptp-ux-local:visual1226`，ID 为 `sha256:78496d589ea98514f6ec95fb2c2006729776814582e083b53d4051ff74daa9f7`。构建清单中有 835 份 Go 生产源码、253 份前端构建产物。嵌入目录与本机前端产物逐文件比对零差异，两个测试容器的镜像、二进制和首页摘要一致。[构建记录](apple-visual/build.json) · [前端摘要](apple-visual/artifacts.json) · [首页、健康检查、详情地址响应](apple-visual/response.json)

### 首次未通过的记录

1. 文件侧栏合并空态时，原有 4 项测试发现权限和加载错误提示丢失。恢复侧栏在独立使用时的反馈，完整文件页由父层统一展示。原用例单独重跑 5/5，完整前端单测也通过。较早镜像另有 5 次 WebKit 超时，按相同地址与尺寸在最终镜像对照。[最初失败](apple-visual/rechecks.json) · [侧栏复测](apple-visual/sidebar.log)
2. 最终镜像的英文桌面组曾在站点选择器处等待超时，单组再跑时在媒体详情导航处超时；320 英文键盘组曾在页面导航时超时。分别单独复跑，通过 56 项与 62 项。保留[初次记录](apple-visual/first-next-step.json)、[当时截图](apple-visual/images/timeout.png)、[第二次记录](apple-visual/repeat-wide.json)、[键盘初次记录](apple-visual/first-interactions.json)。

3. WebKit 桌面告警抽屉的首次测量在打开 300 毫秒后读到横坐标 1360–1780，紧接着的截图中抽屉已经完整出现。原条件单独复测，77 项通过；同一时点测得 940–1360，内容裁切为 0。记录说明首轮出现过显示延迟，不能用后续通过推断高负载下一定不会出现。[原始坐标](apple-visual/first-panels.json) · [紧接着的截图](apple-visual/images/first-alert.png) · [复测坐标](apple-visual/panels-webkit.json) · [复测截图](apple-visual/images/retry-alert.png)

4. 首轮 WebKit 同时开三个页面时 61 项超时。逐页复测后，剩下大模型网关桌面、Servarr 窄屏、字幕窄屏三项，继续单页复测通过。保留原来的加载超时、点击与布局断言，成功的截图按地址和宽度配对。首次失败和复测不重复计入通过数。[首次 166 项](apple-visual/original-pages-webkit.json) · [分轮记录](apple-visual/page-attempts.json) · [复测 61 项](apple-visual/retry-pages-webkit.json) · [浏览器批次退出码](apple-visual/browser-exits.log)

### 如何复查

在项目根目录运行：

```powershell
node docs/ux-review-2026-12-26/apple-visual/verify.mjs --workspace
```

此命令用 Node 内置模块核对 [SHA-256 清单](apple-visual/SHA256SUMS)、路由与截图、面板覆盖、断言、失败和复测对应关系，还会核对 32 个工作区文件的验收版本。只复核已归档的结果时去掉 `--workspace`。该命令不会重新执行浏览器、Flutter 或 Docker 测试。完整图集的打开、搜索、清空、切换与图片尺寸检查见[图库验收](apple-visual/reader-check.json)。

侧栏单测独立挂载时有 `SptIcon` 组件解析警告。生产构建由 Vite 自动导入，已检查文件管理脚本中对图标模块的引用及其 JS、CSS 产物。该警告保留在侧栏复测日志中。

站点考核和辅种在 WebKit 的部分首屏截图里仍可见加载层。图库 70 和 72 默认展示[等待加载完成后的 4 项复查](apple-visual/settled-webkit.json)，原始首屏仍可单独查看。补拍不增加通过数。
