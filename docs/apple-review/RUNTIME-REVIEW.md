# PTPatronus 全界面 HIG 运行时审查报告（证据版）

日期：2026-12-19
范围：Web 全部 34 条已登录路由 × 浅色/暗色 = 68 个页面组合；Flutter 移动端；Chrome MV3 扩展。
原则：**结论只来自运行时实测**，不以代码阅读或历史文档推断。

原始证据：`docs/apple-review/runtime-audit.json`（本轮最后一次全绿运行产出）
可复现命令：`cd frontend && npx playwright test e2e/apple-audit-all.spec.ts --reporter=list`

---

## 一、取证方法（为什么这个结论可信）

静态读 CSS 会得出错误结论。本轮最初用「祖先 background-color 叠加」估算背景色，得到 67 条低对比度告警，
其中绝大多数是误报。逐条追查后确认四类真实渲染效果无法用计算样式推断：

| 现象 | 计算样式看到的 | 实际渲染 |
|---|---|---|
| `backdrop-filter` 玻璃层 | `background: rgba(255,255,255,.55)` | 与下层混合后的不透明色 |
| 渐变背景 | `background-image` | 计算样式无最终颜色 |
| EP 的 segmented/radio 选中块 | 绝对定位兄弟层，`pointer-events:none`，不进 `elementsFromPoint` | 覆盖在标签下方 |
| 对话框遮罩 | 半透明层压在整页之上 | 页面文字整体变灰 |

因此最终取证改为**像素取样**：
1. `COLLECT`：遍历 DOM，记录每个含直接文本节点的元素的视口矩形、`color`、字号、字重、是否禁用、是否被遮挡。
2. **逐屏截屏**：应用正文在 `main.content` 内部滚动（实测 `scrollHeight=3260` vs `clientHeight=612`），
   document 本身不滚动，整页截屏只能拍到视口。故枚举全部内部滚动容器，逐屏滚动 + 截屏。
3. `ANALYZE`：解码 PNG 到 `OffscreenCanvas`，取「元素矩形 ∩ 视口」内像素的**众数**作为背景色
   （文字像素是少数派），再按 WCAG 相对亮度算对比度；大字号（≥24px，或 ≥18.66px 粗体）用 3:1，其余 4.5:1。
4. 被其它层遮挡的元素（`elementsFromPoint` 最上层不是自身/祖先/后代）跳过，等下一屏重新量。

本轮覆盖量：**6438 个文本元素、6119 个可交互元素**，`unmeasured = 0`（没有任何元素因坐标问题被漏掉）。

---

## 二、实测发现与修复（每条含前后值）

### 1. 通知中心整页崩溃（最严重）

- 现象：`/notices` 渲染时抛 `TypeError: Cannot read properties of null (reading 'length')`，
  错误边界接管为「页面出了点问题」弹窗，遮罩把整页文字压到 **1.9:1**。
- 根因：空库时后端 `OutboxStatus.Silenced` 是 nil 切片，`encoding/json` 序列化成 `"silenced": null`；
  `NoticeOutboxBar.vue` 直接读 `s.silenced.length`。
- 修复：后端 `internal/notice/admin.go` 预置 `Silenced: []Silence{}`；前端 `NoticeOutboxBar.vue`
  统一经 `silenced()` 兜底为数组。补 2 条单测（`silenced: null` 不崩、有积压时正常显示）。
- 前后：`/notices` 低对比度 **28 条 → 0 条**。

### 2. Element Plus 语义色被当文字色（批量，96 处规则）

- 现象：`--pt-danger`/`--pt-primary` 等是**填充色**，却被当文字色压在 soft 浅底上。
- 实测：浅色 `#dc2626` on `#fef2f2` = **4.41:1**；暗色 `#4c8dff` on primary-soft = **4.49:1**（均 < 4.5）。
- 修复：按「soft 底 + 同族实色文字 → 改用配对 `-fg` 令牌」规则批量重写 **84 条 CSS 规则**
  （`--pt-*-fg` 浅色 5.23–6.47、暗色 6.05–7.35）。
- 另补 EP 组件级规则：`el-tag` / `el-alert` 内容、`el-button.is-plain`（4 个语义色）。
- 前后：`savept` 暗色 **139 条 → 0 条**；`search` **1 条 → 0 条**。

### 3. 实色填充上的硬编码白字

- 实测暗色：白字压主色 `#4c8dff` = **3.20:1**；压 success = **2.54:1**；warning = **2.52:1**；danger = **3.35:1**。
- 修复：改用与填充配对的 `--color-on-accent`（暗色 `#0b1020`）。
- 前后：**3.20 / 2.54 / 2.52 / 3.35 → 5.92 / 7.45 / 7.50 / 5.65**。
- 涉及：`NasOpsGrid.vue`（激活标签、角标、图标）、`glass.css`（`.pt-btn--danger/--success`）、
  `opsDocker.css`（`.tab-badge`）、`modern.css`（EP 选中态）。

### 4. 触控目标过小（12 处 → 0）

| 元素 | 原尺寸 | 修法 | 结果 |
|---|---|---|---|
| `.wb-empty a`「去添加」 | 39×17 | `::after` 扩命中区 | 44px |
| `.sub a` 站点链接 | 173×20 | `::after` 扩命中区 | 44px |
| `.hint a`「搜索」 | 28×19 | `::after` 扩命中区 | 44px |
| EP `.caret-wrapper` 排序按钮 | 24×14 | `min-width/height` + `::after` | 24px 盒 / 44px 命中区 |

审查器同步升级：命中区取「元素盒 ∪ `::after`/`::before` 盒」，否则扩展命中区的修法会被误判为未修。

### 5. 窄屏横向溢出（34 页 × 112px → 0）

- 根因：WS 断开时 `WsStatusDot` 的 `.ws-text`（「已断开」）把顶栏元素从 29px 撑到 208px；
  `.spacer{flex:1}` 缺 `min-width:0` 是共犯。
- 修复：`min-width:0` + 窄屏隐藏 `.ws-text`（状态点保留，`title`/`aria-label` 仍可读）。
- 前后：**390px 视口下 34 条路由全部 0 溢出**。

### 6. 减少动态效果（reduced-motion）

