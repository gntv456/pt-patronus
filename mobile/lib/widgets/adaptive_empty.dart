// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

// 从 adaptive.dart 拆出（part of 主库；行为不变）。
part of 'package:ptpatronus/widgets/adaptive.dart';

/// 统一空状态：图标 + 标题 + 说明 + 可选动作。
///
/// 取代各页散落的裸 `Center(Text(...))`（约 12 页），对齐 Web 的 `EmptyState` 组件。
/// 渲染为可滚动 ListView，保证作为 `RefreshIndicator` 子件时空列表仍可下拉刷新。
class PTEmptyState extends StatelessWidget {
  final IconData icon;
  final String? title;
  final String? text; // 兼容仅一行文案的旧用法
  final String? description;
  final String? actionLabel;
  final VoidCallback? onAction;
  final VoidCallback? onRetry;
  final IconData actionIcon; // actionLabel 按钮图标（默认 add；原硬编码 refresh 语义错——审计 P2）
  /// 内嵌于外层滚动视图时置 true：不再用 ListView。
  /// 否则同向嵌套会抛「Vertical viewport was given unbounded height」，
  /// 连带外层整个 ListView 布局失败、正文不绘制（仪表盘空库时实测空白）。
  /// 内嵌时不需要下拉刷新（由外层滚动视图承担）。
  final bool embedded;

  const PTEmptyState({
    super.key,
    this.icon = Icons.inbox_outlined,
    this.title,
    this.text,
    this.description,
    this.actionLabel,
    this.onAction,
    this.onRetry,
    this.actionIcon = Icons.add,
    this.embedded = false,
  });

  @override
  Widget build(BuildContext context) {
    final isDark = Theme.of(context).brightness == Brightness.dark;
    final main = text ?? title ?? '暂无数据';
    // 正文本身（图标 + 文案 + 动作）两种宿主共用：
    // 作滚动根时裹一层 ListView（保证空列表也能下拉刷新）；
    // 内嵌在外层滚动视图时只能是普通 Column（见 embedded）。
    final content = Column(
      mainAxisSize: MainAxisSize.min,
      children: [
        const SizedBox(height: 96),
        Center(
          child: PTEntrance(
            child: Padding(
              padding: const EdgeInsets.all(24),
              child: Column(
                mainAxisSize: MainAxisSize.min,
                children: [
                  PTBreathIcon(
                    icon: icon,
                    size: 56,
                    color: Theme.of(context).colorScheme.onSurfaceVariant.withValues(alpha: 0.4),
                  ),
                const SizedBox(height: 14),
                Text(
                  main,
                  textAlign: TextAlign.center,
                  style: TextStyle(
                    fontSize: PTFs.lg,
                    fontWeight: FontWeight.w600,
                    color: isDark ? Colors.white70 : context.dimText,
                  ),
                ),
                if (description != null && description!.isNotEmpty) ...[
                  const SizedBox(height: 6),
                  Text(
                    description!,
                    textAlign: TextAlign.center,
                    style: TextStyle(
                      fontSize: PTFs.body,
                      color: isDark ? Colors.white38 : Colors.black38,
                    ),
                  ),
                ],
                if (actionLabel != null && onAction != null) ...[
                  const SizedBox(height: 18),
                  FilledButton.icon(
                    onPressed: onAction,
                    icon: Icon(actionIcon),
                    label: Text(actionLabel!),
                  ),
                ] else if (onRetry != null) ...[
                  const SizedBox(height: 18),
                  OutlinedButton(onPressed: onRetry, child: const Text('重试')),
                ],
              ],
            ),
          ),
          ),
        ),
      ],
    );
    // 兜底：外层若已是滚动视图，这里拿到的最大高度是无穷大，再套 ListView 就是
    // 同向嵌套（会抛 Vertical viewport was given unbounded height，连带外层整块
    // 不绘制）。调用点漏传 embedded 时也靠这条约束检测自动降级为 Column。
    return LayoutBuilder(
      builder: (context, constraints) {
        if (embedded || !constraints.hasBoundedHeight) return content;
        return ListView(children: [content]);
      },
    );
  }
}
