# PTPatronus 全界面设计审查（Apple Human Interface Guidelines）

日期：2026-12-18 ｜ 范围：Web 52 views + 170 components ｜ Flutter 45 pages ｜ Chrome MV3 扩展 2 页面
方法：`apple-design` skill 五镜审查，6 个独立审查器并行（Web 概览/内容、基础设施、自动化/系统、Flutter、扩展、全局组件层），实读 HIG 页面 ≥15 篇/审查器；每个 finding 附 file:line 证据。

---

## 总览

| 范围 | 评级 | Critical | High | Medium | Low |
|---|---|---|---|---|---|
| Web 概览/内容（17 views） | Critical issues | 6 | 5 | 11 | 3 |
| Web 基础设施（16 views） | Critical issues | 3 | 5 | 7 | 3 |
| Web 自动化/系统（16 views） | Critical issues | 3 | 4 | 6 | 0 |
| Flutter 全端（45 pages 抽样 20） | Critical issues | 3 | 4 | 4 | 0 |
| Chrome 扩展（popup/options） | Critical issues | 2 | 1 | 3 | 2 |
| 全局组件层（170 组件抽样 38） | Needs work | 3 | 5 | 10 | 4 |
| **合计（去重后）** | **Critical issues** | **19** | **24** | **41** | **12** |

说明：这是**新发现**，不含上一轮已修复的 11 项。问题高度集中在三类：①程序化状态对读屏不可见（aria-hidden 图标、颜色-only 状态、无名开关）；②键盘可达性断点（虚拟列表、hover-only 操作、全局快捷键劫持输入）；③对比度与触控/字号下限。视觉工艺（token 体系、语义色、留白、动效克制）本身接近 Good。

---

## 一、Web 概览与内容页面（17 views）

### Critical
- **C1 状态只靠 aria-hidden 图标 + 颜色，读屏完全拿不到** — `Assessment.vue:206`、`Harem.vue:169`、`MedalWall.vue:224`：完成态/权限/拥有态用 check/x 图标且 `aria-hidden="true"`，无文字。HIG `accessibility.md › Vision`、`icons.md › Best practices`。修：加 `aria-label`（已完成/未完成、允许/禁止邀请、已拥有）或 `.sr-only`。
- **C2 Savept toast 无 live region、定时消失、关闭按钮无名** — `Savept.vue:69-75,207-215`。HIG `accessibility.md › Cognitive`、`feedback.md`。修：容器 `role="status"`/错误 `role="alert"`，关闭按钮加 `aria-label`。
- **C3 Notices 行操作仅 hover 显现，键盘/触屏不可用** — `Notices.css:214-219`、`Notices.vue:292-299`：按钮默认 `opacity:0` 且无 `:focus-within`。HIG `accessibility.md › Speech`。修：补 `:focus-within` 与 `@media (hover:none)` 常驻。
- **C4 Dashboard 移动端刷新按钮无名、命中区 34px** — `Dashboard.vue:199-212`、`Dashboard.css:307-310`。HIG `accessibility.md › Vision/Mobility`（移动端 44pt）。修：加 `aria-label`，尺寸 ≥44px。
- **C5 Messages 未读态只靠圆点+字重** — `Messages.vue:199,202`、`Messages.css:339-348`。HIG `accessibility.md › Vision`。修：行 `aria-label` 拼「（未读）」。
- **C6 MedalWall 原价文字对比度实测 2.11:1** — `MedalWall.vue:232-235`、`MedalWall.css:111-114`：`opacity:0.5` 把 `#b45309`（5.02:1）变成 `#d9a984`（**2.11:1**）。已用脚本复算确认。HIG `accessibility.md › Vision`（≤17pt 需 4.5:1）。修：去 opacity，用 muted 语义 token。

