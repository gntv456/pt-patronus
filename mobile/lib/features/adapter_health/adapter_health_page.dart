// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

import 'package:flutter/material.dart';
import 'package:ptpatronus/api/site.dart';
import 'package:ptpatronus/core/err_text.dart';
import 'package:ptpatronus/theme/glass.dart';
import 'package:ptpatronus/widgets/adaptive.dart';
import 'package:ptpatronus/widgets/pt_motion.dart';
import 'package:ptpatronus/widgets/pt_page_scaffold.dart';

/// 适配器健康页（对齐 Web AdapterHealth.vue）：
/// 最近一次站点连通性检测结果 + 「站点定义有配置没生效」的诊断列表。
///
/// 两件事必须分开说：连通性失败通常是 Cookie 失效或站点改版；
/// 定义诊断说的是「连通正常也可能抓空」的配置问题，混在一起会误导排障方向。
class AdapterHealthPage extends StatefulWidget {
  const AdapterHealthPage({super.key, this.siteApi});
  final SiteApi? siteApi;
  @override
  State<AdapterHealthPage> createState() => _AdapterHealthPageState();
}

class _AdapterHealthPageState extends State<AdapterHealthPage> {
  late final SiteApi _api = widget.siteApi ?? SiteApi();
  List<SiteConnectivityStatus> _statuses = [];
  DefinitionDiagnostics _diag = const DefinitionDiagnostics();
  bool _loading = true;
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
      final statuses = await _api.statuses();
      final diag = await _api.definitionDiagnostics();
      if (!mounted) return;
      setState(() {
        _statuses = statuses;
        _diag = diag;
      });
    } catch (e) {
      if (!mounted) return;
      setState(() => _error = errTextOf(e) ?? '加载失败，请检查网络');
    } finally {
      if (mounted) setState(() => _loading = false);
    }
  }

  /// 重新检测全部站点：后端 test 接口逐站，顺序跑完再整体刷新一次。
  Future<void> _recheckAll() async {
    setState(() {
      _loading = true;
      _error = null;
    });
    try {
      for (final s in List<SiteConnectivityStatus>.from(_statuses)) {
        try {
          await _api.test(s.siteId);
        } catch (_) {
          // 单站失败不影响其它站：最终以重新拉取的 statuses 为准。
        }
      }
      await _load();
    } catch (e) {
      if (!mounted) return;
      setState(() => _error = errTextOf(e) ?? '检测失败，请检查网络');
    } finally {
      if (mounted) setState(() => _loading = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    return PTPageScaffold(
      title: '适配器健康',
      actions: [
        PTBarAction(
          icon: Icons.network_check,
          label: '重新检测',
          onPressed: _loading ? null : _recheckAll,
        ),
        PTBarAction(
          icon: Icons.refresh,
          label: '刷新',
          loading: _loading,
          onPressed: _loading ? null : _load,
        ),
      ],
      body: RefreshIndicator(onRefresh: _load, child: _body()),
    );
  }

  Widget _body() {
    if (_loading) return const PTLoadingView();
    final err = _error;
    if (err != null) return PTEmptyState(text: err, onRetry: _load);
    if (_statuses.isEmpty) {
      return const PTEmptyState(
        icon: Icons.dns_outlined,
        text: '暂无站点',
        description: '先在「站点」里添加站点，这里才有可检测的对象',
      );
    }
    return ListView(
      padding: const EdgeInsets.all(12),
      children: [
        _summary(),
        const SizedBox(height: 10),
        _diagCard(),
        const SizedBox(height: 10),
        for (final s in _statuses)
          Padding(
            padding: const EdgeInsets.only(bottom: 10),
            child: PTListItemEntrance(index: 0, child: _siteCard(s)),
          ),
      ],
    );
  }

  int get _connected =>
      _statuses.where((s) => s.state == SiteConnectivityState.connected).length;
  int get _disconnected => _statuses
      .where((s) => s.state == SiteConnectivityState.disconnected)
      .length;

  Widget _summary() {
    return GlassCard(
      padding: const EdgeInsets.all(14),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          const Text(
            '适配器健康来自最近一次站点连通性检测；连续失败通常意味着 Cookie '
            '失效或站点改版。',
            style: TextStyle(fontSize: 13, height: 1.5),
          ),
          const SizedBox(height: 12),
          Wrap(
            spacing: 20,
            runSpacing: 8,
            children: [
              _metric('已配置站点', '${_statuses.length}'),
              _metric('连接正常', '$_connected', color: const Color(0xFF15803D)),
              if (_disconnected > 0)
                _metric('连接失败', '$_disconnected', color: PTColors.danger),
            ],
          ),
        ],
      ),
    );
  }

  Widget _metric(String label, String value, {Color? color}) {
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Text(label, style: TextStyle(color: context.dimText, fontSize: 12)),
        const SizedBox(height: 2),
        Text(
          value,
          style: TextStyle(
            fontSize: 20,
            fontWeight: FontWeight.w700,
            color: color,
          ),
        ),
      ],
    );
  }

  Widget _diagCard() {
    final readError = _diag.readError;
    final items = _diag.items;
    // 读不到 ≠ 没问题：必须说出来，否则排障会以为「一切正常」。
    final String head;
    if (readError.isNotEmpty) {
      head = '站点定义诊断读取失败：$readError';
    } else if (items.isEmpty) {
      head = '站点定义诊断：没有发现未生效的配置';
    } else {
      head = '站点定义有 ${items.length} 条配置没有生效'
          '（连通性正常也可能抓空）：';
    }
    return GlassCard(
      padding: const EdgeInsets.all(14),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Text(
            head,
            style: TextStyle(
              fontSize: 13,
              height: 1.5,
              color: readError.isNotEmpty ? PTColors.danger : null,
            ),
          ),
          if (items.isNotEmpty) const SizedBox(height: 8),
          for (final d in items)
            Padding(
              padding: const EdgeInsets.only(top: 6),
              child: Row(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  const Icon(Icons.info_outline, size: 16),
                  const SizedBox(width: 6),
                  Expanded(
                    child: Text(
                      [
                        if (d.target.isNotEmpty) d.target,
                        if (d.kind.isNotEmpty) d.kind,
                        if (d.detail.isNotEmpty) d.detail,
                      ].join(' · '),
                      style: const TextStyle(fontSize: 12, height: 1.5),
                    ),
                  ),
                ],
              ),
            ),
        ],
      ),
    );
  }

  Widget _siteCard(SiteConnectivityStatus s) {
    final (label, color) = switch (s.state) {
      SiteConnectivityState.connected => ('正常', const Color(0xFF15803D)),
      SiteConnectivityState.disabled => ('停用', const Color(0xFF6B7280)),
      SiteConnectivityState.disconnected => ('失败', PTColors.danger),
    };
    return GlassCard(
      padding: const EdgeInsets.all(14),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Row(
            children: [
              Expanded(
                child: Text(
                  s.siteName,
                  maxLines: 1,
                  overflow: TextOverflow.ellipsis,
                  style: const TextStyle(
                    fontWeight: FontWeight.w600,
                    fontSize: 15,
                  ),
                ),
              ),
              Container(
                padding: const EdgeInsets.symmetric(
                  horizontal: 8,
                  vertical: 2,
                ),
                decoration: BoxDecoration(
                  color: color.withValues(alpha: 0.14),
                  borderRadius: BorderRadius.circular(999),
                ),
                child: Text(
                  label,
                  style: TextStyle(color: color, fontSize: 12),
                ),
              ),
            ],
          ),
          if (s.error.isNotEmpty)
            Padding(
              padding: const EdgeInsets.only(top: 6),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Text(
                    _advice(s.error),
                    style: const TextStyle(fontSize: 12, height: 1.5),
                  ),
                  // 原始错误留给需要排查的人：正文说人话，细节收进次要行，
                  // 否则英文串会挤满卡片且用户读不懂。
                  Text(
                    s.error,
                    style: TextStyle(
                      fontSize: 11,
                      height: 1.4,
                      color: context.dimText,
                    ),
                  ),
                ],
              ),
            ),
        ],
      ),
    );
  }

  /// 把原始错误翻译成「下一步做什么」：只把错误码丢给用户等于没说。
  String _advice(String error) {
    final e = error.toLowerCase();
    if (e.contains('cookie') || e.contains('unauthor') || e.contains('401')) {
      return '疑似 Cookie 失效：重新导入 Cookie，或检查浏览器扩展同步';
    }
    if (e.contains('selector') || e.contains('parse') || e.contains('404')) {
      return '疑似站点改版选择器失配：到站点详情校准或反馈定义维护者';
    }
    if (e.contains('no such host') ||
        e.contains('lookup') ||
        e.contains('resolve') ||
        e.contains('unreachable')) {
      // 域名解析不了是最常见的一类：多半是域名写错/站点换域名/DNS 被拦，
      // 不是「服务器挂了」，给出的下一步也不同。
      return '域名解析失败：确认站点域名是否变更，或检查 DNS / 代理设置';
    }
    if (e.contains('timeout') ||
        e.contains('refused') ||
        e.contains('dial') ||
        e.contains('network')) {
      return '网络/连接问题：检查站点可达性与代理配置';
    }
    return '检测失败，请查看下方技术细节';
  }
}
