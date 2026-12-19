// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

import 'package:flutter/material.dart';
import 'package:ptpatronus/api/downloader.dart';
import 'package:ptpatronus/api/transfer.dart';
import 'package:ptpatronus/theme/glass.dart';
import 'package:ptpatronus/widgets/adaptive.dart';
import 'package:ptpatronus/widgets/pt_motion.dart';
import 'package:ptpatronus/widgets/pt_page_scaffold.dart';
import 'transfer_account.dart';

part 'transfer_sheets.dart';
part 'transferopsmixin.dart';
part 'transfer_widgets.dart';

/// 媒体整理页（对齐 Web Transfer.vue）：下载完成 → 识别 → 重命名 → 硬链/移动 → 刮削入库。
/// 历史 + 配置 + 手动整理 + 扫描兜底。复用后端 /transfer/*。
class TransferPage extends StatefulWidget {
  const TransferPage({super.key});
  @override
  State<TransferPage> createState() => _TransferPageState();
}

class _TransferPageState extends State<TransferPage> with TransferOpsMixin {
  @override
  void _toast(String msg) {
    if (!mounted) return;
    ScaffoldMessenger.of(context).showSnackBar(SnackBar(content: Text(msg)));
  }

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _sweep() async {
    try {
      await _api.sweep();
      _toast('已触发扫描，稍后刷新');
      await Future.delayed(const Duration(seconds: 4));
      _load();
    } catch (_) {
      _toast('扫描失败');
    }
  }

  Future<void> _delete(TransferHistory h) async {
    final ok = await showDialog<bool>(
      context: context,
      builder: (_) => AlertDialog(
        title: const Text('删除历史'),
        content: Text('删除「${h.title}」？'),
        actions: [
          TextButton(
            onPressed: () => Navigator.pop(context, false),
            child: const Text('取消'),
          ),
          TextButton(
            onPressed: () => Navigator.pop(context, true),
            child: const Text('删除'),
          ),
        ],
      ),
    );
    if (ok != true) return;
    try {
      await _api.deleteHistory(h.id);
      _load();
    } catch (_) {
      _toast('删除失败');
    }
  }

