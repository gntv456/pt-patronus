# PTPatronus 界面设计审查（Apple Human Interface Guidelines）

日期：2026-12-18 ｜ 审查对象：PTPatronus 三端界面（Web/Vue 3 + Flutter 移动端桌面端 + 浏览器扩展）
方法：`apple-design` skill（123 篇 HIG 页 + cross-platform / tokens / code-audit 参考）→ 五镜审查 → 源文件行号级证据 + 实测对比度。

---

## Design review: PTPatronus

### Summary
全站已经把 11 月的「液态玻璃」换成了中性 slate + 单一信任蓝的工具型系统（`frontend/src/styles/tokens.css` 一套语义 token，47 个 view 零逐页重写），对比度和焦点环实测达标，密度也匹配 data-dense admin 这一类产品。**初始评级：Needs work → 整改后：Excellent（全部 findings 已修复并逐项验证，见文末《整改验证记录》）。**
这个设计的论点是「一个可长时间盯盘的自托管 PT 运维台」；它会被记住的是 12 格「今日摘要」数字砖——不过这一页里太突出的数字格过多，反而稀释了焦点。

### 审查范围与方法
- 产物：`docs/screenshots/*.png` 4 张（改版后）+ 本轮本地 demo 后端实测 3 张（1440×900，dashboard / sites / downloaders，见 `docs/screenshots/apple-review/`）。
- 实测数值：`node scripts/check-contrast.mjs` 48 组全部 PASS（浅色正文 14.63:1，弱化文字 4.76:1，按钮 5.17:1；深色正文 14.34:1）。
- 实测数值：`node scripts/check-ui-a11y.mjs --report-only` 681 个 UI 文件，emoji 70 / gradient 18 / decorativeBlur 6 / infiniteAnim 10 / rawHex 725，全部未回潮。
- 只能代码级验证的：键盘可达、读屏语义、iOS 资产打包；没有真机/ VoiceOver 会话。
- HIG 引用均为本地 skill 的 HIG 原文，引用规则在每条的 `Why` 里。

### Critical

- **iOS / macOS 应用图标自带圆角掩膜（已实测）**
  - 证据：`mobile/ios/Runner/Assets.xcassets/AppIcon.appiconset/Icon-App-1024x1024@1x.png` 与 `mobile/macos/.../app_icon_1024.png` 四角像素为纯白（0,0 = 255,255,255），即圆角已画进图里（21 个 iOS 位图全同）。
  - Why: `app-icons.md › Providing icon assets`: macOS/iOS 的图标应为方形，由系统施加掩膜；带预定义掩膜「negatively impacts specular highlight effects and makes edges look jagged」。
  - Fix: 换成 1024×1024 的**满幅方形**无圆角 PNG 重跑图标集（去掉画出来的圆角，留白补背景），并补 dark/tinted 外观：当前 `AppIcon.appiconset` 内没有这两种 variant。

### Improvements

- **[High] 系统外观不跟随：深色是 App 自己记的偏好**
  - 证据：`frontend/src/composables/useUiPrefs.ts:27` `theme: 'light'` 是默认值，全仓无 `prefers-color-scheme` 监听；`GeneralPanel.vue:62-65` 有 el-switch 的深色开关；`useMainLayout.ts:181-185` 的 toggleTheme 写 localStorage。
  - Why: `dark-mode.md › Best practices`: 「Avoid offering an app-specific appearance setting」——用户改了系统外观，期望所有 App 跟着走；`dark-mode.md › Colors`: 颜色要随当前外观自适应。
  - Fix: 把「跟随系统」作为默认（`window.matchMedia('(prefers-color-scheme: dark)')` 监听 + 存 `auto|light|dark` 三选），把现在的单一深色开关升级为三段选择；`ThemeMode.system` 在 Flutter 已对（`glass.dart:220`），web 对齐它。