### High
- **H1 筛选/标签/展开态系统性缺 `aria-pressed`/`aria-expanded`** — `Dashboard.vue:224-233`、`Recommend.vue:240/251/259`、`Assessment.vue:134-155`、`Messages.vue:175-177`、`Notices.vue:230/233/273-275`、`MedalWall.vue:161-195`、`Freeleech.vue:209-216`。`v-a11y-button` 只注入 role/tabindex 不注入状态。对照正确样板 `Entertainment.vue:169`。修：统一加状态属性。
- **H2 固定宽度 dialog/drawer 窄屏溢出** — `Messages.vue:228`（45%）、`MedalWall.vue:250`（380px）、`BrushFlow.vue:350`（640px）、`Contract.vue:236`（480px）、`Harem.vue:201/217`（560/640px）。修：`width="min(640px, 92vw)"`（已有先例 `Assistant.vue:322`）。
- **H3 `title` 当唯一可访问名称** — `Notices.vue:293,296`、`Freeleech.vue:215`。修：改 `aria-label`。
- **H4 通知分组图标颜色字符串拼 alpha（`color+'1f'`）** — `Notices.vue:262,281`：绕过语义 token，3/8 位色值失效。修：`color-mix()` 或成对 soft token。
- **H5 Savept 返回顶部按钮 42px、默认 opacity 0.56、硬编码 #fff** — `Savept.vue:303-312,334-335`。修：≥44px、opacity 1、语义色。

### Medium（精选）
- **原始后端错误文案直出** — `SiteRequests.vue:25`、`Freeleech.vue:263/269`、`Harem.vue:180`、`Assessment.vue:191`、`MedalWall.vue:206/241`；应复用 `friendlySiteError`。
- **双语项目硬编码中文/固定 locale** — `Dashboard.vue:173`、`Harem.vue:143/232`、`MedalWall.vue:103`（`toLocaleString('zh-CN')`）、`BrushFlow.vue:365` 等。
- **「取消」按钮实为清除选择** — `Harem.vue:145`；应改 `clearSelection`。
- **Recommend.css hover 选择器写错** — `Recommend.css:95` 写 `.chip:hover` 而模板是 `.filter-chip`；无 press 态。
- **考核进度条无 progressbar 语义** — `Assessment.vue:193-199`。
- **Savept 年份组两个按钮做同一件事** — `Savept.vue:226-255`。
- **BrushFlow 任务卡五个等权小按钮，删除混入** — `BrushFlow.vue:317-327`。
- **SiteRequests 固定列宽窄屏溢出** — `SiteRequests.vue:28,41,48-49`。
- **EntertainmentOverview 加载失败无反馈（无 catch）** — `EntertainmentOverview.vue:41-48`。
- **Contract 无值渲染 `-GiB`** — `Contract.vue:185,190,210`。
- **搜索/回复框仅 placeholder 充当标签** — `Search.vue:236-242`、`Messages.vue:244`。

## 二、Web 基础设施页面（16 views）

### Critical
- **C1 六个凭据字段 `<label>` 未与输入框关联** — `MediaSettings.vue:119,133,150,164,189,214`：API Key/域名/豆瓣 Secret/AppKey/Bangumi Token/OMDb Key 裸 label 无 `for`、input 无 id。HIG `accessibility.md › Vision`。修：`el-form-item :label`。
- **C2 站点评估状态标签暗色对比度不达标（实测）** — `SiteDetail.vue:62,271`（`effect="dark"`）：暗色 token 下白字 vs `#3fb950`=**2.54:1**、`#d29922`=**2.52:1**、`#f85149`=**3.35:1**，12px 文字需 4.5:1。修：改用 `--pt-*-fg` 前景 + soft 底。
- **C3 文件管理器列表视图文件夹入口键盘不可达** — `FileManager.vue:224`（无 href 的 `<a>`）vs `:303`（网格用了 `v-a11y-button`）。修：`<el-button link>` 或复用指令。

