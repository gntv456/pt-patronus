# 2026-12-29 · 入口与布局复核明细

[返回测试报告](qa-2026-12-29.md)

## Web · 83 个地址

每行包含 Chromium 和 WebKit 各两次检查：1360×900 中文浅色、360×800 英文深色。核对页面标题、主内容区、落点、选中分区、横向溢出、控件裁切和浏览器错误。数字是通过的页面检查次数，并非业务分支数。站点 1 和 review 插件使用测试数据。侧栏列另计两种引擎及两档尺寸下实际点击、当前高亮和菜单收起。

| 入口 | 类型或实际落点 | 页面检查 | 侧栏点击 |
| --- | --- | ---: | ---: |
| `/adapter-health` | 页面 | 4/4 | 4/4 |
| `/announcements` | 页面 | 4/4 | 4/4 |
| `/assessment` | 页面 | 4/4 | 4/4 |
| `/assistant` | 页面 | 4/4 | — |
| `/backup` | → `/settings?section=maintain&tab=backup` | 4/4 | 4/4 |
| `/brushflow` | 页面 | 4/4 | 4/4 |
| `/cloud` | → `/settings?section=connect&tab=cloud` | 4/4 | 4/4 |
| `/contract` | 页面 | 4/4 | 4/4 |
| `/dashboard` | 页面 | 4/4 | 4/4 |
| `/doctor` | → `/settings?section=maintain&tab=doctor` | 4/4 | 4/4 |
| `/downloaders` | 页面 | 4/4 | 4/4 |
| `/entertainment` | 页面 | 4/4 | 4/4 |
| `/entertainment/overview` | 页面 | 4/4 | — |
| `/files` | 页面 | 4/4 | 4/4 |
| `/filter-rules` | → `/settings?section=media&tab=filter-rules` | 4/4 | 4/4 |
| `/freeleech` | 页面 | 4/4 | 4/4 |
| `/harem` | 页面 | 4/4 | 4/4 |
| `/login` | 页面 | 4/4 | — |
| `/medal-wall` | 页面 | 4/4 | 4/4 |
| `/media-detail` | 页面 | 4/4 | — |
| `/media-settings` | → `/settings?section=media&tab=media-settings` | 4/4 | — |
| `/mediaquality` | → `/settings?section=media&tab=mediaquality` | 4/4 | 4/4 |
| `/mediaserver` | 页面 | 4/4 | 4/4 |
| `/messages` | 页面 | 4/4 | 4/4 |
| `/nas-server` | 页面 | 4/4 | 4/4 |
| `/notices` | 页面 | 4/4 | 4/4 |
| `/ops-center` | 页面 | 4/4 | 4/4 |
| `/ops-center?tab=database` | 分区 / 锚点 | 4/4 | — |
| `/ops-center?tab=disk` | 分区 / 锚点 | 4/4 | — |
| `/ops-center?tab=docker` | 分区 / 锚点 | 4/4 | — |
| `/ops-center?tab=files` | 分区 / 锚点 | 4/4 | — |
| `/ops-center?tab=process` | 分区 / 锚点 | 4/4 | — |
| `/ops-center?tab=ssh` | 分区 / 锚点 | 4/4 | — |
| `/ops-center?tab=terminal` | 分区 / 锚点 | 4/4 | — |
| `/plugins` | 页面 | 4/4 | 4/4 |
| `/plugins?tab=market` | 分区 / 锚点 | 4/4 | — |
| `/plugins/view/review/summary` | 页面 | 4/4 | — |
| `/recommend` | 页面 | 4/4 | 4/4 |
| `/reseed` | 页面 | 4/4 | 4/4 |
| `/rss` | 页面 | 4/4 | 4/4 |
| `/savept` | 页面 | 4/4 | 4/4 |
| `/search` | 页面 | 4/4 | 4/4 |
| `/settings` | 页面 | 4/4 | 4/4 |
| `/settings?section=automation&tab=schedule` | 分区 / 锚点 | 4/4 | — |
| `/settings?section=connect&tab=cloud` | 分区 / 锚点 | 4/4 | — |
| `/settings?section=connect&tab=cloud&cloudTab=records` | 分区 / 锚点 | 4/4 | — |
| `/settings?section=connect&tab=cloud&cloudTab=rules` | 分区 / 锚点 | 4/4 | — |
| `/settings?section=connect&tab=cloud&cloudTab=tasks` | 分区 / 锚点 | 4/4 | — |
| `/settings?section=connect&tab=cookiecloud` | 分区 / 锚点 | 4/4 | — |
| `/settings?section=connect&tab=files` | 分区 / 锚点 | 4/4 | — |
| `/settings?section=connect&tab=llmgateway` | 分区 / 锚点 | 4/4 | — |
| `/settings?section=connect&tab=ocr` | 分区 / 锚点 | 4/4 | — |
| `/settings?section=connect&tab=oidc` | 分区 / 锚点 | 4/4 | — |
| `/settings?section=connect&tab=servarr` | 分区 / 锚点 | 4/4 | — |
| `/settings?section=connect&tab=trakt` | 分区 / 锚点 | 4/4 | — |
| `/settings?section=maintain&tab=backup` | 分区 / 锚点 | 4/4 | — |
| `/settings?section=maintain&tab=doctor` | 分区 / 锚点 | 4/4 | — |
| `/settings?section=maintain&tab=logs` | 分区 / 锚点 | 4/4 | — |
| `/settings?section=media&tab=filter-rules` | 分区 / 锚点 | 4/4 | — |
| `/settings?section=media&tab=filter-rules&rulesTab=custom` | 分区 / 锚点 | 4/4 | — |
| `/settings?section=media&tab=filter-rules&rulesTab=group` | 分区 / 锚点 | 4/4 | — |
| `/settings?section=media&tab=media-settings` | 分区 / 锚点 | 4/4 | — |
| `/settings?section=media&tab=mediaquality` | 分区 / 锚点 | 4/4 | — |
| `/settings?section=media&tab=subtitle` | 分区 / 锚点 | 4/4 | — |
| `/settings?section=notify&tab=notification` | 分区 / 锚点 | 4/4 | — |
| `/settings?section=notify&tab=tgbot` | 分区 / 锚点 | 4/4 | — |
| `/settings#about` | 分区 / 锚点 | 4/4 | — |
| `/site-requests` | 页面 | 4/4 | 4/4 |
| `/sites` | 页面 | 4/4 | 4/4 |
| `/sites/1` | 页面 | 4/4 | — |
| `/sites/1?tab=assessment` | 分区 / 锚点 | 4/4 | — |
| `/sites/1?tab=brushflow` | 分区 / 锚点 | 4/4 | — |
| `/sites/1?tab=freeleech` | 分区 / 锚点 | 4/4 | — |
| `/sites/1?tab=reseed` | 分区 / 锚点 | 4/4 | — |
| `/sites/1?tab=savept` | 分区 / 锚点 | 4/4 | — |
| `/subscriptions` | 页面 | 4/4 | 4/4 |
| `/subscriptions?tab=rss` | 分区 / 锚点 | 4/4 | — |
| `/subtitle` | → `/settings?section=media&tab=subtitle` | 4/4 | 4/4 |
| `/trakt` | → `/settings?section=connect&tab=trakt` | 4/4 | 4/4 |
| `/transfer` | 页面 | 4/4 | 4/4 |
| `/transfer?view=pending` | 分区 / 锚点 | 4/4 | — |
| `/workflow` | 页面 | 4/4 | 4/4 |
| `/workflow-editor` | 页面 | 4/4 | — |