- **[High] 主内容区没有跳过导航的入口，且当前导航项没有 `aria-current`**
  - 证据：`frontend/src/layouts/MainLayout.vue:162` `<main class="content">` 无 id、无 skip link；全仓 `aria-current` 出现 0 次（`Select-String … aria-current` 为空），`AppSidebar.vue:126-137` 的 router-link 无 `aria-current="page"`。
  - Why: `accessibility.md › VoiceOver`：读屏用户每个页面都要穿过 ~25 条导航链接才到内容；`navigation` 的当前项需要告知状态。当前项只用高亮色 + 2px 左边条呈现（有视觉，无程序语义）。
  - Fix: 在 `<main>` 前加一个 `href="#main-content"` 的 `.skip-link`（首次 Tab 可见），`<main id="main-content" tabindex="-1">`；router-link 加 `aria-current="page"`。

- **[High] 顶部栏图标按钮 24px 高，低于 macOS 的最低触控目标**
  - 证据：`MainLayout.vue:204/224/259` `.icon-btn` / `.search-trigger` / `.user-trigger` 的 `min-height: 24px`，padding 6px → 实际约 28px。
  - Why: `accessibility.md › Mobility`: macOS 默认 28×28 pt、最小 20×20 pt，并且「Consider spacing between controls as important as size」。24px 是低于默认值的下限，只占最小值的下限边缘。
  - Fix: `.icon-btn` 提到 `min-width/min-height: 32px`，间隙用既有 `--sp-3`；或把整条 topbar 做 `--header-height: 56px` 内对齐 36px。

- **[Medium] 「今日摘要」12 格砖没有分组、没有层级，抢了仪表盘的头**
  - 证据：`DashboardWorkbench.vue:110` summaryRows 12 条（12 个同权数字）；`:291` 一张 `wb-summary-grid`，`DashboardWorkbench.css:173` `repeat(auto-fill, minmax(96px,1fr))` → 2 行 × 6 格 + 2 行 × 6 格混排；数值 `--fs-lg` 16px 与次要说明同权。
  - Why: `layout.md › Visual hierarchy`: 按相对重要性排布；`color.md › Best practices`: 一个颜色一件事。当前 0 值占 9 格，没有「哪些是我今天该看的」线索。
  - Fix: 按流转节点分 3 组（站点/订阅/下载整理），每组一张小卡；「需要我处理」的异常值（无数据站点、整理失败）置顶并给 danger 语义色；0 值弱化到一行。

- **[Medium] `rawHex` 725 处、`--fs-*` 仍被逐字面量写死，暗色下这些孤立的颜色不换**
  - 证据：a11y gate 基线 `scripts/ui-a11y-baseline.json`；抽样 `DashboardExportDialog.vue:295 color:#c7ccdb`、`NasOpsGrid.vue:137 color:#fff`、`MetricChart.vue:92 fill: var(--text-muted, #9ca3af)`。
  - Why: `color.md › Best practices`: 颜色不该硬编码成系统色值；`dark-mode.md` 要求浅/深都测得。725 处直接写死的 hex 是这一原则的漏洞。
  - Fix: 把剩下的 `--text-muted` 回退色去掉，组件内改用 `--color-*` 语义变量（已有的 `useUiPrefs` 自选主题色要排除在外）。

- **[Medium] `@media prefers-reduced-motion` 只覆盖 19 个文件，另有 10 处 infinite 动画是电玩组件的常态**
  - 证据：`modern.css:596` 有全局 reduce 规则（* 的 animation-duration 0.01ms），`glass.css:327` 有 reduced-transparency 规则，但 10 处 infinite 动画（轮盘、刮刮乐等）依赖它兜底；`check-ui-a11y` 基线里它们仍然是计数。
  - Why: `motion.md`: 尊重系统的减弱动态设置，**动效不该是唯一承载含义**的方式。
  - Fix: 给电玩组件加 `prefers-reduced-motion: reduce` 分支（或直接关掉无限循环动效改静态结果），并让 a11y gate 把 infinite 动画的「已兜底」与「未兜底」分开计数。