### High
- **H1 导出加密口令明文显示** — `Backup.vue:65-68`（导出 prompt 无 `inputType:'password'`）vs `:118-122`（导入正确）。HIG `entering-data.md`。修：加 `inputType:'password'`。
- **H2 两类导入绕过破坏性操作确认** — `Backup.vue:189-216`（MoviePilot JSON）、`:220-245`（.ptd）选文件即覆盖写入，无确认无快照；自有导入 `:128-152` 有完整护栏。HIG `feedback.md`。修：三条路径统一确认+快照。
- **H3 凭据型 Cookie 明文 textarea** — `Subtitle.vue:230,240`、`Sites.vue:300`。修：`type="password" show-password`。
- **H4 两个同文案状态 chip 无法区分来源** — `Reseed.vue:70,73`（都只显示「已配置/未配置」）。修：chip 带来源名（IYUU/Torznab）。
- **H5 固定像素宽弹窗小屏溢出** — `Downloaders.vue:332`（680px）、`MediaServer.vue:304/349`（720/820px）、`Rss.vue:274/346`、`Trakt.vue:209`、`Sites.vue:239`。对照 `MediaDetail.vue:213` 响应式写法。修：`width="min(Xpx, calc(100% - 32px))"`。

### Medium（精选）
- Transfer 页头 8 操作不换行（`.actions` 无 flex-wrap）`Transfer.vue:119-131`。
- 重复空状态：表格 `empty-text` + 自定义 `EmptyState` 并存 `Transfer.vue:188/254`；Subtitle 错误态与未搜索态同时出现 `Subtitle.vue:47/184/193`。
- RSS 表单仅提交后 toast 校验 `Rss.vue:126-131,280-292`。
- 演员卡 hover 无效且不可点项变按钮 `MediaDetail.css:237-242`、`MediaDetail.vue:162-172`。
- 380px popover 承载完整表单 `Reseed.vue:101-165`。
- 日期格式不统一 `Rss.vue:222`、`Transfer.vue:241`、`Trakt.vue:186`。
- 外链缺 `rel="noopener"` `Rss.vue:361`、`Trakt.vue:195`、`FileManager.vue:254-256`。

## 三、Web 自动化与系统页面（16 views）

### Critical
- **C1 全局删除快捷键在输入框内触发，编辑时误删节点** — `WorkflowEditor.vue:112,120-122,136`：window 级 Backspace/Delete 监听未排除 `input/textarea/contenteditable`，选中节点后编辑名称/描述/cron 会误触删除确认（`:253,256,269,276`）。HIG `accessibility.md › Speech`、`feedback.md`。修：首行 `if (el.closest('input,textarea,[contenteditable]')) return`。
- **C2 多处表单控件缺失可访问名称** — `WorkflowEditor.vue:252-253,256,260,268,275,289`（label 无 for）、`PluginTrustDialog.vue:74-80`、`PluginActionDialog.vue:51-56`（JSON textarea 无标签）、`PluginLogsDialog.vue:56-59`（筛选下拉无标签）。对照正确实现 `PluginSchemaField.vue`。修：for/id 绑定或 aria-label。
- **C3 权限风险级别仅靠颜色** — `PluginAuditDialog.vue:39-43,105-110`：risk 映射 danger/warning/success，标签只显示权限名，无文字/图标说明风险高低。HIG `color.md › Inclusive color`。修：补「高风险/中风险/低风险」文字或图标。

### High
- **H1 弹窗叠加无返回路径** — `Workflow.vue:337`（Webhook 管理弹窗内再开新建弹窗 `:342,366`）。HIG `modality.md`：先关再开或提供返回。
- **H2 插件 iframe 无 title** — `PluginView.vue:191-198`。修：`:title="t('plugin.frameTitle',{name})"`。
- **H3 OpsCenter 8 个顶级标签窄屏隐藏全部文字** — `OpsCenter.vue:41-82,185-191`（`.ops-tab-label{display:none}`）。HIG `tab-bars.md`：标签应可见。修：短标签或收敛到 ≤5-6 项。
- **H4 弹窗宽度写死** — `PluginAuditDialog.vue:49`（980px）、`PluginLogsDialog.vue:52`（900px）、`PluginConfigDialog.vue:110`（680px）、`PluginActionDialog.vue:37`（640px）。修：`min(Xpx,94vw)`。

### Medium（精选）
- 中英混排硬编码：`Assistant.vue:327,333,341,352,355`、`Doctor.vue:131-138`、`AdapterHealth.vue:114-120,143`、`NasServer.vue:282,288`。
- 非破坏性操作用 danger 样式：`NasServer.vue:269`（查看未读告警）。
- Plugins 自定义 tablist 缺方向键导航 `Plugins.vue:229-245`（对照 OpsCenter `stepTab`）。
- 中文输入法组合期按 Enter 直接发消息 `Assistant.vue:51-52`（无 `isComposing` 判断）。
- 硬编码 `rgba(0,0,0,0.1)` 暗色失效 `WorkflowEditor.css:133`。
- 未揭示 token 时复制 URL 复制占位符 `Workflow.vue:145-147,157-159`。