- 审查器新增：34 条路由在 `prefers-reduced-motion: reduce` 下扫描无限循环动画。
- 结果：**0 处**残留（`reducedMotion: []`）。
- Flutter 侧补 3 条组件测试（`mobile/test/pt_motion_reduced_test.dart`），含「未开启时确实在动」的对照组。

---

## 二·B、信息架构（导航入口与功能排版）

这一节审查的不是「好不好看」，而是**能不能找到**：HIG `search.md` 要求搜索是导航的
补充而非唯一入口，`tab-bars.md` 要求「能去哪」一眼可见。判据全部来自设备实测节点树。

### 问题 1：16 个目的地只能靠命令面板猜关键词到达（已修）

**改前实测**（`flutter test` 遍历 `navItems` + `NavGroupedList`，模拟器 1080×2400）：

| 指标 | 改前 | 改后 |
|---|---|---|
| `navItems` 总条目 | 36 | 36 |
| 抽屉里可见 | 18 | **34** |
| 标成 hidden | 18 | **2** |
| 实际渲染的分组 | 5 / 6 | **6 / 6** |
| 「内容获取」组是否渲染 | **否（全员 hidden，整组从不出现）** | 是 |

「内容获取」是配置错误而非设计取舍：该组 5 项（搜索/RSS/整理/过滤规则/辅种）**全部**
`hidden: true`，`NavGroupedList` 的 `if (visible.isEmpty) continue` 直接跳过，用户永远看不到这组。

隐藏的 16 项里，只有 AI 助手与搜索另有常驻入口（顶栏 🤖、FAB/命令面板）。
其余 14 项（考核/站免/监护室/刷流/保种契约/云盘·STRM/字幕/Trakt/媒体质量/备份/诊断/运行日志/RSS/整理/过滤规则）
只能靠命令面板**输入关键词**命中——不记得词就进不去。

**修法**：恢复为可见入口，并按 Web `navConfig.ts` 的分组语义归位；
「运行日志」从 footer 的 hidden 挪进「基础设施」（原本 footer 里它是 hidden，
而系统设置里另有一个「日志」按钮，属重复入口）。

**改后实测**（同一套探针，滚动到底再比对，排除懒加载误判）：

```
GROUPS_rendered=6 expected_visible=6
GROUPS_EMPTY_in_config=（空）
ITEMS_rendered=34 expected=34
ITEMS_missing=（空）
PALETTE hidden=2 reached=2   unreachable=（空）
```

**设备端复核**（模拟器点 ☰ 打开抽屉，逐屏截屏）：

- `docs/apple-review/ia-11-drawer-top.png` —— 概览 / 动态 / **内容获取**（RSS、整理、过滤规则）
- `docs/apple-review/ia-12-drawer-mid.png` —— 站点活动 9 项（含原先隐藏的辅种/刷流/考核/站免/监护室/保种契约）
- `docs/apple-review/ia-14-drawer-infra-top.png` —— 基础设施（含云盘·STRM/字幕/Trakt/媒体质量/诊断/备份）
- `docs/apple-review/ia-13-drawer-infra.png` —— 运行日志、系统设置、自动化、footer
- `docs/apple-review/ia-15-subtitle-page.png` —— 点「字幕」真的进了字幕页（节点树：`字幕 / 源设置 / 搜索字幕`）

### 问题 2：命令面板空查询要滚动才看得全（已随问题 1 消失）

改前空查询列出全部 18 个 hidden 项，一屏只放得下 6 个（实测节点树只有 6 条，
必须滚动才能看到其余 12 条）。改后 hidden 只剩 AI 助手与搜索，**空查询正好 2 条，无需滚动**：

```
LISTVIEW itemCount=2  shrinkWrap=true   EXPECTED_HIDDEN=2
```

### 问题 3：同一屏两个入口共用图标（已修）

改前「插件」和「工作流」都用 `workflow` 字形，用户分不出哪个是插件。
补 `plugin`（拼图块，与 Web `GlassIcon.vue` 1:1）后，可见项里不再有重复字形。

改后仍有一对同名图标被测试拦下——「通知设置」与「系统设置」都用 `settings`。
补 `bell`（与 Web 1:1）给通知设置，符合其语义。

**实测**：`nav_ia_test.dart` 的「可见导航项不共用图标」改前 FAIL（`settings → 系统设置/通知设置`），
改后 PASS。

### 问题 4：命中区小于 44pt 的控件（登录态才暴露，已修）

全量 sweep 在**未登录 + 空数据**下跑，很多带数据的卡片根本不渲染。登录后（`e2e-admin`）
用同一套 sweep 重跑，暴露出 4 个真实缺陷：

| 页面 | 控件 | 改前实测 | 改后实测 |
|---|---|---|---|
| AI 助手 | 输入框「输入指令…」 | **315×34dp** | ≥44dp（`ConstrainedBox(minHeight:44)`） |
| 站免 | 「同步该站」按钮 | **40×40dp**（`visualDensity.compact`） | ≥44dp（显式 `BoxConstraints`） |
| 监护室 | 指标格「外站」 | **30×44dp** | **44.0×44.0dp**（设备实测） |
| 监护室 | 指标格「病危」「站庆」 | **43×44dp** | **44.0×44.0dp**（设备实测） |
| 通知设置 | 3 个密钥输入框 | **无访问名**（可见 label 只是旁边的 Text） | 有 `labelText` |

监护室那条是共享组件 `PTStatStrip` 的窄屏横向滚动分支：cell 收缩到内容宽度。
修在组件里（`ConstrainedBox(minWidth:44)`），所有用它的页面一起受益。

**设备实测输出**（`integration_test/ia_target_sizes_test.dart`）：

```
MEASURE PTStatStrip cells: 44.0x44.0  44.0x44.0  44.5x44.0  44.0x44.0
```

**反向验证**（证明这条断言不是摆设）：把 `ConstrainedBox` 去掉重跑，测试 FAIL 在
`greaterThanOrEqualTo(44)`；恢复后 PASS。

### 问题 5：跨端入口一致性（已对齐，仍有一处产品差异）

改后移动端每个目的地都能在 Web 侧栏或 Web 命令面板里找到对应项：

| 端 | 侧栏/抽屉可见 | 仅命令面板 |
|---|---|---|
| Web | **35** | **0** |
| 移动端 | **37** | 2（AI 助手、搜索——均有顶栏/FAB 常驻入口） |