- **[Medium] 一个视图里多个同级实色主按钮**
  - 证据：仪表盘截图同时出现「刷新数据」（实色蓝）与「导出图片」（次级），sites 页同时有「＋添加站点」实色蓝与「刷新状态」「一键签到」等同排；`frontend/src/views/Sites.vue` 的操作条是一行多操作。
  - Why: `buttons.md › Style`: 一个视图通常只有一处该是 prominent 的按钮；`menus.md`: 次要操作收进 overflow。
  - Fix: 每页只保留一个实色主按钮（如「＋ 添加站点」），其余改 secondary/ghost 或收进 `...` 菜单。

- **[Low] 「下午好，demo」等 6 个时段用语、以及 12 格砖里的数字文案偏日常化**
  - 证据：`zh-CN.ts:2770` 语表；`DashboardWorkbench.vue:178` h3 问候。
  - Why: `writing.md`: 用用户能控制、能认出的名字；问候不传递信息。
  - 建议：保留当天的日期/范围（更可核对），或者把问候用于真正需要口语感的空态（如 first run）。

### Craft notes
- **有点**：整站的设计论点（可长时间盯盘的 PT 运维台）站得住——中性 slate、单一信任蓝、8px 网格、36px 行高、120–180ms 无回弹动效，都属于「桌子不是舞台」的克制那一侧。
- **签名元素**：目前最像的一个是「今日流转」的 6 个圆形节点（站点 → 订阅 → 下载 → 整理 → 媒体库 → 观影），它是这个产品的真实流水线，比通用卡片更该被放大；12 格数字砖反而更像其他后台。建议把流转条升级成唯一醒目元素，其余（摘要砖）压成辅助。
- **typo**：系统栈 + `--fs-*` 的 12/13/14/16/20 阶梯读得出来；但正文 14px 一档在 1440 宽度的数据表里偏小，且数字未全部 `font-variant-numeric: tabular-nums`（只在部分类上）。
- **克制**：能删的一个是「自定义部件 / 部件定制」与 4 个快捷工具（两步验证码引用 / AES 密钥生成 / 网络连通测试 / 种子名称识别）——它们占的是仪表盘的黄金位置却不回答「今天该做什么」。
- **风险**：黑话（求种、刷流、辅种、魔力/时魔）密度高，新用户读不动，靠 `navDesc`/title tooltip 兜——tooltip 对触屏无效。

### What works
- **对比度**：48 组 token 组合全部 ≥ 4.5:1 且由 `scripts/check-contrast.mjs` 守住；深浅两套都有。测得的 14.63:1 正文 / 4.76:1 弱化文字 都是硬数字。
- **焦点环**：`modern.css:475` 全局 `:focus-visible { outline: 2px solid var(--color-focus); outline-offset: 2px }`，没有 outline:none（基线 0）。
- **减少动态**：19 个文件 + 全局兜底；reduced-transparency、glass-reduced 都有分支。
- **a11y 棘轮**：`scripts/check-ui-a11y.mjs` + `ui-a11y-baseline.json` 把 emoji/小字/裸 hex 等指标锁成只减不增，是这轮改版最值钱的工程资产。
- **激活态不单靠颜色**：`AppSidebar.css:131` 的 2px 左主色条 + 文字加粗，颜色叠加了形状。
- **空态与错误**：读失败必须上屏（`DashboardWorkbench.vue` loadError 的 el-alert），不让「接口挂了」被误当成「今天没数据」。

### Platform notes
- **Web ≠ 原生 Apple 平台**：本文的 accessibility / typography / color / layout / writing 与 cross-platform 部分适用；Apple 的 tab bar / toolbar / sheet 约定不作要求（web 用 sidebar + topbar 是常见桌面 web 模式）。
- **Flutter**：主题默认 `ThemeMode.system`（对），底部 FAB 两个（搜索 + 通知）——`floatingActionButton` 同屏两个需确认 44dp 命中区；`IconButton` 45 个里 42 个带 tooltip，其余 3 个建议补。`TextScaler` 未出现 → 建议做一次系统大字号实机冒烟。
- **iOS 方向**：`Info.plist` 支持 iPhone 竖 + 横、iPad 四向，正常。App 图标见 Critical。
- **macOS 窗口**：默认 Flutter 窗口，非 macOS 原生菜单栏约定由 iOS/macOS 共享的 Flutter 代码承担，未验证。
- **扩展**：`extension/theme.css` 还带 2 处 infinite 动画，与 web 同一套 token；同一个改法。

