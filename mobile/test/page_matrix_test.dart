// SPDX-License-Identifier: AGPL-3.0-or-later
import 'package:flutter/material.dart';
import 'package:flutter_inappwebview/flutter_inappwebview.dart';
import 'package:ptpatronus/api/site.dart';
import 'package:ptpatronus/features/home/home_shell.dart';
import 'package:ptpatronus/features/webview_login/webview_login_page.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:shared_preferences/shared_preferences.dart';
import 'package:ptpatronus/api/monitor.dart';
import 'package:ptpatronus/core/api_client.dart';
import 'package:ptpatronus/features/account/account_page.dart';
import 'package:ptpatronus/features/adapter_health/adapter_health_page.dart';
import 'package:ptpatronus/features/announcements/announcements_page.dart';
import 'package:ptpatronus/features/assessment/assessment_page.dart';
import 'package:ptpatronus/features/assistant/assistant_page.dart';
import 'package:ptpatronus/features/backup/backup_page.dart';
import 'package:ptpatronus/features/brushflow/brushflow_page.dart';
import 'package:ptpatronus/features/cloud/cloud_page.dart';
import 'package:ptpatronus/features/contract/contract_page.dart';
import 'package:ptpatronus/features/dashboard/dashboard_page.dart';
import 'package:ptpatronus/features/doctor/doctor_page.dart';
import 'package:ptpatronus/features/downloaders/downloaders_page.dart';
import 'package:ptpatronus/features/entertainment/bet_game_view.dart';
import 'package:ptpatronus/features/entertainment/bigsmall_view.dart';
import 'package:ptpatronus/features/entertainment/blackjack_game_view.dart';
import 'package:ptpatronus/features/entertainment/card_synth_view.dart';
import 'package:ptpatronus/features/entertainment/cspt_scratch_view.dart';
import 'package:ptpatronus/features/entertainment/event_bet_view.dart';
import 'package:ptpatronus/features/entertainment/jgg_game_view.dart';
import 'package:ptpatronus/features/entertainment/longpt_daily_view.dart';
import 'package:ptpatronus/features/entertainment/longpt_medal_view.dart';
import 'package:ptpatronus/features/entertainment/longpt_wheel_view.dart';
import 'package:ptpatronus/features/entertainment/magic_farm_view.dart';
import 'package:ptpatronus/features/entertainment/magic_scratch_view.dart';
import 'package:ptpatronus/features/entertainment/novahd_lucky_view.dart';
import 'package:ptpatronus/features/entertainment/novahd_scratch_view.dart';
import 'package:ptpatronus/features/entertainment/panda_flip_view.dart';
import 'package:ptpatronus/features/entertainment/spinner_game_view.dart';
import 'package:ptpatronus/features/entertainment/entertainment_page.dart';
import 'package:ptpatronus/features/file_manage/file_manage_page.dart';
import 'package:ptpatronus/features/filter_rules/filter_rules_page.dart';
import 'package:ptpatronus/features/freeleech/freeleech_page.dart';
import 'package:ptpatronus/features/harem/harem_page.dart';
import 'package:ptpatronus/features/login/login_page.dart';
import 'package:ptpatronus/features/login/server_config_page.dart';
import 'package:ptpatronus/features/medal_wall/medal_wall_page.dart';
import 'package:ptpatronus/features/media/media_detail_page.dart';
import 'package:ptpatronus/features/media/media_settings_page.dart';
import 'package:ptpatronus/features/media_quality/media_quality_page.dart';
import 'package:ptpatronus/features/media_server/media_server_page.dart';
import 'package:ptpatronus/features/messages/messages_page.dart';
import 'package:ptpatronus/features/monitor/monitor_detail_page.dart';
import 'package:ptpatronus/features/monitor/monitor_page.dart';
import 'package:ptpatronus/features/notice/notice_page.dart';
import 'package:ptpatronus/features/notification/notification_settings_page.dart';
import 'package:ptpatronus/features/ops/ops_page.dart';
import 'package:ptpatronus/features/plugin/plugin_page.dart';
import 'package:ptpatronus/features/recommend/recommend_page.dart';
import 'package:ptpatronus/features/reseed/reseed_page.dart';
import 'package:ptpatronus/features/rss/rss_page.dart';
import 'package:ptpatronus/features/savept/savept_page.dart';
import 'package:ptpatronus/features/search/search_page.dart';
import 'package:ptpatronus/features/site_requests/site_requests_page.dart';
import 'package:ptpatronus/features/sites/sites_page.dart';
import 'package:ptpatronus/features/subscriptions/subscriptions_page.dart';
import 'package:ptpatronus/features/subtitle/subtitle_page.dart';
import 'package:ptpatronus/features/system/logs_page.dart';
import 'package:ptpatronus/features/system_settings/system_settings_page.dart';
import 'package:ptpatronus/features/trakt/trakt_page.dart';
import 'package:ptpatronus/features/transfer/transfer_page.dart';
import 'package:ptpatronus/features/workflow/workflow_editor_page.dart';
import 'package:ptpatronus/features/workflow/workflow_list_page.dart';

