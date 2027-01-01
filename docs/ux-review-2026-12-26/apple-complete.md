# PTPatronus 页面与交互验收 · 2026-12-26

版本 1.03.35 · 本机与隔离 Docker · [打开可搜索验收页](apple-complete/index.html) · [Web 逐页表](apple-complete/pages.md) · [移动端逐页表](apple-complete/mobile.md) · [弹窗与标签索引](apple-complete/panels.md)

本轮从页面源码反查入口，再按实际任务做交互测试。走查覆盖仓库中识别到的全部命名路由、移动端页面与独立娱乐视图、扩展分区和独立插件。可搜索索引包含 202 条记录，包含跨端重复功能和子入口。全量指页面清单；不代表每一个业务分支、每个弹窗都在真实设备上操作过。

![云盘默认选中和任务入口前后对照](apple-complete/cloud.png)

## 用户能感知的变化

| 优先级 | 旧行为 | 新行为和复验证据 |
| --- | --- | --- |
| P0 | 新安装时助手配置返回空工具列表，打开配置报 `null.length`；自选工具清空后保存可能变为全开 | 统一空值。自选为空时停在权限页并阻止提交。两个引擎均检查了 3 个标签和零写入。[对照](apple-complete/assistant.png) · [操作记录](apple-complete/paths-webkit.json) |
| P0 | 进入二十一点直接发起新局；空奖品转盘读取越界 | Web 和 Flutter 改为明确点击“新一局”才开始；未开始时其他动作禁用。空奖品时可重新加载。拦截接口核对自动写请求，未连接真实站点。[中间版记录](apple-complete/intermediate-360.json) · [最终记录](apple-complete/views-chromium.json) |
| P1 | 云盘和监控没有选中内容；过期订阅标签空白；告警跳往通用设置 | 外层设置、云盘、过滤规则各自保留选择，旧链接兼容；NAS 切换同步地址、清除旧勾选；告警原地查看并关闭。[监控对照](apple-complete/monitor.png) · [订阅对照](apple-complete/subscriptions.png) |
| P1 | 子功能埋在多层设置里；移动端进入其他功能仍高亮概览 | 全局与设置搜索直达 STRM 规则、STRM 记录、任务队列、自定义规则和规则组；管理员 24 项、普通用户 19 项。移动端增加“更多”，下载器与整理移至第一组。[角色检查](apple-complete/flows-chromium.json) · [移动端点击路径](apple-complete/matrix.log) |
| P1 | 容器卡片子组件样式失效，图标占据屏幕；列表日志、全选、移除未正确转发 | 工作区统一样式，统计图标 22 px，操作图标 16 px。卡片进详情，列表看日志、全选与取消，取消移除未发送写请求。[容器对照](apple-complete/docker.png) · [七个详情标签](apple-complete/docker-detail.png) · [测量](apple-complete/detail-webkit.json) |
| P1 | 整理入口脱离当前目录，筛选未生效；待入库仍有历史的操作 | 整理放到浏览目录中，确认时列出网盘和路径，取消无请求；筛选和任务同步，忽略较慢的旧响应，按列表显示操作。[目录确认](apple-complete/confirm.png) · [整理对照](apple-complete/transfer.png) |
| P2 | 站点标签遮挡，过滤规则空白提示重复，RSS 大小输入挤在一行 | 360 宽站点标签完整可见 3/6 → 6/6；规则空状态 2 → 1；RSS 分行，媒体和 RSS 使用各自操作区。[站点](apple-complete/site.png) · [规则](apple-complete/rules.png) · [RSS](apple-complete/rss.png) |
| P2 | 娱乐快捷栏占据首屏，翻牌区超宽 207 px，另 4 个面板在 320 宽溢出 | 窄屏快捷栏横向滚动，翻牌区改为五列，按钮换行、滚轴随可用宽度收缩；切换同类玩法重置上一项状态。[前后对照](apple-complete/flip.png) · [320 宽中间版](apple-complete/intermediate-320.json) |

**证据口径。** 六组基础对照取自 `nav1226-final` 与本轮镜像的相同视口；助手、RSS、娱乐、容器对照左图为排查中的中间版本，非同一次构建。图片只加标题并排展示。360 宽中文整理页可见按钮高度由 24 增至 44 CSS px；云盘 4 个分区由没有选中项、末项在可视区外，变为默认选中网盘、全部可见。[基线数值](apple-complete/before.json) · [最终数值](apple-complete/panels-chromium.json)。
## 设计依据和验收标准

按 `apple-design` 配套的 Apple Human Interface Guidelines 审查，以下为项目落地决策。`Tab views / Best practices` 和 `Lists and tables / Content`：当前分区唯一、标题对应内容、相关操作紧邻对象。`Modality / Best practices`、`Sheets / Best practices`：保留取消与返回，重要动作明确对象。`Entering data / Best practices` 与 `Loading / Best practices`：分组输入，区分未加载、读取失败、空结果并提供恢复。`Layout / Adaptability`、`Typography / Supporting Dynamic Type`、`Accessibility / Mobility`：大字和窄屏重排、焦点可见、扩大触控目标。延续项目既有浅深色和语义色，选中同时用底色、文字和指示线表达。

Web 的 44 CSS px 是本项目触控专项阈值，与 Apple 的 pt、Flutter 逻辑像素不是同一单位。全站运行时脚本另按小于 20 px 标记极小目标，正文/大字对比度阈值 4.5:1 和 3:1；名称检查按脚本可识别的文字、属性或图片替代文本计算。不能据此推断全站所有按钮均达 44 px，或已通过辅助技术认证。详见 [测量实现](../../frontend/e2e/apple-audit-all.spec.ts)。