## Flutter · 65 个页面、容器和独立视图

四组离线布局分别为 360 亮色、360 深色双倍字号、320 深色、1024 亮色 1.3 倍字号，高度均为 800。检查组件挂载、布局异常和退出清理。WebView 两项仅检查宿主外框。

| 组件 | 源文件 | 布局 |
| --- | --- | ---: |
| AccountPage | [account_page.dart](../mobile/lib/features/account/account_page.dart) | 4/4 |
| AdapterHealthPage | [adapter_health_page.dart](../mobile/lib/features/adapter_health/adapter_health_page.dart) | 4/4 |
| AnnouncementsPage | [announcements_page.dart](../mobile/lib/features/announcements/announcements_page.dart) | 4/4 |
| AssessmentPage | [assessment_page.dart](../mobile/lib/features/assessment/assessment_page.dart) | 4/4 |
| AssistantPage | [assistant_page.dart](../mobile/lib/features/assistant/assistant_page.dart) | 4/4 |
| BackupPage | [backup_page.dart](../mobile/lib/features/backup/backup_page.dart) | 4/4 |
| BrushFlowPage | [brushflow_page.dart](../mobile/lib/features/brushflow/brushflow_page.dart) | 4/4 |
| CloudPage | [cloud_page.dart](../mobile/lib/features/cloud/cloud_page.dart) | 4/4 |
| ContractPage | [contract_page.dart](../mobile/lib/features/contract/contract_page.dart) | 4/4 |
| DashboardPage | [dashboard_page.dart](../mobile/lib/features/dashboard/dashboard_page.dart) | 4/4 |
| DoctorPage | [doctor_page.dart](../mobile/lib/features/doctor/doctor_page.dart) | 4/4 |
| DownloadersPage | [downloaders_page.dart](../mobile/lib/features/downloaders/downloaders_page.dart) | 4/4 |
| BetGameView | [bet_game_view.dart](../mobile/lib/features/entertainment/bet_game_view.dart) | 4/4 |
| BigSmallView | [bigsmall_view.dart](../mobile/lib/features/entertainment/bigsmall_view.dart) | 4/4 |
| BlackjackGameView | [blackjack_game_view.dart](../mobile/lib/features/entertainment/blackjack_game_view.dart) | 4/4 |
| CardSynthView | [card_synth_view.dart](../mobile/lib/features/entertainment/card_synth_view.dart) | 4/4 |
| CsptScratchView | [cspt_scratch_view.dart](../mobile/lib/features/entertainment/cspt_scratch_view.dart) | 4/4 |
| EntertainmentPage | [entertainment_page.dart](../mobile/lib/features/entertainment/entertainment_page.dart) | 4/4 |
| EventBetView | [event_bet_view.dart](../mobile/lib/features/entertainment/event_bet_view.dart) | 4/4 |
| JggGameView | [jgg_game_view.dart](../mobile/lib/features/entertainment/jgg_game_view.dart) | 4/4 |
| LongPTDailyView | [longpt_daily_view.dart](../mobile/lib/features/entertainment/longpt_daily_view.dart) | 4/4 |
| LongPTMedalView | [longpt_medal_view.dart](../mobile/lib/features/entertainment/longpt_medal_view.dart) | 4/4 |
| LongPTWheelView | [longpt_wheel_view.dart](../mobile/lib/features/entertainment/longpt_wheel_view.dart) | 4/4 |
| MagicFarmView | [magic_farm_view.dart](../mobile/lib/features/entertainment/magic_farm_view.dart) | 4/4 |
| MagicScratchView | [magic_scratch_view.dart](../mobile/lib/features/entertainment/magic_scratch_view.dart) | 4/4 |
| NovaHDLuckyView | [novahd_lucky_view.dart](../mobile/lib/features/entertainment/novahd_lucky_view.dart) | 4/4 |
| NovaHDScratchView | [novahd_scratch_view.dart](../mobile/lib/features/entertainment/novahd_scratch_view.dart) | 4/4 |
| PandaFlipView | [panda_flip_view.dart](../mobile/lib/features/entertainment/panda_flip_view.dart) | 4/4 |
| SpinnerGameView | [spinner_game_view.dart](../mobile/lib/features/entertainment/spinner_game_view.dart) | 4/4 |
| FileManagePage | [file_manage_page.dart](../mobile/lib/features/file_manage/file_manage_page.dart) | 4/4 |
| FilterRulesPage | [filter_rules_page.dart](../mobile/lib/features/filter_rules/filter_rules_page.dart) | 4/4 |
| FreeleechPage | [freeleech_page.dart](../mobile/lib/features/freeleech/freeleech_page.dart) | 4/4 |
| HaremPage | [harem_page.dart](../mobile/lib/features/harem/harem_page.dart) | 4/4 |
| HomeShell | [home_shell.dart](../mobile/lib/features/home/home_shell.dart) | 4/4 |
| LoginPage | [login_page.dart](../mobile/lib/features/login/login_page.dart) | 4/4 |
| ServerConfigPage | [server_config_page.dart](../mobile/lib/features/login/server_config_page.dart) | 4/4 |
| MedalWallPage | [medal_wall_page.dart](../mobile/lib/features/medal_wall/medal_wall_page.dart) | 4/4 |
| MediaDetailPage | [media_detail_page.dart](../mobile/lib/features/media/media_detail_page.dart) | 4/4 |
| MediaSettingsPage | [media_settings_page.dart](../mobile/lib/features/media/media_settings_page.dart) | 4/4 |
| MediaQualityPage | [media_quality_page.dart](../mobile/lib/features/media_quality/media_quality_page.dart) | 4/4 |
| MediaServerPage | [media_server_page.dart](../mobile/lib/features/media_server/media_server_page.dart) | 4/4 |
| MessagesPage | [messages_page.dart](../mobile/lib/features/messages/messages_page.dart) | 4/4 |
| InAppWebViewPage（外框） | [inapp_webview_page.dart](../mobile/lib/features/monitor/inapp_webview_page.dart) | 4/4 |
| MonitorDetailPage | [monitor_detail_page.dart](../mobile/lib/features/monitor/monitor_detail_page.dart) | 4/4 |
| MonitorPage | [monitor_page.dart](../mobile/lib/features/monitor/monitor_page.dart) | 4/4 |
| NoticePage | [notice_page.dart](../mobile/lib/features/notice/notice_page.dart) | 4/4 |
| NotificationSettingsPage | [notification_settings_page.dart](../mobile/lib/features/notification/notification_settings_page.dart) | 4/4 |
| OpsPage | [ops_page.dart](../mobile/lib/features/ops/ops_page.dart) | 4/4 |
| PluginPage | [plugin_page.dart](../mobile/lib/features/plugin/plugin_page.dart) | 4/4 |
| RecommendPage | [recommend_page.dart](../mobile/lib/features/recommend/recommend_page.dart) | 4/4 |
| ReseedPage | [reseed_page.dart](../mobile/lib/features/reseed/reseed_page.dart) | 4/4 |
| RssPage | [rss_page.dart](../mobile/lib/features/rss/rss_page.dart) | 4/4 |
| SaveptPage | [savept_page.dart](../mobile/lib/features/savept/savept_page.dart) | 4/4 |
| SearchPage | [search_page.dart](../mobile/lib/features/search/search_page.dart) | 4/4 |
| SiteRequestsPage | [site_requests_page.dart](../mobile/lib/features/site_requests/site_requests_page.dart) | 4/4 |
| SitesPage | [sites_page.dart](../mobile/lib/features/sites/sites_page.dart) | 4/4 |
| SubscriptionsPage | [subscriptions_page.dart](../mobile/lib/features/subscriptions/subscriptions_page.dart) | 4/4 |
| SubtitlePage | [subtitle_page.dart](../mobile/lib/features/subtitle/subtitle_page.dart) | 4/4 |
| LogsPage | [logs_page.dart](../mobile/lib/features/system/logs_page.dart) | 4/4 |
| SystemSettingsPage | [system_settings_page.dart](../mobile/lib/features/system_settings/system_settings_page.dart) | 4/4 |
| TraktPage | [trakt_page.dart](../mobile/lib/features/trakt/trakt_page.dart) | 4/4 |
| TransferPage | [transfer_page.dart](../mobile/lib/features/transfer/transfer_page.dart) | 4/4 |
| WebViewLoginPage（外框） | [webview_login_page.dart](../mobile/lib/features/webview_login/webview_login_page.dart) | 4/4 |
| WorkflowEditorPage | [workflow_editor_page.dart](../mobile/lib/features/workflow/workflow_editor_page.dart) | 4/4 |
| WorkflowListPage | [workflow_list_page.dart](../mobile/lib/features/workflow/workflow_list_page.dart) | 4/4 |

