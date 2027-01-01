# PTPatronus 全页面体验复审 · 2026-12-26

[打开 365 条可搜索记录与 9 组前后截图](apple-depth/index.html) · [Web 地址](apple-depth/pages.md) · [控件](apple-depth/panels.md) · [Flutter 界面](apple-depth/mobile.md) · [初验和复测](apple-depth/rechecks.json)

## 结论

本机与隔离 Docker 验收范围内，修复后评级为良好。产品面向管理站点、下载、整理和家庭媒体服务的用户。最值得保留的是“从任务找到对象，再就地处理”：文件名旁有操作，库名旁有扫描，容器模板和参数在同一个创建流程里。不增加一层导航，也不要求用户切换视图寻找同一项操作。

这轮复核以当前代码为准，不沿用上一版的通过数。由 Vue 编译器和 TypeScript 解析器重新枚举 228 个 Vue 文件、47 条路由声明、207 处界面声明，另对照 65 个 Flutter 界面和 5 份独立 HTML。47 条中有 36 个命名页面、8 个命名跳转、一个布局及两个未命名跳转；地址矩阵另外包含设置子页和兼容入口。365 是索引行数（75 + 207 + 65 + 15 + 3），不是 365 个独立页面。

## 影响操作的关键问题

| 级别 | 实测问题与处理 | 复验 |
|---|---|---|
| 严重 | [容器向导](../../frontend/src/components/ops/DockerWizardSteps.vue#L226) 的 6 个增删按钮触发表单默认提交，添加端口就可能刷新，前面输入丢失。明确按钮用途并阻止表单默认提交。 | 从运维页进入，验证六个步骤、第三至五步增删映射和确认页取消，写入 0 次。独立组件另测逐步返回后保留镜像名。[记录](apple-depth/wizard-webkit.json) |
| 严重 | [透明按钮](../../frontend/src/styles/modern.css#L602) 沿用了实心按钮的文字颜色，浅色媒体库里的“生成封面”白底白字。为主操作、危险、成功三类文本按钮分别使用语义前景色。 | 同一组件修改前后的截图见索引；修改后取实际前景和窗口底色，浅色 6.70:1、深色 8.40:1。两种引擎相同。[浅色](apple-depth/images/panel-135.png) · [深色](apple-depth/images/cover-dark.png) |
| 高 | [文件管理](../../frontend/src/views/FileManager.vue#L235) 360 像素下必须横滑才看到操作列，网格没有对应动作。改为两种视图共用菜单，点击文件预览，勾选独立；桌面保留快捷入口，删除放到有分隔线的菜单末尾。修复侧栏输出 `folder` 及工具栏样式失效。 | [列表](apple-depth/images/360-list.png) · [网格](apple-depth/images/360-grid.png) · [操作记录](apple-depth/files-chromium.json)。取消选择后勾选同步清除。 |
| 高 | [压缩](../../frontend/src/composables/useFileExtraOps.ts#L78) 选择 ZIP 后仍提交 `.tar.gz`，改为独立文件名与固定后缀。权限输入不再把 `758` 只解析为有效前缀。 | [前](apple-depth/images/before-360-zip.png) · [后](apple-depth/images/360-zip.png)。截获唯一预期写请求目标 `/自定义.zip`，错误权限不写入。未在用户文件上执行压缩或改权限。 |
| 高 | [切换存储](../../frontend/src/composables/useFileManager.ts#L242) 旧响应可能覆盖当前列表；失败显示空目录。按请求次序更新，提供可重试的失败状态，限制上级导航到配置根目录。 | 故意延迟本地响应后切到云盘；旧结果不会盖回，根目录上级禁用。故障恢复后[原地重试](apple-depth/images/360-retry.png)显示文件。 |
| 高 | [应用商店](../../frontend/src/components/ops/DockerAppStore.vue#L158) 窄屏分类栏抢占宽度，外文下“全部”误被当成分类。按数据值匹配分类，窄屏改为上方选择器，搜索忽略两端空格。向导把手输镜像提前、模板折叠，当前步骤显示名称与进度。 | [商店](apple-depth/images/360-store.png) · [向导](apple-depth/images/360-wizard.png) · [端口](apple-depth/images/360-row2.png)。实测搜索和切换两种模式；未执行安装。 |
| 高 | [服务器表单](../../frontend/src/components/mediaserver/MediaServerDialogs.vue#L192) 和[媒体库](../../frontend/src/views/MediaServer.vue#L324) 分别超宽 10、6 像素，回调地址被截断。标签在窄屏移到输入框上方，按库、重复影片分组并允许路径换行。 | 360 像素下两个组件内容区横向超宽均为 0；[表单](apple-depth/images/panel-52.png) · [带数据的库](apple-depth/images/panel-135.png)。 |
| 高 | [全局搜索](../../frontend/src/components/CommandPalette.vue#L52) 用方向键从首项选到末项时，放大字号会让已选结果滑出视野。键盘操作时跟随列表和内容尺寸变化，用户改用触控、鼠标移动、滚轮时停止跟随。 | WebKit 768 × 680、英文深色、双倍字号下，[修复前](apple-depth/images/before-keyboard.png)等满 1 秒仍遮挡 58.375 像素。[修复后](apple-depth/images/keyboard.png)重新缩放时列表内容从 1909 增到 3406 像素，第 30 项说明仍可读，焦点保留在输入框。 |

## 设计依据与取舍

依照 `apple-design` 所附 HIG 的原文条目审查，Web 使用可访问性、视觉层次和交互原则。下列 44 CSS 像素是本项目窄屏触控目标，不是 Apple 的 pt 与 CSS px 等价换算。

- `accessibility.md › Vision`：“Strive to meet color contrast minimum standards.” 结合 `color.md › Best practices`，对透明操作用实际表面色测量。普通正文目标至少 4.5:1。
- `layout.md › Visual hierarchy`：“Group related items to clearly express related information or functionality.” 以对象为单位聚合入口；更多操作按 `toolbars.md › Best practices` 做渐进展开。
- `buttons.md › Content`：“Ensure that each button clearly communicates its purpose.” 容器增删按钮、文件菜单、存储连接状态都有明确含义。`modality.md › Best practices`：“Always give people an obvious way to dismiss a modal view.” 检查退出及取消；`entering-data.md › Best practices` 提供选择与动态验证。
- `focus-and-selection.md`、`typography.md`：文字放大时仍要让人知道下一次按 Enter 会打开什么。逐项读取高亮、辅助技术关联的选项 ID 和可视区域，并核对键盘焦点。测试本身不滚动列表。

## 怎样判断入口是否好用

| 用户任务 | 可直接操作的路径 | 验收点 |
|---|---|---|
| 找文件、处理单个文件 | 文件管理 → 文件名旁的“更多” | 列表、网格均可操作；打开、选择和删除互不混淆，读失败可原地重试。 |
| 查找设置或内容 | 顶栏搜索或快捷键 → 输入 → 方向键 / 回车 | 唯一匹配可直达；没有匹配时选择资源或媒体搜索，保留原词；输入法组字期间不提前提交。 |
| 配置容器 | 运维中心 → Docker → 应用商店 / 创建容器 | 先分类或搜索，手动创建可直接输入镜像；增删端口等内容不刷新，最终可取消。 |
| 管理媒体 | 媒体服务器 → 对应库 → 库内操作 | 操作紧邻所属库；长地址换行，浅深色下能看到“生成封面”。 |
| 首次配置与纠错 | 首页引导 → 站点 / 下载器 | 空提交定位到无效项，关闭后返回原入口；有对话框时快捷键不抢走焦点。 |

## 本机与 Docker 验收

每组按实际的记录类型计数。一个页面可以同时出现在访问、交互、对比度等多组检查中，不能把各行相加当作页面总数。

| 范围 | 结果与证据 |
|---|---|
| Web 页面和跳转 | [75 个地址](apple-depth/pages.md) × Chromium / WebKit × 360 / 1360，共 300 次。校验标题、正文、落点、选中分区和裁切。插件市场 4 次为隔离环境离线，验证 502 时可重试；插件视图用测试内容验证加载。 |
| 导航和输入 | 36 个侧栏入口逐项点击，共 [144 次](apple-depth/links-webkit.json)。输入、焦点、弹窗与键盘专项每种引擎各 8 组、497 项，包括 320 像素窄屏与 667 × 320 横屏。[Chromium](apple-depth/interactions-chromium.json) · [WebKit](apple-depth/interactions-webkit.json) |
| 面板与深层入口 | [主体面板](apple-depth/panels-webkit.json) 462 项；[路径与失败恢复](apple-depth/paths-chromium.json) 80 项；[运维、下载器和排行榜标签](apple-depth/detail-webkit.json) 56 次；[NAS、工作流等二级入口](apple-depth/additional-chromium.json) 36 次；[娱乐入口](apple-depth/views-webkit.json) 44 项 × 3 宽度 × 2 引擎。 |
| 文件、容器 | 文件页 [80 项](apple-depth/files-webkit.json)；从运维页打开商店和创建向导，两引擎各两宽度，逐个确认六步、返回或取消。[向导记录](apple-depth/wizard-chromium.json) |
| 界面声明 | [207 处逐项对应](apple-depth/panels.md)。103 处关联到相应页面流程。另 104 处原本仅有源码记录：92 处由 84 个独立场景覆盖、11 处从文件页操作、1 处从侧栏点击。两种引擎各两种宽度；每组 73 个弹窗或抽屉实际关闭。独立组件中的商店、创建向导及其步骤另有真实入口验证。 |
| 浅深色与布局 | [34 页 × 2 外观，另测 390 宽](apple-depth/runtime-audit.json)。7772 个文字候选，7906 个交互元素；未报告低对比度、极小目标、未命名、未测量、横向溢出或不稳定路由。[全站脚本](../../frontend/e2e/apple-audit-all.spec.ts)对极小命中区域的判定是任一边小于 20 CSS px；44 CSS px 用于已列出的触控专项。 |
| 构建与业务 | [前端单测](apple-depth/frontend.log) 139 个文件、718 项；[Docker 桌面](apple-depth/desktop.log) 43 项、[窄屏](apple-depth/narrow.log) 21 项，均含登录准备。[类型、样式、行数及 UI 检查](apple-depth/checks.log)均成功。 |
| 移动端 | [Flutter 全套](apple-depth/flutter.log) 524 项；[独立矩阵](apple-depth/matrix.log) 261 项，包括 65 个界面 × 4 种尺寸和字号。两者有重叠；[逐页表](apple-depth/mobile.md)可跳至对应日志行。 |
| 扩展及插件 | 扩展 15 个分区、两种宽度，[界面](apple-depth/extension.log) 55 项、[单测](apple-depth/extension-tests.log) 134 项；[3 个独立插件页](apple-depth/plugins.json)各在 300、360、1024 像素下打开。 |

## 初验异常与复测

[原始异常与修复后读数](apple-depth/rechecks.json)保留了影响结论的失败记录。早期 WebKit 并发访问有 7 次超时，相同断言串行重测通过，最终镜像的 150 次 WebKit 访问也全部通过。独立组件初验有 3 次未能在 1.4 秒内完成关闭点击，重新操作时允许 10 秒，并在点击后等待窗口实际消失。云盘面板初验有 3 个请求在切页时取消，测试改为等三组预取和筛选结果成功完成，再验证下一个入口。

键盘问题经延长观察仍可复现，因此改了产品代码。复现方法：768 × 680、英文深色、根字号 32 px，打开全局搜索，输入 `a` 再按 ↑，核对末项；保持选择，将字号改为 16 再改回 32。修复后两种引擎的第 30 项均可见。WebKit 按键后的遍历取样最长 57 ms，字号更改后的取样为 81 ms。`paintMs` 从页面开始观测计时，不代表真实设备的端到端延时；小数坐标允许 1 CSS px 的取整误差。

## 范围和复核

本次以当前代码的用户界面为范围。独立组件使用测试数据，`DockerCreateDialog.vue` 和 `components/plugins/PluginActionDialog.vue` 是没有直接挂载入口的旧组件。移动端为离线 Flutter 测试，两个 WebView 只验原生外壳。Playwright WebKit 无法代替 iPhone 上的 Safari 或 VoiceOver；未连接真实 NAS、私人站点、云盘或在线插件市场。实测外部操作的入口、表单、错误反馈和取消，没有据此判定真实设备联动、生产文件写入或在线安装成功。

[构建记录](apple-depth/build.json)包括镜像、两个测试容器、程序和首页摘要，核对了 835 个生产 Go 文件及 249 个前端产物。[浏览器各批退出码](apple-depth/browser-exits.log)对应最终镜像。独立组件另用 Vite 打包，由[组件测试](../../frontend/e2e/audit-depth.mjs)注入声明编号以核验覆盖范围。运行以下命令可离线检查记录、断言、覆盖关系和完整性，第二条用于从当前工作区重新生成源码清单，与 [sources.json](apple-depth/sources.json) 对照。

```sh
node docs/ux-review-2026-12-26/apple-depth/verify.mjs
node frontend/e2e/audit-inventory.mjs .tmp/ux-inventory
```

重新操作需独立的本地空库和 Playwright 登录准备。脚本默认使用本机 18489 端口；本次在两个隔离项目中分别使用 18497 和 18498。主要脚本：[页面](../../frontend/e2e/audit-pages.mjs) · [键盘与输入](../../frontend/e2e/audit-interactions.mjs) · [文件管理](../../frontend/e2e/audit-files.mjs) · [创建向导](../../frontend/e2e/audit-wizard.mjs) · [Flutter 矩阵](../../mobile/test/page_matrix_test.dart)。[SHA256SUMS](apple-depth/SHA256SUMS)覆盖本报告及证据目录内除清单自身以外的文件。
