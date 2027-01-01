# PTPatronus · Apple 界面设计复审

2026-12-26 · 本机与隔离 Docker · 桌面指针与键盘、触控浏览器、Flutter、浏览器扩展和三款插件。

**设计主旨**：自托管用户先接入站点看统计，再按需完成下载和订阅。日常使用时，应当能从同一条任务路径看清进度、定位问题、进入处理页。

## 先看变化

![相同 360 × 800 深色视口下的通知菜单，左右均裁至顶部 282 像素](apple-design/notifications.png)

![首屏三步引导](apple-design/onboarding.png)

![抽屉内的关闭键、选中态和收藏](apple-design/drawer.png)

![同样的三条示例通知和站点同步进度，取顶部 720 像素](apple-design/progress.png)

[桌面浅色，上旧下新](apple-design/desktop.png) · [320 宽、英文、深色、大字及增强对比](apple-design/large-type.png)。对照为同一 Playwright 脚本截图，除标签、并排或上下拼接与所述等比例裁切外未修图。旧版来自上轮本机镜像 `ptp-ux-local:pages1226-final`；新版以 [打包核对记录](apple-design/build.json) 为准。

## 问题、依据和改动

分级为本项目对使用影响的判断。Apple HIG 采用 `apple-design` 配套的 HIG 文本章节，按原小节意译；另从 Apple Developer 的 Accessibility 文档核对小节。颜色比、位置、尺寸和通过数为项目实测。Web 用 CSS px 设置工程目标，Flutter 用逻辑像素；没有将二者与 Apple 的 pt 视作同一单位。

