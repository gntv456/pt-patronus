// SPDX-License-Identifier: AGPL-3.0-or-later
import 'dart:async';

import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:ptpatronus/core/api_client.dart';
import 'package:ptpatronus/features/entertainment/entertainment_page.dart';
import 'package:ptpatronus/features/filter_rules/filter_rules_page.dart';
import 'package:ptpatronus/features/home/home_controller.dart';
import 'package:ptpatronus/features/home/home_nav_items.dart';
import 'package:ptpatronus/features/home/home_shell.dart';
import 'package:ptpatronus/features/search/search_page.dart';
import 'package:ptpatronus/widgets/adaptive.dart';
import 'package:ptpatronus/widgets/pt_filter_sheet.dart';
import 'package:ptpatronus/widgets/pt_page_scaffold.dart';
import 'package:shared_preferences/shared_preferences.dart';

void main() {
  testWidgets('主壳逐一切换所有导航目的地，横竖屏转换后仍可返回概览', (tester) async {
    SharedPreferences.setMockInitialValues({});
    ApiClient().user = {'is_admin': true};
    addTearDown(() => ApiClient().user = null);
    tester.view.devicePixelRatio = 1;
    tester.view.physicalSize = const Size(320, 760);
    addTearDown(tester.view.resetDevicePixelRatio);
    addTearDown(tester.view.resetPhysicalSize);
    await tester.pumpWidget(const MaterialApp(home: HomeShell()));
    final shell = tester.element(find.byType(NavigationBar));
    final controller = HomeShellScope.of(shell);
    for (final (index, item) in navItems.indexed) {
      controller.select(index);
      await tester.pump();
      await tester.pump(const Duration(milliseconds: 400));
      expect(tester.takeException(), isNull, reason: item.label);
      expect(
        find.byType(item.builder(shell).runtimeType),
        findsOneWidget,
        reason: item.label,
      );
      expect(find.byType(ErrorWidget), findsNothing, reason: item.label);
    }
    tester.view.physicalSize = const Size(1024, 760);
    await tester.pump();
    await tester.pump(const Duration(seconds: 1));
    expect(find.byType(NavigationBar), findsNothing);
    tester.view.physicalSize = const Size(320, 760);
    await tester.pump();
    await tester.tap(find.text('概览').last);
    await tester.pump();
    expect(controller.index, 0);
    await tester.pumpWidget(const SizedBox.shrink());
    await tester.pump(const Duration(seconds: 2));
  });

  testWidgets('切到另一站点后第一站返回的玩法不能覆盖当前站', (tester) async {
    final slow = Completer<http.Response>();
    ApiClient.testClient = MockClient((req) async {
      final path = req.url.path;
      if (path.endsWith('/entertainment')) {
        return http.Response(
          '{"sites":[{"id":1,"name":"Site A"},{"id":2,"name":"Site B"}]}',
          200,
        );
      }
      if (path.endsWith('/1/games')) return slow.future;
      return http.Response('{"games":[{"id":"beta","name":"Game B"}]}', 200);
    });
    addTearDown(() {
      ApiClient.testClient?.close();
      ApiClient.testClient = null;
    });
    await tester.pumpWidget(const MaterialApp(home: EntertainmentPage()));
    await tester.pump();
    await tester.tap(find.byTooltip('站点：Site A'));
    await tester.pump();
    await tester.pump(const Duration(milliseconds: 500));
    await tester.tap(find.textContaining('Site B'));
    await tester.pump();
    await tester.pump(const Duration(milliseconds: 500));
    expect(find.text('Game B'), findsOneWidget);
    slow.complete(
      http.Response('{"games":[{"id":"alpha","name":"Game A"}]}', 200),
    );
    await tester.pump();
    await tester.pump();
    expect(find.text('Game B'), findsOneWidget);
    expect(find.text('Game A'), findsNothing);
  });

  testWidgets('从媒体详情推入搜索页后可通过顶栏返回', (tester) async {
    await tester.pumpWidget(
      MaterialApp(
        home: Builder(
          builder: (context) => TextButton(
            onPressed: () => Navigator.push(
              context,
              MaterialPageRoute(builder: (_) => const SearchPage()),
            ),
            child: const Text('查找资源'),
          ),
        ),
      ),
    );
    await tester.tap(find.text('查找资源'));
    await tester.pump();
    await tester.pump(const Duration(seconds: 1));
    await tester.tap(find.byType(BackButton));
    await tester.pump();
    await tester.pump(const Duration(seconds: 1));
    expect(find.byType(SearchPage), findsNothing);
  });

  testWidgets('娱乐单选切换站点只提交新站点，选中即关', (tester) async {
    var selected = [1];
    await tester.pumpWidget(
      MaterialApp(
        home: PTPageScaffold(
          title: '娱乐',
          siteFilter: PTSiteFilterConfig(
            single: true,
            selected: selected,
            onChanged: (v) => selected = v,
            options: const [
              PTFilterOption(value: 1, label: '示例站一'),
              PTFilterOption(value: 2, label: '示例站二'),
            ],
          ),
          body: const SizedBox(),
        ),
      ),
    );
    await tester.tap(find.byTooltip('站点：示例站一'));
    await tester.pumpAndSettle();
    await tester.tap(find.text('示例站二'));
    await tester.pumpAndSettle();
    expect(selected, [2]);
    expect(find.byType(FilterChip), findsNothing);
  });

  testWidgets('侧栏占用宽度时仪表盘站点表格可横滚到最后一列', (tester) async {
    tester.view.devicePixelRatio = 1;
    tester.view.physicalSize = const Size(1024, 760);
    addTearDown(tester.view.resetDevicePixelRatio);
    addTearDown(tester.view.resetPhysicalSize);
    await tester.pumpWidget(
      MaterialApp(
        home: Scaffold(
          body: SizedBox(
            width: 680,
            child: PTAdaptiveTable<String>(
              items: const ['示例站'],
              columns: [
                PTColumn(label: '站点', flex: 8, cell: (_, site) => Text(site)),
                PTColumn(
                  label: '操作',
                  flex: 1,
                  cell: (_, _) => const Text('刷新'),
                ),
              ],
              minTableWidth: 860,
              narrowCard: (_, site) => Text(site),
            ),
          ),
        ),
      ),
    );
    expect(find.text('刷新').hitTestable(), findsNothing);
    await tester.drag(find.text('示例站'), const Offset(-350, 0));
    await tester.pumpAndSettle();
    expect(find.text('刷新').hitTestable(), findsOneWidget);
  });

  testWidgets('新增过滤规则按钮和全局通知按钮都可直接点击', (tester) async {
    SharedPreferences.setMockInitialValues({});
    await tester.pumpWidget(const MaterialApp(home: HomeShell()));
    final shell = tester.element(find.byType(NavigationBar));
    HomeShellScope.of(
      shell,
    ).select(navItems.indexWhere((item) => item.label == '过滤规则'));
    await tester.pump();
    expect(find.byType(FilterRulesPage), findsOneWidget);
    await tester.tap(find.text('自定义规则'));
    await tester.pump();
    await tester.pump(const Duration(milliseconds: 600));
    await tester.pump(const Duration(milliseconds: 400));
    final create = find.byTooltip('新增自定义规则');
    final notices = find.byTooltip('通知中心');
    expect(tester.getRect(create).overlaps(tester.getRect(notices)), isFalse);
    await tester.tap(create);
    await tester.pump();
    await tester.pump(const Duration(milliseconds: 500));
    expect(find.text('新增自定义规则'), findsOneWidget);
    await tester.pumpWidget(const SizedBox.shrink());
    await tester.pump(const Duration(seconds: 2));
  });
}
