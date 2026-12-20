// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

import 'package:flutter/material.dart';
import 'package:ptpatronus/api/monitor.dart';
import 'package:ptpatronus/api/system.dart';
import 'package:ptpatronus/core/api_client.dart';
import 'package:ptpatronus/core/err_text.dart';
import 'package:ptpatronus/theme/glass.dart';
import 'package:ptpatronus/widgets/adaptive.dart';
import 'package:ptpatronus/widgets/pt_motion.dart';
import 'package:ptpatronus/widgets/pt_page_scaffold.dart';

/// 运维页（对齐 Web OpsCenter.vue 的只读部分）：
/// 本机资源快照（CPU / 内存 / 磁盘 / 负载）+ 监控告警列表。
///
/// 不做 Web 端的 Docker / 数据库 / SSH / 磁盘分区等写操作：这些在手机上误触代价太大，
/// 且都需要管理员权限与远程主机上下文。移动端只负责「看得见、能判断要不要去 Web 处理」。
class OpsPage extends StatefulWidget {
  const OpsPage({super.key, this.loadMetrics, this.loadAlerts});

  /// 取数注入缝：测试可塞假的，用来证「读失败必须在界面上说清楚」。
  final Future<SystemMetrics> Function()? loadMetrics;
  final Future<List<MonitorAlert>> Function()? loadAlerts;

  @override
  State<OpsPage> createState() => _OpsPageState();
}