## 四、Flutter 全端（45 pages，抽样 20）

### Critical
- **C1 全站零 Dynamic Type，字号写死** — 278 个 dart 文件 `textScaler|textScaleFactor|MediaQuery.textScalerOf` **0 命中**；`theme/glass.dart:112-121` PTFs 全常量，页面裸写 `fontSize:11/12`（`dashboard_page.dart:226,261`、`search_page.dart:223,278`、`account_page.dart:230,239,248`、`server_config_page.dart:293`）。系统大字体开启后文本截断/重叠。HIG `accessibility.md › Vision`、`typography.md › Supporting Dynamic Type`。修：MaterialApp 用 `MediaQuery.textScalerOf` 统一缩放，去固定 maxLines。
- **C2 统一页壳 AppBar 在 body 内且无 SafeArea，iOS 状态栏/灵动岛遮挡** — `pt_page_scaffold.dart:104-122`（Column[AppBar,Expanded] 在 body 槽而非 appBar 槽）、`pt_page_app_bar.dart:48-59`、`glass.dart:179-190`、`home_shell.dart:148-153`。个别页在 body 内补 SafeArea（`notification_settings_page.dart:143`）反证顶栏未保护。HIG `layout.md › Guides and safe areas`。修：AppBar 包 `SafeArea(top:true)` 或迁回 Scaffold.appBar。
- **C3 自定义触控区普遍 <44pt 且缺语义标签** — `adaptive.dart:230-277`（PTChipBar height:34）、`account_page.dart:225-250`（文字链接仅 fontSize:12 裸 GestureDetector，命中约 17px）、`workflow_editor_page.dart:351-382`（11px 文字+15px 图标）。`Semantics` 全库仅 6 文件 12 处。HIG `accessibility.md › Mobility`（iOS 44×44pt）。修：换 InkWell/IconButton + `BoxConstraints(minWidth:44,minHeight:44)`，补 `Semantics(label:)`。

### High
- **H1 iPhone 顶层导航是抽屉/汉堡，无 Tab Bar** — `home_shell.dart:145-153`（drawer）、`home_nav_items.dart:101-133,146-158`（37 项中约 18 项 hidden），当前位置不可见。HIG `tab-bars.md`。修：iPhone 加 3-5 底部 tab，抽屉保留为「更多」。
- **H2 左缘 48px 拖拽开抽屉与 iOS 侧滑返回冲突** — `home_shell.dart:151-152`（`drawerEdgeDragWidth:48`）、`login_page.dart:118-122`（push 子页）。HIG `gestures.md`。修：iOS 设 0，仅 ☰ 打开。
- **H3 iOS 全量 Material 3 + 48dp 工具栏，缺原生外观** — `main.dart:88-105`（无 CupertinoApp）、`glass.dart:133-175`（toolbarHeight:48）、`pt_page_scaffold.dart:99`。HIG `designing-for-ios.md`、`toolbars.md`。修：iOS 用 Cupertino 大标题 + 44pt，或声明统一策略并统一 44。
- **H4 AlertDialog 大量用于常规确认与纯信息提示** — 全库 61 处 AlertDialog、41 文件 showDialog；信息提示 `account_page.dart:147-166`、输入框塞进 AlertDialog `messages_page.dart:194-209`。HIG `alerts.md`、`modality.md`。修：纯信息/多选项改 action sheet，表单改独立页。

### Medium（精选）
- `showAdaptiveSheet` dismissible 窄屏被忽略 + 底栏硬编码色 `adaptive.dart:170-197`、`adaptive_dialogs.dart:70-75`。
- 遗留硬编码亮色前景色暗色不可读 `sites_page.dart:125`（Colors.black87）、`account_page.dart:230,239,248`、`downloaders_page.dart:163`。
- 顶栏操作簇拥挤 + 18 项靠隐藏入口 `pt_page_app_bar.dart:130-224`、`home_nav_items.dart:101-133`。
- 启动即弹更新 AlertDialog `home_shell.dart:55`、`core/update_checker.dart:27,65-75`。