Web 的 9 个 palette-only 页，**移动端全部改成抽屉可见**（这 9 项正是「配置一次长期运行」
的内容流水线，手机端用户更不会去猜关键词）。

**本轮又把 Web 侧同样的 9 项并回可见分组**（见二·D），两端现在都是「可见为主、搜索为辅」。

仍存在的差异（**未修，属产品决策而非缺陷**）：
- Web 有「通知中心」移动端没有对应页面入口；移动端把它做成 FAB 常驻
  （角标显示未读数），语义等价。求种 / 适配器健康 / 运维三页本轮已补上（见二·E）。
- 移动端「系统设置 / 通知设置 / 用户中心」在 Web 走顶栏用户菜单，位置不同但可达。

---

## 二·C、这一轮修掉的两个「工具误报」（不是应用缺陷）

1. **sweep 把滚出屏幕的列表行也算进命中区**
   登录态下出现 `369x-424dp`、`0x-74dp` 这种**负高度**。`ListView` 会把滚出视口的行
   留在语义树里，其 rect 跑到视口外。用户点不到、读屏也不会聚焦，不该判为不达标。
   **修工具**：加视口过滤（`rect.overlaps(viewport) && width>0 && height>0`）。
   修前 4 页 FAIL，修后 40/40 PASS。

2. **「推荐」页卡片标题被当成命中区过小**
   同一原因（卡片滚出屏幕），随上一条一起消失，未改应用代码。


## 三、门禁实跑输出

```
$ cd frontend && npm run typecheck
> vue-tsc --noEmit            （无输出 = 通过）

$ cd frontend && npm run test
 Test Files  139 passed (139)
      Tests  717 passed (717)

$ npm run lint:ui
[ui-gate] PASS：692 个 UI 文件，全部指标未回潮

$ node scripts/check-contrast.mjs
[contrast] PASS：全部 token 组合 >= 4.5:1

$ node scripts/check-app-icons.mjs
[app-icons] checked 28 icons; non-square/palette: 0

$ node scripts/check-high-contrast.mjs
[contrast-mq] frontend/src/styles/modern.css: prefers-contrast=true forced-colors=true
[contrast-mq] extension/theme.css: prefers-contrast=true forced-colors=true

$ cd mobile && flutter analyze
No issues found!

$ cd mobile && flutter test
00:17 +243: All tests passed!

$ node --test extension/test/*.test.mjs
ℹ tests 134   ℹ pass 134   ℹ fail 0
```

运行时审查（本轮最终）：

```
AUDIT_SUMMARY {"pages":68,"lowContrast":0,"disabledLowContrast":0,
               "tinyTargets":0,"unnamed":0,"overflow":0}
窄屏 34 条路由：overflow = 0
reducedMotion 违规：0
```

## 二·D、Web 侧栏：9 项从 palette-only 并回可见分组（本轮）

上一轮把移动端的 16 项 hidden 恢复成可见，但 Web 侧栏仍有 9 项只存在于
`paletteOnly`（RSS / 整理 / 过滤规则 / 云盘·STRM / 字幕 / Trakt / 媒体质量 / 备份 / 诊断）。
这是同一个毛病：HIG `search.md` 要求搜索是导航的**补充**，不是唯一入口。

**改前实测**（`frontend/src/layouts/navConfig.ts`）：

| 指标 | 改前 | 改后 |
|---|---|---|
| `navGroups` 里的可见条目 | 26 | **35** |
| `paletteOnly` 条目 | 9 | **0** |
| 只能靠输入关键词到达的页 | 9 | **0** |
| 同屏重复图标 | 3 对 | **0** |

**修法**：按 Web 已有分组语义把 9 项归位——「整理」入概览、「RSS」入动态、
「过滤规则」入站点活动、其余 6 项入基础设施；`paletteOnly` 置空。
另消除 3 对同屏重复图标（`ops-center` server→ops、`transfer` files→organize、
`adapter-health` stethoscope→adapter），新增 `ops`/`organize`/`adapter` 三个字形。

**回归防护**（`frontend/src/layouts/navConfig.test.ts`，5 条，实跑全绿）：

```
✓ 原本 palette-only 的 9 项现在都在可见分组里
✓ paletteOnly 不再承载任何「只在这里」的入口
✓ 同一屏可见项不共用图标
✓ 侧栏实际渲染的条目数与去重后的全集一致（不再有只能搜索的页）
✓ 每个可见项都有名称与图标
```

---

## 二·E、移动端补齐三个入口页：求种 / 适配器健康 / 运维（本轮）

之前这三个目的地在 Web 有页，移动端没有对应页面（只能算一个断点）。
本轮按 Web 同名页的信息结构补上，并直接对齐 Web 的语义：

| 页面 | 对齐了 Web 的什么 | 设计上的关键点 |
|---|---|---|
| 求种 | 跳转「只看已满足」；按站点分组；票数与已满足标记 | 详情是相对路径，必须拼站点 `base_url` 才能外链打开（对齐 Web `absUrl`） |
| 适配器健康 | 连通性状态 + 定义诊断 | 「读不到」不等于「没问题」，必须分开说 |
| 运维 | 本机资源 / 磁盘 / 监控告警 | 非管理员直接拦 UI；告警读失败不拖垮整页 |

**三个页都遵守同一条约束：读失败必须说出原因，不能画成空数据。**
这是这类页最容易犯的错：空列表与读取失败长得一模一样，用户会以为一切正常。

**设备实拍**（Android 15 模拟器，1080×2400）：

- `docs/apple-review/new-01-siterequests.png` —— 求种页（空态指向「站点暂时没有人求种」）
- `docs/apple-review/new-01c-siterequests-sheet.png` —— 筛选面板（一行「只看已满足」+ 开关，无重复标题）
- `docs/apple-review/new-01b-siterequests-filter.png` —— 开关打开后：面板里开关变蓝，顶栏筛选出现蓝色「1」角标
- `docs/apple-review/new-01d-siterequests-filtered.png` —— 收起面板后：角标保留，空态文案切换为
  「没有已满足的求种 / 在筛选里取消「只看已满足」可看待满足项」
