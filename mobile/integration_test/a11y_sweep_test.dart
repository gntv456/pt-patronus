// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

// 模拟器上的全站界面审查：逐页渲染真实页面，读 Flutter 语义树。
//
// 为什么用 integration_test 而不是 uiautomator：uiautomator 靠点按坐标，
// 受动画时序与坐标漂移影响（实测同一脚本时而点到 FAB、时而点到遮罩），
// 而且不导出 hintText。这里直接在设备上渲染每一页并读语义节点，
// 结果稳定可复现，判定的是「读屏实际拿到的节点」。
//
// 运行：
//   flutter test integration_test/a11y_sweep_test.dart -d emulator-5554
import 'dart:ui' show CheckedState, Tristate;

import 'package:flutter/material.dart';
import 'package:flutter/semantics.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:integration_test/integration_test.dart';
import 'package:ptpatronus/features/home/home_nav_items.dart';
import 'package:ptpatronus/main.dart' as app;

/// 命中区下限（HIG：44x44pt）。
const double kMinTarget = 44;

class NodeReport {
  final String label;
  final String cls;
  final double widthDp;
  final double heightDp;

  /// 命中区被视口边缘裁切（只露出一部分）：尺寸不代表控件真实大小。
  final bool clipped;
  NodeReport(
    this.label,
    this.cls,
    this.widthDp,
    this.heightDp, [
    this.clipped = false,
  ]);
}

void main() {
  IntegrationTestWidgetsFlutterBinding.ensureInitialized();

  testWidgets('全站页面可访问性巡检', (tester) async {
    final out = StringBuffer();
    var failures = 0;

    app.main();
    await tester.pumpAndSettle(const Duration(seconds: 1));
    failures += await _audit(tester, out, 'login');

    for (final item in navItems) {
      // 布局异常（溢出/无法布局）是用户真的看不到内容，但 Flutter 只把它丢到异常通道。
      // 不接住的话它会在测试结尾集中报，看不出是哪一页——
      // 实测就是这样淹没在一堆 DISPOSED 堆栈里。这里按页归因。
      final layoutErrors = <String>[];
      final previous = FlutterError.onError;
      FlutterError.onError = (details) {
        layoutErrors.add(details.exceptionAsString());
      };
      try {
        await tester.pumpWidget(
          MaterialApp(
            home: Builder(builder: (context) => item.builder(context)),
          ),
        );
        // 页面首帧常有异步加载：等它稳定，但设上限，避免无限等。
        for (var i = 0; i < 12; i++) {
          await tester.pump(const Duration(milliseconds: 250));
        }
      } finally {
        FlutterError.onError = previous;
      }
      failures += await _audit(tester, out, item.label, layoutErrors);
    }

    final report = out.toString();
    // 设备上 build/ 是只读的（OS Error 30），报告只能走 stdout：
    // 用 flutter test 重定向到文件即可留档。
    // ignore: avoid_print
    print(report);
    expect(failures, 0, reason: '存在界面可访问性问题，详见 build/a11y-sweep.txt');
  });
}

