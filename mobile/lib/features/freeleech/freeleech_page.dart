// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

import 'package:flutter/material.dart';
import 'package:ptpatronus/api/freeleech.dart';
import 'package:ptpatronus/theme/glass.dart';
import 'package:ptpatronus/widgets/adaptive.dart';
import 'package:ptpatronus/widgets/pt_filter_sheet.dart';
import 'package:ptpatronus/widgets/pt_motion.dart';
import 'package:ptpatronus/widgets/pt_page_scaffold.dart';
import 'package:url_launcher/url_launcher.dart';
import 'package:ptpatronus/core/err_text.dart';

/// 站免页（对齐 Web Freeleech.vue）：汇总各站全站免费/促销状态。
/// 宽屏/窄屏均用 PTMasonry 多列可变高卡片；多公告站点默认折叠+展开全部；
/// 每条公告可点「前往 →」打开外链。下拉刷新；单站可独立刷新。
class FreeleechPage extends StatefulWidget {
  const FreeleechPage({super.key});
  @override
  State<FreeleechPage> createState() => _FreeleechPageState();
}

class _FreeleechPageState extends State<FreeleechPage> {
  final _api = FreeleechApi();
  List<FreeleechResult> _results = [];
  bool _loading = true;
  String? _error;
  int? _syncingId;
  FreeleechStatus? _filter;
  List<int> _selectedSiteIds = []; // 站点多选筛选，空=全部
  final Set<int> _expanded = {}; // 多公告站点展开态

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load({bool refresh = false}) async {
    setState(() {
      _loading = true;
      _error = null;
    });
    try {
      _results = await _api.all(refresh: refresh);
    } catch (e) {
      _error = errTextOf(e) ?? '加载失败，请检查网络';
    } finally {
      if (mounted) setState(() => _loading = false);
    }
  }

  Future<void> _syncOne(FreeleechResult r) async {
    setState(() => _syncingId = r.siteId);
    try {
      final one = await _api.syncOne(r.siteId);
      final i = _results.indexWhere((x) => x.siteId == r.siteId);
      if (i >= 0) _results[i] = one;
    } catch (e) {
      if (mounted) {
        ScaffoldMessenger.of(
          context,
        ).showSnackBar(SnackBar(content: Text('$e')));
      }
    } finally {
      if (mounted) setState(() => _syncingId = null);
    }
  }

  Future<void> _openLink(String url) async {
    final uri = Uri.tryParse(url);
    if (uri == null) return;
    if (!await launchUrl(uri, mode: LaunchMode.externalApplication)) {
      if (mounted) {
        ScaffoldMessenger.of(
          context,
        ).showSnackBar(SnackBar(content: Text(url)));
      }
    }
  }

  Color _statusColor(FreeleechStatus s) => switch (s) {
    FreeleechStatus.active => const Color(0xFF2ECC71),
    FreeleechStatus.upcoming => const Color(0xFF3498DB),
    FreeleechStatus.failed => const Color(0xFFF56C6C),
    FreeleechStatus.none => const Color(0xFF95A5A6),
  };

  String _statusLabel(FreeleechStatus s) => switch (s) {
    FreeleechStatus.active => '正在站免',
    FreeleechStatus.upcoming => '即将站免',
    FreeleechStatus.failed => '读取失败',
    FreeleechStatus.none => '暂无站免',
  };

  FreeleechStatus _siteStatus(FreeleechResult r) {
    if (r.error.isNotEmpty ||
        (r.notices.isNotEmpty &&
            r.notices.first.status == FreeleechStatus.failed)) {
      return FreeleechStatus.failed;
    }
    final top = r.notices.isNotEmpty ? r.notices.first.status : null;
    if (top == FreeleechStatus.active) return FreeleechStatus.active;
    if (top == FreeleechStatus.upcoming) return FreeleechStatus.upcoming;
    return FreeleechStatus.none;
  }

