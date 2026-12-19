// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

// 登录页读屏语义回归。
// 来自 Android 模拟器的真实发现（uiautomator 导出的无障碍树）：
//   修复前两个 EditText 的 content-desc 都是空的，TalkBack 只会念「编辑框」，
//   用户不知道哪个填用户名、哪个填密码。
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:ptpatronus/features/login/login_page.dart';

void main() {
  testWidgets('用户名与密码输入框都有可访问名', (tester) async {
    final handle = tester.ensureSemantics();
    await tester.pumpWidget(const MaterialApp(home: LoginPage()));
    await tester.pumpAndSettle();

    for (final label in ['用户名', '密码']) {
      final node = tester.getSemantics(find.bySemanticsLabel(label));
      expect(node.label, label);
      expect(
        node.flagsCollection.isTextField,
        isTrue,
        reason: '$label 必须是可编辑文本框语义，否则读屏不会提示「可输入」',
      );
    }
    handle.dispose();
  });

  testWidgets('密码可见切换按钮有可访问名', (tester) async {
    final handle = tester.ensureSemantics();
    await tester.pumpWidget(const MaterialApp(home: LoginPage()));
    await tester.pumpAndSettle();

    // 图标按钮不能只靠图标表达含义。
    expect(find.bySemanticsLabel(RegExp('显示密码|隐藏密码')), findsOneWidget);
    handle.dispose();
  });
}
