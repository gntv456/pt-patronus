// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

import 'package:flutter/material.dart';
import 'package:ptpatronus/api/site.dart';
import 'package:ptpatronus/api/site_request.dart';
import 'package:ptpatronus/core/err_text.dart';
import 'package:ptpatronus/theme/glass.dart';
import 'package:ptpatronus/widgets/adaptive.dart';
import 'package:ptpatronus/widgets/pt_motion.dart';
import 'package:ptpatronus/widgets/pt_filter_sheet.dart';
import 'package:ptpatronus/widgets/pt_page_scaffold.dart';
import 'package:url_launcher/url_launcher.dart';

/// 求种页（对齐 Web SiteRequests.vue）：按站点分组列出站点求种。
/// 「只看已满足」可切换；下拉刷新；详情用外链打开（详情页本身只在 Web 端）。
class SiteRequestsPage extends StatefulWidget {
  const SiteRequestsPage({super.key, this.api, this.siteApi});

  /// 取数注入缝（测试可塞假的，用来证「加载失败必须说清楚」）。
  final SiteRequestApi? api;
  final SiteApi? siteApi;

  @override
  State<SiteRequestsPage> createState() => _SiteRequestsPageState();
}

class _SiteRequestsPageState extends State<SiteRequestsPage> {
  late final SiteRequestApi _api = widget.api ?? SiteRequestApi();
  late final SiteApi _siteApi = widget.siteApi ?? SiteApi();
  List<SiteRequestResult> _results = [];
  Map<int, String> _baseUrls = const {};
  bool _loading = true;
  bool _filledOnly = false;
  String? _error;

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    setState(() {
      _loading = true;
      _error = null;
    });
    try {
      final results = await _api.all(filled: _filledOnly);
      // 详情是相对路径，必须拼站点 base_url 才能打开（对齐 Web absUrl）。
      // 站点清单读不到不该让整页失败：链接降级为不可点，列表照常显示。
      final sites = await _siteApi.list().catchError((_) => <Site>[]);
      if (!mounted) return;
      setState(() {
        _results = results;
        _baseUrls = {for (final s in sites) s.id: s.baseUrl};
      });
    } catch (e) {
      if (!mounted) return;
      setState(() => _error = errTextOf(e) ?? '加载失败，请检查网络');
    } finally {
      if (mounted) setState(() => _loading = false);
    }
  }

  int get _total => _results.fold(0, (n, r) => n + r.requests.length);

  /// 「只看已满足」走项目统一的筛选维度：
  /// 顶栏用同一个 tune 图标 + 激活角标，不再自造一个看不出状态的方框图标。
  List<PTFilterDimension> _filterDimensions() => [
    PTFilterDimension.toggle(
      label: '只看已满足',
      value: _filledOnly,
      onChanged: (v) {
        setState(() => _filledOnly = v);
        _load();
      },
    ),
  ];

  @override
  Widget build(BuildContext context) {
    return PTPageScaffold(
      title: '求种',
      actions: [
        PTBarAction(
          icon: Icons.refresh,
          label: '刷新',
          loading: _loading,
          onPressed: _loading ? null : _load,
        ),
      ],
      filterDimensions: _filterDimensions(),
      body: RefreshIndicator(
        onRefresh: _load,
        child: _body(),
      ),
    );
  }

  Widget _body() {
    if (_loading) return const PTLoadingView();
    final err = _error;
    if (err != null) return PTEmptyState(text: err, onRetry: _load);
    if (_results.isEmpty) {
      return const PTEmptyState(
        icon: Icons.request_page_outlined,
        text: '暂无数据',
        description: '请先添加并登录支持求种的站点',
      );
    }
    if (_total == 0) {
      return PTEmptyState(
        icon: Icons.request_page_outlined,
        text: _filledOnly ? '没有已满足的求种' : '暂无待满足的求种',
        description: _filledOnly
            ? '在筛选里取消「只看已满足」可看待满足项'
            : '站点暂时没有人求种',
      );
    }
    return ListView.builder(
      padding: const EdgeInsets.all(12),
      itemCount: _results.length,
      itemBuilder: (_, i) => PTListItemEntrance(
        index: i,
        child: _group(_results[i]),
      ),
    );
  }

  Widget _group(SiteRequestResult r) {
    final items = r.requests;
    return GlassCard(
      padding: const EdgeInsets.all(14),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Row(
            children: [
              Flexible(
                child: Text(
                  r.siteName,
                  maxLines: 1,
                  overflow: TextOverflow.ellipsis,
                  style: const TextStyle(
                    fontWeight: FontWeight.w600,
                    fontSize: 15,
                  ),
                ),
              ),
              const SizedBox(width: 8),
              _status(r),
            ],
          ),
          if (items.isNotEmpty)
            ...items.map((it) => _item(r, it))
          else if (r.error.isEmpty)
            Padding(
              padding: const EdgeInsets.only(top: 8),
              child: Text(
                '该站没有返回求种条目',
                style: TextStyle(color: context.dimText, fontSize: 13),
              ),
            ),
        ],
      ),
    );
  }

  Widget _status(SiteRequestResult r) {
    if (r.requests.isNotEmpty) {
      return Container(
        padding: const EdgeInsets.symmetric(horizontal: 8, vertical: 2),
        decoration: BoxDecoration(
          color: PTColors.primary.withValues(alpha: 0.16),
          borderRadius: BorderRadius.circular(999),
        ),
        child: Text(
          '${r.requests.length} 条',
          style: TextStyle(color: PTColors.primary, fontSize: 12),
        ),
      );
    }
    if (r.error.isNotEmpty) {
      return Expanded(
        child: Text(
          r.error,
          maxLines: 2,
          overflow: TextOverflow.ellipsis,
          style: const TextStyle(color: PTColors.danger, fontSize: 12),
        ),
      );
    }
    return Text(
      '暂无求种',
      style: TextStyle(color: context.dimText, fontSize: 12),
    );
  }

  Widget _item(SiteRequestResult r, SiteRequestItem it) {
    final url = _absUrl(r.siteId, it.detailUrl);
    return Padding(
      padding: const EdgeInsets.only(top: 10),
      child: InkWell(
        onTap: url == null ? null : () => _open(url),
        borderRadius: BorderRadius.circular(8),
        child: Padding(
          padding: const EdgeInsets.symmetric(vertical: 4),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Row(
                children: [
                  Expanded(
                    child: Text(
                      it.title.isNotEmpty ? it.title : '（无标题）',
                      style: const TextStyle(
                        fontWeight: FontWeight.w600,
                        fontSize: 14,
                      ),
                    ),
                  ),
                  if (it.filled) const _FilledTag(),
                ],
              ),
              const SizedBox(height: 4),
              Text(
                _meta(it),
                style: TextStyle(color: context.dimText, fontSize: 12),
              ),
            ],
          ),
        ),
      ),
    );
  }

  String _meta(SiteRequestItem it) {
    final parts = <String>[
      if (it.category.isNotEmpty) it.category,
      if (it.votes > 0) '${it.votes} 票',
      if (it.comments > 0) '${it.comments} 评论',
      if (it.createdBy.isNotEmpty) it.createdBy,
      if (it.timeAdded.isNotEmpty) it.timeAdded,
    ];
    return parts.join(' · ');
  }

  /// 相对路径拼站点 base_url（对齐 Web absUrl）；拼不出绝对地址就返回 null（不可点）。
  String? _absUrl(int siteId, String href) {
    if (href.isEmpty) return null;
    if (href.startsWith('http://') || href.startsWith('https://')) return href;
    final base = _baseUrls[siteId] ?? '';
    if (base.isEmpty) return null;
    final b = base.replaceAll(RegExp(r'/\$'), '');
    final h = href.replaceFirst(RegExp(r'^/'), '');
    return '$b/$h';
  }

  Future<void> _open(String url) async {
    final uri = Uri.tryParse(url);
    if (uri == null) return;
    final ok = await launchUrl(uri, mode: LaunchMode.externalApplication);
    if (!ok && mounted) {
      ScaffoldMessenger.of(
        context,
      ).showSnackBar(const SnackBar(content: Text('无法打开链接')));
    }
  }
}

class _FilledTag extends StatelessWidget {
  const _FilledTag();

  @override
  Widget build(BuildContext context) {
    return Container(
      padding: const EdgeInsets.symmetric(horizontal: 8, vertical: 2),
      decoration: BoxDecoration(
        color: const Color(0xFF22C55E).withValues(alpha: 0.16),
        borderRadius: BorderRadius.circular(999),
      ),
      child: const Text(
        '已满足',
        style: TextStyle(color: Color(0xFF15803D), fontSize: 11),
      ),
    );
  }
}