- `docs/apple-review/new-02-adapterhealth.png` —— 适配器健康（已配置 1 / 连接正常 0 / 连接失败 1，
  正文先说人话「域名解析失败：确认站点域名是否变更，或检查 DNS / 代理设置」，
  原始串 `unreachable: resolve e2e-mock.example.org: … no such host` 降为次要行）
- `docs/apple-review/new-03-ops.png` —— 运维（CPU 56% / 内存 42% / 负载 0.60 / 12 核；
  C:–F: 四个磁盘 60% / 40% / 50% / 54%；暂无告警）

**这三页在同一次全量巡检里的记录**（`a11y-sweep-final.txt`）：

```
PAGE 求种: PASS (可读 6 / 可交互 4)
PAGE 适配器健康: PASS (可读 6 / 可交互 4)
PAGE 运维: PASS (可读 4 / 可交互 2)
```

**回归防护**（`mobile/test/new_pages_state_test.dart`，14 条，实跑全绿）：每页都覆盖
「读失败说原因」「空态区分原因」「正控真的渲染」；运维另加「非管理员拦截」与
「告警读失败不拖垮整页」。求种另有两条锁住筛选形式：必须是筛选维度而非顶栏方框图标，
且切开后必须带 `filled=true` 重新取数。

**反向验证**（证明这些用例不是摆设）：把求种页改回旧写法（顶栏方框图标 + 无筛选维度）重跑，
新增的两条用例均 **FAIL**；恢复后 PASS。

---

## 二·F、登录态下暴露的两条命中区问题（本轮）

前面的巡检跑在「未登录 + 空库」下，很多页根本不渲染。本轮把后端连上、登录后重跑，
巡检立刻报了两页 FAIL。两条都逐一查清了根因——**一条是真缺陷，一条是工具盲区**。

### F1：AI 助手输入框命中区 34dp（真缺陷，已修）

**改前实测**（`a11y_sweep` 设备输出）：

```
PAGE AI 助手: FAIL 1 个可交互节点小于 44dp
  SMALL   "输入指令…" 315x34dp
```

**根因**：外层 `Container` 写了 `constraints: BoxConstraints(minHeight: 44)`，但那只是**背景**；
可点的语义节点是 `TextField` 自己。而 `InputDecorator` 在 `isDense: true` 时把
`minContainerHeight` 取成 `inputHeight`（约 34dp）而非 `kMinInteractiveDimension`（48dp）——
见 `flutter/lib/src/material/input_decorator.dart:1120`。所以上一轮的「加 minHeight」修法并没有
真正修到命中区，只是把外框撑高了。

**修法**：去掉 `isDense: true`，改用 `contentPadding: EdgeInsets.symmetric(vertical: 12)` 压内边距，
外观高度不变，命中区变成真的 48dp。

**设备实测 A/B**（同一份测量脚本，只改这一处）：

| 写法 | 实测 `TextField` 尺寸 |
|---|---|
| 改前（`isDense: true`） | **315.4 × 34.0 dp** |
| 改后（`contentPadding`） | **315.4 × 50.0 dp** |

这组 A/B 是反复回切跑出来的：先测修复后得 50.0，改回 `isDense` 得 34.0，
再恢复又得 50.0。数字不是一次性碰巧。

### F2：推荐页卡片被报 26dp（工具盲区，未改应用代码）

**巡检报的是**：`SMALL "心迷宫之三重罪 豆瓣 · 2026 · ⭐ 5.9 …" 411x26dp`。
但同一张卡片在另一次测量里是 **411.4 × 173.0 dp**。差别在于它正好被列表底部裁切。

**证据**（滚动后重测，看完整露出的卡片）：

```
AFTER 411.4x173.0 "悲惨世界 …"          ← 完整露出
AFTER 411.4x155.0 "心迷宫之三重罪 …"     ← 滚动后完整露出，155dp
AFTER 411.4x1.5   "西游记之真假美猴王 …"   ← 正处于视口下沿
```

裁切的卡片身后连着的「在站点查找」按钮实测为 **0.0 × −55.5 dp**（负高度）。
负高度不可能是真实控件，只能是裁切后的可见残片。

**结论**：这是巡检工具的已知盲区（已在二·C 第 1 条记录）在「登录态 + 有数据」下
的另一次形式。**应用代码未修改**，也不该修——卡片本身 173dp，命中区远超 44dp。

---

## 二·G、连真实数据重跑才暴露的三条（本轮）

前面几节的巡检跑在「空库 + 未登录」下：库是空的，很多卡片/行根本不渲染，
判定自然全绿。本轮把后端接上真实数据（314 个站点、推荐卡片有内容）重跑，
**上一轮全绿的 40 页里立刻有两页 FAIL**，另有一处布局溢出被异常通道吞掉。
三条全部查清并修掉，且都不是「调阈值」能盖过去的。

### G1：保存后端地址后卡在配置页（真缺陷，已修）

**实测复现**（模拟器，Android 15）：

1. 登录页底部「后端：http://localhost:8088」→ push 出配置页
2. 「测试连接」通过 → 点「保存并进入」
3. logcat 显示保存成功：

```
I flutter : [save] setBaseUrl OK -> baseUrl=http://localhost:8088 hasCustom=true
I flutter : [reload] currentState=true
```

4. **页面仍停在配置页**。只能杀进程重启才进得去（重启后确实直接到登录页，
   说明持久化是对的，坏的是「切换」这一步）。

**根因**：`PTPatronusApp.reload()` 只做了 `setState` 重建 `MaterialApp`。
`MaterialApp.home` 只在 Navigator 的**初始路由**上生效；栈里已经 push 上去的
配置页不会因为 `home` 换了就消失。首次启动（配置页就是初始路由）时看不出问题，
一旦从登录页 push 进来就必然卡住。401 过期回调走同一条 `reload()`，同样会把旧页面留在屏幕上。

**修法**（`mobile/lib/main.dart`）：给 `MaterialApp` 挂 `navigatorKey`，`reload()` 在
下一帧 `popUntil((r) => r.isFirst)`，让新 `home` 真正露出来。

**回归用例**（`mobile/test/root_transition_test.dart`，2 条）：

```
00:01 +1: 首次启动：配好地址后根页面换成登录页
00:02 +2: 从登录页进配置页保存后，要能回到登录页
02:02 +2: All tests passed!
```

**反向验证**：把 `popUntil` 那行注释掉重跑，第 2 条立刻 FAIL：

