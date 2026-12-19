// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

import 'package:flutter/material.dart';
import 'package:ptpatronus/api/message.dart';
import 'package:ptpatronus/theme/glass.dart';
import 'package:ptpatronus/widgets/adaptive.dart';
import 'package:ptpatronus/widgets/pt_motion.dart';
import 'package:ptpatronus/widgets/pt_filter_sheet.dart';
import 'package:ptpatronus/widgets/pt_page_scaffold.dart';
import 'package:ptpatronus/core/err_text.dart';

class MessagesPage extends StatefulWidget {
  const MessagesPage({super.key});
  @override
  State<MessagesPage> createState() => _MessagesPageState();
}

class _MessagesPageState extends State<MessagesPage> {
  final _api = MessageApi();
  Mailbox _mailbox = Mailbox.inbox;
  List<MessageResult> _results = [];
  bool _loading = true;
  String? _error;
  List<int> _selectedSiteIds = []; // 站点多选筛选，空=全部

  List<MessageResult> get _filteredResults => _selectedSiteIds.isEmpty
      ? _results
      : _results.where((r) => _selectedSiteIds.contains(r.siteId)).toList();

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
      _results = await _api.all(_mailbox);
    } catch (e) {
      _error = errTextOf(e) ?? '加载失败，请检查网络';
    } finally {
      if (mounted) setState(() => _loading = false);
    }
  }

  void _switchMailbox(Mailbox m) {
    _mailbox = m;
    _load();
  }

  Future<void> _openDetail(Message msg) async {
    String content = msg.content;
    try {
      if (msg.url.isNotEmpty) content = await _api.content(msg.siteId, msg.url);
      if (!msg.isRead && msg.adminActions?.itemId.isNotEmpty == true) {
        // 标已读的成败要回到界面：站点常回 HTTP 200 却 failed:1（或明确不支持远程标记），
        // 旧写法把这两种都吞成「什么都没发生」，红点原地不动且 rejection 无人处理。
        _api.markRead(msg.siteId, [msg.adminActions!.itemId]).then((r) {
          if (!mounted) return;
          final failed = (r['failed'] as num?)?.toInt() ?? 0;
          final success = (r['success'] as num?)?.toInt() ?? 0;
          if (failed > 0 || success < 1) {
            final errs = r['errors'];
            final why = errs is List && errs.isNotEmpty ? '${errs.first}' : '标记已读失败';
            ScaffoldMessenger.of(context).showSnackBar(SnackBar(content: Text(why)));
            return;
          }
          _load(); // 守卫：避免 dispose 后 setState（审计 P1）
        }).catchError((Object e) {
          if (!mounted) return;
          ScaffoldMessenger.of(context)
              .showSnackBar(SnackBar(content: Text('标记已读失败：${_friendlyError('$e')}')));
        });
      }
    } catch (e) {
      content = '加载失败：${_friendlyError('$e')}';
    }
    if (!mounted) return;
    await showAdaptiveSheet(
      context,
      title: msg.title,
      wideWidth: 720,
      builder: (_) => _detailContent(msg, content),
    );
  }

  Widget _detailContent(Message msg, String content) {
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Text(
          '${msg.sender} · ${msg.date} · ${msg.siteName}',
          style: TextStyle(color: context.dimText, fontSize: 13),
        ),
        const SizedBox(height: 12),
        SelectableText(
          content.isNotEmpty ? content : '（无正文）',
          style: const TextStyle(fontSize: 14, height: 1.6),
        ),
        const SizedBox(height: 16),
        Row(
          children: [
            Expanded(
              child: OutlinedButton.icon(
                onPressed: () => _reply(msg),
                icon: const Icon(Icons.reply),
                label: const Text('回复'),
              ),
            ),
            const SizedBox(width: 10),
            Expanded(
              child: OutlinedButton.icon(
                onPressed: () => _delete(msg),
                icon: Icon(Icons.delete_outline, color: PTColors.danger),
                label: Text('删除', style: TextStyle(color: PTColors.danger)),
              ),
            ),
          ],
        ),
      ],
    );
  }

  Future<void> _reply(Message msg) async {
    Navigator.pop(context);
    final text = await _inputDialog('回复消息');
    if (text == null || text.isEmpty) return;
    try {
      final r = await _api.reply(msg.siteId, msg.url, text);
      if (mounted) {
        ScaffoldMessenger.of(context).showSnackBar(
          SnackBar(content: Text(r['message'] as String? ?? '已发送')),
        );
      }
    } catch (e) {
      if (mounted) {
        ScaffoldMessenger.of(
          context,
        ).showSnackBar(SnackBar(content: Text(_friendlyError('$e'))));
      }
    }
  }

  Future<void> _delete(Message msg) async {
    final ok = await showDialog<bool>(
      context: context,
      builder: (_) => AlertDialog(
        title: const Text('删除消息'),
        content: const Text('确定删除该消息？'),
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
    if (!mounted) return;
    Navigator.pop(context);
    try {
      await _api.remove(
        msg.siteId,
        msg.adminActions?.deleteUrl.isNotEmpty == true
            ? msg.adminActions!.deleteUrl
            : msg.url,
      );
      if (mounted) {
        ScaffoldMessenger.of(
          context,
        ).showSnackBar(const SnackBar(content: Text('已删除')));
      }
      _load();
    } catch (e) {
      if (mounted) {
        ScaffoldMessenger.of(
          context,
        ).showSnackBar(SnackBar(content: Text(_friendlyError('$e'))));
      }
    }
  }

  Future<String?> _inputDialog(String title) async {
    final ctrl = TextEditingController();
    // H4（HIG `alerts.md`）：带输入框的表单不放进 AlertDialog，
    // 窄屏走底部 sheet / 宽屏走对话框，两种形态共用同一套表单内容。
    final result = await showAdaptiveSheet<String>(
      context,
      title: title,
      builder: (ctx) => Column(
        mainAxisSize: MainAxisSize.min,
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          TextField(
            controller: ctrl,
            maxLines: 6,
            decoration: const InputDecoration(border: OutlineInputBorder()),
          ),
          const SizedBox(height: 12),
          Row(
            mainAxisAlignment: MainAxisAlignment.end,
            children: [
              TextButton(
                onPressed: () => Navigator.pop(ctx),
                child: const Text('取消'),
              ),
              const SizedBox(width: 8),
              FilledButton(
                onPressed: () => Navigator.pop(ctx, ctrl.text),
                child: const Text('发送'),
              ),
            ],
          ),
        ],
      ),
    );
    ctrl.dispose();
    return result;
  }

  @override
  Widget build(BuildContext context) {
    return PTPageScaffold(
      title: '消息',
      actions: [
        PTBarAction(
          icon: Icons.refresh,
          label: '刷新',
          loading: _loading,
          onPressed: _loading ? null : _load,
        ),
      ],
      filterDimensions: _filterDimensions(),
      siteFilter: PTSiteFilterConfig(
        selected: _selectedSiteIds,
        onChanged: (v) => setState(() => _selectedSiteIds = v),
        options: _results
            .map((r) => PTFilterOption<Object?>(value: r.siteId, label: r.siteName))
            .toList(),
      ),
      body: RefreshIndicator(
        onRefresh: _load,
        child: _loading
            ? const PTLoadingView()
            : _error != null
            ? PTEmptyState(text: _error!, onRetry: _load)
            : _results.isEmpty
            ? PTEmptyState(icon: Icons.mail_outline, text: '暂无消息')
            : ListView(
                padding: const EdgeInsets.all(12),
                children: _filteredResults
                  .asMap()
                  .entries
                  .map(
                    (e) => PTListItemEntrance(
                      index: e.key,
                      child: _group(e.value),
                    ),
                  )
                  .toList(),
              ),
      ),
    );
  }

  // 邮箱维度（原 PTChipBar 主导航 tab，标 structural 不计入激活徽标），收进通用筛选按钮。
  // 站点筛选单独成按钮（siteFilter）。邮箱切换触发 _load 重新拉该邮箱数据。
  List<PTFilterDimension> _filterDimensions() {
    const mailboxes = [
      (Mailbox.inbox, '收件箱'),
      (Mailbox.system, '系统'),
      (Mailbox.sent, '发件箱'),
      (Mailbox.cheater, '作弊者'),
      (Mailbox.reports, '举报信箱'),
      (Mailbox.staff, '管理组信箱'),
    ];
    return [
      PTFilterDimension.choice(
        label: '邮箱',
        selected: _mailbox,
        isDefault: false,
        isStructural: true,
        onChanged: (v) => _switchMailbox(v as Mailbox),
        options: [
          for (final m in mailboxes)
            PTFilterOption<Object?>(value: m.$1, label: m.$2),
        ],
      ),
    ];
  }

  Widget _group(MessageResult r) {
    return GlassCard(
      padding: const EdgeInsets.all(12),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Row(
            children: [
              Text(
                r.siteName,
                style: const TextStyle(fontWeight: FontWeight.w600),
              ),
              const SizedBox(width: 8),
              if (r.error.isNotEmpty)
                Expanded(
                  child: Text(
                    _friendlyError(r.error),
                    maxLines: 2,
                    overflow: TextOverflow.ellipsis,
                    style: const TextStyle(
                      color: PTColors.danger,
                      fontSize: 12,
                    ),
                  ),
                )
              else if (r.messages.isEmpty)
                Text(
                  '无消息',
                  style: TextStyle(color: context.dimText, fontSize: 12),
                ),
            ],
          ),
          ...r.messages.map(
            (m) => ListTile(
              dense: true,
              contentPadding: EdgeInsets.zero,
              leading: m.isRead
                  ? null
                  : CircleAvatar(radius: 4, backgroundColor: PTColors.primary),
              title: Text(
                m.title,
                style: TextStyle(
                  fontWeight: m.isRead ? FontWeight.w400 : FontWeight.w600,
                ),
              ),
              subtitle: Text(
                '${m.sender} · ${m.date}',
                style: const TextStyle(fontSize: 12),
              ),
              onTap: () => _openDetail(m),
            ),
          ),
        ],
      ),
    );
  }
}

/// 站点原始错误 → 中文友好提示（对齐 Web Messages.vue 的 friendlyError）。原文不可读时降级返回原串。
String _friendlyError(String e) {
  final l = e.toLowerCase();
  if (l.contains('context deadline exceeded') ||
      l.contains('timeout') ||
      l.contains('deadline')) {
    return '站点超时（可能未登录或 Cookie 失效）';
  }
  if (l.contains('no such host') || l.contains('dns')) return '无法解析站点域名';
  if (l.contains('403') || l.contains('forbidden')) return '站点拒绝访问（可能未登录）';
  if (l.contains('cookie')) return 'Cookie 失效，请重新登录站点';
  if (l.contains('eof') ||
      l.contains('connection reset') ||
      l.contains('connection refused')) {
    return '站点连接异常';
  }
  return e;
}
