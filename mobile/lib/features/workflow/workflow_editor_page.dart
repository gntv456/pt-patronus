// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

import 'dart:math' as math;
import 'package:flutter/material.dart';
import 'package:ptpatronus/api/workflow.dart';
import 'package:ptpatronus/core/responsive.dart';
import 'package:ptpatronus/theme/glass.dart';
import 'package:ptpatronus/widgets/adaptive.dart';
import 'package:ptpatronus/widgets/pt_motion.dart';
import 'node_config_sheet.dart';

part 'workflow_edge_painter.dart';

part 'workfloweditoropsmixin.dart';
part 'workflow_editor_widgets.dart';

/// 工作流编辑器（自绘节点画布）：InteractiveViewer 缩放平移 + Stack/Positioned 可拖拽节点 +
/// CustomPainter 贝塞尔连线。点节点的「连线」进入连接态，再点目标节点建边（条件节点选 真/假 分支）。
class WorkflowEditorPage extends StatefulWidget {
  final int workflowId; // 0=新建
  const WorkflowEditorPage({super.key, required this.workflowId});
  @override
  State<WorkflowEditorPage> createState() => _WorkflowEditorPageState();
}

class _WorkflowEditorPageState extends State<WorkflowEditorPage>
    with WorkflowEditorOpsMixin {
  @override
  void _toast(String s) {
    if (!mounted) return;
    ScaffoldMessenger.of(context).showSnackBar(SnackBar(content: Text(s)));
  }

  @override
  Future<String?> _pickBranch() async {
    return showDialog<String>(
      context: context,
      builder: (_) => SimpleDialog(
        title: const Text('选择分支'),
        children: [
          SimpleDialogOption(
            onPressed: () => Navigator.pop(context, 'true'),
            child: const Text('真（条件成立）'),
          ),
          SimpleDialogOption(
            onPressed: () => Navigator.pop(context, 'false'),
            child: const Text('假（不成立）'),
          ),
        ],
      ),
    );
  }
  @override
  Map<String, dynamic> _body() {
    return {
      'name': _nameCtl.text.trim(),
      'description': _descCtl.text.trim(),
      'trigger_type': _triggerType,
      'timer': _timerCtl.text.trim(),
      'event_type': _eventTypeCtl.text.trim(),
      'enabled': _enabled,
      'nodes': _nodes.map((n) => n.toJson()).toList(),
      'edges': _edges.map((e) => e.toJson()).toList(),
    };
  }
  @override
  void initState() {
    super.initState();
    _load();
  }

  @override
  void dispose() {
    _nameCtl.dispose();
    _descCtl.dispose();
    _timerCtl.dispose();
    _eventTypeCtl.dispose();
    _trans.dispose();
    super.dispose();
  }

  double get _scale {
    final s = _trans.value[0]; // m11（x 缩放）
    return s == 0 ? 1.0 : s;
  }

  bool _narrowFitApplied = false;

  @override
  Widget build(BuildContext context) {
    final wide = isWideScreen(context);
    if (!_loading && !wide && !_narrowFitApplied) {
      _narrowFitApplied = true;
      WidgetsBinding.instance.addPostFrameCallback((_) {
        if (!mounted) return;
        _trans.value = Matrix4.diagonal3Values(0.68, 0.68, 1);
      });
    }
    return GlassBackground(
      child: PopScope(
        canPop: !_dirty,
        onPopInvokedWithResult: _confirmExit,
        child: Scaffold(
          backgroundColor: Colors.transparent,
          appBar: AppBar(
            title: Text(widget.workflowId > 0 ? '编辑工作流' : '新建工作流'),
            backgroundColor: Colors.transparent,
            elevation: 0,
            actions: [
              PTIconAction(
                icon: Icons.dynamic_form,
                tooltip: '从模板导入',
                onPressed: _openTemplates,
              ),
              PTIconAction(
                icon: Icons.play_arrow,
                tooltip: '运行',
                onPressed: _run,
              ),
              PTIconAction(
                icon: Icons.save,
                tooltip: '保存',
                onPressed: _saving ? null : _save,
                loading: _saving,
              ),
            ],
          ),
          body: _loading
              ? const PTLoadingView()
              : wide
              ? _wideBody()
              : _narrowBody(),
          bottomNavigationBar: (!wide && !_loading) ? _narrowActionBar() : null,
        ),
      ),
    );
  }

  // 窄屏：元信息卡 + 连接提示 + 画布（节点库/节点配置走 FAB 与节点 ⚙ 的 sheet）。
  Widget _narrowBody() => Column(
    children: [
      Padding(
        padding: const EdgeInsets.fromLTRB(12, 4, 12, 8),
        child: _metaCard(),
      ),
      if (_connectFrom != null) _connectBanner(),
      Expanded(child: _canvasWidget()),
    ],
  );

  // 宽屏三栏（对齐 Web WorkflowEditor.vue）：左节点库 | 中画布 | 右配置面板。
  Widget _wideBody() => Row(
    children: [
      _palettePanel(),
      const VerticalDivider(width: 1),
      Expanded(
        child: Column(
          children: [
            if (_connectFrom != null) _connectBanner(),
            Expanded(child: _canvasWidget()),
          ],
        ),
      ),
      const VerticalDivider(width: 1),
      _configPanel(),
    ],
  );


  Widget _nodeWidget(GraphNode n) {
    final selected = _selectedId == n.id;
    final connecting = _connectFrom?.id == n.id;
    final info = _infos[n.type];
    final color = _catColor(n.type);
    return Positioned(
      left: n.position.x,
      top: n.position.y,
      width: WorkflowEditorOpsMixin._nodeW,
      child: GestureDetector(
        onTap: () => _onNodeTap(n),
        onPanUpdate: (d) {
          setState(() {
            n.position = Position(
              x: math.max(0, n.position.x + d.delta.dx / _scale),
              y: math.max(0, n.position.y + d.delta.dy / _scale),
            );
          });
        },
        child: AnimatedContainer(
          duration: const Duration(milliseconds: 120),
          padding: const EdgeInsets.all(8),
          decoration: BoxDecoration(
            color: Theme.of(context).colorScheme.surface,
            borderRadius: BorderRadius.circular(10),
            border: Border.all(
              color: connecting
                  ? PTColors.danger
                  : (selected ? color : color.withValues(alpha: 0.5)),
              width: selected || connecting ? 2.5 : 1.5,
            ),
            boxShadow: const [
              BoxShadow(
                color: Colors.black26,
                blurRadius: 6,
                offset: Offset(0, 3),
              ),
            ],
          ),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            mainAxisSize: MainAxisSize.min,
            children: [
              Row(
                children: [
                  Icon(Icons.circle, size: 10, color: color),
                  const SizedBox(width: 6),
                  Expanded(
                    child: Text(
                      n.name,
                      maxLines: 1,
                      overflow: TextOverflow.ellipsis,
                      style: const TextStyle(
                        fontWeight: FontWeight.w700,
                        fontSize: 13,
                      ),
                    ),
                  ),
                ],
              ),
              const SizedBox(height: 2),
              Text(
                info?.category ?? '',
                style: TextStyle(fontSize: PTFs.xs, color: context.dimText),
              ),
              const SizedBox(height: 4),
              Row(
                children: [
                  Icon(Icons.south, size: 14, color: context.dimText),
                  const SizedBox(width: 2),
                  // HIG 44pt：原 11px 文字 + 15px 图标裸 GestureDetector 命中仅 ~17px。
                  Semantics(
                    button: true,
                    label: '连线 ${n.name}',
                    child: SizedBox(
                      width: 44,
                      height: 44,
                      child: InkWell(
                        onTap: () => _startConnect(n),
                        borderRadius: BorderRadius.circular(8),
                        child: Center(
                          child: Container(
                            padding: const EdgeInsets.symmetric(
                              horizontal: 4,
                              vertical: 2,
                            ),
                            decoration: BoxDecoration(
                              color: color.withValues(alpha: 0.15),
                              borderRadius: BorderRadius.circular(6),
                            ),
                            child: const Text(
                              '连线',
                              style: TextStyle(fontSize: PTFs.xs),
                            ),
                          ),
                        ),
                      ),
                    ),
                  ),
                  const Spacer(),
                  Semantics(
                    button: true,
                    label: '配置 ${n.name}',
                    child: SizedBox(
                      width: 44,
                      height: 44,
                      child: IconButton(
                        tooltip: '配置 ${n.name}',
                        icon: Icon(
                          Icons.settings,
                          size: 18,
                          color: context.dimText,
                        ),
                        onPressed: () => _configNode(n),
                      ),
                    ),
                  ),
                  Semantics(
                    button: true,
                    label: '删除 ${n.name}',
                    child: SizedBox(
                      width: 44,
                      height: 44,
                      child: IconButton(
                        tooltip: '删除 ${n.name}',
                        icon: const Icon(
                          Icons.delete_outline,
                          size: 18,
                          color: PTColors.danger,
                        ),
                        onPressed: () => _deleteNode(n),
                      ),
                    ),
                  ),
                ],
              ),
            ],
          ),
        ),
      ),
    );
  }
}