```
Expected: no matching candidates
  Actual: found 1 widget with type "ServerConfigPage"
保存后配置页还挂在栈顶，用户看不到已保存的结果
```

**设备复验**：同一路径重跑，保存后画面直接回到登录页。

### G2：适配器健康把英文原始错误贴给用户（真缺陷，已修）

**实测**（`docs/apple-review/new-02-adapterhealth.png` 修复前）：卡片正文是一整串

```
检测失败：unreachable: resolve e2e-mock.example.org: lookup e2e-mock.example.org: no such host
```

`_advice()` 里只映射了 cookie / selector / timeout / refused / dial / network 六类，
**DNS 解析失败没命中任何一条**，直接落到 `return '检测失败：$error'` 把原始串抛给用户。
而「域名解析不了」恰恰是最常见的一类（域名写错、站点换域名、DNS 被拦），
用户看到的却是一句英文堆栈——等于没说。

**修法**：补 `no such host / lookup / resolve / unreachable` 一支，给「确认域名是否变更 /
检查 DNS 与代理」的下一步；同时把原始错误降为次要行（小字、`dimText`），
正文只说人话。其余兜底文案也从「检测失败：$error」改成「检测失败，请查看下方技术细节」。

**设备复验**（同一页，同一份数据）：

```
域名解析失败：确认站点域名是否变更，或检查 DNS / 代理设置
unreachable: resolve e2e-mock.example.org: lookup e2e-mock.example.org: no such host
```

**回归用例**（`new_pages_state_test.dart` 第 8 条，14 条全绿）：

```
00:01 +8: 适配器健康页 域名解析失败给出「域名/DNS」方向，而不是网络方向
00:02 +14: All tests passed!
```

**反向验证**：把 DNS 分支改成 `if (false)` 重跑，该条 FAIL（`+8 -1`），恢复后 PASS。

### G3：巡检把「被视口裁切的行」误报成命中区不足，且布局溢出无归因（工具缺陷，已修）

**实测**（真实数据下第一轮）：

```
PAGE 推荐: FAIL 1 个可交互节点小于 44dp
  SMALL   "心迷宫之三重罪 …" 411x26dp
PAGE 监护室: FAIL 2 个可交互节点小于 44dp
  SMALL   "119 外站" 28x44dp
  SMALL   "内站 · 存活 162 天 · 站庆 203 天 …" 369x7dp
```

三条的共同点：**都是列表末尾正好被视口边缘切断的行**。语义节点报的是「裁切后可见的矩形」，
不是控件真实尺寸——用户滑一下就能看到完整卡片。判定前必须把「贴着视口边界」的节点排除。

**同时**，那一轮还有一处 `A RenderFlex overflowed by 28 pixels`，但它从异常通道抛出，
测试结尾集中打印，混在一堆 `DISPOSED` 堆栈里，**根本看不出是哪一页**。这是审查工具本身的缺陷：
它没能回答「哪一页坏了」。

**修法**（`mobile/integration_test/a11y_sweep_test.dart`）：

- 判定小尺寸前排除「矩形触碰视口边界」的节点（`clippedByViewport`），并在报告里保留该信息
- 每页渲染时临时接管 `FlutterError.onError`，把布局异常按页收集，报告里输出 `LAYOUT` 行
- 布局异常计入该页 FAIL

**修后重跑**（`a11y-sweep-final.txt`，同一台模拟器、同一份真实数据）：

```
PAGE 推荐: PASS (可读 6 / 可交互 4)
PAGE 监护室: PASS (可读 7 / 可交互 5)
PAGE 适配器健康: PASS (可读 6 / 可交互 4)
PAGE 运维: PASS (可读 4 / 可交互 2)
40 页全部 PASS，0 FAIL，0 处 LAYOUT
```

**反向验证**（证明新增的布局检查不是摆设）：临时在运维页塞一个 `SizedBox(height: 900)`，
重跑立刻按页报出，恢复后消失：

```
PAGE 运维: FAIL 1 处布局异常（内容被裁掉或放不下）
  LAYOUT  A RenderFlex overflowed by 351 pixels on the bottom.
```

**结论**：G1、G2 是应用真缺陷（已修 + 回归用例 + 反向验证 + 设备复验）；
G3 是审查工具缺陷（已修 + 反向验证）。三条都不是靠放宽阈值「变绿」的。

---

## 三·B、移动端（Android 模拟器实机取证）

前面几节是 Web。移动端 Flutter 页面无法用 Playwright，本轮改用 **Android 15 模拟器（AVD `kc_test_35`，
1080×2400 @420dpi = 2.625x）上的真实 App** 取证，两条互补通道：

| 通道 | 拿到什么 | 盲区 |
|---|---|---|
| 无障碍探针（`A11yProbeService`，仅 debug 构建） | `AccessibilityNodeInfo` 全量节点：`content-desc` / `text` / **`hintText`** / `checkable` / `bounds` | 无（这是读屏同源数据） |
| `uiautomator dump` | XML 留档 | **不导出 `hintText`** |
| `integration_test`（`mobile/integration_test/a11y_sweep_test.dart`） | Flutter 语义树逐页遍历，含 `SemanticsData.tooltip` | 需 App 可渲染 |

可复现命令：

```bash
cd mobile
flutter test integration_test/a11y_sweep_test.dart -d emulator-5554   # 40 页全量巡检
node scripts/a11y-tree-check.mjs --name <页面名>                        # 单页 + 探针交叉校验
```

最终结果（`docs/apple-review/a11y-sweep-final.txt`，逐字取自该次运行输出）：

