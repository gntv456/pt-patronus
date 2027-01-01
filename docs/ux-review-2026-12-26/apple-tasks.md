# PTPatronus · 从用户任务到页面入口

[逐页查看截图及 9 组前后对照](apple-tasks/index.html) · [全部 83 个地址](apple-tasks/pages.md) · [207 处界面声明](apple-tasks/coverage.md) · [65 个移动界面](apple-tasks/mobile.md) · [核验脚本](apple-tasks/verify.mjs)

2026-12-26，本机与隔离 Docker。改后的核心体验是让人按要办的事找功能：输入“SSH”直接选中运维中心的 SSH 页签，输入“待整理”进入待入库列表，搜到“消息”页面时仍能拿原词搜资源或影视。遇到来源离线、链接不完整、筛选无匹配三种情况时，界面分别给出重试、重新搜索或清除筛选的路径。

## 实际发现与修复

| 用户遇到的问题 | 调整后的操作 | 可核对的证据 |
|---|---|---|
| SSH 的首项是“定时任务”；Docker 和数据库只到运维首页。 | 顶栏搜索或 ⌘K / Ctrl K → 输入功能 → 回车或轻点。系统监控、Docker、数据库、磁盘、进程、终端、SSH 分别打开对应标签。内部标识不再靠零散字符把无关项排到前面。 | [两种宽度同词前后结果](apple-tasks/search.json) · [Docker 前](apple-tasks/images/old-docker.png) / [后](apple-tasks/images/new-docker.png) · [SSH](apple-tasks/images/ssh.png) |
| 原来输入终端、磁盘、进程、插件市场、新建工作流、娱乐总览、待整理、关于、修改密码均没有页面结果。RSS 订阅还会进入另一页。 | 共享任务入口，管理员可见插件市场；编辑工作流时隐藏新建快捷项。“关于 / 版本 / 下载扩展”定位到设置内对应区域。修改密码打开对话框，取消后回到原页。 | [任务目录](../../frontend/src/layouts/useTaskDirectory.ts) · [关于与扩展](apple-tasks/images/about.png) · [操作记录](apple-tasks/tasks-webkit.json) |
| 命中同名页面时，搜种子和搜影视的入口消失。 | 输入下方保留两种搜索范围，按回车仍默认打开选中的页面。设置内查找只搜设置。空查询优先显示最近访问的其他页面，最多三个；记录的是页面标识。 | [消息前](apple-tasks/images/old-message.png) / [后](apple-tasks/images/new-message.png) · [最近访问](apple-tasks/images/recent.png) |
| 插件市场读取失败的全局提示会跟到 RSS 页面，遮住顶栏搜索。 | 错误留在市场区域；无数据时说明失败，有上次结果时保留列表并注明过期。重试成功后恢复，筛选无匹配也与市场空库分开。 | [遮挡现场](apple-tasks/images/covered.png) / [修复后](apple-tasks/images/rss.png) · [离线](apple-tasks/images/offline.png) · [保留列表](apple-tasks/images/touch.png) |
| 360 宽下，市场搜索框和刷新高 24，重试高 32，收藏仅 24 × 24；英文按钮仍显示中文。 | 搜索独占一行，仓库和刷新并排。切换控件报告选中状态；安装、修复、升级等按钮使用当前语言。 | [窄屏前](apple-tasks/images/small.png) / [后](apple-tasks/images/touch.png) · [英文前](apple-tasks/images/mixed.png) / [后](apple-tasks/images/english.png)；两种引擎中英文各量 10 个控件，均至少 44 × 44 CSS px。 |
| 推荐页多条来源报错叠在导航、标题和筛选上；中文误称市场源。日历刷新也可能误刷推荐。 | 状态移到推荐列表旁，长原因折叠，可原地重试，部分结果仍可用。切换来源后旧分页不会混入。日历刷新只取当前日历。 | [前](apple-tasks/images/recommend-old.jpg) / [后](apple-tasks/images/webkit-40-360.jpg) · [带部分结果](apple-tasks/images/partial.png) · [测试](apple-tasks/recovery-webkit.json) |
| 不完整的影视链接显示“缺少 source/id”，点重试仍无法修复。 | 不完整链接引导去影视搜索；有效链接请求失败才显示重试。换片时清掉旧内容，忽略过期响应。 | [前](apple-tasks/images/detail-old.jpg) / [后](apple-tasks/images/webkit-16-360.jpg) · [重试后示例影片](apple-tasks/images/detail.png) · [演员列表](apple-tasks/images/cast.png) |
| 规则表在窄屏上只露出一小段表达式，横滑前很难判断对应规则。 | 760 宽及以下按名称逐条展开，包含、排除、大小与做种人数分别换行；宽屏恢复表格。 | [前](apple-tasks/images/rules-old.jpg) / [后](apple-tasks/images/webkit-56-360.jpg) · [展开](apple-tasks/images/rule.png)；320 / 360 宽下首条包含条件为 256 字符，4 个字段，横向溢出 0。 |

