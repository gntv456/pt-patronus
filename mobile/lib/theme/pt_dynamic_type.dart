// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

import 'package:flutter/material.dart';

/// Apple HIG `accessibility.md › Vision` /
/// `typography.md › Supporting Dynamic Type`。
///
/// 全站唯一的 Dynamic Type 入口。系统「字体大小 / 显示与亮度」变化时，
/// [apply] 注入的 MediaQuery.textScaler 会被所有 Text / RichText 自动继承，
/// 不再依赖各页自己处理。倍率收敛到 iOS Dynamic Type 的有效区间 [minScale, maxScale]，
/// 避免极端辅助设置击穿本就紧凑的元信息布局。
class PTDynamicType {
  const PTDynamicType._();

  /// iOS Dynamic Type 系统可选倍率下限（默认）。
  static const double minScale = 1.0;

  /// iOS Dynamic Type 系统可选倍率上限（辅助功能最大字号）。
  static const double maxScale = 3.0;

  /// 从系统 textScaler 还原倍率并收敛到 [minScale]..[maxScale]。
  /// scale(10)/10 可同时处理 TextScaler.linear 与 noScaling。
  static double systemScale(BuildContext context) {
    final scaler = MediaQuery.textScalerOf(context);
    return (scaler.scale(10) / 10).clamp(minScale, maxScale);
  }

  /// 供 `MaterialApp.builder` 调用：把收敛后的系统倍率写回 MediaQuery。
  /// 必须在 MaterialApp.builder（而非 runApp 之前）注入，才能拿到系统 MediaQuery。
  static Widget apply(BuildContext context, Widget? child) => MediaQuery(
        data: MediaQuery.of(context).copyWith(
          textScaler: TextScaler.linear(systemScale(context)),
        ),
        child: child ?? const SizedBox.shrink(),
      );

  /// 自绘 / Canvas 场景的迁移辅助：基线字号经系统倍率放大后的实际逻辑像素。
  /// 普通 Text 不需要调用——Text 会自动套用 MediaQuery.textScaler。
  static double scaled(BuildContext context, double baseFontSize) =>
      MediaQuery.textScalerOf(context).scale(baseFontSize);
}
