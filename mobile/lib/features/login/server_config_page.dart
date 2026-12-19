// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

import 'package:flutter/material.dart';
import 'package:http/http.dart' as http;
import 'package:ptpatronus/core/api_client.dart';
import 'package:ptpatronus/core/config.dart';
import 'package:ptpatronus/core/log.dart';
import 'package:ptpatronus/main.dart';
import 'package:ptpatronus/theme/glass.dart';

/// 服务器配置页：填后端地址 → 测试连接 → 保存。
/// 分发场景必需——每个用户/部署的后端地址不同，不能靠编译期 --dart-define=API_BASE_URL。
/// 首次启动（未配过后端）由此页引导；登录页「切换服务器」也跳到这里。
class ServerConfigPage extends StatefulWidget {
  const ServerConfigPage({super.key});
  @override
  State<ServerConfigPage> createState() => _ServerConfigPageState();
}

class _ServerConfigPageState extends State<ServerConfigPage> {
  final _url = TextEditingController();
  bool _busy = false;
  String? _msg;
  bool _ok = false;
  String? _testedUrl;
  bool _allowInsecure = false;

  /// 翻转「允许公网 HTTP」：先更新 UI 再落盘。
  /// 持久化失败（存储不可用/被系统拒绝）时开关仍要响应，
  /// 否则用户点了没反应，也看不出是存储的问题。
  Future<void> _toggleInsecure() async {
    final v = !_allowInsecure;
    setState(() {
      _allowInsecure = v;
      _ok = false;
      _msg = v ? '已放行公网 http：凭据将明文传输，风险自负' : null;
    });
    await ApiClient().setAllowInsecureHttp(v);
  }

  @override
  void initState() {
    super.initState();
    _url.text = ApiClient().baseUrl;
    _allowInsecure = ApiClient().allowInsecureHttp;
    _url.addListener(_onUrlChanged);
  }

  @override
  void dispose() {
    _url.removeListener(_onUrlChanged);
    _url.dispose();
    super.dispose();
  }

  String _trim(String s) => s.trim().replaceAll(RegExp(r'/+$'), '');

  void _onUrlChanged() {
    final changedAfterTest = _ok && _testedUrl != _trim(_url.text);
    if (!changedAfterTest) return;
    setState(() {
      _ok = false;
      _msg = '地址已修改，请重新测试连接';
    });
  }

  /// 校验后端地址：必须有 scheme+host；http 仅允许私网（公网 http 凭据可被嗅探）。
  /// 勾选「允许公网 http」后跳过私网检查（自负风险）。返回 null=合法，否则返回错误提示。
  String? _validateUrl(String url) {
    final u = Uri.tryParse(url);
    if (u == null ||
        u.host.isEmpty ||
        (u.scheme != 'http' && u.scheme != 'https')) {
      return '请填合法地址（以 http:// 或 https:// 开头）';
    }
    final h = u.host;
    final isPrivate =
        h == 'localhost' ||
        h == '127.0.0.1' ||
        h == '0.0.0.0' ||
        h == '10.0.2.2' || // Android 模拟器→宿主机
        h.startsWith('10.') ||
        h.startsWith('192.168.') ||
        RegExp(r'^172\.(1[6-9]|2\d|3[01])\.').hasMatch(h);
    if (u.scheme == 'http' && !isPrivate && !_allowInsecure) {
      return '公网地址请用 https://，否则登录凭据在共享网络下可被窃听';
    }
    return null;
  }