## 覆盖和证据

| 检查 | 结果 | 可复查资料 |
| --- | --- | --- |
| 路由与源码 | 47 条路由声明 = 36 个命名页面 + 8 个命名跳转 + 布局 + 2 个未命名跳转。另检查 31 个分区地址，首页和未知地址回到仪表盘 | [源码清单](apple-complete/sources.json) · [全部地址](apple-complete/pages.md) |
| Web | 75 地址 × 2 引擎 × 2 视口 = 300 次。1360 中文浅色、360 英文深色。插件市场四次为 502 可见重试；样本站点和插件按脚本注入 | [Chromium](apple-complete/pages-chromium.json) · [WebKit](apple-complete/pages-webkit.json) |
| 导航与交互 | 36 个侧栏入口 × 4 = 144 次；6 组核心页面 462 项，异常恢复及直达 80 项；8 组搜索和表单交互 × 62 × 2 = 992 项；包含中英文、两倍字号、横屏、输入法和焦点 | [侧栏](apple-complete/links-webkit.json) · [交互](apple-complete/interactions-webkit.json) · [外观](apple-complete/shell-chromium.json) |
| 数据依赖界面 | 44 个娱乐入口 × 3 种宽度 × 2 引擎 = 264 次；下载任务、容器和排行 14 个标签 × 4 = 56 次；NAS 与工作流 9 个入口 × 4 = 36 次 | [娱乐](apple-complete/views-webkit.json) · [详情](apple-complete/detail-chromium.json) · [补充](apple-complete/additional-webkit.json) |
| 运行时审计 | 34 页浅/深色各一次，另测 390 宽。7,772 个文字候选、7,906 个交互元素；低对比度、极小目标、未命名、未测文字、横向溢出及不稳定路由报告为零 | [原始测量](apple-complete/runtime-audit.json) |
| Flutter | 48 个 Page、HomeShell、16 个娱乐 View × 4 种布局 + 1 条点击路径 = 261 项，包含在 524 项全量测试中。修复侧栏品牌、辅种徽标、九宫格、转盘和勋章的大字布局，以及离开后继续弹错 | [页面与源码](apple-complete/mobile.md) · [页面日志](apple-complete/matrix.log) · [全量日志](apple-complete/flutter.log) · [静态分析](apple-complete/analyze.log) |
| 扩展与独立插件 | popup 4 个、选项 11 个分区，各测 360 点击、1024 键盘。界面 55/55，扩展单测 134/134。3 个独立页面 × 300/360/1024 三档宽度 = 9/9 | [导航](apple-complete/extension.json) · [界面](apple-complete/extension.log) · [单测](apple-complete/extension-tests.log) · [插件](apple-complete/plugins.json) |
| 构建与回归 | 前端 139 文件 718 项通过，类型、构建、ESLint、样式、UI、行列门槛和差异检查通过。Docker 桌面 43/43、窄屏 21/21，含每套登录准备。数字有重合，不相加作独立场景计数 | [前端](apple-complete/frontend.log) · [检查](apple-complete/checks.log) · [桌面](apple-complete/desktop.log) · [窄屏](apple-complete/narrow.log) |

**检查与复验记录。** WebKit 首次并发巡检中，固定等待后有 3 个场景报字号或焦点未恢复。改为等初始化完成，要求两倍字号实际达到 28 CSS px（允许 0.1 px 浮点误差），面板从 DOM 移除且焦点回到通知按钮；条件分别限时 2 秒。两端 32 组外观检查通过，Chromium 210 项、WebKit 204 项，增强对比仿真仅在 Chromium。记录证明条件最终成立，不能用来推断 110 ms 内已关闭。[初测](apple-complete/first-shell-webkit.json) · [复验](apple-complete/shell-webkit.json) · [Chromium](apple-complete/shell-chromium.json)。

**边界。** 207 处模板声明中，103 处关联到具体浏览器记录，104 处标为源码检查；包括依赖设备、账号、数据和特定操作的弹窗或内部控件。标签声明数不等于页面数。Flutter 测试使用 iOS 主题，两个 WebView 只渲染外框和示例域名；Playwright WebKit 不等于 iPhone Safari。未实测真机触感、VoiceOver、原生 WebView 登录、真实站点操作和市场在线安装。结果限于记录中的版本、尺寸、环境与样本。

## 离线复核

在仓库根目录运行下列命令，核对归档数据，不会发起网络请求。重新生成源码清单可运行 `node frontend/e2e/audit-inventory.mjs .tmp/recheck`，与归档的 `sources.json` 比对。需重新操作时，浏览器脚本见 `frontend/e2e/audit-*.mjs`，使用隔离空库和独立 Playwright 登录准备；不要指向日常使用的实例。

```powershell
node docs/ux-review-2026-12-26/apple-complete/verify.mjs
```

[镜像与运行二进制](apple-complete/build.json) · [换行后重新构建](apple-complete/rebuild.json) · [校验清单](apple-complete/SHA256SUMS)。镜像 `ptp-ux-local:complete1226`，两组运行实例的 ID 与二进制摘要一致。核对 835 个生产 Go 文件、249 个前端产物；最后一次仅调整模板换行，再次构建的 249 个产物与受测版本逐个一致。未归档登录会话。