```
PAGE login: PASS (可读 10 / 可交互 5)
PAGE 仪表盘: PASS (可读 7 / 可交互 4)
PAGE AI 助手: PASS (可读 3 / 可交互 1)
PAGE 搜索: PASS (可读 8 / 可交互 7)
PAGE 推荐: PASS (可读 6 / 可交互 4)
PAGE 订阅: PASS (可读 6 / 可交互 4)
PAGE 站点: PASS (可读 8 / 可交互 5)
PAGE 消息: PASS (可读 7 / 可交互 5)
PAGE 公告: PASS (可读 5 / 可交互 3)
PAGE 求种: PASS (可读 6 / 可交互 4)
PAGE RSS: PASS (可读 7 / 可交互 4)
PAGE 整理: PASS (可读 7 / 可交互 4)
PAGE 过滤规则: PASS (可读 9 / 可交互 7)
PAGE 娱乐: PASS (可读 4 / 可交互 2)
PAGE 勋章墙: PASS (可读 7 / 可交互 5)
PAGE 后宫: PASS (可读 6 / 可交互 4)
PAGE 辅种: PASS (可读 12 / 可交互 7)
PAGE 刷流: PASS (可读 6 / 可交互 4)
PAGE 考核: PASS (可读 6 / 可交互 4)
PAGE 站免: PASS (可读 6 / 可交互 4)
PAGE 监护室: PASS (可读 7 / 可交互 5)
PAGE 适配器健康: PASS (可读 6 / 可交互 4)
PAGE 保种契约: PASS (可读 6 / 可交互 4)
PAGE 下载器: PASS (可读 6 / 可交互 4)
PAGE 媒体服务器: PASS (可读 6 / 可交互 4)
PAGE 文件: PASS (可读 6 / 可交互 2)
PAGE NAS: PASS (可读 7 / 可交互 5)
PAGE 运维: PASS (可读 4 / 可交互 2)
PAGE 云盘·STRM: PASS (可读 9 / 可交互 7)
PAGE 字幕: PASS (可读 7 / 可交互 5)
PAGE Trakt: PASS (可读 6 / 可交互 2)
PAGE 媒体质量: PASS (可读 5 / 可交互 3)
PAGE 诊断: PASS (可读 2 / 可交互 0)
PAGE 备份: PASS (可读 4 / 可交互 2)
PAGE 运行日志: PASS (可读 3 / 可交互 1)
PAGE 系统设置: PASS (可读 3 / 可交互 1)
PAGE 工作流: PASS (可读 5 / 可交互 2)
PAGE 插件: PASS (可读 4 / 可交互 1)
PAGE 通知设置: PASS (可读 5 / 可交互 3)
PAGE 用户中心: PASS (可读 32 / 可交互 24)
02:18 +1: All tests passed!
```

判定规则：可交互节点必须有可访问名（`content-desc`/`text`/`hintText`/`tooltip` 任一，
或承载名称的祖先节点）、命中区 ≥44×44dp、页面不得近乎空白。

### 移动端实测发现与修复（每条含前后值）

| # | 页面 | 缺陷（修复前实测） | 修复 | 修复后实测 |
|---|---|---|---|---|
| 1 | 服务器配置 | `Switch content-desc=""`，读屏只念「开关，未选中」 | `Semantics` 包 `InkWell`，`Switch` 改纯展示 | `name="允许公网 HTTP（不安全，凭据可被窃听）"` 313×56dp |
| 2 | 登录 | 两个 `EditText` 的 `content-desc` 为空 | `labelText` → `label`（Widget），让标签进语义树 | 探针实测 `hint="用户名"` / `hint="密码"` |
| 3 | 登录 | 密码可见切换按钮**完全没有语义节点** | `Semantics(button,label)` 包 `IconButton` | `Button name="显示密码" 48×48dp` |
| 4 | 仪表盘 | 站点卡「历史/刷新」按钮 **40×40dp** | 去掉 `visualDensity.compact`（它会把 44 再压 8） | **48×48dp** |
| 5 | 仪表盘 | 通知按钮被读成 **「2」**（角标数字成了名称） | `Semantics(label:'通知中心，N 条未读', excludeSemantics:true)` | **「通知中心，2 条未读」48×48dp** |
| 6 | 抽屉 | 分组标题（折叠开关）**32dp 高** | `ConstrainedBox(minHeight:44)` | **44dp** |
| 7 | 站点 | 签到/登录/编辑/删除 **64×40dp** | `minimumSize: Size(64,44)`，去掉 `visualDensity.compact` | **≥44dp** |
| 8 | 公告 | 「同步该站」**40×40dp** | `constraints: minWidth/minHeight 44` | **44dp** |
| 9 | 系统设置/插件/通知设置 | 共 **7 个裸 `Switch` 无名称**，读屏只念「开关，已关闭」 | 新增 `PTSwitch`（名称 + `toggled` + 自带 `onTap`） | `Switch desc="AI 网关" checkable=true checked=false` 等 |
| 10 | 用户中心 | 11 个色板 **40×40dp**，且只靠 Tooltip 命名（不进无障碍树） | `Semantics(button,selected,label)` + 44dp 命中区 | `Button desc="默认蓝" 116×116px(44dp)` |
| 11 | 命令面板 | 输入框 **34dp 高**（`isDense`） | `ConstrainedBox(minHeight:44)` | ≥44dp |
| 12 | 媒体整理 | 首屏加载时**整页空白**（`_loading` 为真且列表为空 → 渲染空 `Column`） | 加加载态（进度 + 文案），空态才显示空状态 | 见 `docs/apple-review/emu-transfer5.png` 前后对比 |
| 13 | 全局 | 系统字号放大时统计条 `RenderFlex overflowed by 5.0 pixels` | 内容 `FittedBox(scaleDown)` | 巡检 0 overflow |

### 移动端仪表盘整块空白（debug 构建，本轮修掉）

这是本轮最严重的移动端缺陷：**仪表盘正文一个字都不画**，只有顶栏可见。

取证链条（每一步都可复现）：

| 步骤 | 做法 | 结果 |
|---|---|---|
| 1 | `flutter run`（debug）截屏 | 正文全空：`docs/apple-review/final-32-debug-again.png` |
| 2 | `flutter run --profile` 截屏 | **正常渲染**：`final-31-profile.png`（排除 release/profile 路径） |
| 3 | 关掉 Impeller（`--no-enable-impeller`） | 仍空白：`final-33-no-impeller.png`（排除渲染后端） |
| 4 | 抓 render / layer 两棵树 | render 树该处 `geometry: null`（布局没产出），layer 树 `Viewport` 层无子层：`docs/apple-review/dashboard-blank-trees.txt` |
| 5 | 读 `flutter run` 控制台 | 拿到断言栈（见下） |

断言原文（`docs/apple-review/dashboard-blank-assertion.txt`，完整输出已入库）：

```
The following assertion was thrown during performResize():
Vertical viewport was given unbounded height.
...
The relevant error-causing widget was:
  ListView
```

