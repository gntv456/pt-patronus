// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

// 回归：系统开启「减少动态效果」时，加载指示器与骨架屏不得继续无限循环。
// 这两处曾在 initState 里直接 ..repeat()，完全绕过该偏好（HIG motion.md）。
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:ptpatronus/widgets/pt_motion.dart';

Widget host(Widget child, {required bool reduce}) {
  return MediaQuery(
    data: MediaQueryData(disableAnimations: reduce),
    child: MaterialApp(home: Scaffold(body: Center(child: child))),
  );
}

void main() {
  testWidgets('PTLoadingView 在减少动态效果时不挂起持续动画', (tester) async {
    await tester.pumpWidget(host(const PTLoadingView(), reduce: true));
    await tester.pump(const Duration(milliseconds: 50));
    // 有未完成的循环动画时 pumpAndSettle 会超时；这里必须能收敛。
    await tester.pumpAndSettle(const Duration(milliseconds: 100));
    expect(find.byType(PTLoadingView), findsOneWidget);
    expect(tester.binding.hasScheduledFrame, isFalse);
  });

  testWidgets('PTShimmerBlock 在减少动态效果时不挂起持续动画', (tester) async {
    await tester.pumpWidget(host(const PTShimmerBlock(height: 40), reduce: true));
    await tester.pump(const Duration(milliseconds: 50));
    await tester.pumpAndSettle(const Duration(milliseconds: 100));
    expect(find.byType(PTShimmerBlock), findsOneWidget);
    expect(tester.binding.hasScheduledFrame, isFalse);
  });

  testWidgets('未开启减少动态效果时加载指示器持续动（对照）', (tester) async {
    await tester.pumpWidget(host(const PTLoadingView(), reduce: false));
    await tester.pump(const Duration(milliseconds: 100));
    expect(tester.binding.hasScheduledFrame, isTrue);
  });
}