  int _count(FreeleechStatus s) =>
      _results.where((r) => _siteStatus(r) == s).length;

  List<FreeleechResult> get _filtered {
    var list = _results;
    if (_filter != null) {
      list = list.where((r) => _siteStatus(r) == _filter).toList();
    }
    if (_selectedSiteIds.isNotEmpty) {
      list = list.where((r) => _selectedSiteIds.contains(r.siteId)).toList();
    }
    return list;
  }

  // 站点筛选候选项（从结果去重 siteId/siteName）。
  List<PTFilterOption<Object?>> get _siteOptions {
    final seen = <int, String>{};
    for (final r in _results) {
      seen.putIfAbsent(r.siteId, () => r.siteName);
    }
    return seen.entries
        .map((e) => PTFilterOption<Object?>(value: e.key, label: e.value))
        .toList();
  }

  @override
  Widget build(BuildContext context) {
    return PTPageScaffold(
      title: '站免',
      actions: [
        PTBarAction(
          icon: Icons.refresh,
          label: '刷新',
          loading: _loading,
          onPressed: _loading ? null : () => _load(refresh: true),
        ),
      ],
      filterDimensions: _filterDimensions(),
      siteFilter: _results.isEmpty
          ? null
          : PTSiteFilterConfig(
              selected: _selectedSiteIds,
              onChanged: (v) => setState(() => _selectedSiteIds = v),
              options: _siteOptions,
            ),
      filterOnClearAll: () => setState(() {
        _filter = null;
        _selectedSiteIds = [];
      }),
      body: _loading
          ? const PTLoadingView()
          : _error != null
          ? PTEmptyState(text: _error!, onRetry: _load)
          : _results.isEmpty
          ? PTEmptyState(
              icon: Icons.discount_outlined,
              text: '暂无数据',
              description: '请先添加并登录站点',
            )
          : RefreshIndicator(
              onRefresh: () => _load(refresh: true),
              child: _filtered.isEmpty
                  ? PTEmptyState(
                      icon: Icons.filter_alt_off_outlined,
                      text: '没有「${_statusLabel(_filter!)}」的站点',
                      actionLabel: '显示全部',
                      onAction: () => setState(() => _filter = null),
                    )
                  : PTMasonry<FreeleechResult>(
                      items: _filtered,
                      minItemWidth: 340,
                      padding: const EdgeInsets.fromLTRB(12, 0, 12, 12),
                      itemBuilder: (_, r) => _siteCard(r),
                    ),
            ),
    );
  }

  List<PTFilterDimension> _filterDimensions() {
    return [
      PTFilterDimension.choice(
        label: '状态',
        selected: _filter,
        isDefault: _filter == null,
        onChanged: (v) => setState(() => _filter = v as FreeleechStatus?),
        options: [
          PTFilterOption<Object?>(
            value: null,
            label: '全部',
            count: _results.length,
          ),
          PTFilterOption<Object?>(
            value: FreeleechStatus.active,
            label: '正在站免',
            count: _count(FreeleechStatus.active),
          ),
          PTFilterOption<Object?>(
            value: FreeleechStatus.upcoming,
            label: '即将站免',
            count: _count(FreeleechStatus.upcoming),
          ),
          PTFilterOption<Object?>(
            value: FreeleechStatus.none,
            label: '暂无',
            count: _count(FreeleechStatus.none),
          ),
          PTFilterOption<Object?>(
            value: FreeleechStatus.failed,
            label: '失败',
            count: _count(FreeleechStatus.failed),
          ),
        ],
      ),
    ];
  }