  Future<void> _test() async {
    final url = _trim(_url.text);
    if (url.isEmpty) {
      setState(() => _msg = '请填后端地址');
      return;
    }
    final verr = _validateUrl(url);
    if (verr != null) {
      setState(() => _msg = '✗ $verr');
      return;
    }
    setState(() {
      _busy = true;
      _msg = '测试中...';
      _ok = false;
    });
    try {
      final r = await http
          .get(Uri.parse('$url/api/v1/system/health'))
          .timeout(const Duration(seconds: 8));
      if (r.statusCode == 200) {
        setState(() {
          _msg = '✓ 连接成功';
          _ok = true;
          _testedUrl = url;
        });
      } else {
        setState(() => _msg = '✗ 后端返回 HTTP ${r.statusCode}');
      }
    } catch (e) {
      // 人话优先：SocketException/ClientException 这类原始异常直接展示会吓退
      // 非技术用户（UX 实测 W10：整段堆栈贴在卡片上）。细节收敛到次要行。
      final detail = e.toString();
      final String friendly;
      const refused = ['Connection refused', 'Connection timed out'];
      const noHost = ['no such host', 'Failed host lookup'];
      bool has(List<String> needles) => needles.any(detail.contains);
      if (has(refused)) {
        friendly = '连不上这台服务器——请确认服务端已启动、地址与端口正确';
      } else if (has(noHost)) {
        friendly = '找不到这个地址——请检查主机名/IP 是否写对';
      } else if (detail.contains('HandshakeException') ||
          detail.contains('certificate')) {
        friendly = 'HTTPS 证书校验失败——自签名证书需在服务端配置受信任证书';
      } else {
        friendly = '连接失败，请检查地址后重试';
      }
      setState(() => _msg = '✗ $friendly\n技术细节：$detail');
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  Future<void> _save() async {
    final url = _trim(_url.text);
    ptLog('[save] enter, url="$url"');
    if (url.isEmpty) {
      setState(() => _msg = '请填后端地址');
      return;
    }
    final verr = _validateUrl(url);
    if (verr != null) {
      setState(() => _msg = '✗ $verr');
      return;
    }
    if (!_ok || _testedUrl != url) {
      setState(() => _msg = '请先测试连接成功，再保存进入');
      return;
    }
    try {
      await ApiClient().setBaseUrl(url);
      ptLog(
        '[save] setBaseUrl OK -> baseUrl=${ApiClient().baseUrl} '
        'hasCustom=${ApiClient().hasCustomBaseUrl}',
      );
      if (!mounted) return;
      // 保存后重算 app home：已配 + 未登录 → LoginPage（reload 走 appRootKey，稳）。
      PTPatronusApp.reload(context);
    } catch (e, st) {
      ptLog('[save] EXCEPTION: $e\n$st');
      // release 下异步回调异常会被静默吞掉 → 显式提示，避免「点了没反应」。
      if (mounted) setState(() => _msg = '✗ 保存失败：$e');
    }
  }

  @override
  Widget build(BuildContext context) {
    final compact = MediaQuery.widthOf(context) < 390;
    final pagePadding = compact ? 16.0 : 24.0;
    final cardPadding = compact ? 18.0 : 24.0;
    return Scaffold(
      body: GlassBackground(
        child: Center(
          child: SingleChildScrollView(
            padding: EdgeInsets.all(pagePadding),
            child: GlassCard(
              padding: EdgeInsets.all(cardPadding),
              child: ConstrainedBox(
                constraints: const BoxConstraints(maxWidth: 380),
                child: Column(
                  mainAxisSize: MainAxisSize.min,
                  crossAxisAlignment: CrossAxisAlignment.stretch,
                  children: [
                    Row(
                      children: [
                        Icon(
                          Icons.shield_outlined,
                          size: 30,
                          color: PTColors.primary,
                        ),
                        SizedBox(width: 10),
                        Text(
                          'PTPatronus',
                          style: TextStyle(
                            fontSize: 22,
                            fontWeight: FontWeight.w700,
                          ),
                        ),
                      ],
                    ),
                    const SizedBox(height: 4),
                    Text(
                      '配置后端服务器地址',
                      style: TextStyle(color: context.dimText),
                    ),
                    const SizedBox(height: 8),
                    Text(
                      '填入你部署的 docker 服务端地址（如 '
                      'http://192.168.1.10:8088 或 https://你的域名），'
                      '客户端通过它连接后端。',
                      style: TextStyle(
                        color: context.dimText,
                        fontSize: 12,
                        height: 1.5,
                      ),
                    ),
                    const SizedBox(height: 20),
                    // 输入框名称交给 Flutter 的 InputDecoration.label：
                    // 它在语义树里以 hint 呈现，TalkBack 会念「后端地址，编辑框，<当前值>」。
                    // 不要在外面再套 Semantics(label:)：uiautomator 只能看到 Android 的
                    // text/content-desc 字段，套壳会得到一个有名字但 text 为空的外层节点，
                    // 真正的可编辑节点仍是无名——等于把问题藏起来而不是修掉。
                    TextField(
                      controller: _url,
                      decoration: const InputDecoration(
                        labelText: '后端地址',
                        hintText: 'http://服务器IP:8088',
                        border: OutlineInputBorder(),
                      ),
                      keyboardType: TextInputType.url,
                      autocorrect: false,
                    ),
                    const SizedBox(height: 12),
                    // 开关与说明文字原本是并列兄弟节点：读屏只念「开关，未选中」，
                    // 用户不知道它控制什么。合并成一个可点区域并给出单一可访问名。
                    Semantics(
                      container: true,
                      toggled: _allowInsecure,
                      label: '允许公网 HTTP（不安全，凭据可被窃听）',
                      child: InkWell(
                        onTap: _toggleInsecure,
                        borderRadius: BorderRadius.circular(8),
                        child: Padding(
                          padding: const EdgeInsets.symmetric(vertical: 4),
                          child: Row(
                            children: [
                              // 纯展示：交互统一由外层 InkWell/语义节点处理。
                              // 否则 Switch 会吞掉落在它身上的点击，导致点左半边有效、
                              // 点右半边无效——同一个控件两种行为。
                              IgnorePointer(
                                child: ExcludeSemantics(
                                  child: Switch(
                                    value: _allowInsecure,
                                    onChanged: (_) {},
                                  ),
                                ),
                              ),
                              const Expanded(
                                // 语义名已由外层 Semantics 提供；这里排除，
                                // 否则读屏会把同一句话念两遍。
                                child: ExcludeSemantics(
                                  child: Text(
                                    '允许公网 HTTP（不安全，凭据可被窃听）',
                                    style: TextStyle(
                                      color: Colors.orange,
                                      fontSize: 12,
                                    ),
                                  ),
                                ),
                              ),
                            ],
                          ),
                        ),
                      ),
                    ),
                    const SizedBox(height: 12),
                    if (compact)
                      Column(
                        crossAxisAlignment: CrossAxisAlignment.stretch,
                        children: [
                          OutlinedButton(
                            onPressed: _busy ? null : _test,
                            child: const Text('测试连接'),
                          ),
                          const SizedBox(height: 8),
                          FilledButton(
                            onPressed: _busy ? null : _save,
                            child: const Text('保存并进入'),
                          ),
                        ],
                      )
                    else
                      Row(
                        children: [
                          TextButton(
                            onPressed: _busy ? null : _test,
                            child: const Text('测试连接'),
                          ),
                          const Spacer(),
                          FilledButton(
                            onPressed: _busy ? null : _save,
                            child: const Text('保存并进入'),
                          ),
                        ],
                      ),
                    if (_msg != null)
                      Padding(
                        padding: const EdgeInsets.only(top: 12),
                        child: Text(
                          _msg!,
                          style: TextStyle(
                            color: _ok ? Colors.green : Colors.red,
                            fontSize: 13,
                          ),
                        ),
                      ),
                    const SizedBox(height: 16),
                    Text(
                      '编译期默认：${Config.baseUrl}',
                      style: TextStyle(
                        color: context.dimText,
                        fontSize: PTFs.xs,
                      ),
                    ),
                  ],
                ),
              ),
            ),
          ),
        ),
      ),
    );
  }
}
