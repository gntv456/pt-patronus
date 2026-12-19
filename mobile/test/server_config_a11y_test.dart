// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

// 服务器配置页的读屏语义回归。
//
// 这些断言来自 Android 模拟器上的真实发现（uiautomator 导出的无障碍树）：
//   修复前 Switch 的 content-desc 为空 → TalkBack 只念「开关，未选中」，
//   用户不知道它控制的是「允许公网 HTTP」。
// 这里用 Flutter 语义树断言锁住修复，不依赖模拟器即可复现。
import 'dart:ui' show Tristate;

import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:ptpatronus/features/login/server_config_page.dart';

void main() {
  testWidgets('公网 HTTP 开关带完整可访问名，读屏能说明它控制什么', (tester) async {
    final handle = tester.ensureSemantics();
    await tester.pumpWidget(const MaterialApp(home: ServerConfigPage()));
    await tester.pumpAndSettle();

    expect(
      find.bySemanticsLabel(RegExp('允许公网 HTTP')),
      findsOneWidget,
      reason: '开关必须有可访问名，否则读屏只念「开关」',
    );

    // 开关状态必须能被播报（toggled），而不是只有颜色/位置变化。
    final node = tester.getSemantics(find.bySemanticsLabel(RegExp('允许公网 HTTP')));
    // isToggled 是三态：none = 没有开关状态（读屏不会播报开/关），
    // isFalse/isTrue = 有状态且当前为关/开。
    expect(node.flagsCollection.isToggled, Tristate.isFalse);

    handle.dispose();
  });

  testWidgets('开关点击后状态翻转并被播报为「已开启」', (tester) async {
    final handle = tester.ensureSemantics();
    await tester.pumpWidget(const MaterialApp(home: ServerConfigPage()));
    await tester.pumpAndSettle();

    // 点 InkWell 而不是语义节点中心：语义节点中心被 Switch 自身覆盖，
    // tester.tap 会落在 Switch 上，绕过了合并区域的 onTap。
    await tester.tap(find.byType(InkWell).first);
    await tester.pumpAndSettle();

    final node = tester.getSemantics(find.bySemanticsLabel(RegExp('允许公网 HTTP')));
    expect(node.flagsCollection.isToggled, Tristate.isTrue);
    handle.dispose();
  });

  testWidgets('后端地址输入框有标签，读屏不只念地址值', (tester) async {
    final handle = tester.ensureSemantics();
    await tester.pumpWidget(const MaterialApp(home: ServerConfigPage()));
    await tester.pumpAndSettle();

    // 断言真正承载标签的语义节点：TextField 外层包装节点不带标签，
    // 直接 getSemantics(TextField) 会取到空 label，必须按标签反查。
    final field = tester.getSemantics(find.bySemanticsLabel('后端地址'));
    expect(field.label, '后端地址');
    expect(field.value, isNotEmpty, reason: '当前地址值应作为 value 播报');
    expect(field.flagsCollection.isTextField, isTrue);
    handle.dispose();
  });

  testWidgets('两个主操作按钮都有可访问名', (tester) async {
    final handle = tester.ensureSemantics();
    await tester.pumpWidget(const MaterialApp(home: ServerConfigPage()));
    await tester.pumpAndSettle();

    expect(find.bySemanticsLabel('测试连接'), findsOneWidget);
    expect(find.bySemanticsLabel('保存并进入'), findsOneWidget);
    handle.dispose();
  });
}
