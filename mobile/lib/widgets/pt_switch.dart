// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

import 'package:flutter/material.dart';

/// 带可访问名的开关。
///
/// 为什么需要它：裸 [Switch] 在 Android 无障碍树里只有 `checkable=true`，
/// 没有名称——模拟器实测读屏只会念「开关，已关闭」，用户不知道它在控制什么
/// （系统设置页 2 个、插件页 3 个、通知设置页 2 个都是这个问题）。
/// 这里把名称挂到开关自身，让「名称 + 开关状态」在同一个可聚焦节点上播报。
class PTSwitch extends StatelessWidget {
  /// 读屏播报的控制对象名称，如「CookieCloud 同步」。
  final String label;
  final bool value;
  final ValueChanged<bool>? onChanged;

  const PTSwitch({
    super.key,
    required this.label,
    required this.value,
    required this.onChanged,
  });

  @override
  Widget build(BuildContext context) {
    return Semantics(
      container: true,
      toggled: value,
      label: label,
      // 自己带点击动作：ExcludeSemantics 把 Switch 的语义摘掉了，
      // 若这里不给 onTap，读屏聚焦后双击不会切换（只剩视觉上的开关）。
      onTap: onChanged == null ? null : () => onChanged!(!value),
      child: ExcludeSemantics(
        child: Switch(value: value, onChanged: onChanged),
      ),
    );
  }
}