  Future<void> _batchDelete() async {
    if (_list.isEmpty) {
      _toast('暂无记录');
      return;
    }
    final picked = <TransferHistory>[];
    final ok = await showAdaptiveSheet<bool>(
      context,
      title: '批量删除整理记录',
      wideWidth: 460,
      builder: (_) => StatefulBuilder(
        builder: (ctx, setS) {
          return Column(
            mainAxisSize: MainAxisSize.min,
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              ..._list.map(
                (h) => CheckboxListTile(
                  dense: true,
                  contentPadding: const EdgeInsets.symmetric(horizontal: 4),
                  value: picked.contains(h),
                  title: Text(
                    '${h.title}${h.year > 0 ? ' (${h.year})' : ''}',
                    style: const TextStyle(fontSize: 14),
                    maxLines: 1,
                    overflow: TextOverflow.ellipsis,
                  ),
                  subtitle: Text(
                    h.status == 'success' ? '成功' : '失败',
                    style: const TextStyle(fontSize: 11),
                  ),
                  onChanged: (v) => setS(() {
                    if (v == true) {
                      picked.add(h);
                    } else {
                      picked.remove(h);
                    }
                  }),
                ),
              ),
              const SizedBox(height: 8),
              FilledButton(
                onPressed: picked.isEmpty
                    ? null
                    : () => Navigator.pop(ctx, true),
                style: FilledButton.styleFrom(
                  backgroundColor: Colors.redAccent,
                ),
                child: Text('删除选中（${picked.length}）'),
              ),
            ],
          );
        },
      ),
    );
    if (ok != true || picked.isEmpty) return;
    if (!mounted) return;
    final confirm = await showDialog<bool>(
      context: context,
      builder: (ctx) => AlertDialog(
        title: const Text('批量删除'),
        content: Text('确认删除选中的 ${picked.length} 条整理记录？'),
        actions: [
          TextButton(
            onPressed: () => Navigator.pop(ctx, false),
            child: const Text('取消'),
          ),
          TextButton(
            onPressed: () => Navigator.pop(ctx, true),
            style: TextButton.styleFrom(foregroundColor: Colors.redAccent),
            child: const Text('删除'),
          ),
        ],
      ),
    );
    if (confirm != true) return;
    try {
      final res = await _api.batchDeleteHistory(
        picked.map((h) => h.id).toList(),
      );
      final deleted = res['deleted'] as int? ?? 0;
      final failed = (res['failed'] as List?)?.length ?? 0;
      _toast(failed > 0 ? '已删除 $deleted 条，失败 $failed 条' : '已删除 $deleted 条记录');
      _load();
    } catch (e) {
      _toast('失败：$e');
    }
  }

  Future<void> _clearFailed() async {
    final confirm = await showDialog<bool>(
      context: context,
      builder: (ctx) => AlertDialog(
        title: const Text('清除全部失败记录'),
        content: const Text('确认清除全部失败整理记录？此操作不可撤销。'),
        actions: [
          TextButton(
            onPressed: () => Navigator.pop(ctx, false),
            child: const Text('取消'),
          ),
          TextButton(
            onPressed: () => Navigator.pop(ctx, true),
            style: TextButton.styleFrom(foregroundColor: Colors.redAccent),
            child: const Text('清除'),
          ),
        ],
      ),
    );
    if (confirm != true) return;
    try {
      final res = await _api.clearFailedHistory();
      final deleted = res['deleted'] as int? ?? 0;
      _toast('已清除 $deleted 条失败记录');
      _load();
    } catch (e) {
      _toast('失败：$e');
    }
  }

  @override
  Widget build(BuildContext context) {
    return PTPageScaffold(
      title: const Text(
        '媒体整理',
        style: TextStyle(fontSize: 17, fontWeight: FontWeight.w700),
      ),
      actions: [
        PTBarAction(
          icon: Icons.refresh,
          label: '刷新',
          loading: _loading,
          onPressed: _loading ? null : _load,
        ),
        PTBarAction(
          icon: Icons.delete_sweep,
          label: '批量删除',
          onPressed: _batchDelete,
          overflow: true,
        ),
        PTBarAction(
          icon: Icons.delete_forever,
          label: '清除失败',
          onPressed: _clearFailed,
          overflow: true,
        ),
        PTBarAction(
          icon: Icons.cleaning_services,
          label: '扫描兜底',
          onPressed: _sweep,
        ),
        PTBarAction(
          icon: Icons.post_add,
          label: '手动整理',
          onPressed: _openOrganize,
        ),
        PTBarAction(
          icon: Icons.settings,
          label: '整理设置',
          onPressed: _openConfig,
        ),
      ],
      body: RefreshIndicator(
        onRefresh: _load,
        child: _list.isEmpty
            // 首次加载时 _list 为空：原来这里落到下面的 Column，itemCount=0，
            // 整页只剩标题栏——模拟器实测就是一整屏空白，用户以为页面坏了。
            // 加载中给明确进度，加载完再给空状态。
            ? (_loading ? _loadingState() : _empty())
            : Column(
                children: [
                  if (_historyNote.isNotEmpty)
                    Padding(
                      padding: const EdgeInsets.fromLTRB(14, 6, 14, 0),
                      child: Text(
                        _historyNote,
                        style: TextStyle(
                          fontSize: 12,
                          color: Theme.of(context).colorScheme.outline,
                        ),
                      ),
                    ),
                  Expanded(
                    child: ListView.separated(
                      padding: const EdgeInsets.fromLTRB(14, 4, 14, 16),
                      itemCount: _list.length,
                      separatorBuilder: (_, _) => const SizedBox(height: 8),
                      itemBuilder: (_, i) => PTListItemEntrance(
                        index: i,
                        child: _historyCard(_list[i]),
                      ),
                    ),
                  ),
                ],
              ),
      ),
    );
  }

  Widget _miniTag(String t) {
    return Container(
      padding: const EdgeInsets.symmetric(horizontal: 5, vertical: 1),
      decoration: BoxDecoration(
        color: Theme.of(context).colorScheme.surfaceContainerHighest,
        borderRadius: BorderRadius.circular(4),
      ),
      child: Text(t, style: const TextStyle(fontSize: 10)),
    );
  }

  String _modeLabel(String m) =>
      const {'link': '硬链', 'softlink': '软链', 'move': '移动', 'copy': '复制'}[m] ??
      m;

  // 带标签的下拉（对齐代码库 DropdownButton + label 习惯，避开 DropdownButtonFormField.value 弃用）。
  Widget _drop(
    String label,
    String value,
    Map<String, String> opts,
    ValueChanged<String?> onChanged,
  ) {
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Padding(
          padding: const EdgeInsets.only(bottom: 4),
          child: Text(label, style: const TextStyle(fontSize: 13)),
        ),
        DropdownButton<String>(
          value: value,
          isExpanded: true,
          items: opts.entries
              .map((e) => DropdownMenuItem(value: e.key, child: Text(e.value)))
              .toList(),
          onChanged: onChanged,
        ),
      ],
    );
  }

  String _fmtTime(String s) {
    final t = DateTime.tryParse(s);
    return t == null
        ? ''
        : '${t.month.toString().padLeft(2, '0')}-${t.day.toString().padLeft(2, '0')} ${t.hour.toString().padLeft(2, '0')}:${t.minute.toString().padLeft(2, '0')}';
  }
}