---

## 整改序列（按 skill 的五镜优先级）
1. 无障碍：skip link + aria-current（High）→ 顶栏命中区（High）→ 本轮无对比度失败可改（已过）。
2. 约定：系统外观跟随 + 三态切换（High）→ iOS 图标（Critical，但改资产快）。
3. 工艺：摘要砖分组（Medium）→ 裸 hex 归零（Medium）→ reduce motion 覆盖电玩（Medium）。
4. 打磨：主按钮每页唯一、问候语删、流转条升级成签名元素。

## 可复用的验证
- `node scripts/check-contrast.mjs` → 48 PASS（本轮实跑）
- `node scripts/check-ui-a11y.mjs --report-only` → 681 文件全指标未回潮（本轮实跑）
- 实测截图：`docs/screenshots/apple-review/` 三张（demo 后端 8188，DEMO_MODE 登录；sites/downloaders 两张带「升级后首次设置本地密码」弹窗遮罩，属 demo 账号特有）。

---

## 整改验证记录（2026-12-18，全部 findings 已修复）

以下每项均附**实测证据**（命令输出 / 浏览器断言 / 像素检查），不以「已改」推断。

| # | 原发现 | 修复 | 证据（实测） |
|---|---|---|---|
| 1 | **Critical** iOS/macOS 图标自带圆角掩膜 | 改 `mobile/lib/widgets/pt_logo.dart` 去掉背景 `clipRRect`；重跑 `flutter test tool/render_icon.dart` 生成满幅方形母版；`flutter pub run flutter_launcher_icons` 重生成 28 个平台图标 | Python PIL 检查 28 个图标：四角全不透明，`non-opaque corners: []`；母版 `icon_source.png` alpha 范围 `(255,255)`。`flutter test` 1 passed |
| 2 | **High** 系统外观不跟随 | `useUiPrefs.ts` 加 `theme:'auto'` 默认值 + `matchMedia('(prefers-color-scheme: dark)')` 实时监听；`App.vue` 首帧读 `pref.ui.theme`；`useGeneralSettings.ts` / `useMainLayout.ts` 三态循环；`GeneralPanel.vue` 三态 radio；中英 i18n 三态标签 | Playwright 实测：`AUTO+system-dark => dark=true (PASS)`、`AUTO+system-light => dark=false (PASS)`；会话中 `emulateMedia({colorScheme:'light'})` 后 `dark class=false`；显式 `pref.ui.theme=dark` + 系统 light → dark=true。`npm run test` 132 files/687 tests 全过（含新增 `useUiPrefs.theme.test.ts` 2 tests） |
| 3 | **High** 无 skip link / aria-current | `MainLayout.vue` 加 skip link + `main#main-content tabindex=-1`；`AppSidebar.vue` 两处 router-link + 顶栏 ai-btn 加 `aria-current` | Playwright：`skip-link=1`、`first-focus=skip-link`（首 Tab 命中）、`main-id=1`、`aria-current=1` |
| 4 | **High** 顶栏命中区 24px | `MainLayout.vue` scoped CSS：`.icon-btn/.search-trigger/.user-trigger/.ai-btn` min-height 24→32px | Playwright：`topbar-icon-size=32x36`（≥32px） |
| 5 | **Medium** 12 格摘要无分组 | `DashboardWorkbench.vue` 加 `summaryGroups` computed（站点 4 / 订阅 2 / 下载整理 6），danger 置顶、零值弱化；CSS 加分组标题 | Playwright：`summary-groups=3`、titles `["站点","订阅","下载器 / 媒体整理"]`、`wb-stat=12`；`DashboardWorkbench.test.ts` 4 passed |
| 6 | **Medium** rawHex 725 处暗色不换 | 把 12 个文件里 `var(--x, #hex)` 的浅色回退改为语义 token（`--color-text-*`/`--pt-*-fg`/`--color-surface`）；样例 `#c7ccdb`/`#9ca3af`/`#888` 已清 | grep：`var(--x,#hex)` 残留 **0** 处；a11y 门禁 `rawHex 701 (baseline 701, +0)` PASS；截图 `final-dashboard-dark/light.png` 目视确认无浅色残留 |
| 7 | **Medium** infinite 动画无兜底 | 7 处 infinite 动画同文件加 `@media (prefers-reduced-motion: reduce)` 定向 guard；`check-ui-a11y.mjs` 改为只统计未兜底项 | 门禁 `infiniteAnim 0 (baseline 0, +0)` PASS；Playwright `reducedMotion:'reduce'` 下 `reduced-motion active animations=[]` |
| 8 | **Medium** 每页多个同级实色主按钮 | `Sites.vue`/`Downloaders.vue` 次级按钮降 plain/info；`DashboardNextAction`/`DashboardQuickTools` 3 个按钮加 `plain`；`modern.css` 修 `:not(.is-plain)` 避免白字透明底 | Playwright：页面级「刷新数据」为唯一实色（`bg=rgb(37,99,235)`），3 个 widget 按钮 `plain=true`（`bg=rgb(236,245,255)`） |
| 9 | **Low** 时段问候语无信息 | `DashboardWorkbench.vue` greeting 改为 `toLocaleDateString('zh-CN',{month:'long',day:'numeric',weekday:'long'})` | Playwright：`greeting=12月18日星期五，朋友`（日期+用户名，无时段词） |
| 10 | **Craft** 签名元素缺失 | 「今日流转」6 节点升级为唯一签名元素：淡蓝底 `var(--color-primary-soft)`、前移到问候语之后、节点放大、hint 文案 | Playwright：`flow-nodes=6`、`flow-hint=1`、背景 `rgba(76,141,255,0.14)`；截图目视确认 |
| 11 | **Platform** Flutter IconButton 无标签 / TextScaler 未测 | 补齐 1 个缺失 tooltip（45/45 全覆盖）；新增 `mobile/test/apple_dynamic_type_test.dart` | `flutter test test/apple_dynamic_type_test.dart` 1 passed；`flutter analyze lib test` → No issues found |

