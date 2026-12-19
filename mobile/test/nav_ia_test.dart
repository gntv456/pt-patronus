// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

// 信息架构（IA）回归：保证每个目的地都有「看得见」的入口。
//
// 背景：曾有一版把 16 项标成 hidden，只留命令面板模糊搜索可达 —— 用户不知道
// 关键词就永远进不去；「内容获取」整组因全员 hidden 从不渲染（实测抽屉
// 18 项 / 全量 36 项，5 个分组只画出 3 个）。HIG `search.md` 明确要求搜索是
// 导航的补充而非唯一入口，`tab-bars.md` 要求能去哪一眼可见。
//
// 这些断言锁住三件事：
//   1. 抽屉里没有空分组（空分组 = 用户看不到的配置错误）
//   2. hidden 只允许「另有常驻入口」的两项（AI 助手 / 搜索）
//   3. 同一屏可见的导航项不共用图标（共用会让图标失去辨识度）
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:ptpatronus/features/home/home_controller.dart';
import 'package:ptpatronus/features/home/home_nav_items.dart';
import 'package:ptpatronus/features/home/home_nav_panel.dart';
import 'package:ptpatronus/widgets/glyphs.dart';

/// 顶栏 / FAB 另有常驻入口、因此允许不出现在抽屉里的目的地。
const kEntryPointBacked = {'AI 助手', '搜索'};

void main() {
  test('抽屉里没有空分组', () {
    final empty = navGroups
        .where((g) => g.items.every((it) => it.hidden))
        .map((g) => g.title)
        .toList();
    expect(
      empty,
      isEmpty,
      reason: '这些分组全员 hidden，永远不会被渲染：$empty',
    );
  });

  test('hidden 项必须另有常驻入口', () {
    final hidden = navItems.where((it) => it.hidden).map((it) => it.label).toSet();
    expect(
      hidden.difference(kEntryPointBacked),
      isEmpty,
      reason: '这些项在抽屉里看不到、也没有顶栏/FAB 入口，只能靠命令面板猜关键词：'
          '${hidden.difference(kEntryPointBacked)}',
    );
  });

  test('搜索必须留在 navItems 里（searchIndex 靠它解析）', () {
    // HomeShell 用 glyph=='search' 注入 HomeController.searchIndex，
    // 命令面板的「无匹配 → 回车搜索」也走这个索引。删掉会让两个入口静默失效。
    expect(navItems.where((it) => it.glyph == 'search'), isNotEmpty);
    expect(navItems.where((it) => it.glyph == 'bot'), isNotEmpty);
  });

  test('可见导航项不共用图标', () {
    final byGlyph = <String, List<String>>{};
    for (final it in navItems.where((it) => !it.hidden)) {
      byGlyph.putIfAbsent(it.glyph, () => []).add(it.label);
    }
    final dups = byGlyph.entries.where((e) => e.value.length > 1).toList();
    expect(
      dups,
      isEmpty,
      reason: '同一屏里两个入口用同一个图标，用户分不出来：'
          '${dups.map((e) => '${e.key} → ${e.value.join("/")}').join(", ")}',
    );
  });

  test('导航用到的图标都在字形字典里', () {
    final missing = navItems
        .map((it) => it.glyph)
        .where((g) => !kGlyphs.containsKey(g))
        .toSet();
    expect(missing, isEmpty, reason: '这些 glyph 没有对应 SVG，会渲染成空块：$missing');
  });

  testWidgets('抽屉真的把所有可见项画出来了（不是只在配置里有）', (tester) async {
    final controller = HomeController();
    addTearDown(controller.dispose);
    // 用真机尺寸，避免默认 800x600 影响懒加载列表的可见范围。
    tester.view.physicalSize = const Size(1080, 2400);
    tester.view.devicePixelRatio = 2.625;
    addTearDown(tester.view.reset);

    await tester.pumpWidget(
      MaterialApp(
        home: Scaffold(
          body: HomeShellScope(
            controller: controller,
            child: const NavGroupedList(),
          ),
        ),
      ),
    );
    await tester.pumpAndSettle();

    final seenGroups = <String>{};
    final seenItems = <String>{};
    void snap() {
      for (final g in navGroups) {
        if (find.text(g.title).evaluate().isNotEmpty) seenGroups.add(g.title);
      }
      for (final it in navItems) {
        if (find.text(it.label).evaluate().isNotEmpty) seenItems.add(it.label);
      }
    }

    snap();
    // ListView 懒加载：一路滚到底再比对，否则「没画出来」和「还没滚到」分不清。
    final list = find.byType(ListView).first;
    final wantItems = navItems.where((it) => !it.hidden).length;
    for (var i = 0; i < 40 && seenItems.length < wantItems; i++) {
      await tester.drag(list, const Offset(0, -150), warnIfMissed: false);
      await tester.pumpAndSettle();
      snap();
    }

    expect(
      seenGroups,
      navGroups.map((g) => g.title).toSet(),
      reason: '配置里的分组没有全部画出来',
    );
    final missing =
        navItems.where((it) => !it.hidden).map((it) => it.label).toSet().difference(seenItems);
    expect(missing, isEmpty, reason: '这些入口在抽屉里滚到底也找不到：$missing');
  });
}