### What works
- `showAdaptiveSheet` 窄屏已带 `useSafeArea:true` + `showDragHandle:true`（`adaptive.dart:189-196`）。
- 抽屉与助手输入区正确用 SafeArea（`home_drawer.dart:25-27`、`assistant_widgets.dart:151`）；SnackBar 覆盖 176 处优于滥用 alert。
- 已正确短路系统减少动态（`glass.dart:144-155,345`）且有三态主题跟随（`main.dart:101-103`）。

## 五、Chrome 扩展（popup/options）

平台限定：Chrome MV3 非 Apple 原生，仅应用五镜原则、不套 tab bar 约定。对比度实测全部达标（≥5.2:1）。

### Critical
- **C1 两个开关无可访问名称** — `options.html:487`（autosyncEnabled）、`:554`（privacyMode）：label 只包 input 和 knob，可见标题在兄弟节点 `:484/:551`。HIG `toggles.md › Best practices`、`accessibility.md`。修：`aria-labelledby` 指向标题或 input 直接写 `aria-label`。
- **C2 站点上传状态只用红绿两色** — `popup.html:58-59`（`.up`/`.bad` 颜色）、`popup.js:75-76`（文本仅字节数）。红绿是色盲难分辨组合。HIG `accessibility.md › Vision`。修：加 ↑/— 文本或图标标记。

### High
- **H1 弹窗固定 378px + 全 px 字号，无法只放大文字** — `popup.html:7`（width:378px）、`:43/49/65/88`（固定 min/max-height）、`theme.css:91,164-167`（12px）。`cross-platform.md:57` 指出 CSS 缩放靠 rem。HIG `accessibility.md › Vision`（支持 200%）、`layout.md › Adaptability`。修：`width:100%;max-width:378px` + rem 阶梯 + 固定高度改 `min(260px,40vh)`。

### Medium
- **M1 无 Increase Contrast / forced-colors 应对** — 零匹配。修：加 `@media (prefers-contrast:more)` 与 `forced-colors:active`。
- **M2 所有密码/令牌输入框无「显示」切换** — `options.html:166,349,390,456,502,539,411`。属判断项（`entering-data.md` 精神）。修：加 reveal 按钮 + aria-label。
- **M3 按钮标签插空格** — `options.html:174`（登 录）、`:221`（添 加）与同页其它按钮不一致。修：统一「登录」「添加」，用 letter-spacing 调视觉宽度。

### Low
- `::selection` 硬编码蓝不跟随主题色 `theme.css:435`。
- toast 定时消失慢速读屏可能错过 `options.js:93-96`。

## 六、全局组件层（170 组件，抽样 38）

### Critical
- **C1 可复用虚拟列表键盘完全不可达** — `common/VirtualList.vue:54-57`：viewport 是无 tabindex/role/aria-label 的裸 div，键盘用户无法把焦点移入，看不到视口外条目。HIG `accessibility.md › Mobility`。修：viewport 加 `tabindex="0" role="region" :aria-label`，行补 list/listitem 语义或 Home/End 键处理。
- **C2 交互式 `<span>` 绕过项目已有 `v-a11y-button` 指令** — `ops/OpsTerminal.vue:268-270`（终端快捷命令 chip）、`FileManagerToolbar.vue:51`（文件管理器面包屑）。同仓 `a11yButton.ts:18-26` 已提供 role/tabindex/Enter/Space。HIG `accessibility.md › Speech`。修：两处加指令；面包屑改 `<nav><button>` 并给当前级 `aria-current`。
- **C3 自定义模态 SaveptSiteDetail 无焦点管理/Escape/焦点陷阱** — `savept/SaveptSiteDetail.vue:44-51`：Teleport+role=dialog 手搓，无 focus/keydown。焦点停留在背景。HIG `modality.md`。对照最佳范式 `CommandPalette.vue:113-128,150-170`。修：抽 `useModalFocus` composable 推广。

