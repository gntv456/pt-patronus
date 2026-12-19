// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

// 带名开关的读屏回归。
// 来自 Android 模拟器的真实发现（无障碍探针导出的节点树）：
//   系统设置页 2 个、插件页 3 个、通知设置页 2 个 Switch 的 content-desc
//   都是空的，读屏只念「开关，已关闭」，用户不知道它控制什么。
import 'dart:ui' show SemanticsAction, Tristate;

import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:ptpatronus/widgets/pt_switch.dart';

void main() {
  testWidgets('开关带可访问名与当前状态', (tester) async {
    final handle = tester.ensureSemantics();
    var value = false;
    await tester.pumpWidget(
      MaterialApp(
        home: Scaffold(
          body: PTSwitch(
            label: 'CookieCloud 同步',
            value: value,
            onChanged: (v) => value = v,
          ),
        ),
      ),
    );
    await tester.pumpAndSettle();

    final node = tester.getSemantics(find.bySemanticsLabel('CookieCloud 同步'));
    expect(node.label, 'CookieCloud 同步');
    // isToggled 为 none 时读屏不会播报开/关，等同于「哑开关」。
    expect(node.flagsCollection.isToggled, Tristate.isFalse);
    handle.dispose();
  });

  testWidgets('读屏双击开关能切换状态', (tester) async {
    final handle = tester.ensureSemantics();
    var value = false;
    await tester.pumpWidget(
      MaterialApp(
        home: Scaffold(
          body: StatefulBuilder(
            builder: (context, setState) => PTSwitch(
              label: '目录监视',
              value: value,
              onChanged: (v) => setState(() => value = v),
            ),
          ),
        ),
      ),
    );
    await tester.pumpAndSettle();

    // 语义节点自己必须带点击动作：只把 Switch 的语义排除掉而不补 onTap，
    // 读屏用户聚焦后双击不会有任何反应。
    final node = tester.getSemantics(find.bySemanticsLabel('目录监视'));
    expect(node.getSemanticsData().hasAction(SemanticsAction.tap), isTrue);

    await tester.tap(find.bySemanticsLabel('目录监视'));
    await tester.pumpAndSettle();
    expect(value, isTrue, reason: '点击后回调应收到取反后的值');
    handle.dispose();
  });
}
