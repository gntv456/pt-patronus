// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

// TransferPage 的两个底部面板（整理设置 / 手动整理）。
// 从 transfer_page.dart 拆出以满足单文件 400 行门禁，行为不变。
part of 'package:ptpatronus/features/transfer/transfer_page.dart';

extension on _TransferPageState {
  // —— 配置 ——
  void _openConfig() async {
    final TransferConfig cfg;
    try {
      cfg = await _api.getConfig();
    } catch (_) {
      _toast('加载配置失败');
      return;
    }
    if (!mounted) return;
    final catsCtrl = TextEditingController(text: cfg.categories.join(','));
    final skipCtrl = TextEditingController(text: cfg.skipTags.join(','));
    final movieDirCtrl = TextEditingController(text: cfg.movieDir);
    final tvDirCtrl = TextEditingController(text: cfg.tvDir);
    final saved = await showModalBottomSheet<bool>(
      context: context,
      isScrollControlled: true,
      builder: (ctx) => StatefulBuilder(
        builder: (ctx, setS) {
          return SafeArea(
            child: Padding(
              padding: EdgeInsets.fromLTRB(
                16,
                12,
                16,
                16 + MediaQuery.of(ctx).viewInsets.bottom,
              ),
              child: SingleChildScrollView(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.stretch,
                  children: [
                    const Text(
                      '整理设置',
                      style: TextStyle(
                        fontSize: 16,
                        fontWeight: FontWeight.w700,
                      ),
                    ),
                    const SizedBox(height: 12),
                    SwitchListTile(
                      value: cfg.enabled,
                      onChanged: (v) => setS(() => cfg.enabled = v),
                      title: const Text('启用整理'),
                    ),
                    SwitchListTile(
                      value: cfg.refreshLibrary,
                      onChanged: (v) => setS(() => cfg.refreshLibrary = v),
                      title: const Text('整理后扫库'),
                    ),
                    SwitchListTile(
                      value: cfg.typeFolder,
                      onChanged: (v) => setS(() => cfg.typeFolder = v),
                      title: const Text('库下加 movie/tv 子目录'),
                    ),
                    SwitchListTile(
                      value: cfg.overwriteFiles,
                      onChanged: (v) => setS(() => cfg.overwriteFiles = v),
                      title: const Text('覆盖已存在文件'),
                    ),
                    const SizedBox(height: 4),
                    _drop('整理模式', cfg.mode, const {
                      'link': '硬链接（保种，推荐）',
                      'softlink': '软链接',
                      'move': '移动（断种）',
                      'copy': '复制',
                    }, (v) => setS(() => cfg.mode = v ?? 'link')),
                    const SizedBox(height: 8),
                    _drop(
                      '刮削策略',
                      cfg.scrape,
                      const {
                        'missing_only': '仅缺失时写',
                        'overwrite': '覆盖',
                        'skip': '不刮削',
                      },
                      (v) => setS(() => cfg.scrape = v ?? 'missing_only'),
                    ),
                    const SizedBox(height: 8),
                    TextField(
                      controller: movieDirCtrl,
                      decoration: const InputDecoration(
                        labelText: '电影库目录',
                        isDense: true,
                      ),
                    ),
                    const SizedBox(height: 8),
                    TextField(
                      controller: tvDirCtrl,
                      decoration: const InputDecoration(
                        labelText: '剧集库目录',
                        isDense: true,
                      ),
                    ),
                    const SizedBox(height: 8),
                    TextField(
                      controller: catsCtrl,
                      decoration: const InputDecoration(
                        labelText: '整理分类（逗号分隔）',
                        isDense: true,
                      ),
                    ),
                    const SizedBox(height: 8),
                    TextField(
                      controller: skipCtrl,
                      decoration: const InputDecoration(
                        labelText: '跳过标签（逗号分隔）',
                        isDense: true,
                      ),
                    ),
                    const SizedBox(height: 16),
                    FilledButton(
                      onPressed: () async {
                        cfg.movieDir = movieDirCtrl.text.trim();
                        cfg.tvDir = tvDirCtrl.text.trim();
                        cfg.categories = catsCtrl.text
                            .split(',')
                            .map((s) => s.trim())
                            .where((s) => s.isNotEmpty)
                            .toList();
                        cfg.skipTags = skipCtrl.text
                            .split(',')
                            .map((s) => s.trim())
                            .where((s) => s.isNotEmpty)
                            .toList();
                        try {
                          await _api.setConfig(cfg);
                          if (ctx.mounted) Navigator.pop(ctx, true);
                        } catch (_) {
                          _toast('保存失败');
                        }
                      },
                      child: const Text('保存'),
                    ),
                  ],
                ),
              ),
            ),
          );
        },
      ),
    );
    catsCtrl.dispose();
    skipCtrl.dispose();
    movieDirCtrl.dispose();
    tvDirCtrl.dispose();
    if (saved == true) _toast('配置已保存');
  }

  // —— 手动整理：选下载器 → 选种子 ——
  void _openOrganize() async {
    List<Downloader> dls;
    try {
      dls = await _dlApi.list();
    } catch (_) {
      _toast('加载下载器失败');
      return;
    }
    if (!mounted) return;
    if (dls.isEmpty) {
      _toast('无下载器');
      return;
    }
    int selDl = dls.first.id;
    List<Torrent> torrents = [];
    bool loadingT = true;
    String selHash = '';

    Future<void> loadT(setS) async {
      setS(() => loadingT = true);
      try {
        torrents = await _dlApi.torrents(selDl);
      } catch (e) {
        torrents = [];
        // 以前是 catch (_) 直接留空表：下载器挂了 / Cookie 失效看起来像「这个下载器没种子」。
        if (mounted) _toast('读取种子失败：$e');
      }
      if (mounted) setS(() => loadingT = false);
    }

    await showModalBottomSheet(
      context: context,
      isScrollControlled: true,
      builder: (ctx) => StatefulBuilder(
        builder: (ctx, setS) {
          if (loadingT && torrents.isEmpty) loadT(setS);
          return SafeArea(
            child: Padding(
              padding: const EdgeInsets.fromLTRB(16, 12, 16, 16),
              child: Column(
                mainAxisSize: MainAxisSize.min,
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  const Text(
                    '手动整理',
                    style: TextStyle(fontSize: 16, fontWeight: FontWeight.w700),
                  ),
                  const SizedBox(height: 8),
                  DropdownButton<int>(
                    value: selDl,
                    isExpanded: true,
                    items: dls
                        .map(
                          (d) => DropdownMenuItem(
                            value: d.id,
                            child: Text(d.name),
                          ),
                        )
                        .toList(),
                    onChanged: (v) {
                      if (v != null) {
                        selDl = v;
                        torrents = [];
                        setS(() {});
                        loadT(setS);
                      }
                    },
                  ),
                  const SizedBox(height: 8),
                  SizedBox(
                    height: 320,
                    child: loadingT
                        ? const PTLoadingView()
                        : torrents.isEmpty
                        ? const Center(child: Text('无种子'))
                        : ListView.builder(
                            itemCount: torrents.length,
                            itemBuilder: (_, i) {
                              final t = torrents[i];
                              final selected = t.hash == selHash;
                              return ListTile(
                                dense: true,
                                leading: Icon(
                                  selected
                                      ? Icons.check_circle
                                      : Icons.radio_button_unchecked,
                                  size: 20,
                                  color: selected ? PTColors.success : null,
                                ),
                                title: Text(
                                  t.name,
                                  maxLines: 1,
                                  overflow: TextOverflow.ellipsis,
                                  style: const TextStyle(fontSize: 13),
                                ),
                                subtitle: Text(
                                  '${t.category} · ${t.state}',
                                  style: const TextStyle(fontSize: 11),
                                ),
                                selected: selected,
                                onTap: () => setS(() => selHash = t.hash),
                              );
                            },
                          ),
                  ),
                  FilledButton(
                    onPressed: selHash.isEmpty
                        ? null
                        : () async {
                            try {
                              final r = await _api.organize(selDl, selHash);
                              final ok = r?['Success'] == true;
                              final files =
                                  (r?['Files'] as List?)?.length ?? 0;
                              _toast(
                                ok
                                    ? '整理完成：$files 文件'
                                    : '未成功：${r?['ErrMsg'] ?? '未知'}',
                              );
                              if (ctx.mounted) Navigator.pop(ctx);
                              _load();
                            } catch (_) {
                              _toast('整理失败');
                            }
                          },
                    child: const Text('整理'),
                  ),
                ],
              ),
            ),
          );
        },
      ),
    );
  }
}