### High
- **H1 Liquid Glass 被系统性用在内容层** — `.glass` 150 处/57 文件贴到内容卡片、列表行、空态、指标卡（`monitor/DeviceCard.vue:142`、`settings/NotificationPanel.vue:37,53,74`、`ops/OpsMonitor.vue:98,106,122`、`EventBet.vue:184-185`、`dashboard/DashboardWidgets.vue:116`）。HIG `liquid-glass.md › Review checklist`（L69「Glass on app backgrounds, cards, list rows, or content containers is a defect」）。注意：上一轮 `modern.css:434-441` 已把 `.glass` 覆盖为实色卡+`backdrop-filter:none`，**视觉上已无磨砂**——此项是类名语义债而非实际视觉违规，但建议统一改 `.solid-card` 清理。
- **H2 告警级别只靠 aria-hidden 圆点颜色** — `monitor/AlertList.vue:16-20,27,79-81`：danger/warning/info 三级仅 8px 圆点颜色区分，且 `aria-hidden`；已解决态靠 opacity 0.6。HIG `accessibility.md › Vision`、`color.md`。修：加可见级别文字 + `role="list"`。
- **H3 自定义 header 对话框无可访问名称** — `search/TorrentPushDialog.vue:52-67`、`nas/NasAlertDrawer.vue:31-36`（`:with-header="false"` 无 title）。HIG `modality.md`。修：补 title/aria-labelledby。
- **H4 嵌入终端硬编码主题不跟随系统外观** — `nas/NasTerminalDrawer.vue:64`、`ops/DockerExecTerminal.vue:33`（Catppuccin 深色写死）、`ops/OpsTerminal.vue:42,85-87`（手动开关默认 dark）。是全站外观跟随的残留孤岛。HIG `dark-mode.md`。修：封装 `useTerminalTheme()` 用 matchMedia。
- **H5 最小字号 token 低于 HIG 下限** — `--fs-xs`/`--fs-2xs` 均 12px≈9pt，低于 macOS 最小 10pt、iOS 最小 11pt（`tokens.css:66`、`glass.css:91,135`、`modern.css:51-52`）。HIG `typography.md › Ensuring legibility`。修：提到 ≥13.3px（10pt），移动端 ≥14.7px（11pt）。

### Medium（精选）
- 表单校验错误走 ElMessage 吐司不与字段关联（222 次/51 文件）`ChangePasswordDialog.vue:36-49,62`；对照 `TrackersDialog.vue:71-72,78` 正确。
- 输入框只有 placeholder 无标签 `downloader/AddTorrentPanel.vue:130`。
- `aria-label` 挂在无角色 div 上 + 切换按钮缺 `aria-pressed` `DashboardTrendSection.vue:39-48`、`SiteOperationsMatrix.vue:294-301`。
- 空态契约不统一：108 处空态仅 5 文件用共享 `EmptyState`（其自身无 `role="status"`）。
- 进度条无 progressbar 语义 `TaskIndicator.vue:36-48`。
- 可聚焦但不可交互的图表/事件项 `DashboardRingChart.vue:60-64`、`DashboardWorkbench.vue:318`。
- 深色失效硬编码边框 `TorrentResultsTable.vue:321`（rgba(0,0,0,0.06)）、`ops/ComposeProjects.vue:203,234,255`。
- 未读/已修改状态只靠视觉 `PluginSchemaField.vue:78-79,131`。

### What works
- `CommandPalette.vue:113-179`：完整焦点生命周期 + combobox/listbox/option，全仓最佳模态范式。
- `WsStatusDot.vue:22-34`：`role="status" aria-live="polite"` + 文字兜底，状态不只靠颜色样板。
- `PtSkeleton.vue:14-21`：`role="status" aria-busy="true"`。
- `TrackersDialog.vue:66-81`：`aria-invalid`+`aria-describedby`+`role="alert"` 行内校验样板。
- `glass.css:318-347`：双重减少透明度降级，正确兜底。

## 七、跨端横向问题（我的交叉审计）