  Widget _siteCard(FreeleechResult r) {
    final top = r.notices.isNotEmpty ? r.notices.first : null;
    final color = top != null
        ? _statusColor(top.status)
        : const Color(0xFF95A5A6);
    final expanded = _expanded.contains(r.siteId);
    final showAll = expanded || r.notices.length <= 1;
    final visible = showAll ? r.notices : r.notices.take(1).toList();
    return GlassCard(
      padding: const EdgeInsets.all(14),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Row(
            children: [
              Text(
                r.siteName,
                style: const TextStyle(
                  fontWeight: FontWeight.w600,
                  fontSize: 15,
                ),
              ),
              const SizedBox(width: 8),
              if (top != null)
                Container(
                  padding: const EdgeInsets.symmetric(
                    horizontal: 8,
                    vertical: 2,
                  ),
                  decoration: BoxDecoration(
                    color: color.withValues(alpha: 0.18),
                    borderRadius: BorderRadius.circular(999),
                  ),
                  child: Text(
                    _statusLabel(top.status),
                    style: TextStyle(color: color, fontSize: 12),
                  ),
                ),
              const Spacer(),
              if (_syncingId == r.siteId)
                const Padding(
                  padding: EdgeInsets.all(8),
                  child: SizedBox(
                    width: 16,
                    height: 16,
                    child: CircularProgressIndicator(strokeWidth: 2),
                  ),
                )
              else
                IconButton(
                  icon: const Icon(Icons.refresh, size: 18),
                  tooltip: '同步该站',
                  onPressed: () => _syncOne(r),
                  // 命中区下限 44dp：visualDensity.compact 会把它压到 40x40
                  // （模拟器实测），低于 HIG 的 44pt 触摸目标。
                  constraints: const BoxConstraints(
                    minWidth: 44,
                    minHeight: 44,
                  ),
                ),
            ],
          ),
          if (r.error.isNotEmpty)
            Padding(
              padding: const EdgeInsets.only(top: 6),
              child: Text(
                r.error,
                style: const TextStyle(color: Color(0xFFF56C6C), fontSize: 13),
              ),
            )
          else if (r.notices.isEmpty)
            Padding(
              padding: const EdgeInsets.only(top: 6),
              child: Text(
                '该站点未开启站免检测',
                style: TextStyle(color: context.dimText, fontSize: 13),
              ),
            )
          else ...[
            ...visible.map((n) => _notice(n)),
            if (r.notices.length > 1)
              Align(
                alignment: Alignment.centerLeft,
                child: TextButton(
                  style: TextButton.styleFrom(
                    padding: const EdgeInsets.symmetric(horizontal: 4),
                    minimumSize: const Size(0, 28),
                    tapTargetSize: MaterialTapTargetSize.shrinkWrap,
                  ),
                  onPressed: () => setState(() {
                    if (expanded) {
                      _expanded.remove(r.siteId);
                    } else {
                      _expanded.add(r.siteId);
                    }
                  }),
                  child: Text(
                    expanded ? '收起' : '展开全部 (${r.notices.length})',
                    style: const TextStyle(fontSize: 12),
                  ),
                ),
              ),
          ],
        ],
      ),
    );
  }

  Widget _notice(SiteFreeleech n) {
    return Padding(
      padding: const EdgeInsets.only(top: 8),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Text(
            n.title.isNotEmpty ? n.title : _statusLabel(n.status),
            style: const TextStyle(fontWeight: FontWeight.w600, fontSize: 14),
          ),
          if (n.content.isNotEmpty || n.error.isNotEmpty)
            Padding(
              padding: const EdgeInsets.only(top: 2),
              child: Text(
                n.content.isNotEmpty ? n.content : n.error,
                style: const TextStyle(fontSize: 13),
              ),
            ),
          if (n.link.isNotEmpty)
            Padding(
              padding: const EdgeInsets.only(top: 2),
              child: GestureDetector(
                onTap: () => _openLink(n.link),
                child: Text(
                  '前往 →',
                  style: TextStyle(
                    fontSize: 12,
                    color: PTColors.primary2,
                    decoration: TextDecoration.underline,
                    decorationColor: PTColors.primary2,
                  ),
                ),
              ),
            ),
        ],
      ),
    );
  }
}
