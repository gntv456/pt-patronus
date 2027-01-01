# PTPatronus · 搜索与表单交互复审

2026-12-26 · 以本机自托管用户常走的路径为主：从任意页面跳转，接入站点和下载器，修改账号信息或退出。

## 结果和截图

本轮从 [上一版](apple-design.md) 的 `ptp-ux-local:apple1226` 出发，优化共用命令面板、站点和下载器接入、修改密码、退出确认、搜索页与空状态。基准和最终结果均直接来自本机 Docker。对照图是同一视口、语言、外观和操作下的原始截图，仅加标题并排拼接，左旧右新。

![320 × 568 · 下载器选择](apple-interactions/downloader.png)

![320 × 568 · 搜索无菜单命中](apple-interactions/empty.png)

![320 × 640 · 英文两倍字号，提交空站点表单](apple-interactions/large.png)

更多对照：[搜索面板初始状态](apple-interactions/open.png) · [方向键回绕](apple-interactions/keyboard.png) · [站点表单](apple-interactions/site.png) · [密码校验](apple-interactions/password.png) · [退出确认](apple-interactions/logout.png) · [WebKit 大字](apple-interactions/webkit-large.png) · [WebKit 单个清除键](apple-interactions/webkit-clear.png)。

| 专项实测 | 基准镜像 | 最终镜像 |
| --- | ---: | ---: |
| Chromium / WebKit 各 8 组，每组 62 项 | 235 / 496、240 / 496 | 496 / 496、496 / 496 |
| 两引擎中键盘选中行完整可见 | 102 / 472 次 | 464 / 464 次 |
| 中文组合输入的 Enter 使面板关闭或跳转 | 16 / 16 组 | 0 / 16 组 |
| 命令面板无匹配时，90 个连续拉丁字母的横向溢出（Chromium，320 宽中文深色） | 391 px | 0 px |
| 下载器横向溢出（Chromium，320 / 360 宽） | 54 / 14 px | 0 / 0 px |
| 320 宽中文站点输入区、帮助和底部操作高度 | 32 / 18 / 32 px | 44 / 44 / 44 px |
| 添加站点主按钮悬停对比度（浅 / 深） | 2.03 / 3.95 | 6.70 / 7.40 |
| 四类弹窗悬停主按钮最低对比度 | 2.03:1 | 6.47:1 |
| 320 宽英文两倍字号的命令标题 | 14 px | 32 px |

按键样本数不同，是因为对 `a` 的匹配结果去掉了重复搜索入口，脚本均从首行回绕到末行，再走完实际列表。专项通过数包含新能力的检查，不能把旧版失败项相加当作独立缺陷数。组合输入的回车事件后，基准 Chromium 在 160 ms 观察窗内有 5 组提前请求站点列表；基准 WebKit 另记录 3 次搜索页加载站点时的请求异常。最终两个引擎均无提前请求和页面异常。

独立进入搜索页，在 360 和 1360 宽下从种子切到影视，输入“星海”。[Chromium](apple-interactions/search-chromium.json) 和 [WebKit](apple-interactions/search-webkit.json) 共 4 组，候选词回车均未发请求，普通回车均只查 1 次。[无站点状态](apple-interactions/empty-sites.png) 的“添加站点”链接均为 56 × 44，指向 `/sites`。

## 逐页验收

[75 个入口逐页表](apple-interactions/pages.md) · [Chromium 原始记录](apple-interactions/pages-chromium.json) · [WebKit 原始记录](apple-interactions/pages-webkit.json) · [巡检脚本](../../frontend/e2e/audit-pages.mjs)。

**300 / 300 组达到预期。** 每个入口在 1360 × 900 中文浅色桌面、360 × 800 英文深色触控两种视口下，用 Chromium 和 WebKit 各跑一次。覆盖具名路由、重定向、设置、运维、站点详情和市场标签，检查内容是否存在、目的地址、页面标题、主内容、激活标签、横向越界、错误响应及脚本异常。4 组插件市场是在隔离外网下收到 502 并显示重试操作；站点详情和插件视图使用测试数据。此项测的是页面抵达和布局，具体操作另看交互专项和业务回归。

## 回归检查

[业务与构建日志](apple-interactions/checks.txt) · [全站原始测量](apple-interactions/runtime.json) · [测量方法](../../frontend/e2e/apple-audit-all.spec.ts) · [证据校验脚本](apple-interactions/verify.mjs) · [文件摘要](apple-interactions/sha256.json)。