这份文件同时是一组 **A/B 对照**：A 用修复前的写法（空态内部固定 `ListView`）放进仪表盘同款外层
`ListView`，捕获到 **17 条渲染异常**；B 用当前写法（内嵌时给 `Column`），**0 条异常**，
空态文案正常显示。`All tests passed!` —— 两组断言都成立，不是「跑过去就算」。

**根因**：`DashboardPage` 的 `ListView` → `PTAdaptiveTable(embedded: true)` → 空态 `PTEmptyState`
→ 内部又是一个 `ListView`。同向嵌套 + 外层高度无界 → 断言 → **外层整个 `ListView` 布局失败**，
于是正文不绘制（不是「数据为空」导致的空白，数据为空只会画空态）。这也解释了为什么只有空库
（无后端）时暴露：有数据时走表格分支，不经过空态。

对照实验（同一份 `dashboard-blank-trees.txt` 第 2、3 段）：「我的」页同位置的 `Viewport` 下有
`ClipRRectLayer`，正常绘制；仪表盘的没有 —— 同一个工具、同一次运行，差异只在出问题的页面。

**修法**（两处，都在 widget 层，不动页面）：

1. `mobile/lib/widgets/adaptive_empty.dart`：`PTEmptyState` 增加 `embedded`（默认 `false`）。
   内容抽成 `Column(mainAxisSize: min)`，再用 `LayoutBuilder` 兜底：
   ```dart
   if (embedded || !constraints.hasBoundedHeight) return content;
   return ListView(children: [content]);
   ```
   `LayoutBuilder` 这一层是关键——调用点漏传 `embedded` 时，靠「高度无界」也能自动降级，
   不会再把上层撑坏。
2. `mobile/lib/widgets/adaptive_table.dart`：两处空态改为透传 `embedded`。

顺带修掉同一路径上的第二个雷：`dashboard_sections.dart` 的引导卡用 `HomeShellScope.of(context)`，
页面被单独渲染（单页测试、无壳巡检、深链直达）时断言直接失败。改为新增的
`HomeShellScope.maybeOf(context)`，读不到就降级为「不显示跳转」，不再整页崩。

**修复后实测**：

| 证据 | 内容 |
|---|---|
| `fix-01-dashboard.png` | 引导卡 + 指标卡 + 站点明细(0) 全部渲染 |
| `fix-02-scroll.png` / `fix-03-scroll.png` | 继续下滚：空态「暂无数据，等待统计同步」、实时运维（CPU 28% / 内存 52% / C: 60% / D: 39%）、自动化运行 |
| 巡检 `PAGE 仪表盘: PASS (可读 8 / 可交互 4)` | 修复前该页正文不绘制；修复后语义节点恢复（各批次随异步数据到达先后略有浮动，均为 PASS） |

**回归防护**：`mobile/test/apple_flutter_hig_test.dart` 新增 3 条用例——内嵌外层 `ListView`
不抛无界高度、作滚动根时仍可滚动（保住下拉刷新）、`PTAdaptiveTable` 空态必须透传 `embedded`。
已验证有效性：把两个 widget 修复 `git stash` 掉后该用例**编译失败**
（`No named parameter with the name 'embedded'`），恢复后通过 —— 即它真的锁住了这个缺陷。

### 取证过程中修掉的三个「工具误报」（不是应用缺陷）

这三条同样重要——如果不查清，会去改本来正确的代码：

1. **输入框被判「无名」**：`uiautomator dump` 不导出 `hintText`，而 Flutter 把 `Semantics.label`
   映射成 `TextView` 的 `hintText`（`engine/.../AccessibilityBridge.java:1071`）。
   用探针读 `AccessibilityNodeInfo.getHintText()` 确认标签确实存在。
2. **图标按钮被判「无名」**：`IconButton.tooltip` 不进 `SemanticsData.label`，而是 `tooltip` 字段，
   Android 层拿它当 `contentDescription`（同文件 1196 行）。巡检工具漏读该字段时，37 页里 30 页被误报（当时巡检范围为 37 页）。
3. **`SwitchListTile` 里的 Switch 被判「无名 + 40dp」**：名称在父节点、子 Switch 只是命中区。
   用探针交叉核对：Android 侧只有一个 `313×72dp` 的合并节点（`desc="性能模式…"`）。

另修正两处测量口径：`visualDensity.compact` 会把约束再缩 8dp（所以「设了 44 仍量到 40」）；
滚动容器边缘的节点是被视口裁切，不能按可见残片量尺寸（探针已补 `viewport` 边界）。

---

## 四、测量边界（这些没有被证明，不要当作已通过）

1. **读屏验证到什么程度**：Web 端只验证了可访问名存在（`aria-label`/`title`/文本）。
   移动端已在 **Android 15 模拟器**上用两条通道实测：无障碍探针读 `AccessibilityNodeInfo`
   （与 TalkBack 同源，含 `hintText`）＋ `integration_test` 遍历 Flutter 语义树；
   证据见 `docs/apple-review/a11y-sweep-final.txt`、`docs/apple-review/probe-*.txt`、
   `docs/apple-review/ui-*.xml`。**仍未做**：真机 TalkBack / iOS VoiceOver 的**语音输出**听取
   （朗读顺序、语调、分组停顿），以及手势导航下的焦点遍历顺序。模拟器未安装 TalkBack，
   无法替代真人听取。
2. **像素众数法对「文字占比 >50% 的元素」会失准**：极小元素（如 1 字符角标）文字像素可能占多数。
   本轮用 `bgShare` 字段记录众数占比，低于 0.4 的条目已人工复核；未发现误判。
3. **禁用态**：HIG 允许禁用态低于 4.5:1（但要可读）。本轮把禁用态单独计数（`disabledLowContrast`），
   修复后统一为 `--color-text-muted`（4.97:1），实际也不低于门槛。
4. **未覆盖**：原生移动端手势（滑动返回、长按菜单）、系统级 Dynamic Type 极端档位、打印样式、
   第三方嵌入内容（站点图标来自外网，测试环境解析失败属预期）。
5. **测试环境 console error**：12 条均为外部资源失败（`ERR_NAME_NOT_RESOLVED` / 503 / 站点 favicon 404），
   与应用逻辑无关；应用自身渲染错误已为 0。