class _OpsPageState extends State<OpsPage> {
  SystemMetrics? _metrics;
  List<MonitorAlert> _alerts = [];
  bool _loading = true;
  String? _error;
  String _alertError = '';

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
      final metrics = await (widget.loadMetrics ?? SystemApi.metrics)();
      var alerts = <MonitorAlert>[];
      var alertError = '';
      try {
        alerts = await (widget.loadAlerts ?? MonitorApi().alerts)();
      } catch (e) {
        // 告警读不到不该让整页失败：指标照常显示，但必须说明告警没读到。
        alertError = errTextOf(e) ?? '告警读取失败';
      }
      if (!mounted) return;
      setState(() {
        _metrics = metrics;
        _alerts = alerts;
        _alertError = alertError;
      });
    } catch (e) {
      if (!mounted) return;
      setState(() => _error = errTextOf(e) ?? '加载失败，请检查网络');
    } finally {
      if (mounted) setState(() => _loading = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    return PTPageScaffold(
      title: '运维',
      actions: [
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
    if (!ApiClient().isAdmin) {
      return const PTEmptyState(
        icon: Icons.lock_outline,
        text: '仅管理员可访问',
        description: '运维数据涉及服务器状态，请用管理员账号登录',
      );
    }
    if (_loading) return const PTLoadingView();
    final err = _error;
    if (err != null) return PTEmptyState(text: err, onRetry: _load);
    final m = _metrics;
    if (m == null) return PTEmptyState(text: '暂无数据', onRetry: _load);
    return ListView(
      padding: const EdgeInsets.all(12),
      children: [
        PTListItemEntrance(index: 0, child: _metricsCard(m)),
        const SizedBox(height: 10),
        PTListItemEntrance(index: 1, child: _disksCard(m)),
        const SizedBox(height: 10),
        PTListItemEntrance(index: 2, child: _alertsCard()),
      ],
    );
  }

  Widget _metricsCard(SystemMetrics m) {
    return GlassCard(
      padding: const EdgeInsets.all(14),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          _cardTitle('本机资源'),
          const SizedBox(height: 10),
          Wrap(
            spacing: 20,
            runSpacing: 10,
            children: [
              _metric('CPU', '${m.cpuUsage.toStringAsFixed(0)}%'),
              _metric('内存', '${m.memUsage.toStringAsFixed(0)}%'),
              _metric('负载', m.load1.toStringAsFixed(2)),
              _metric('核心', '${m.cpuCores}'),
            ],
          ),
          const SizedBox(height: 10),
          LinearProgressIndicator(
            value: (m.cpuUsage / 100).clamp(0.0, 1.0),
            minHeight: 6,
            borderRadius: BorderRadius.circular(999),
          ),
          const SizedBox(height: 8),
          Text(
            '内存 ${_bytes(m.memUsed)} / ${_bytes(m.memTotal)}'
            '${m.hostname.isEmpty ? '' : ' · ${m.hostname}'}',
            style: TextStyle(color: context.dimText, fontSize: 12),
          ),
        ],
      ),
    );
  }

  Widget _disksCard(SystemMetrics m) {
    return GlassCard(
      padding: const EdgeInsets.all(14),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          _cardTitle('磁盘'),
          if (m.disks.isEmpty)
            Padding(
              padding: const EdgeInsets.only(top: 8),
              child: Text(
                '没有磁盘数据（后端未返回）',
                style: TextStyle(color: context.dimText, fontSize: 12),
              ),
            ),
          for (final d in m.disks)
            Padding(
              padding: const EdgeInsets.only(top: 10),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Row(
                    children: [
                      Expanded(
                        child: Text(
                          d.device,
                          maxLines: 1,
                          overflow: TextOverflow.ellipsis,
                          style: const TextStyle(
                            fontSize: 13,
                            fontWeight: FontWeight.w600,
                          ),
                        ),
                      ),
                      Text(
                        '${d.usage.toStringAsFixed(0)}%',
                        style: TextStyle(
                          fontSize: 12,
                          color: d.usage >= 90
                              ? PTColors.danger
                              : context.dimText,
                        ),
                      ),
                    ],
                  ),
                  const SizedBox(height: 4),
                  LinearProgressIndicator(
                    value: (d.usage / 100).clamp(0.0, 1.0),
                    minHeight: 6,
                    borderRadius: BorderRadius.circular(999),
                  ),
                  const SizedBox(height: 4),
                  Text(
                    '${_bytes(d.used)} / ${_bytes(d.total)}',
                    style: TextStyle(color: context.dimText, fontSize: 11),
                  ),
                ],
              ),
            ),
        ],
      ),
    );
  }

  Widget _alertsCard() {
    return GlassCard(
      padding: const EdgeInsets.all(14),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          _cardTitle('监控告警'),
          if (_alertError.isNotEmpty)
            Padding(
              padding: const EdgeInsets.only(top: 8),
              child: Text(
                _alertError,
                style: const TextStyle(color: PTColors.danger, fontSize: 12),
              ),
            )
          else if (_alerts.isEmpty)
            Padding(
              padding: const EdgeInsets.only(top: 8),
              child: Text(
                '暂无告警',
                style: TextStyle(color: context.dimText, fontSize: 12),
              ),
            )
          else
            for (final a in _alerts)
              Padding(
                padding: const EdgeInsets.only(top: 8),
                child: Row(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Icon(
                      a.resolvedAt == null
                          ? Icons.error_outline
                          : Icons.check_circle_outline,
                      size: 16,
                      color: _levelColor(a.level),
                    ),
                    const SizedBox(width: 6),
                    Expanded(
                      child: Text(
                        [
                          if (a.message.isNotEmpty) a.message,
                          if (a.metric.isNotEmpty) a.metric,
                          if (a.createdAt.isNotEmpty) a.createdAt,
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

  Widget _cardTitle(String text) => Text(
    text,
    style: const TextStyle(fontSize: 15, fontWeight: FontWeight.w600),
  );

  Widget _metric(String label, String value) {
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Text(label, style: TextStyle(color: context.dimText, fontSize: 12)),
        const SizedBox(height: 2),
        Text(
          value,
          style: const TextStyle(fontSize: 20, fontWeight: FontWeight.w700),
        ),
      ],
    );
  }

  Color _levelColor(String level) => switch (level) {
    'danger' => PTColors.danger,
    'warning' => const Color(0xFFD97706),
    _ => const Color(0xFF15803D),
  };

  /// 字节 → 人类可读（1024 进制，对齐后端 humanBytes 口径）。
  String _bytes(int n) {
    if (n <= 0) return '0 B';
    const units = ['B', 'KB', 'MB', 'GB', 'TB', 'PB'];
    var v = n.toDouble();
    var i = 0;
    while (v >= 1024 && i < units.length - 1) {
      v /= 1024;
      i++;
    }
    return '${v.toStringAsFixed(i == 0 ? 0 : 1)} ${units[i]}';
  }
}
