// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

// Apple HIG 全端修复实测：C2 SafeArea / C3 44pt+语义 / H1-H4 与 Medium。
import 'dart:io';

import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:ptpatronus/theme/glass.dart';
import 'package:ptpatronus/widgets/adaptive.dart';
import 'package:ptpatronus/widgets/pt_page_scaffold.dart';
import 'package:ptpatronus/widgets/pt_filter_sheet.dart';

void main() {
  testWidgets('C2 统一页壳顶栏被 SafeArea(top) 保护，不被灵动岛遮挡', (tester) async {
    await tester.pumpWidget(
      MaterialApp(
        home: MediaQuery(
          data: MediaQueryData(
            size: const Size(390, 844),
            padding: const EdgeInsets.only(top: 47),
          ),
          child: const PTPageScaffold(
            title: '安全区测试',
            body: SizedBox.expand(),
          ),
        ),
      ),
    );
    final safe = find.byWidgetPredicate(
      (w) =>
          w is SafeArea &&
          w.top == true &&
          w.bottom == false &&
          w.left == false &&
          w.right == false,
    );
    expect(safe, findsOneWidget);
    expect(tester.getTopLeft(find.byType(AppBar)).dy, greaterThanOrEqualTo(47));
  });

  testWidgets('C3 PTChipBar 命中区 >=44pt 且带 VoiceOver 语义', (tester) async {
    final semanticsHandle = tester.ensureSemantics();
    var tapped = -1;
    await tester.pumpWidget(
      MaterialApp(
        home: Scaffold(
          body: PTChipBar<int>(
            items: const [
              PTChipItem(value: 1, label: '全部'),
              PTChipItem(value: 2, label: '进行中'),
            ],
            selected: 1,
            onSelected: (v) => tapped = v,
            // 故意传旧的小高度，验证组件强制 44pt 下限。
            height: 34,
          ),
        ),
      ),
    );
    final wells = find.byType(InkWell);
    expect(wells, findsNWidgets(2));
    for (final e in wells.evaluate()) {
      expect((e.renderObject as RenderBox).size.height, greaterThanOrEqualTo(44));
    }
    expect(find.bySemanticsLabel(RegExp('全部')), findsWidgets);
    await tester.tap(wells.at(1));
    expect(tapped, 2);
    semanticsHandle.dispose();
  });

  testWidgets('C3 PTFilterPill 药丸命中区 >=44pt', (tester) async {
    final semanticsHandle = tester.ensureSemantics();
    await tester.pumpWidget(
      MaterialApp(
        home: Scaffold(
          body: PTFilterPill(value: '正在站免', label: '状态', onTap: _noop),
        ),
      ),
    );
    expect(tester.getSize(find.byType(InkWell)).height, greaterThanOrEqualTo(44));
    expect(find.bySemanticsLabel(RegExp('正在站免')), findsWidgets);
    semanticsHandle.dispose();
  });

  test('H3 全端统一工具栏高度 44pt（Material 统一策略）', () {
    expect(buildAppTheme(Brightness.light).appBarTheme.toolbarHeight, 44);
    const scaffold = PTPageScaffold(title: 'x', body: SizedBox.shrink());
    expect(scaffold.toolbarHeight, 44);
  });

  test('H1/H2 iPhone 底部 Tab Bar + iOS 禁用边缘拖抽屉', () {
    final shell = File('lib/features/home/home_shell.dart').readAsStringSync();
    expect(shell, contains('bottomNavigationBar: wide'));
    expect(shell, contains('NavigationDestination('));
    expect(shell, contains('drawerEdgeDragWidth: isIOS ? 0 : 48'));
    expect(shell, contains("('用户中心', '我的'"));
  });

  test('H4 纯信息/输入表单改用 action sheet，不再塞 AlertDialog', () {
    final account = File('lib/features/account/account_page.dart').readAsStringSync();
    expect(account, contains('showAdaptiveSheet<void>'));
    expect(account, isNot(contains("title: const Text('使用帮助')")));
    final messages = File('lib/features/messages/messages_page.dart').readAsStringSync();
    expect(messages, contains('await showAdaptiveSheet<String>'));
    expect(messages, contains('title: title,'));
  });

  test('Medium 底栏 dismissible/主题色 + 启动更新不弹模态框', () {
    final adaptive = File('lib/widgets/adaptive.dart').readAsStringSync();
    expect(adaptive, contains('isDismissible: dismissible'));
    expect(adaptive, contains('enableDrag: dismissible'));
    final dialogs = File('lib/widgets/adaptive_dialogs.dart').readAsStringSync();
    expect(dialogs, contains('PTColors.surfaceDark'));
    final updater = File('lib/core/update_checker.dart').readAsStringSync();
    expect(updater, contains('silent && context.mounted'));
    expect(updater, contains('showSnackBar(SnackBar(content: Text(text)))'));
    final sites = File('lib/features/sites/sites_page.dart').readAsStringSync();
    expect(sites, isNot(contains('color: Colors.black87')));
  });

  // 回归：PTEmptyState 曾固定渲染为 ListView。它一旦被嵌进外层 ListView
  // （仪表盘站点明细 PTAdaptiveTable(embedded:true) 的空库分支），就是同向嵌套，
  // 会抛「Vertical viewport was given unbounded height」——不只该区段空，外层
  // 整个 ListView 布局失败、正文整块不绘制（模拟器实测仪表盘全空白）。
  // 因此空态必须支持 embedded：内嵌时只用 Column，不自带滚动视图。
  testWidgets('PTEmptyState 内嵌外层 ListView 不抛无界高度（仪表盘空库空白回归）', (tester) async {
    await tester.pumpWidget(
      MaterialApp(
        home: Scaffold(
          body: ListView(
            children: const [
              PTEmptyState(text: '暂无数据，等待统计同步', embedded: true),
            ],
          ),
        ),
      ),
    );
    expect(tester.takeException(), isNull);
    expect(find.text('暂无数据，等待统计同步'), findsOneWidget);
    // 内嵌分支不得再产生第二个滚动视图（否则又回到同向嵌套）。
    expect(
      find.descendant(
        of: find.byType(PTEmptyState),
        matching: find.byType(Scrollable),
      ),
      findsNothing,
    );
  });

  testWidgets('PTEmptyState 作滚动根时仍可滚动（保留下拉刷新能力）', (tester) async {
    await tester.pumpWidget(
      const MaterialApp(
        home: Scaffold(body: PTEmptyState(text: '空')),
      ),
    );
    expect(tester.takeException(), isNull);
    expect(
      find.descendant(
        of: find.byType(PTEmptyState),
        matching: find.byType(Scrollable),
      ),
      findsOneWidget,
    );
  });

  testWidgets('筛选面板：toggle 维度只出现一次标题，不上下重复', (tester) async {
    // HIG：同一件事不说两遍。改前节标题 + 开关行标题都取 dims[i].label，
    // 弹窗里会出现上下两行完全相同的「仅看近期站庆」。
    var value = false;
    await tester.pumpWidget(
      MaterialApp(
        home: Builder(
          builder: (context) => Scaffold(
            body: Center(
              child: ElevatedButton(
                onPressed: () => showMultiFilterSheet(
                  context,
                  title: '筛选',
                  dimensions: [
                    PTFilterDimension.toggle(
                      label: '仅看近期站庆',
                      value: value,
                      onChanged: (v) => value = v,
                    ),
                  ],
                ),
                child: const Text('open'),
              ),
            ),
          ),
        ),
      ),
    );
    await tester.tap(find.text('open'));
    await tester.pumpAndSettle();
    expect(find.text('仅看近期站庆'), findsOneWidget);
  });

  test('PTAdaptiveTable 内嵌时空态必须透传 embedded（否则同向嵌套复发）', () {
    final table = File('lib/widgets/adaptive_table.dart').readAsStringSync();
    expect(table, contains('PTEmptyState(text: emptyText, embedded: embedded)'));
    expect(table, contains('PTEmptyState(text: emptyText, embedded: embedded);'));
  });
}

void _noop() {}