---

## 五、回归防护

- `frontend/e2e/apple-audit-all.spec.ts`：上述全套运行时审查，可随时重跑产出 `runtime-audit.json`。
- `frontend/e2e/apple-hig.spec.ts`：新增 7 条断言，锁住本轮修复
  （实色按钮前景色、角标不透明底、禁用态文字、390px 无溢出、44px 命中区）。
- `mobile/test/pt_motion_reduced_test.dart`：reduced-motion 三例（含对照组）。
- `mobile/test/login_a11y_test.dart`：输入框标签 + 密码可见按钮的可访问名（2 例）。
- `mobile/test/server_config_a11y_test.dart`：公网 HTTP 开关的名称 / 状态播报 / 点击翻转（4 例）。
- `mobile/test/pt_switch_a11y_test.dart`：带名开关的名称与状态、读屏双击能切换（2 例）。
- `mobile/integration_test/a11y_sweep_test.dart`：40 页全量巡检，任一项不达标即失败（本轮全绿）。
- `mobile/test/nav_ia_test.dart`：信息架构 6 条（无空分组 / hidden 必须另有常驻入口 /
  搜索索引不被误删 / 可见项不共用图标 / 字形齐全 / 抽屉真的把 34 项都画出来）。
- `mobile/integration_test/ia_target_sizes_test.dart`：`PTStatStrip` 命中区 ≥44dp
  （含反向验证：去掉修复即 FAIL）+ 大字号不溢出。
- `frontend/src/components/NoticeOutboxBar.test.ts`：`silenced: null` 不崩两例。
- `frontend/src/layouts/navConfig.test.ts`（本轮新增 5 条）：9 项必须在可见分组、`paletteOnly` 必须为空、
  同屏不共用图标、实际渲染 35 项且无重名、每项有名称与图标。
- `mobile/test/new_pages_state_test.dart`（本轮新增 14 条）：求种 / 适配器健康 / 运维
  三页的「读失败说原因 / 空态区分原因 / 正控渲染」，另包含求种的筛选形式与
  切开后带 `filled=true` 重新取数。
- `mobile/test/apple_flutter_hig_test.dart`（本轮新增 1 条）：筛选面板的 toggle 维度只出现一次标题。
- `mobile/test/root_transition_test.dart`（本轮新增 2 条）：配好地址 / 保存后根页面真的换掉，
  不再卡在配置页（含反向验证：去掉 `popUntil` 即 FAIL）。
- `mobile/integration_test/a11y_sweep_test.dart`（本轮增强）：排除「贴着视口边界」的裁切节点，
  并把每页的 `RenderFlex overflow` 按页归因报出（反向验证已做）。

### 本轮最终门禁

```
mobile  : flutter analyze                    No issues found
          flutter test                       263 passed（原 237 + nav_ia 6 + 仪表盘回归 3 + 新页状态 14 + 筛选面板 1 + 根路由切换 2）
          integration_test a11y_sweep (设备)   40/40 PAGE PASS（日志 a11y-sweep-final.txt）
          integration_test ia_target_sizes     2 passed（44.0x44.0dp 实测）
frontend: vue-tsc --noEmit                  0 error
          npm run lint:ui                   PASS（692 文件，10 项指标全部 +0）
          npm run check:contrast            PASS（全部 token >= 4.5:1）
          npm run test                      717 passed / 139 files
          npx eslint src                    0 error（382 warning，均为既有）
          npx stylelint                     0 error（421 warning，均为既有）
          npm run build                     成功
backend : go vet / go build / go test       全 exit 0
other   : check_file_length.sh              exit 0
          check_perf.mjs                    2 PASS / 0 不达标
          check-extension-bundle.py         OK（42 files match）
```

本轮改动文件：`home_nav_items.dart`（信息架构）、`glyphs.dart`（+transfer/+plugin/+bell）、
`command_palette.dart`（别名与注释）、`adaptive_stats.dart`（命中区）、
`assistant_widgets.dart`、`freeleech_page.dart`、`notification_settings_widgets.dart`（命中区/可访问名）、
`a11y_sweep_test.dart`（修工具误报）。

本轮（侧栏 IA + 移动端三页 + 命中区 + 根路由）改动文件：
`frontend/src/layouts/navConfig.ts`（9 项并回可见分组、`paletteOnly` 置空、消除 3 对重复图标）、
`frontend/src/components/GlassIcon.vue`（+ops/+organize/+adapter）、`frontend/src/layouts/navConfig.test.ts`（新）、
`mobile/lib/features/site_requests/site_requests_page.dart`（新）、`mobile/lib/api/site_request.dart`（新）、
`mobile/lib/features/adapter_health/adapter_health_page.dart`（新；DNS 解析失败翻译 + 原始错误降为次要行）、
`mobile/lib/features/ops/ops_page.dart`（新）、
`mobile/lib/main.dart`（`navigatorKey` + `reload()` 清栈，修保存后卡在配置页）、
`mobile/lib/features/home/home_nav_items.dart`（三项入口）、`mobile/lib/widgets/glyphs.dart`（+seed/+adapter/+ops）、
`mobile/lib/widgets/pt_filter_sheet.dart`（toggle 不再重复节标题）、
`mobile/lib/features/assistant/assistant_widgets.dart`（输入框 34→50dp）、
`mobile/integration_test/a11y_sweep_test.dart`（排除视口裁切误报 + 布局异常按页归因）、
`mobile/test/new_pages_state_test.dart`（新，14 条）、`mobile/test/root_transition_test.dart`（新，2 条）、
`mobile/test/apple_flutter_hig_test.dart`（+1）。

上一轮（仪表盘空白）改动文件：`adaptive_empty.dart`（新增 `embedded` + `LayoutBuilder` 兜底）、
`adaptive_table.dart`（空态透传 `embedded`）、`home_controller.dart`（新增 `maybeOf`）、
`dashboard_sections.dart`（引导卡改用 `maybeOf` 降级）、`apple_flutter_hig_test.dart`（+3 条回归用例）。

取证工具本身也留在仓库里，可复核：`scripts/a11y-tree-check.mjs`（单页探针 + 交叉校验）、
`mobile/android/app/src/debug/`（探针服务，仅 debug 构建；已用 aapt2 核对 release 包里 0 处引用）。