## 设计依据

按本地 `apple-design` 技能所附的 Apple HIG 原文审查。这里把 Apple 的交互原则用于 Web 和 Flutter；44 CSS px 是本项目指定场景的触控验收目标，不把 Web 像素与原生 pt 直接等同。

- `searching.md › Best practices`：“Clearly display the current scope of a search.” 顶栏保留页面与两种内容入口，设置内只显示设置项。最近访问减少重复输入。
- `search-fields.md › Best practices`：“Simplify search results.” 任务名称、别名与准确目的地优先。记录首项还不够，必须点击或按回车，核对 URL 和选中的面板。
- `feedback.md › Best practices`：“Consider integrating status feedback into your interface.” 插件和推荐页都把失败反馈放回受影响的内容附近。数据不完整时保留结果；缺参数时给出有效的下一步。
- `layout.md › Visual hierarchy`：“Group related items to clearly express related information or functionality.” 过滤条件按规则分组，窄屏先选规则再看细节。结合 `accessibility.md › Vision` 和 `typography.md › Ensuring legibility` 检查文字、对比度、焦点、字号变化与点击尺寸。

## 各端覆盖

以[当前源代码清单](apple-tasks/sources.json)作为检查分母，而不是从成功记录反推。下表各行有重叠，地址、声明、检查项、截图不能相加当作独立页面数。

| 对象 | 实际覆盖与结果 |
|---|---|
| 路由与首屏 | 228 个 Vue 文件，47 条路由声明：36 个命名页面、8 个命名跳转、1 个布局和 2 个未命名跳转。44 条命名路径 + 39 个子入口，共 83 个地址 × Chromium / WebKit × 1360 中文浅色 / 360 英文深色，332 次。标题、正文、目标、所选区域和横向越界无失败。根地址和未知地址在[路径测试](apple-tasks/paths-webkit.json)验证，布局由每个登录后页面共用。截图为首屏，点击原图可放大。 |
| 任务与角色 | [Chromium](apple-tasks/tasks-chromium.json) 和 [WebKit](apple-tasks/tasks-webkit.json) 中，中文 / 英文、窄屏触摸 / 桌面键盘、管理员 / 普通界面组合为 16 组。8 组管理员各打开 13 个指定位置，共 104 次；另验密码弹窗、设置内定位、同词搜内容和最近访问。8 组普通用户通过模拟状态核对市场入口隐藏，只验证界面。 |
| 操作和输入 | 36 个侧栏入口，144 次[实点](apple-tasks/links-chromium.json)。两引擎各 8 组、497 项[交互检查](apple-tasks/interactions-webkit.json)，含 320 窄屏、667 × 320 横屏、双倍字号、输入法、选项遍历和弹窗焦点。[PT 业务路径](apple-tasks/flows-webkit.json)每引擎 99 项。推荐、详情与内置规则专项 [Chromium](apple-tasks/recovery-chromium.json) / [WebKit](apple-tasks/recovery-webkit.json) 共 58 项。 |
| 面板与深层入口 | [主体面板](apple-tasks/panels-chromium.json) 462 项，[深层路径](apple-tasks/paths-chromium.json) 80 项。207 处声明里 103 处关联到页面流程；另外 104 处由 84 个独立场景覆盖 92 处（含 2 个无直接挂载入口的旧组件）、文件页 11 处、侧栏 1 处。两种引擎各两种宽度，每组关闭 73 个弹窗或抽屉。[对应清单](apple-tasks/coverage.md)标出了验证方式，不能将页面关联理解为每个业务按钮都已执行。 |
| 视觉和可读性 | [逐屏测量](apple-tasks/runtime-audit.json) 34 页 × 浅深色，另查 390 宽。7,778 个文字候选、7,906 个交互元素；未报告低对比度、极小目标、未命名、未测量或页面横向溢出。全站脚本对极小目标的判定为任一边小于 20 CSS px；44 CSS px 用于报告指明的触控专项。 |
| 移动、扩展和插件 | 本轮 Flutter [离线矩阵](apple-tasks/matrix.log) 261 项（65 个界面 × 4 个宽度或字号组合，另有清单检查）。扩展 15 分区 × 2 宽度，[界面](apple-tasks/extension.log) 55 项、[单测](apple-tasks/extension-tests.log) 134 项；[独立插件页](apple-tasks/plugins.json) 3 个 × 300 / 360 / 1024。此前 [Flutter 全套 524 项](apple-depth/flutter.log)是上一轮记录，本轮没有把它作为新增结果。 |
| 构建与验收 | [前端单测](apple-tasks/frontend.log) 139 个文件、718 项；[Docker 桌面](apple-tasks/desktop.log) 43 项、[窄屏](apple-tasks/narrow.log) 21 项，均含登录准备。[基础检查](apple-tasks/checks.log)与[UI 检查](apple-tasks/ui.log)通过。 |