- 本机前端 139 个测试文件、718 项测试通过。TypeScript 类型检查、ESLint 零警告、Stylelint、UI 规则、仓库行列门槛及生产构建均通过。单元测试后又调整了样式、输入框类型和类型标注，最终产物由浏览器和 Docker 重新验收。
- Docker 桌面 43 / 43、390 × 844 深色触控 21 / 21（各含一次 setup，有重叠用例）。包括真实路由、添加站点与下载器、模拟下载器、搜索与失败重试、设置切换、订阅处理与退出。34 条路由明暗共 68 组，另测 34 个窄屏场景与减少动态。共 7,654 条文字、7,784 条交互记录，全站扫描中低对比度、交互目标短边小于 20 CSS px、缺少可访问名称、横向越界、未测文字和页面异常均为 0。此处的 20 是已有扫描的报警线，并非建议的控件尺寸。
- 245 个前端构建文件、835 个非测试 Go 文件与打包目录比对无差异。运行中的容器镜像 ID 与本机镜像一致，容器内程序的 SHA-256 与打包程序一致。完整结果见 `build.json`。

在仓库根目录执行 `node docs/ux-review-2026-12-26/apple-interactions/verify.mjs`，不启动服务即可复核汇总、前后样本、关键断言及保留文件的摘要；它只验证现存证据，不能替代下方的重新运行。

## 设计方案

