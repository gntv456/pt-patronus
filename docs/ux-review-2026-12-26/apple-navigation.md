# PTPatronus · 从搜种到查看下载任务

2026-12-26 · Vue Web 控制台。本轮评估以可发现性、操作成本和落点正确性为主。设计判断依据任务依赖顺序，不是用户行为统计。

## 改动前审查和设计约束

- 高：下载器在第 23 位，360 × 800 中文侧栏至少滚动 708 CSS px 才能完整显示。备份等跳转后失去选中位置。保留自定义收藏及折叠，把站点、搜索、订阅、下载器、整理串在一起。`sidebars.md › Best practices`：“Group hierarchy with disclosure controls if your app has a lot of content.”
- 高：搜索无站点时“添加”落在列表；推送后进入指定编号的任务链接也只到列表。按任务就近提供下一步。`settings.md › Task-specific options`：“When possible, prefer letting people modify task-specific options without going to your settings area.”
- 中：设置依赖账号菜单，CookieCloud 精确搜索无结果。全局和设置内共用目录，按用户可见范围匹配。`searching.md › Best practices`：“Clearly display the current scope of a search.”

```text
宽屏  ┌ 收藏 / 常用      │ 查页面、操作或资源                 账号 ┐
      │ 站点 → 搜索      │ 设置                     查找设置     │
      │ 订阅 → 下载器    │ 分区  /  当前项                        │
      │ 整理 · 更多分组  │ 正文及就近操作                        │
      └ 系统设置（固定） │                                       ┘
窄屏  [菜单] [搜索]            [通知] [账号]
      [抽屉：可滚动分组]    或    [设置      查找设置]
      [底部：系统设置]           [分区 / 当前项 / 正文]
```

沿用 [主题实测色板](apple-design.md)：浅/深底 #FFFFFF / #161A21，正文 #1E293B / #E6E9EF，强调 #2563EB / #4C8DFF。正文 1rem，层次用字重、对齐、当前项指示条表达。窄屏优先保留操作目标与换行；动态只用于原有抽屉和状态过渡，尊重减少动态偏好。PT 的特征是从站点、资源到特定下载器的连续操作，页面跳转后应能看出自己在哪里。

## 任务实测

测试时使用默认偏好，从仪表盘开始；手机先打开抽屉。对照环境为 `ptp-ux-local:interact1226` 和 `ptp-ux-local:nav1226`。以往收藏和分组折叠仍按原有键读取，测试中的初始排序不代表个人收藏后的排序。

| 用户想做的事 | 改前 | 本轮结果 |
|---|---|---|
| 找下载器 | 第 23 位；360×800 需滚动 708，1360×900 需滚动 464 | 第 5 位，12 组环境都无需滚动。320×568 也是 940 → 0 CSS px。 |
| 进入系统设置 | 桌面先点账号、再点设置 | 侧栏固定入口，桌面 2 → 1 次点击。手机仍需两次（菜单、设置），也保留账号菜单。 |
| 找 CookieCloud | 输入全名无匹配，可能改为搜索种子 | 全局搜索首项命中。设置内有独立目录，不匹配时不会启动搜种；19 项中 5 项按管理员权限隐藏。 |
| 从无站点的搜索页添加 | 进入站点列表，再点添加 | 一次点击弹出创建表单。已有站点但全部停用时改为“管理站点”。 |
| 推送后查看任务 | `/downloaders?dl=2` 到列表，需要自行找设备 | 直接打开 Lab-2，关闭后刷新不重开；过期编号提示重新选择，不选其他设备。 |
| 阅读种子信息并下载 | 窄屏固定列遮住标题，有结果还会显示空提示 | 窄屏逐条列出站点、大小、做种与下载人数、标题和操作。详情和下载实测短边均 ≥44 CSS px。 |
| 配置不完整时继续操作 | 今天没有整理成功就提示接入下载器，今天无订阅命中就提示配置订阅 | 只在配置确实缺失或所有站点停用时给出对应建议。订阅可从常用组或影视搜索继续。 |

[12 组测量](apple-navigation/navigation.md) · [桌面侧栏裁切](apple-navigation/desktop.png) · [设置查找](apple-navigation/find.png) · [备份定位](apple-navigation/backup.png) · [添加站点](apple-navigation/site.png) · [任务工作台](apple-navigation/tasks.png)

![默认抽屉，360×800 中文浅色](apple-navigation/sidebar.png)