## 复测与证据边界

[保留的失败记录](apple-tasks/rechecks.json)：初验中市场消息挡住顶栏，导致 3 次点击失败。移除全局提示后又发现窄屏尺寸和英文按钮问题，继续调整。中间版本的 WebKit 667 × 320 横屏曾在打开站点帮助后发生一次 12 秒点击超时；最终版本在相同超时与真实点击下完成全部 62 项，未能稳定复现，未将它归为已知根因的产品缺陷。最后 4 次独立演员列表超时来自原测试缺少有效影片链接，改用有效参数、14 名样本演员和实际“更多”按钮后，4 次均能打开和关闭。首次坐标核验还发现 13 次抽屉测量发生在入场之前，左边界仍在窗口右侧。增加等待完整进入视口的条件后，两种引擎、两种宽度全部重跑 84 个场景；保留了前后坐标，未放宽视口判定。初验、修改中和最终镜像编号均可区分。

本轮用隔离空库和模拟数据。插件市场 4 次请求收到预期的离线 502，只有出现重试入口才通过；请求失败、重试成功、保留旧列表通过受控响应验证。推荐离线、站点样本、插件示例、娱乐未启用和无参数详情均在图库标明。移动端为离线 Flutter 测试，WebView 只检查外壳；Playwright WebKit 不等同于真机 Safari 或 VoiceOver。没有连接私人站点、真实 NAS、云盘，也没有执行真实插件安装或生产数据写入。

## 如何复核

[构建记录](apple-tasks/build.json)保留两个容器的镜像、程序和首页摘要，核对了 835 个生产 Go 文件及 [250 个前端文件](apple-tasks/artifacts.json)，嵌入产物与 `frontend/dist` 逐个一致。较早的格式调整引起过样式标识变化，本次完整重建后的逐文件比对差异为 0。浏览器[各批退出码](apple-tasks/browser-exits.log)对应同一镜像。独立组件另通过 Vite 测试包运行。

从项目根目录执行以下命令。第一条只读核验原始记录、判定条件、截图和 [SHA-256 清单](apple-tasks/SHA256SUMS)；第二条可用当前源码重新生成清单，与归档的 `sources.json` 比对。截图查看器在 360、1280 两种窗口下均逐张解码和切换了全部 332 张图，另核对 9 组前后对照，[查看验证记录](apple-tasks/reader-check.json)。

```sh
node docs/ux-review-2026-12-26/apple-tasks/verify.mjs
node frontend/e2e/audit-inventory.mjs .tmp/ux-inventory
```

复跑浏览器流程需隔离库与 Playwright 登录准备。脚本默认指向本机 18489；本次隔离映射为 18497（页面）和 18498（业务）。设置 `UX_PAGE_GALLERY=1` 可开启逐页截图，`APPLE_ENGINE=webkit` 切换引擎。主要脚本：[页面](../../frontend/e2e/audit-pages.mjs) · [任务查找](../../frontend/e2e/audit-tasks.mjs) · [恢复](../../frontend/e2e/audit-recovery.mjs) · [键盘与焦点](../../frontend/e2e/audit-interactions.mjs) · [独立面板](../../frontend/e2e/audit-depth.mjs)。[上轮完整验收](apple-depth.md)保留了文件管理、压缩、向导和媒体服务器等修复的历史对照。