// Use the test binding's offline HTTP responses. Never initialize a native WebView.
class _OfflinePlatform extends InAppWebViewPlatform {
  @override
  PlatformInAppWebViewWidget createPlatformInAppWebViewWidget(
    PlatformInAppWebViewWidgetCreationParams params,
  ) => _OfflineView(params);
}

class _OfflineView extends PlatformInAppWebViewWidget {
  _OfflineView(super.params) : super.implementation();

  @override
  Widget build(BuildContext context) => Text(params.initialUrlRequest!.url!.host);

  @override
  T controllerFromPlatform<T>(PlatformInAppWebViewController controller) =>
      throw UnsupportedError('Offline test');

  @override
  void dispose() {}
}

void main() {
  final original = InAppWebViewPlatform.instance;
  setUpAll(() => InAppWebViewPlatform.instance = _OfflinePlatform());
  if (original != null) {
    tearDownAll(() => InAppWebViewPlatform.instance = original);
  }
  final pages = <String, Widget>{
    'HomeShell': const HomeShell(),
    'InAppWebViewPage': const InAppWebViewPage(
      initialUrl: 'https://sample.invalid/monitor',
    ),
    'WebViewLoginPage': WebViewLoginPage(
      site: Site.fromJson({
        'name': '示例站点',
        'base_url': 'https://sample.invalid/',
      }),
    ),
    'AccountPage': const AccountPage(),
    'AdapterHealthPage': const AdapterHealthPage(),
    'AnnouncementsPage': const AnnouncementsPage(),
    'AssessmentPage': const AssessmentPage(),
    'AssistantPage': const AssistantPage(),
    'BackupPage': const BackupPage(),
    'BrushFlowPage': const BrushFlowPage(),
    'CloudPage': const CloudPage(),
    'ContractPage': const ContractPage(),
    'DashboardPage': const DashboardPage(),
    'DoctorPage': const DoctorPage(),
    'DownloadersPage': const DownloadersPage(),
    'BetGameView': const BetGameView(siteId: 1, game: 'sample', name: 'Sample'),
    'BigSmallView': const BigSmallView(siteId: 1, game: 'sample', name: 'Sample'),
    'BlackjackGameView': const BlackjackGameView(siteId: 1, game: 'sample', name: 'Sample'),
    'CardSynthView': const CardSynthView(siteId: 1),
    'CsptScratchView': const CsptScratchView(siteId: 1),
    'EventBetView': const EventBetView(siteId: 1),
    'JggGameView': const JggGameView(siteId: 1),
    'LongPTDailyView': const LongPTDailyView(siteId: 1),
    'LongPTMedalView': const LongPTMedalView(siteId: 1),
    'LongPTWheelView': const LongPTWheelView(siteId: 1),
    'MagicFarmView': const MagicFarmView(siteId: 1),
    'MagicScratchView': const MagicScratchView(siteId: 1),
    'NovaHDLuckyView': const NovaHDLuckyView(siteId: 1),
    'NovaHDScratchView': const NovaHDScratchView(siteId: 1),
    'PandaFlipView': const PandaFlipView(siteId: 1),
    'SpinnerGameView': const SpinnerGameView(siteId: 1, game: 'sample', name: 'Sample'),
    'EntertainmentPage': const EntertainmentPage(),
    'FileManagePage': const FileManagePage(),
    'FilterRulesPage': const FilterRulesPage(),
    'FreeleechPage': const FreeleechPage(),
    'HaremPage': const HaremPage(),
    'LoginPage': const LoginPage(),
    'ServerConfigPage': const ServerConfigPage(),
    'MedalWallPage': const MedalWallPage(),
    'MediaDetailPage': const MediaDetailPage(source: 'tmdb', id: '1'),
    'MediaSettingsPage': const MediaSettingsPage(),
    'MediaQualityPage': const MediaQualityPage(),
    'MediaServerPage': const MediaServerPage(),
    'MessagesPage': const MessagesPage(),
    'MonitorDetailPage': MonitorDetailPage(
      target: MonitorTarget.fromJson({
        'id': 1,
        'name': 'Sample',
        'type': 'host',
      }),
    ),
    'MonitorPage': const MonitorPage(),
    'NoticePage': const NoticePage(),
    'NotificationSettingsPage': const NotificationSettingsPage(),
    'OpsPage': const OpsPage(),
    'PluginPage': const PluginPage(),
    'RecommendPage': const RecommendPage(),
    'ReseedPage': const ReseedPage(),
    'RssPage': const RssPage(),
    'SaveptPage': const SaveptPage(),
    'SearchPage': const SearchPage(),
    'SiteRequestsPage': const SiteRequestsPage(),
    'SitesPage': const SitesPage(),
    'SubscriptionsPage': const SubscriptionsPage(),
    'SubtitlePage': const SubtitlePage(),
    'LogsPage': const LogsPage(),
    'SystemSettingsPage': const SystemSettingsPage(),
    'TraktPage': const TraktPage(),
    'TransferPage': const TransferPage(),
    'WorkflowEditorPage': const WorkflowEditorPage(workflowId: 0),
    'WorkflowListPage': const WorkflowListPage(),
  };
  testWidgets('More opens downloads, returns to overview', (tester) async {
    SharedPreferences.setMockInitialValues({});
    tester.view.devicePixelRatio = 1;
    tester.view.physicalSize = const Size(360, 800);
    addTearDown(tester.view.resetDevicePixelRatio);
    addTearDown(tester.view.resetPhysicalSize);
    await tester.pumpWidget(const MaterialApp(home: HomeShell()));
    await tester.tap(find.text('更多').last);
    await tester.pump();
    await tester.pump(const Duration(seconds: 1));
    await tester.pump();
    await tester.tap(find.text('下载器').last);
    await tester.pump();
    await tester.pump(const Duration(seconds: 1));
    expect(find.byType(DownloadersPage), findsOneWidget);
    int current() => tester.widget<NavigationBar>(
      find.byType(NavigationBar),
    ).selectedIndex;
    expect(current(), 4);
    await tester.tap(find.text('概览').last);
    await tester.pump();
    expect(current(), 0);
    expect(find.byType(DashboardPage), findsOneWidget);
    await tester.pumpWidget(const SizedBox.shrink());
    await tester.pump(const Duration(seconds: 2));
  });
  for (final (width, scale, brightness) in [
    (360.0, 1.0, Brightness.light),
    (360.0, 2.0, Brightness.dark),
    (320.0, 1.0, Brightness.dark),
    (1024.0, 1.3, Brightness.light),
  ]) {
    for (final entry in pages.entries) {
      testWidgets('${width}px offline, ${scale}x: ${entry.key}', (tester) async {
        SharedPreferences.setMockInitialValues({});
        ApiClient().user = {'is_admin': true};
        addTearDown(() => ApiClient().user = null);
        tester.view.devicePixelRatio = 1;
        tester.view.physicalSize = Size(width, 800);
        addTearDown(tester.view.resetDevicePixelRatio);
        addTearDown(tester.view.resetPhysicalSize);
        tester.platformDispatcher.textScaleFactorTestValue = scale;
        addTearDown(tester.platformDispatcher.clearTextScaleFactorTestValue);
        await tester.pumpWidget(MaterialApp(
          theme: ThemeData(brightness: brightness, platform: TargetPlatform.iOS),
          home: entry.key.endsWith('View')
              ? Scaffold(body: entry.value)
              : entry.value,
        ));
        await tester.pump();
        await tester.pump(const Duration(seconds: 1));
        expect(find.byType(entry.value.runtimeType), findsOneWidget);
        expect(find.byType(ErrorWidget), findsNothing);
        if (entry.key == 'BlackjackGameView') {
          final buttons = tester.widgetList<FilledButton>(find.byType(FilledButton));
          expect(buttons.map((b) => b.onPressed != null), [true, false, false, false]);
          expect(find.byType(SnackBar), findsNothing);
        }
        if (entry.key.contains('WebView')) {
          expect(find.text('sample.invalid'), findsOneWidget);
          expect(find.byType(AppBar), findsOneWidget);
        }
        await tester.pumpWidget(const SizedBox.shrink());
        await tester.pump(const Duration(seconds: 2));
      });
    }
  }
}