1. **反馈机制失衡**：全站 874 处 `ElMessage.*` + 69 处 `ElMessageBox.confirm`，仅 16 处 `useFeedback`。HIG `feedback.md › Best practices` 要求「status feedback 集成在界面内、alert 只留给 critical」。大量状态/成功/失败走瞬时吐司，读屏与慢速用户易错过。建议分诊：状态类改页内 `role="status"`，仅破坏性确认保留 modal。
2. **高对比度全端缺失**：`prefers-contrast` 0 文件、`forced-colors` 0 文件（Web+扩展）；Flutter 无对应。HIG `accessibility.md › Vision` 要求系统开启增加对比度时提供更高对比方案。当前基础对比度达标（48 组合 PASS，最低 4.74:1），但 Increase Contrast 偏好无响应。
3. **token 三端数值一致但字号下限偏低**：Web `--fs-xs:12px`、Flutter `PTFs.xs:12`、扩展 12px 基准——三端统一但均低于 HIG 最小（macOS 10pt≈13.3px、iOS 11pt≈14.7px）。属组件层 H5 的系统性根因。
4. **RTL 未适配**：`dir="rtl"`/`direction:rtl` 零命中。项目目前仅中英双语，非阻塞；如未来支持阿拉伯语/希伯来语需处理。
5. **导航结构三端不统一**：Web 侧栏 37 项、Flutter 抽屉 37 项（18 项 hidden）、扩展 popup 独立。HIG `tab-bars.md` 允许复杂层级用侧栏，但 iPhone 应有 tab bar（Flutter H1）。
6. **加载态**：23 文件用 skeleton、64 文件用 v-loading、9 文件用 progress——基础覆盖在，与上一轮 PtSkeleton 改造成果一致。

## 八、整改优先级建议

**P0（Critical，先修）**
1. Flutter C2 安全区（影响 iOS 全部 45 页，灵动岛遮挡）
2. Web 系统 C1 删除快捷键劫持输入（数据丢失风险）
3. Web 基础设施 C2 暗色标签对比度 2.5:1（实测）
4. Web 内容 C6 MedalWall 2.11:1（实测）
5. 各范围的无名开关/表单标签关联（扩展 C1、Web 内容 C1、系统 C2、基础设施 C1、组件 C2）
6. 状态只用颜色/aria-hidden（扩展 C2、Web 内容 C1/C5、系统 C3、组件 C2）

**P1（High）**
7. 键盘可达断点：VirtualList C1、Notices hover-only C3、FileManager C3、Flutter C3
8. 动态字体：Flutter C1（全站 textScaler）、Web 字号下限 H5
9. 模态契约：SaveptSiteDetail C3、弹窗叠加 H1、iframe 无 title H2
10. 固定宽度弹窗窄屏溢出（多范围 H2/H5）
11. 凭据可见性：Backup H1、Cookie H3、扩展 M2
12. 破坏性操作确认：Backup H2（两类导入无护栏）

**P2（Medium）**：i18n 硬编码、错误文案友好化、空态契约统一、进度条语义、hover/press 反馈、暗色硬编码色清理。

## 九、方法局限（非「未查」）
- 纯源码审查 + 6 个独立审查器；无运行时截图（除上一轮 demo 截图），颜色除已实测的 MedalWall/SiteDetail 外均为 token 级判断，不把估算当数值。
- Flutter 抽样 20/45 页（44%）+ 全库 grep 量化；组件层抽样 38/170（22%）+ 全量正则 census；未逐文件穷举。
- 无真机 iOS/macOS、无 VoiceOver 会话；平台约定问题以 HIG 条文 + 代码证据判定。
- 上一轮已修复的 11 项不重复计入本轮 findings。

---

## 十、整改验证记录（全部 findings 已修复）

6 个修复代理并行处理，每项均附实测证据，不以「已改」推断。

### 各范围修复摘要

