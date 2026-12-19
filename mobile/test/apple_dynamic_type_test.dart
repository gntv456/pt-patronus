// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

// Apple HIG 动态字体：冒烟 + C1 统一 Dynamic Type 倍率断言。
import 'package:flutter/material.dart';
import 'package:flutter/rendering.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:ptpatronus/theme/glass.dart';
import 'package:ptpatronus/theme/pt_dynamic_type.dart';

Future<double> _scaleOf(WidgetTester tester, double input) async {
  double? got;
  await tester.pumpWidget(
    MediaQuery(
      data: MediaQueryData(
        size: const Size(390, 844),
        textScaler: TextScaler.linear(input),
      ),
      child: Builder(
        builder: (context) {
          got = PTDynamicType.systemScale(context);
          return const SizedBox.shrink();
        },
      ),
    ),
  );
  return got!;
}

void main() {
  testWidgets('大字号下卡片仍渲染且无溢出异常', (WidgetTester tester) async {
    const label = '今日摘要 · 大字号冒烟';
    const detail = '种子数 128 · 做种中 96 · 异常 2';

    for (final scale in [2.0, 3.0]) {
      double? effectiveScale;
      await tester.pumpWidget(
        MaterialApp(
          home: MediaQuery(
            data: MediaQueryData(size: const Size(390, 844), textScaler: TextScaler.linear(scale)),
            child: Builder(
              builder: (context) {
                effectiveScale = MediaQuery.textScalerOf(context).scale(10);
                return const Scaffold(
                  body: Center(
                    child: Card(
                      child: Padding(
                        padding: EdgeInsets.all(16),
                        child: Column(
                          mainAxisSize: MainAxisSize.min,
                          children: [
                            Text(label, textAlign: TextAlign.center),
                            SizedBox(height: 8),
                            Text(detail, textAlign: TextAlign.center),
                          ],
                        ),
                      ),
                    ),
                  ),
                );
              },
            ),
          ),
        ),
      );
      await tester.pump();

      expect(effectiveScale, scale * 10);
      expect(tester.takeException(), isNull);
      expect(find.text(label), findsOneWidget);
      expect(find.text(detail), findsOneWidget);
    }
  });

  // C1：统一 Dynamic Type 倍率与字号下限断言。
  testWidgets('系统字号倍率收敛到 iOS Dynamic Type 1.0~3.0', (tester) async {
    expect(await _scaleOf(tester, 0.5), 1.0);
    expect(await _scaleOf(tester, 1.0), 1.0);
    expect(await _scaleOf(tester, 2.0), 2.0);
    expect(await _scaleOf(tester, 4.0), 3.0);
  });

  testWidgets('PTDynamicType.apply 把系统倍率写给所有 Text', (tester) async {
    double? effective;
    await tester.pumpWidget(
      MaterialApp(
        home: MediaQuery(
          data: MediaQueryData(
            size: const Size(390, 844),
            textScaler: TextScaler.linear(2.5),
          ),
          child: Builder(
            builder: (context) => PTDynamicType.apply(
              context,
              Builder(
                builder: (inner) {
                  effective = MediaQuery.textScalerOf(inner).scale(10) / 10;
                  return const Scaffold(
                    body: Text('大字号 2.5x', key: Key('scaled-text')),
                  );
                },
              ),
            ),
          ),
        ),
      ),
    );
    expect(effective, closeTo(2.5, 0.001));
    final paragraph = tester.renderObject<RenderParagraph>(
      find.byKey(const Key('scaled-text')),
    );
    expect(paragraph.textScaler.scale(PTFs.xs), closeTo(PTFs.xs * 2.5, 0.01));
    expect(tester.takeException(), isNull);
  });

  test('元信息字号下限满足 HIG iOS 最小 11pt ≈ 14.7px', () {
    expect(PTFs.xs, greaterThanOrEqualTo(14.7));
    expect(PTFs.sm, greaterThanOrEqualTo(PTFs.xs));
  });
}