把“找功能”和“查种子”区分开：保留「保级」「刷流」等站内别名与导航分组，先显示能去的页面，无匹配时给出明确的跨站检索动作。紧凑视口移除重复的桌面键位表，空间留给结果和可触控的取消键。桌面用系统字体，输入和结果标题 1rem、说明 0.875rem、键位提示 0.8125rem，标题 600 字重；沿用[前一轮实测色板](apple-design.md#设计取舍)，浅/深表面 #FFFFFF / #161A21，正文 #1E293B / #E6E9EF（14.63 / 14.34），次要文字 #475569 / #9AA4B2（7.58 / 6.92），操作 #1D4ED8 / #79B8FF（6.70 / 8.40），焦点 #2563EB / #4C8DFF（5.17 / 5.45）。不加位移动画，键盘选中直接跟随，高亮用线和底色双重提示。

```text
宽  [搜索页面或种子                         清除] 取消    [添加下载器             ×]
    ▏考核    站点活动                                     名称           设为默认
     …       …                                          客户端  按可用宽度分列
    ↑↓ 选择    Enter 打开    Esc 关闭         Ctrl K       [取消] [添加下载器]
窄  [搜索词             清除] 取消   [添加站点        ×]
    未找到匹配页面                  名称 / 输入框
    [搜索种子] [搜索影视]            Cookie / 输入框 / 帮助
                                   [取消] [添加]
```

## 问题与设计依据

按 Apple HIG 原章节意译，使用 `apple-design` 的跨平台指导，把原生交互原则落实到 Vue、HTML 和 Element Plus。以下等级、布局断点、字号倍数和像素门槛均为项目判断。Web 使用 CSS px，原生平台的 pt 不作等值换算。

| 优先级 | 发现和影响 | 处理与依据 |
| --- | --- | --- |
| 高 | 中文输入法选词时按回车会跳出当前页；已有表单时按 Ctrl K 能再打开一层命令面板。 | [命令面板](../../frontend/src/components/CommandPalette.vue) 使用原生 `dialog.showModal()`，忽略组合输入和键码 229；只在输入框处理选项键，面板内正反 Tab、Esc 与关闭归焦。已打开模态框时阻止快捷键叠层。[搜索页](../../frontend/src/views/Search.vue) 也区分选词与提交。`keyboards.md › Best practices`、`sheets.md › Best practices`。 |
| 高 | 用方向键上下循环后，读屏指示的选中项可能完全离开画面。长查询无结果时只能读到截断的 Enter 提示。 | 高亮滚动到最近可见位置，搜索框有独立名称、当前项关联与清除键；结果保留分组与描述，去掉重复的名称前缀。小屏显示可点击操作，桌面保留 Enter 提示。`search-fields.md › Best practices`、`text-fields.md › Mobile (iOS, iPadOS)`。 |
| 高 | 添加下载器时，右列的 Transmission 等项目在 320/360 宽被截断；接入和账号弹窗按钮偏小，悬停时文字颜色与底色太接近。 | [下载器](../../frontend/src/views/Downloaders.css) 用可自适应的网格，删掉相同的磁盘装饰图标，连接提示移至相关字段之后。[共用样式](../../frontend/src/styles/dialog.css) 保留可见的底部动作，表单独立滚动，主操作改用配对色。`layout.md › Adaptability`、`accessibility.md › Vision` 和 `Mobility`。 |
| 高 | 添加站点时 Cookie 帮助被挤成窄列，英文对话框仍有中文标题；表单错误在滚动区域内可能被错过。 | [站点表单](../../frontend/src/views/Sites.vue) 窄屏标签上置，帮助改用可展开的独立按钮；错误随字段排版。下载器、[修改密码](../../frontend/src/components/ChangePasswordDialog.vue) 提交无效内容时聚焦首个出错字段。`text-fields.md › Best practices`、`typography.md › Supporting Dynamic Type`。 |
| 中 | 搜索菜单返回两个同目标入口，打开工作台会把菜单名作为查询。退出时不论语言都显示“确认”。 | [布局逻辑](../../frontend/src/layouts/useMainLayout.ts) 合并重复入口，正确使用侧栏语言分组。无菜单命中才展示两种检索动作，保留回车搜索种子的习惯；将“确认”改成“退出登录 / Log out”，同时保留取消。`searching.md › Best practices`、`alerts.md › Buttons`。 |

本轮取舍：优化前最影响使用的是键盘操作不可见和表单内容被裁切。保留关键词跳转和菜单导航两条路径；不向设备端保存搜索历史。没有额外的弹跳、模糊层或自动提交表单。空状态的[引导链接和按钮](../../frontend/src/components/EmptyState.vue)支持换行，避免把操作挤出内容区。

## 验收口径和复现

[逐场景数据表](apple-interactions/matrix.md) · [Chromium 改前](apple-interactions/old-chromium.json) / [改后](apple-interactions/new-chromium.json) · [WebKit 改前](apple-interactions/old-webkit.json) / [改后](apple-interactions/new-webkit.json) · [新旧镜像、运行中程序校验值](apple-interactions/build.json)。

测试使用同一组中英文、明暗外观、根字号和视口。8 组包括 320 × 568 中文深色、320 × 640 英文两倍字号、360 × 800 中文浅色、390 × 844 英文深色、667 × 320 横屏、768 × 680 英文两倍字号、1360 × 900 中英文各一组。前六组启用触控模拟，全部启用减少动态。组合按风险选取，没有覆盖每个条件的全排列。

- [交互专项](../../frontend/e2e/audit-interactions.mjs) 每组 62 项，检查选中行边界和活动 ID、对话框归焦、搜索关键词传递、字段及底部动作位置、七种下载器选项、退出取消、模态互斥和主按钮悬停对比度。表单滚动区域允许纵向滚动，横向容差 1 CSS px。输入框检查外层可点击区域。动作和输入区的触控短边目标 44 CSS px、指针目标 28 CSS px。测试通过不表示所有页面的全部控件都达到 44。
- 当前景、背景均为不透明颜色时，悬停测量取浏览器计算色，按 sRGB 相对亮度计算 `(L亮 + 0.05) / (L暗 + 0.05)`。页面级抽查另用真实截图像素取样，门槛与专项不同。两倍字号用根字号 32 CSS px 模拟，未模拟操作系统所有动态字体等级。
- [搜索页提交检查](../../frontend/e2e/audit-search-entry.mjs) 在本地拦截影视请求，分别发送带 `isComposing` 的 Enter 事件和普通 Enter，统计关键词和次数。它检验网页对输入事件的处理；不能证明真实输入法、屏幕键盘、VoiceOver 或实机 Safari 行为。WebKit 是 Windows 上的 Playwright 浏览器引擎。
- 复测中途发现 WebKit 站点下拉框可见区 44、内容高 53，改为根据字号设置最小高度后重测。另保留[中间镜像重复清除键截图](apple-interactions/intermediate-two-clears.png)和[超时日志](apple-interactions/intermediate-timeouts.txt)。基线每个引擎 3 个并发上下文，5.5 秒操作超时；最终专项每个引擎 2 个并发上下文，12 秒超时，两个引擎依次运行。检查项和阈值不变；这不是性能对比。历史异常单列，未计入通过数。

使用全新隔离项目，默认端口 18489 仅绑定宿主机回环，必须先完成下方只读专项，再执行会写测试数据的业务回归。需要本机已构建镜像、前端依赖及 Playwright 的 Chromium 和 WebKit。以下 PowerShell 示例对单个镜像执行；切换基准时使用另一个新的 Compose 项目和输出目录，勿复用有数据的库。

```powershell
$env:UX_IMAGE='ptp-ux-local:interact1226'
$compose='docs/ux-review-2026-12-26/compose.test.yml'
$config='../docs/ux-review-2026-12-26/docker-e2e.config.cjs'
$project='ptp-review-'+[Guid]::NewGuid().ToString('N')
$out=".tmp/$project"
docker compose -p $project -f $compose up -d --wait --wait-timeout 100
npm --prefix frontend run e2e -- -c $config --project=setup
foreach ($engine in 'chromium','webkit') {
  $env:APPLE_ENGINE=$engine
  node frontend/e2e/audit-interactions.mjs "$out/$engine"
  node frontend/e2e/audit-search-entry.mjs "$out/search-$engine"
  node frontend/e2e/audit-pages.mjs "$out/pages-$engine"
}
$env:E2E_AUDIT_DIR=[IO.Path]::GetFullPath("$out/runtime")
foreach ($narrow in '0','1') {
  $env:UX_NARROW=$narrow
  npm --prefix frontend run e2e -- -c $config
}
docker compose -p $project -f $compose down -v
```