| 等级 | 复现与影响 | 依据和处理 |
| --- | --- | --- |
| Critical | 360 宽时铃铛面板 x=−126，324 宽的面板有 39% 在屏幕外。320 宽时 x=−127。 | `layout.md › Adaptability`：按可用尺寸重排。[通知面板](../../frontend/src/components/NotificationCenter.css#L343) 在窄屏相对整条工具栏对齐，左右各留 9 px；长标题换行，操作可另起一行，展开与已读各自可聚焦。 |
| Critical | 收起导航后，Tab 仍到达 x=−253 的隐藏分组。打开后焦点留在背景，Esc 不关闭。 | `accessibility.md › Speech`：允许单独使用键盘操作。[抽屉](../../frontend/src/layouts/AppSidebar.vue#L39) 用 `inert` 隔离不可交互区域，显式关闭键、循环 Tab 和 Esc；[布局](../../frontend/src/layouts/MainLayout.vue) 负责恢复焦点。铃铛也支持键盘关闭、归还焦点。 |
| Critical | Flutter 360×800、两倍字号：账号/登录/服务器配置/监护室分别向右溢出 179、213、193、1.2 个逻辑像素。 | `typography.md › Supporting Dynamic Type`：保留有用内容，减少截断。统一[品牌行](../../mobile/lib/widgets/pt_logo.dart#L8)，限制仅用于字标的缩放；[监护室](../../mobile/lib/features/savept/savept_widgets.dart#L71) 窄屏保留标题，副标题写入可访问名称。页面正文仍跟随系统。 |
| High | 360 宽的菜单/搜索/铃铛/助手短边仅 32/32/32/34。收藏按钮 24×44、透明、嵌套在链接里。 | `accessibility.md › Mobility`、`buttons.md › Best practices`：给相邻操作足够命中面积。[导航行](../../frontend/src/layouts/AppSidebar.vue#L208) 分离链接和收藏；触屏显示星标，标签包含目标页。顶栏和通知操作以触屏短边 ≥44、桌面 ≥28 为验收目标。 |
| High | 三条未读与同步同时出现，320/360/390 宽的原顶栏分别溢出 134/94/64 px。 | `toolbars.md › Best practices`：避免拥挤。[同步进度](../../frontend/src/layouts/MainLayout.css#L211) 占独立行；手机用账号图标，在菜单确认账号。 |
| Medium | 深色增加对比时次要文案未加强，减少动态时侧栏实测仍为 120 ms。 | `dark-mode.md › Best practices`、`motion.md › Best practices`：[系统偏好](../../frontend/src/styles/modern.css#L759) 同时覆盖深色根节点和过渡变量；减少透明度时取消经典外观的模糊与半透明。 |
| Medium | 360×800 中文首屏仅看见两个完整操作，设置根字号 200% 后说明仍为 13.3 px。 | `layout.md › Visual hierarchy`、`typography.md › Supporting Dynamic Type`：用[三步有序列表](../../frontend/src/views/Dashboard.css#L193) 和连线取代三层嵌套卡片，正文 0.875rem，按内容区在 40rem 处切为竖排，按钮高度随文字增加。 |
| Low | 在线状态数字“1”容易误读为通知计数；收藏提示写死 ⌘K，英文环境仍有中文跳转和确认提示。 | `toolbars.md › Actions`、`sidebars.md › Best practices`：在线显示“实时 / Live”，离线以不同形状和读屏名称区分；[文案](../../frontend/src/i18n/locales/mainLayout.ts) 使用当前语言，收藏提示指向真实星标。 |

## 设计取舍

**整体评级：改前 C（有内容不可见、键盘无法正常退出）；本轮专项复测 A−（本机所测交互达标，仍需实机核验）。** 这是内部设计评价。优先保留项目已有的仪表盘任务流、分组导航、品牌吉祥物和一个主操作。新手三步沿用任务流的节点和连线，解释为什么只看数据的用户可以停在第一步。移除每个导航图标的底板、空收藏的虚线框和重复的步骤卡片，以选中条、字重、星标形态和状态文本表达层级。没有为业务内容加材质遮罩。

```text
宽：分组与收藏 │ 收起  跳转…                  实时  通知  助手  账号
              │ 注册站点后可查看的内容 / 自动下载需要的条件
              │ ① 添加站点 ────── ② 配置下载器 ────── ③ 订阅影视
窄：菜单  搜索           实时  通知  助手  账号
    [仅同步时：任务进度]
    ① 添加站点     侧栏覆盖 → 关闭 / 分类 / 页面与星标
    │ 说明和操作   通知展开 → 跟随工具栏宽度 / 操作另起一行
    ② 配置下载器
    │ 说明和操作
    ③ 订阅影视
```

沿用 [语义色板](../../frontend/src/styles/tokens.css)，系统无衬线字体优先；欢迎标题 1.5rem / 700、步骤标题 1.0625rem / 600、导航 1rem、说明与操作 0.875rem，默认分别为 24、17、16、14 CSS px；工具栏状态约 13.3 px，计数使用等宽数字。只为打开抽屉、折叠与反馈保留短过渡，系统减少动态时立即切换。配色按 sRGB 相对亮度和 `(L亮+0.05)/(L暗+0.05)` 计算，以下是基础色相对实色表面的结果，实际页面另做像素采样。

| 角色 | 浅色值 · 对白底 | 深色值 · 对深底 |
| --- | --- | --- |
| 表面（参照） | `#FFFFFF` | `#161A21` |
| 正文 | `#1E293B` · 14.63:1 | `#E6E9EF` · 14.34:1 |
| 次要说明 | `#475569` · 7.58:1 | `#9AA4B2` · 6.92:1 |
| 强调与焦点 | `#2563EB` · 5.17:1 | `#4C8DFF` · 5.45:1 |
| 操作文字 | `#1D4ED8` · 6.70:1 | `#79B8FF` · 8.40:1 |
| 正常状态前景 | `#0F766E` · 5.47:1 | `#56D364` · 9.05:1 |

依据：Apple HIG [Accessibility](https://developer.apple.com/design/human-interface-guidelines/accessibility) › Vision、Mobility、Speech；[Layout](https://developer.apple.com/design/human-interface-guidelines/layout) › Visual hierarchy、Adaptability；[Typography](https://developer.apple.com/design/human-interface-guidelines/typography) › Supporting Dynamic Type；[Color](https://developer.apple.com/design/human-interface-guidelines/color)、[Dark Mode](https://developer.apple.com/design/human-interface-guidelines/dark-mode)、[Sidebars](https://developer.apple.com/design/human-interface-guidelines/sidebars)、[Buttons](https://developer.apple.com/design/human-interface-guidelines/buttons)、[Motion](https://developer.apple.com/design/human-interface-guidelines/motion) › Best practices；[Toolbars](https://developer.apple.com/design/human-interface-guidelines/toolbars) › Actions。

## 专项验收

| 场景 | 改前 | 本轮最终镜像 |
| --- | --- | --- |
| 360 × 800，中文深色 | 顶栏 5 项里 4 项短边不足 44；通知 x=−126；三个引导入口只显示两个 | 五项均 44×44；通知 x=9、宽 342；三个入口完整可见 |
| 抽屉和收藏 | 跳过主内容链接后按 Tab 到 x=−253；收藏透明且嵌在跳转链接内 | Tab 到 x=13；抽屉支持正反向 Tab、Esc 归焦；收藏独立、44×44，触控和空格键均能固定页面 |
| 360 深色，根字号 200% + 增强对比 + 减少透明度 + 减少动态 | 说明 13.3px，次要文字 `#9AA4B2`，侧栏 120ms | 说明 28px，次要文字 `#E6E9EF`，侧栏过渡 0.01ms；侧栏无模糊 |
| Chromium 16 组布局、外观及焦点 | [210 次断言，重复失败 121 次](apple-design/shell-baseline.json) | [210/210](apple-design/shell-final.json)；不是 121 个独立缺陷 |
| WebKit 16 组布局、外观及焦点 | [首版修复后](apple-design/webkit-intermediate.json) Tab 从铃铛跳到了账号按钮，16 组均未到达“查看全部”，Esc 也失效 | [204/204](apple-design/webkit-shell.json)；[仅打开时将首次 Tab 交给查看全部](../../frontend/src/components/NotificationCenter.vue#L53)，不锁住非模态面板。系统高对比和减少透明度的组合仅在 Chromium 用 CDP 模拟 |
| 三条未读 + 36/120 同步 + 展开分组 + 收藏/取消 + 手机账户菜单 | [Chromium 原始 8 组](apple-design/live-baseline.json)；最窄时顶栏多出 134px | [Chromium 8/8](apple-design/live-final.json) · [WebKit 8/8](apple-design/webkit-live.json)。窄屏 320/360/390，桌面 1360，中英文各一轮。展开后操作短边触屏 ≥44、桌面 ≥28 |
| Flutter 离线页面 | [两倍字号 42/46](apple-design/mobile-baseline.txt)，在测试页注入 2× TextScaler | [默认与两倍字号 92/92](apple-design/mobile-final.txt)，[测试绑定](../../mobile/test/page_matrix_test.dart#L120) 从系统入口设置 1×、2×，每次独立挂载并捕获渲染异常。全套 355 项通过，分析无问题 |

[75 入口逐页表](apple-design/pages.md) · [Chromium 数据](apple-design/pages-chromium.json) · [WebKit 数据](apple-design/pages-webkit.json)。这 75 个入口是 36 条页面路由、8 个兼容重定向、18 个设置面板、7 个运维面板、5 个站点面板和插件市场。每个引擎分别用中文浅色桌面和英文深色触控浏览器打开，核验地址、标题、正文、面板选中、主内容区横向滚动、越界控件、脚本和请求错误；有意滚动的表格、标签轨道和画布不按越界算。共 300 组，含 4 组插件市场离线 502 且提供重试操作。逐页数据保存完整判定字段和异常响应，省去重复请求清单。

## 回归与边界

[测试输出摘录](apple-design/checks.txt) · [运行时测量](apple-design/runtime.json)。最终 Docker 桌面 43/43、390×844 深色触控 21/21（各含一次 setup）。34 条路由按明暗各测一次，得到 7,654 条文字和 7,784 条可交互元素记录，未采到低对比度、短边小于 20 CSS px、缺少可访问名称或横向溢出；未测文字、取证中断、控制台异常均为 0。另查 34 个 390 宽视图和减少动态偏好。全站使用[原始审计阈值](../../frontend/e2e/apple-audit-all.spec.ts#L158)，不代表全站所有控件达到 44×44。顶栏、通知和星标使用更严格的[控件实测](../../frontend/e2e/audit-shell.mjs)及[带数据操作](../../frontend/e2e/audit-live-panel.mjs)。

- 最终打包镜像在本机启动。[校验清单](apple-design/build.json) 记录镜像 ID、二进制摘要，以及 245 个打包文件和 835 个非测试 Go 源文件的内容比对。使用本地项目源码和编译后的前端；没有发布镜像。
- [第一版镜像](apple-design/build-initial.json) 的桌面套件最初 42/43。失败用例设计为未登录，实际继承了项目的已登录状态，故跳到仪表盘并可被服务端偏好影响。[现在显式提供空浏览器状态](../../frontend/e2e/apple-hig.spec.ts#L99)，刷新前后要求登录表单可见，并保留原主题断言；单独连续 3 次通过。
- Web 生产构建、类型、ESLint 零警告、CSS、699 个 UI 文件检查、行数与列宽、Git 空白检查通过。前端 Vitest 139 个文件、718 项通过；WebKit 焦点修复后重做构建、类型、静态检查及相关 13 项。扩展测试 134 项、界面 21 项；[三个独立插件 9 组](apple-design/plugins.json) 覆盖 300/360/1024 宽。扩展、站点详情、插件页面、未读通知和后台进度使用本地样本或模拟接口。
- 测试范围：Windows 上的 Playwright Chromium 和 WebKit、Flutter 测试绑定、本机容器。未验证物理 iPhone、macOS Safari、VoiceOver、两个原生 WebView 页面、真实 NAS、下载器或第三方站点。Web 根字号放大只确认本次改动的导航和引导区域，不能外推每个页面的所有弹窗、字号、主题和真实数据组合。系统偏好模拟不能代替原生辅助技术验证。

## 复测方法

使用项目已安装的前端依赖、Chromium 和 WebKit。下方 PowerShell 从根目录运行；本机测试镜像为 `ptp-ux-local:apple1226`，端口 18489，使用随机项目名和独立卷。插件、扩展与 Flutter 的本机命令与[上一轮](all-pages.md#复测命令)相同。专项脚本先于业务测试运行，因首次引导需要空库，业务测试结束时会退出测试会话。

```powershell
$review = Join-Path $PWD 'docs/ux-review-2026-12-26'
$project = 'ptpui' + [guid]::NewGuid().ToString('N')
$file = Join-Path $review 'compose.test.yml'
$config = Join-Path $review 'docker-e2e.config.cjs'
$env:UX_IMAGE = 'ptp-ux-local:apple1226'
$env:UX_NARROW = '0'
$env:E2E_AUDIT_DIR = Join-Path $PWD ".tmp/$project/hig"
docker compose -p $project -f $file up -d --wait --wait-timeout 100
if ($LASTEXITCODE) { throw '启动失败' }
try {
  npm --prefix frontend run e2e -- -c $config --project=setup
  if ($LASTEXITCODE) { throw '测试登录失败' }
  foreach ($engine in 'chromium','webkit') {
    $env:APPLE_ENGINE = $engine
    foreach ($test in 'audit-shell','audit-live-panel','audit-pages') {
      node "frontend/e2e/$test.mjs" ".tmp/$project/$engine"
      if ($LASTEXITCODE) { throw "$engine · $test 失败" }
    }
  }
  foreach ($narrow in '0','1') {
    $env:UX_NARROW = $narrow
    npm --prefix frontend run e2e -- -c $config
    if ($LASTEXITCODE) { throw "业务检查失败，窄屏=$narrow" }
  }
} finally {
  docker compose -p $project -f $file down -v
  Remove-Item Env:UX_NARROW, Env:UX_IMAGE, Env:E2E_AUDIT_DIR, Env:APPLE_ENGINE -ErrorAction SilentlyContinue
}
```