Future<int> _audit(
  WidgetTester tester,
  StringBuffer out,
  String page, [
  List<String> layoutErrors = const [],
]) async {
  // 语义必须显式开启：无障碍树默认不构建，未开启时读不到任何节点。
  final handle = tester.ensureSemantics();
  await tester.pump();

  // 不用 rootPipelineOwner.rootSemanticsNode：设备上实测恒为 null
  // （semEnabled=true 但 rootNode=false）。改为按元素取语义节点——
  // 这是 WidgetTester 官方支持的读取方式，走的是同一条语义树。
  final seen = <int>{};
  final nodes = <NodeReport>[];
  var readable = 0;
  var interactive = 0;
  // 视口矩形（逻辑像素）：ListView 会把滚出屏幕的行也留在语义树里，
  // 它们的 rect 会跑到视口外（实测出现 0x-424dp 这种负高度）。
  // 用户点不到、读屏也不会聚焦，不该算命中区不达标——这是审查工具的盲区。
  final vpSize = tester.view.physicalSize / tester.view.devicePixelRatio;
  final viewport = Rect.fromLTWH(0, 0, vpSize.width, vpSize.height);

  // 被视口边缘截断的行（如列表末尾只露出一半）会报出裁切后的尺寸，
  // 那是滚动位置造成的，不是命中区真的变小：用户滑一下就能看到完整的。
  // 已用设备实测核对（同一卡片滚动后 411x173dp）。
  bool clippedByViewport(Rect r) =>
      r.top < viewport.top + 0.5 ||
      r.bottom > viewport.bottom - 0.5 ||
      r.left < viewport.left + 0.5 ||
      r.right > viewport.right - 0.5;
  void visit(SemanticsNode n) {
    if (!seen.add(n.id)) return;
    final d = n.getSemanticsData();
    final rect = n.rect;
    // 完全在视口外的节点跳过（滚出屏幕的行）。
    final onScreen = rect.overlaps(viewport) && rect.width > 0 && rect.height > 0;
    // tooltip 必须算可访问名：IconButton 的 tooltip 不进 label，
    // 而是走 SemanticsData.tooltip，Android 层拿它当 contentDescription
    // （engine/.../AccessibilityBridge.java:1196）。漏读它会把所有
    // 图标按钮误判成「无名」——这是审查工具的盲区，不是应用缺陷。
    final label = [d.label, d.value, d.hint, d.tooltip]
        .map((s) => s.trim())
        .where((s) => s.isNotEmpty)
        .join(' ');
    final flags = d.flagsCollection;
    // SwitchListTile / ListTile 这类组合控件：名称挂在父节点上，
    // 子 Switch 只是「可点的那块区域」。只按子节点判定会误报无名。
    // 判据：自身有名字，或任一祖先节点带名字（读屏聚焦时会把整组念出来）。
    SemanticsNode? host;
    var p = n.parent;
    while (p != null) {
      final pd = p.getSemanticsData();
      final pNamed = pd.label.trim().isNotEmpty ||
          pd.tooltip.trim().isNotEmpty ||
          pd.value.trim().isNotEmpty;
      if (pNamed) {
        host = p;
        break;
      }
      p = p.parent;
    }
    final isInteractive = d.hasAction(SemanticsAction.tap) ||
        d.hasAction(SemanticsAction.longPress) ||
        flags.isToggled != Tristate.none ||
        flags.isChecked != CheckedState.none;
    if (label.isNotEmpty) readable++;
    if (isInteractive && onScreen) {
      interactive++;
      // 被合并进带名祖先的子节点（如 SwitchListTile 里的 Switch）：
      // 平台实际暴露的是整行，触摸目标按整行算，不按子节点那 60x40 算。
      // 已用无障碍探针核对：Android 侧只有一个 313x72dp 的合并节点。
      final target = host?.rect ?? rect;
      // 名称取「实际承载名称的那个节点」：子节点自身无名、靠祖先带名时，
      // 播报用的是祖先的文案，不能拿子节点的空串去判。
      var reported = label;
      if (reported.isEmpty && host != null) {
        final hd = host.getSemanticsData();
        reported = [hd.label, hd.value, hd.tooltip]
            .map((x) => x.trim())
            .where((x) => x.isNotEmpty)
            .join(' ');
      }
      nodes.add(
        NodeReport(
          reported,
          _cls(flags),
          target.width,
          target.height,
          clippedByViewport(target),
        ),
      );

    }
    n.visitChildren((c) {
      visit(c);
      return true;
    });
  }

  // 注意：不能用 find.byType(Widget)——它按「精确运行时类型」匹配，
  // Widget 是抽象基类，永远匹配到 0 个元素（实测 readable=0）。
  // tester.allElements 才是全量遍历。
  // 只从「没有语义父节点」的根节点往下走：从每个元素各自向上找会重复统计，
  // 也会把「名字挂在父节点、子节点只是命中区」的正常结构误判成无名按钮。
  final roots = <SemanticsNode>[];
  for (final element in tester.allElements) {
    final node = element.renderObject?.debugSemantics;
    if (node == null) continue;
    if (node.parent == null) roots.add(node);
  }
  for (final r in roots) {
    visit(r);
  }
  handle.dispose();

  final unnamed = nodes.where((n) => n.label.isEmpty).toList();
  final small = nodes
      .where((n) =>
          (n.widthDp < kMinTarget - 0.5 || n.heightDp < kMinTarget - 0.5) &&
          !n.clipped)
      .toList();

  final problems = <String>[];
  if (layoutErrors.isNotEmpty) {
    problems.add('${layoutErrors.length} 处布局异常（内容被裁掉或放不下）');
  }
  if (unnamed.isNotEmpty) problems.add('${unnamed.length} 个可交互节点没有可访问名');
  if (small.isNotEmpty) problems.add('${small.length} 个可交互节点小于 44dp');
  if (readable == 0 && interactive <= 2) {
    problems.add('页面近乎空白（可读 $readable / 可交互 $interactive）');
  }

  if (problems.isEmpty) {
    out.writeln('PAGE $page: PASS (可读 $readable / 可交互 $interactive)');
    return 0;
  }
  out.writeln('PAGE $page: FAIL ${problems.join("；")}');
  for (final e in layoutErrors) {
    out.writeln('  LAYOUT  ${e.split("\n").first}');
  }
  for (final n in unnamed) {
    out.writeln('  UNNAMED ${n.cls} ${n.widthDp.round()}x${n.heightDp.round()}dp');
  }
  for (final n in small) {
    out.writeln('  SMALL   "${n.label}" ${n.widthDp.round()}x${n.heightDp.round()}dp');
  }
  return 1;
}

String _cls(SemanticsFlags f) {
  if (f.isTextField) return 'TextField';
  if (f.isButton) return 'Button';
  if (f.isToggled != Tristate.none) return 'Switch';
  if (f.isChecked != CheckedState.none) return 'Checkbox';
  return 'View';
}