![同一 CookieCloud 设置子页。本轮第一次实现和修正标签裁切后的对比](apple-navigation/tabs.png)

![新版 WebKit 手机视口，模拟搜种结果和下载器空状态](apple-navigation/search.png)

图像为 Playwright 实际渲染，仅拼接、标注或裁切。默认侧栏和任务对比用相同视口和模拟数据。“查找设置”的落点对比用本轮中间版复现裁切，搜种与确认是新版两个步骤。旧版创建入口直接指向 `/sites`，新版为 `/sites?create=1`；为避免加载站点定义时过早截屏，新版等待表单可见（上限 8 秒）。旧版记录采用 480 毫秒固定观察点，不能以二者比较加载速度。

## 验收记录与复核

| 项目 | 通过 | 原始记录 |
|---|---:|---|
| 侧栏逐项点击，含落点、高亮、抽屉收起和可见性 | 144/144 | [Chromium](apple-navigation/links-chromium.json) · [WebKit](apple-navigation/links-webkit.json) |
| 默认导航与表单，6 种环境 × 9 项 × 2 引擎 | 108/108 | [旧版 Chromium](apple-navigation/before-chromium.json) · [旧版 WebKit](apple-navigation/before-webkit.json) · [新版 Chromium](apple-navigation/verified-chromium.json) · [新版 WebKit](apple-navigation/verified-webkit.json) |
| 权限、菜单、快捷添加、无任务日、失败重试、推送与指定任务 | 158/158 | [Chromium](apple-navigation/final-flow-chromium.json) · [WebKit](apple-navigation/final-flow-webkit.json) |
| 75 个入口 × 桌面与手机 × 2 引擎 | 300/300 | [逐项表](apple-navigation/pages.md)，其中 4 次仅验证插件市场离线重试。 |
| 命令面板与表单 / 外层导航 | 992/992 · 414/414 | [交互 Chromium](apple-navigation/final-chromium.json) · [WebKit](apple-navigation/final-webkit.json) · [导航 Chromium](apple-navigation/shell-chromium.json) · [WebKit](apple-navigation/shell-webkit.json) |
| Vitest / Docker 桌面 / Docker 窄屏 | 718/718 · 43/43 · 21/21 | [构建及回归日志](apple-navigation/checks.txt)，另通过类型、ESLint、样式、行宽和 git diff 检查。 |

[运行时采样](apple-navigation/runtime.json)：34 个页面两种外观，共 7,792 条文字、7,922 条交互元素记录；低对比、过小、未命名、未测文字、横向溢出和运行异常均为 0。全站过小报警线 20 CSS px；新搜种操作专测 44 CSS px。Web 的 px 与 Apple 的 pt 不作一比一换算。

[完整回归镜像](apple-navigation/build-first.json) `nav1226` 用于上述矩阵和截图。随后仅整理了新增文件换行，编译器为 PushSetup 分配了新的样式标识，连带 123 个产物重新命名。[248 个文件的对照](apple-navigation/dist-comparison.json) 每行依次记录两个路径、两个原始摘要和将旧版引用替换为新版文件名与样式标识后的摘要；后两列全部一致。[交付镜像](apple-navigation/build.json) `ptp-ux-local:nav1226-final` 与当前生产构建 248 个产物、835 个 Go 文件一致，容器程序摘要匹配；打包后单独重跑上述 158 项业务检查，[Chromium](apple-navigation/bundle-chromium.json) 和 [WebKit](apple-navigation/bundle-webkit.json) 都通过。

从仓库根目录运行 `node docs/ux-review-2026-12-26/apple-navigation/verify.mjs` 可以离线检查 34 个证据文件的摘要与数据一致性。浏览器复现使用[隔离 Compose](compose.test.yml)和 Playwright setup，再执行[导航](../../frontend/e2e/audit-navigation.mjs)、[侧栏点击](../../frontend/e2e/audit-sidebar-links.mjs)、[业务流程](../../frontend/e2e/audit-pt-flow.mjs)。默认 Chromium，WebKit 设置 `APPLE_ENGINE=webkit`；输出目录作为第一个参数传入。使用空白验收库，普通角色与两台下载器的界面数据、资源站点和搜索结果使用本地样本。Docker 另走真实后端与模拟 qB 的创建、测连、推送、读取任务链路。此处不含手机实机 Safari、VoiceOver、真实 PT 站和 NAS 联调。