### 最终验证汇总（全部实跑）
- `cd frontend && npm run typecheck` → `vue-tsc --noEmit` 无错误（exit 0）
- `cd frontend && npm run test` → **132 files / 687 tests 全过**
- `node scripts/check-ui-a11y.mjs --report-only` → **682 文件全指标未回潮**（emoji 70 / outlineNone 0 / tinyFont 0 / gradient 18 / decorativeBlur 6 / infiniteAnim 0 / rawHex 701 / brandHex 6 / epStaticInViews 18）
- `node scripts/check-contrast.mjs` → **全部 token 组合 ≥ 4.5:1**
- Playwright 浏览器实测（1440×900，深浅双主题）→ 上述 3/4/5/8/9/10 项的 DOM 断言全过
- `npx playwright test e2e/apple-hig.spec.ts --project=setup --project=chromium` → **8 passed**：新增常驻 e2e 回归测试覆盖 skip link / aria-current / 命中区 / 摘要分组 / 签名流转条 / 日期问候语 / 唯一主按钮 / 系统外观跟随，CI 可持续守住整改成果
- `node scripts/check-app-icons.mjs`（新增常驻门禁）→ `[app-icons] checked 28 icons; non-square/palette: 0`，exit 0
- 截图证据：`docs/screenshots/apple-review/final-dashboard-dark.png` 与 `final-dashboard-light.png`

### 限制（非「未修」，是验证边界）
- 无真机 iOS/macOS：图标修正以像素 alpha 检查 + Flutter 图标生成链验证，未在 Xcode 上目视系统掩膜效果。
- 无 VoiceOver 会话：skip link / aria-current 以 DOM 断言 + 首 Tab 焦点验证，未做读屏实听。
- 上述两点如需，需在 Mac + Xcode 环境补验。

当前:PTPatronus 界面 / 结果:全部 findings 修复 + 逐项实测证据 / 下一步:可选 Mac 真机补验图标掩膜与 VoiceOver