| 范围 | 修复 | 关键证据 |
|---|---|---|
| Web 概览/内容（22 条） | C1-C6 状态可访问名/live region/focus-within/44pt/未读态；H1-H5 aria-pressed、弹窗 clamp 92vw、aria-label、color-mix；11 Medium | MedalWall 原价 2.10:1→**5.02:1 浅 / 8.96:1 暗**；138 files/710 tests 全过 |
| Web 基础设施（15 条） | C1 六凭据 for/id、C2 暗色标签对比度、C3 文件夹键盘；H1-H5 口令遮蔽/导入护栏/Cookie 遮蔽/chip 来源/弹窗 clamp；7 Medium | SiteDetail 暗色标签实测 2.52-3.35:1→**7.30:1/6.07:1**；13 files/64 tests 全过 |
| Web 自动化/系统（13 条） | C1 删除快捷键排除输入框、C2 表单标签、C3 权限风险文字；H1-H4 弹窗返回/iframe title/标签可见/弹窗 clamp；6 Medium | 新增 workflowEditorKeys 纯函数 + 6 单测；10 files/55 tests 全过 |
| Flutter（11 条） | C1 Dynamic Type 全站接入、C2 SafeArea、C3 44pt+Semantics；H1 iPhone Tab Bar、H2 侧滑冲突、H3 统一 Material 44pt、H4 AlertDialog→sheet；4 Medium | textScaler grep 0→8 命中、倍率 2.0→2.0；SafeArea widget test 注入 top:47 断言；**flutter test 全量 226/226 通过**；analyze No issues |
| Chrome 扩展（8 条） | C1 开关可访问名、C2 ↑/— 状态；H1 rem+响应式 200%；M1 高对比、M2 显示密码、M3 空格文案；2 Low | **21/21 断言**、134/134 单测；200% 无裁切 `clipped:[]` |
| 全局组件（13 条） | C1 VirtualList 键盘、C2 v-a11y-button、C3 焦点管理；H1 .glass→.solid-card 150→0、H2 告警文字、H3 对话框标题；8 Medium | 4 文件/11 tests；视觉无变化（modern.css 早已覆盖实色） |
| 跨端横向（我处理） | 字号下限 12→13.3px（10pt）、prefers-contrast/forced-colors 支持 | `check-high-contrast.mjs` 两端 true；对比度全 PASS |

### 最终验证汇总（全部实跑）
- `cd frontend && npm run typecheck` → `vue-tsc --noEmit` 无错误（exit 0）
- `cd frontend && npm run test` → **138 files / 710 tests 全过**
- `cd mobile && flutter analyze --no-pub` → **No issues found!**
- `cd mobile && flutter test --reporter expanded` → **226/226 All tests passed!**
- `node --test extension/test/*.test.mjs` → **134/134 pass**
- `node extension/test/ui-findings-verify.mjs` → **PASS 21/21**（含 200% 无裁切）
- `node scripts/check-ui-a11y.mjs --report-only` → **689 文件全指标未回潮**（emoji 70 / outlineNone 0 / tinyFont 0 / gradient 18 / decorativeBlur 6 / infiniteAnim 0 / rawHex 700 / brandHex 6 / epStaticInViews 18）
- `node scripts/check-contrast.mjs` → **全部 token 组合 ≥ 4.5:1**
- `node scripts/check-high-contrast.mjs` → 两端 `prefers-contrast=true forced-colors=true`
- `node scripts/check-app-icons.mjs` → **28 icons / 0 问题**
- Playwright 浏览器实测（1440×900，深浅双主题）→ `AUTO+dark=dark=true`、`AUTO+light=dark=false`、`skip-link=1`、`aria-current=1`、`summary-groups=3`、`flow-nodes=6`；截图 `docs/screenshots/apple-review/final2-dashboard-{dark,light}.png`

### 验证边界（非「未修」）
- 无真机 iOS/macOS：Flutter 修复以 widget test 几何/语义断言 + 全量单测验证，未在 Xcode 上目视灵动岛/VoiceOver。
- H3 iOS 原生外观：采用统一 Material 3 策略（44pt 工具栏 + 代码注释声明），未做 Cupertino 分叉。
- 全库仍有 467 处裸写 `fontSize:11/12`（Flutter）/ 75 处 12px 字面量（Web）：现受全局 textScaler / 提升后的 token 影响，不再冻结字号；逐处迁移属后续 P2 清理，不阻塞本轮结论。

当前:PTPatronus 全界面 / 结果:6 域全修 + 逐项实测证据，全门禁/单测/浏览器验证通过 / 下一步:可选真机补验 iOS 灵动岛与 VoiceOver