## 弹窗、抽屉和导航 · 104 个专项样本

从 207 处模板声明中选出 104 项。下表按组件汇总，包含重复使用的弹窗、子标签、步骤和导航。84 项直接在隔离组件环境中打开，另有 8 个内嵌项随父面板验证，11 项通过文件操作验证，侧栏通过导航实测。未将其余声明计作已逐项操作。

| 所在组件 | 样本数 | 验证途径 |
| --- | ---: | --- |
| [CelebrityDialog.vue](../frontend/src/components/CelebrityDialog.vue) | 1 | 组件打开、布局与交互 |
| [FileManagerDialogs.vue](../frontend/src/components/FileManagerDialogs.vue) | 6 | 文件操作 |
| [FileManagerExtraDialogs.vue](../frontend/src/components/FileManagerExtraDialogs.vue) | 5 | 文件操作 |
| [ReseedMissingDialog.vue](../frontend/src/components/ReseedMissingDialog.vue) | 1 | 组件打开、布局与交互 |
| [SearchPushDialog.vue](../frontend/src/components/SearchPushDialog.vue) | 1 | 组件打开、布局与交互 |
| [SiteFilterDialog.vue](../frontend/src/components/SiteFilterDialog.vue) | 1 | 组件打开、布局与交互 |
| [SiteTorrentFindDialog.vue](../frontend/src/components/SiteTorrentFindDialog.vue) | 1 | 组件打开、布局与交互 |
| [TorrentDetailDrawer.vue](../frontend/src/components/TorrentDetailDrawer.vue) | 1 | 组件打开、布局与交互 |
| [BrushFlowFormDialog.vue](../frontend/src/components/brushflow/BrushFlowFormDialog.vue) | 4 | 组件打开、布局与交互 |
| [CloudDialogs.vue](../frontend/src/components/cloud/CloudDialogs.vue) | 1 | 组件打开、布局与交互 |
| [DashboardExportDialog.vue](../frontend/src/components/dashboard/DashboardExportDialog.vue) | 2 | 组件打开、布局与交互 |
| [DashboardQuickTools.vue](../frontend/src/components/dashboard/DashboardQuickTools.vue) | 1 | 组件打开、布局与交互 |
| [DashboardWidgets.vue](../frontend/src/components/dashboard/DashboardWidgets.vue) | 1 | 组件打开、布局与交互 |
| [AddTorrentPanel.vue](../frontend/src/components/downloader/AddTorrentPanel.vue) | 1 | 组件打开、布局与交互 |
| [TorrentDrawer.vue](../frontend/src/components/downloader/TorrentDrawer.vue) | 2 | 组件打开、布局与交互 |
| [TorrentTable.vue](../frontend/src/components/downloader/TorrentTable.vue) | 1 | 组件打开、布局与交互 |
| [MediaServerDialogs.vue](../frontend/src/components/mediaserver/MediaServerDialogs.vue) | 2 | 组件打开、布局与交互 |
| [MediaServerReportDialog.vue](../frontend/src/components/mediaserver/MediaServerReportDialog.vue) | 1 | 组件打开、布局与交互 |
| [AgentManager.vue](../frontend/src/components/monitor/AgentManager.vue) | 1 | 组件打开、布局与交互 |
| [DeviceDetail.vue](../frontend/src/components/monitor/DeviceDetail.vue) | 1 | 组件打开、布局与交互 |
| [DeviceForm.vue](../frontend/src/components/monitor/DeviceForm.vue) | 1 | 组件打开、布局与交互 |
| [NasConfigDrawer.vue](../frontend/src/components/nas/NasConfigDrawer.vue) | 1 | 组件打开、布局与交互 |
| [NasHelpDialog.vue](../frontend/src/components/nas/NasHelpDialog.vue) | 1 | 组件打开、布局与交互 |
| [NasTerminalDrawer.vue](../frontend/src/components/nas/NasTerminalDrawer.vue) | 1 | 组件打开、布局与交互 |
| [ComposeProjects.vue](../frontend/src/components/ops/ComposeProjects.vue) | 2 | 组件打开、布局与交互 |
| [DockerAppStore.vue](../frontend/src/components/ops/DockerAppStore.vue) | 1 | 组件打开、布局与交互 |
| [DockerComposeLocal.vue](../frontend/src/components/ops/DockerComposeLocal.vue) | 2 | 组件打开、布局与交互 |
| [DockerCreateDialog.vue](../frontend/src/components/ops/DockerCreateDialog.vue) | 1 | 组件打开、布局与交互 |
| [DockerCreateWizard.vue](../frontend/src/components/ops/DockerCreateWizard.vue) | 2 | 组件打开、布局与交互 |
| [DockerExecTerminal.vue](../frontend/src/components/ops/DockerExecTerminal.vue) | 1 | 组件打开、布局与交互 |
| [OpsDisk.vue](../frontend/src/components/ops/OpsDisk.vue) | 3 | 组件打开、布局与交互 |
| [OpsDockerLogDialogs.vue](../frontend/src/components/ops/OpsDockerLogDialogs.vue) | 2 | 组件打开、布局与交互 |
| [OpsSsh.vue](../frontend/src/components/ops/OpsSsh.vue) | 1 | 组件打开、布局与交互 |
| [OpsTerminal.vue](../frontend/src/components/ops/OpsTerminal.vue) | 3 | 组件打开、布局与交互 |
| [PluginActionDialog.vue](../frontend/src/components/plugins/PluginActionDialog.vue) | 1 | 组件打开、布局与交互 |
| [SaveptAnnivCalendarDialog.vue](../frontend/src/components/savept/SaveptAnnivCalendarDialog.vue) | 1 | 组件打开、布局与交互 |
| [SaveptSiteDetail.vue](../frontend/src/components/savept/SaveptSiteDetail.vue) | 1 | 组件打开、布局与交互 |
| [TorrentFindMoreDialog.vue](../frontend/src/components/search/TorrentFindMoreDialog.vue) | 1 | 组件打开、布局与交互 |
| [TorrentPushDialog.vue](../frontend/src/components/search/TorrentPushDialog.vue) | 1 | 组件打开、布局与交互 |
| [CookieCloudPanel.vue](../frontend/src/components/settings/CookieCloudPanel.vue) | 1 | 组件打开、布局与交互 |
| [GeneralPanel.vue](../frontend/src/components/settings/GeneralPanel.vue) | 3 | 组件打开、布局与交互 |
| [NotificationChannelsMore.vue](../frontend/src/components/settings/NotificationChannelsMore.vue) | 1 | 组件打开、布局与交互 |
| [TgBotAuthMode.vue](../frontend/src/components/settings/TgBotAuthMode.vue) | 1 | 组件打开、布局与交互 |
| [SiteMatrixHistoryDialog.vue](../frontend/src/components/sites/SiteMatrixHistoryDialog.vue) | 1 | 组件打开、布局与交互 |
| [SitesRecordsDrawer.vue](../frontend/src/components/sites/SitesRecordsDrawer.vue) | 1 | 组件打开、布局与交互 |
| [TransferMoreDialogs.vue](../frontend/src/components/transfer/TransferMoreDialogs.vue) | 5 | 组件打开、布局与交互 |
| [AppSidebar.vue](../frontend/src/layouts/AppSidebar.vue) | 1 | 侧栏导航 |
| [BrushFlow.vue](../frontend/src/views/BrushFlow.vue) | 1 | 组件打开、布局与交互 |
| [Contract.vue](../frontend/src/views/Contract.vue) | 1 | 组件打开、布局与交互 |
| [Downloaders.vue](../frontend/src/views/Downloaders.vue) | 1 | 组件打开、布局与交互 |
| [Harem.vue](../frontend/src/views/Harem.vue) | 2 | 组件打开、布局与交互 |
| [MedalWall.vue](../frontend/src/views/MedalWall.vue) | 1 | 组件打开、布局与交互 |
| [MediaDetail.vue](../frontend/src/views/MediaDetail.vue) | 1 | 组件打开、布局与交互 |
| [MediaServer.vue](../frontend/src/views/MediaServer.vue) | 2 | 组件打开、布局与交互 |
| [Messages.vue](../frontend/src/views/Messages.vue) | 2 | 组件打开、布局与交互 |
| [NasServer.vue](../frontend/src/views/NasServer.vue) | 1 | 组件打开、布局与交互 |
| [PluginActionDialog.vue](../frontend/src/views/PluginActionDialog.vue) | 1 | 组件打开、布局与交互 |
| [PluginAuditDialog.vue](../frontend/src/views/PluginAuditDialog.vue) | 1 | 组件打开、布局与交互 |
| [PluginConfigDialog.vue](../frontend/src/views/PluginConfigDialog.vue) | 2 | 组件打开、布局与交互 |
| [PluginLogsDialog.vue](../frontend/src/views/PluginLogsDialog.vue) | 1 | 组件打开、布局与交互 |
| [PluginMarketSection.vue](../frontend/src/views/PluginMarketSection.vue) | 2 | 组件打开、布局与交互 |
| [PluginTrustDialog.vue](../frontend/src/views/PluginTrustDialog.vue) | 1 | 组件打开、布局与交互 |
| [Reseed.vue](../frontend/src/views/Reseed.vue) | 1 | 组件打开、布局与交互 |
| [Rss.vue](../frontend/src/views/Rss.vue) | 1 | 组件打开、布局与交互 |
| [Search.vue](../frontend/src/views/Search.vue) | 1 | 组件打开、布局与交互 |
| [Subtitle.vue](../frontend/src/views/Subtitle.vue) | 1 | 组件打开、布局与交互 |
| [Trakt.vue](../frontend/src/views/Trakt.vue) | 1 | 组件打开、布局与交互 |
| [Transfer.vue](../frontend/src/views/Transfer.vue) | 1 | 组件打开、布局与交互 |
| [WorkflowEditor.vue](../frontend/src/views/WorkflowEditor.vue) | 2 | 组件打开、布局与交互 |
