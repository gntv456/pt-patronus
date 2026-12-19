// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

// 命中区修复的定向取证：只测本轮改过的那几个控件，给出前后实测尺寸。
//
// 为什么单独一个文件：全量 sweep 在「未登录 + 空数据」下跑，很多卡片
// （站免的同步按钮、监护室的指标条）根本不会渲染，测不到。
// 这里直接构造带数据的状态渲染，量真实 RenderBox。
//
// 运行：flutter test integration_test/ia_target_sizes_test.dart -d emulator-5554
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:integration_test/integration_test.dart';
import 'package:ptpatronus/widgets/adaptive.dart';

const double kMin = 44;

void main() {
  IntegrationTestWidgetsFlutterBinding.ensureInitialized();

  testWidgets('PTStatStrip 可点单元格 >= 44dp（监护室指标条）', (tester) async {
    var taps = 0;
    await tester.pumpWidget(
      MaterialApp(
        home: MediaQuery(
          // 窄屏：走横向滚动分支，这是 cell 会被压窄的那条路径。
          data: const MediaQueryData(size: Size(393, 851), devicePixelRatio: 2.625),
          child: Scaffold(
            body: Align(
              alignment: Alignment.topLeft,
              child: SizedBox(
                width: 393,
                child: PTStatStrip(
                  height: 44,
                  items: [
                    PTStat(value: '7', label: '病危', color: Colors.red, onTap: () => taps++),
                    PTStat(value: '0', label: '站庆', color: Colors.orange, onTap: () => taps++),
                    PTStat(value: '119', label: '外站', color: Colors.purple, onTap: () => taps++),
                    PTStat(value: '3', label: '内站', color: Colors.blue, onTap: () => taps++),
                  ],
                ),
              ),
            ),
          ),
        ),
      ),
    );
    await tester.pumpAndSettle();

    final wells = find.byType(InkWell);
    expect(wells, findsNWidgets(4));
    final sizes = <String>[];
    for (final e in wells.evaluate()) {
      final box = e.renderObject! as RenderBox;
      sizes.add('${box.size.width.toStringAsFixed(1)}x${box.size.height.toStringAsFixed(1)}');
      expect(box.size.width, greaterThanOrEqualTo(kMin),
          reason: '指标格宽度不足 44dp：${box.size.width}');
      expect(box.size.height, greaterThanOrEqualTo(kMin),
          reason: '指标格高度不足 44dp：${box.size.height}');
    }
    await tester.tap(wells.first);
    expect(taps, 1);
    // ignore: avoid_print
    print('MEASURE PTStatStrip cells: ${sizes.join("  ")}');
  });

  testWidgets('PTStatStrip 大字号下仍不溢出', (tester) async {
    await tester.pumpWidget(
      MaterialApp(
        home: MediaQuery(
          data: const MediaQueryData(
            size: Size(393, 851),
            devicePixelRatio: 2.625,
            textScaler: TextScaler.linear(1.6),
          ),
          child: Scaffold(
            body: Align(
              alignment: Alignment.topLeft,
              child: SizedBox(
                width: 393,
                child: PTStatStrip(
                  height: 44,
                  items: [
                    PTStat(value: '7', label: '病危', color: Colors.red, onTap: () {}),
                    PTStat(value: '119', label: '外站', color: Colors.purple, onTap: () {}),
                  ],
                ),
              ),
            ),
          ),
        ),
      ),
    );
    await tester.pumpAndSettle();
    expect(tester.takeException(), isNull);
  });
}
