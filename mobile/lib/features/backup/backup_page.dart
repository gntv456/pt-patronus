// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

import 'dart:convert';

import 'package:ptpatronus/core/platform/file_picker.dart';
import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:ptpatronus/api/backup.dart';
import 'package:ptpatronus/core/api_client.dart';
import 'package:ptpatronus/features/backup/backup_notice.dart';
import 'package:ptpatronus/theme/glass.dart';
import 'package:ptpatronus/widgets/pt_page_scaffold.dart';
import 'package:share_plus/share_plus.dart';

/// 备份页：导出 / 导入（PTPatronus 格式）/ 导入外部格式站点。对齐 Web Backup.vue。
class BackupPage extends StatefulWidget {
  const BackupPage({super.key});
  @override
  State<BackupPage> createState() => _BackupPageState();
}

class _BackupPageState extends State<BackupPage> {
  final _api = BackupApi();
  bool _busy = false;

  void _toast(String m) {
    if (!mounted) return;
    ScaffoldMessenger.of(context).showSnackBar(SnackBar(content: Text(m)));
  }

  Future<void> _export() async {
    setState(() => _busy = true);
    try {
      final bytes = await _api.export();
      await Share.shareXFiles([
        XFile.fromData(
          bytes,
          mimeType: 'application/json',
          name: 'ptpatronus-backup.json',
        ),
      ]);
      _toast('已导出');
    } on MissingPluginException {
      _toast('当前平台不支持分享/保存，请用 Web 端导出');
    } catch (e) {
      _toast(e.toString().replaceFirst('Exception: ', ''));
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  Future<void> _import(bool moviepilot) async {
    setState(() => _busy = true);
    try {
      final result = await appFilePicker.pickFiles(
        type: 'custom',
        allowedExtensions: ['json'],
        withData: true,
      );
      if (result == null || result.isEmpty) return;
      final bytes = result.first.bytes;
      if (bytes == null) {
        _toast('无法读取所选文件');
        return;
      }
      final decoded = jsonDecode(utf8.decode(bytes));
      if (moviepilot) {
        if (decoded is! List) {
          _toast('文件应为 MoviePilot 站点 JSON 数组');
          return;
        }
        final r = await _api.importMoviePilot(decoded);
        // MP 路径没有下载器维度，跳过账（缺 name / 重复注册域）必须显示出来（#257）。
        _toast(importOutcomeNotice(r, withDownloaders: false));
      } else {
        if (decoded is! Map) {
          _toast('文件应为 PTPatronus 备份 JSON 对象');
          return;
        }
        final r = await _api.importOwn(decoded as Map<String, dynamic>);
        // 跳过/失败/空备份必须可见：从前这里写死「导入完成」，两份账都后端发了却没人读。
        _toast(importOutcomeNotice(r));
      }
    } on MissingPluginException {
      _toast('选文件不可用，请用 Web 端导入');
    } catch (e) {
      _toast(e.toString().replaceFirst('Exception: ', ''));
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  Future<void> _importPTD() async {
    setState(() => _busy = true);
    try {
      final result = await appFilePicker.pickFiles(
        type: 'custom',
        allowedExtensions: ['ptd'],
        withData: true,
      );
      if (result == null || result.isEmpty) return;
      final file = result.first;
      final bytes = file.bytes;
      if (bytes == null) {
        _toast('无法读取所选文件');
        return;
      }
      final r = await _api.importPTD(bytes, file.name);
      // .ptd 包里没 URL 的条目、以及与现有站点重复的，都记在跳过账上（#257）。
      _toast(importOutcomeNotice(r, withDownloaders: false));
    } on MissingPluginException {
      _toast('选文件不可用，请用 Web 端导入');
    } catch (e) {
      _toast(e.toString().replaceFirst('Exception: ', ''));
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  Widget _actionCard({
    required IconData icon,
    required String title,
    required String desc,
    required String buttonLabel,
    required VoidCallback onTap,
  }) => Padding(
    padding: const EdgeInsets.only(bottom: 14),
    child: GlassCard(
      padding: const EdgeInsets.fromLTRB(18, 16, 18, 16),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Row(
            children: [
              Icon(icon, size: 22),
              const SizedBox(width: 8),
              Expanded(
                child: Text(
                  title,
                  style: const TextStyle(
                    fontSize: 16,
                    fontWeight: FontWeight.w600,
                  ),
                ),
              ),
            ],
          ),
          const SizedBox(height: 6),
          Text(desc, style: TextStyle(color: context.dimText, fontSize: 13)),
          const SizedBox(height: 14),
          Align(
            alignment: Alignment.centerRight,
            child: FilledButton(
              onPressed: _busy ? null : onTap,
              child: Text(buttonLabel),
            ),
          ),
        ],
      ),
    ),
  );

  @override
  Widget build(BuildContext context) {
    return PTPageScaffold(
      title: '备份',
      body: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          if (_busy) const LinearProgressIndicator(minHeight: 2),
          Expanded(
            child: ListView(
              padding: const EdgeInsets.all(16),
              children: [
                _actionCard(
                  icon: Icons.download_outlined,
                  title: '导出配置',
                  desc: '导出全部站点与下载器配置（含明文密钥，请妥善保管）为 JSON 文件。',
                  buttonLabel: '导出',
                  onTap: _export,
                ),
                if (ApiClient().isAdmin) ...[
                  _actionCard(
                    icon: Icons.upload_file,
                    title: '导入（PTPatronus 格式）',
                    desc: '从 PTPatronus 备份 JSON 恢复站点与下载器。重复项自动跳过。',
                    buttonLabel: '选择文件',
                    onTap: () => _import(false),
                  ),
                  _actionCard(
                    icon: Icons.movie_outlined,
                    title: '从 MoviePilot 导入站点',
                    desc: '导入 MoviePilot 站点 JSON 数组，自动创建为 NexusPHP 站点。',
                    buttonLabel: '选择文件',
                    onTap: () => _import(true),
                  ),
                  _actionCard(
                    icon: Icons.extension_outlined,
                    title: '从 PT-Depiler (.ptd) 导入站点',
                    desc:
                        '导入 PT-Depiler 浏览器扩展导出的 .ptd 备份，自动恢复站点 URL/Cookie/Passkey/账号。加密备份需先导出未加密版本。',
                    buttonLabel: '选择文件',
                    onTap: _importPTD,
                  ),
                ],
              ],
            ),
          ),
        ],
      ),
    );
  }
}
