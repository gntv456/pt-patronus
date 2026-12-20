// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

import 'package:flutter/material.dart';
import 'package:flutter_localizations/flutter_localizations.dart';
import 'package:media_kit/media_kit.dart';
import 'package:ptpatronus/core/api_client.dart';
import 'package:ptpatronus/core/ws_client.dart';
import 'package:ptpatronus/theme/glass.dart';
import 'package:ptpatronus/theme/pt_dynamic_type.dart';
import 'package:ptpatronus/theme/accent.dart';
import 'features/home/home_shell.dart';
import 'features/login/login_page.dart';
import 'features/login/server_config_page.dart';

void main() async {
  WidgetsFlutterBinding.ensureInitialized();
  await ApiClient().loadToken();
  await ApiClient().loadBaseUrl();
  // 401 全局清洗回调：断 WS（停旧 token 重连循环）+ 重算 home（token 已清 → 回登录页）。
  // 通过静态回调注入，避免 core(api_client) → features/ws 反向 import 循环。
  ApiClient.onSessionExpired = () {
    try {
      WsClient().disconnect();
    } catch (_) {}
    PTPatronusApp.reload();
  };
  // 玻璃降级用户偏好（性能模式）；覆盖 Web 默认。try-catch 防 SharedPreferences 平台异常致白屏（与 MediaKit 同）。
  try {
    await loadGlassPrefs();
  } catch (_) {}
  // 主题模式偏好（跟随系统 / 浅色 / 深色）
  try {
    await loadThemeModePrefs();
    await loadAccentPrefs();
  } catch (_) {}
  // media_kit（摄像头 RTSP→HLS 预览）；鸿蒙无原生实现时跳过，播放器运行时降级提示。
  try {
    MediaKit.ensureInitialized();
  } catch (_) {}
  runApp(PTPatronusApp(key: appRootKey));
}

/// App 根 GlobalKey：跨页面触发 home 重算，不依赖 findAncestorStateOfType(context)
/// （release AOT + MaterialApp 内嵌 Navigator 下，从 home 页 context 向上查 AppState 偶尔取不到，
///  保存后端地址后 reload 成 no-op → 卡在服务器配置页进不去）。
final appRootKey = GlobalKey<_PTPatronusAppState>(debugLabel: 'PTPatronusApp');

/// 根 Navigator 的 key：reload 需要把栈清到根路由，否则新 home 被旧页面盖着。
final appNavKey = GlobalKey<NavigatorState>(debugLabel: 'PTPatronusNav');

class PTPatronusApp extends StatefulWidget {
  const PTPatronusApp({super.key});
  @override
  State<PTPatronusApp> createState() => _PTPatronusAppState();

  /// 触发 home 重算（后端地址配置变化、登录态变化后调用）。
  static void reload([BuildContext? _]) {
    final s = appRootKey.currentState;
    debugPrint('[reload] currentState=${s != null}');
    s?.reload();
  }
}

class _PTPatronusAppState extends State<PTPatronusApp> {
  void reload() {
    setState(() {});
    // 只重建 MaterialApp 不够：Navigator 栈里的旧页面不会自己消失。
    // 实测（模拟器）：登录页「后端：…」push 出配置页→保存成功→页面仍停在配置页，
    // 必须杀进程重启才能进去。同理 401 过期后也会把旧页面留在屏幕上。
    // 放到帧后执行：避开构建期，且等新 home 已经装上去再弹。
    WidgetsBinding.instance.addPostFrameCallback((_) {
      appNavKey.currentState?.popUntil((r) => r.isFirst);
    });
  }

  @override
  Widget build(BuildContext context) {
    final api = ApiClient();
    // 注意：这里不能写 const。PTColors.* 是全局 getter（非 InheritedWidget），
    // 全站 280+ 处直接引用；const 实例会被规范化为同一对象，
    // Element.updateChild 短路跳过整棵 home 子树的 rebuild——调色盘/明暗切换后
    // Material 组件经 Theme.of 更新了，但这些自绘颜色全部停留在旧主色。
    // 每次 build 造新实例，让 accentNotifier/themeModeNotifier 变更穿透重建
    // （Element/State 复用，页面状态不丢，仅多一次整树 rebuild）。
    final Widget home;
    if (!api.hasCustomBaseUrl) {
      // 首次启动：未配后端地址 → 引导配置（分发场景每个用户后端不同）
      home = ServerConfigPage();
    } else if (api.token != null && api.token!.isNotEmpty) {
      home = HomeShell();
    } else {
      home = LoginPage();
    }
    // 双 notifier 监听：明暗（themeMode）与调色盘（accent）任一变更都重建
    // MaterialApp，buildAppTheme/PTColors 运行时主色随之刷新。
    return ValueListenableBuilder<ThemeMode>(
      valueListenable: themeModeNotifier,
      builder: (context, mode, _) => ValueListenableBuilder<String>(
        valueListenable: accentNotifier,
        builder: (context, accent, app) => MaterialApp(
        navigatorKey: appNavKey,
        title: 'PTPatronus',
        debugShowCheckedModeBanner: false,
        // i18n：业务文案为中文硬编码（产品定位中文用户），这里固定 zh locale 让
        // Material/日期选择器等框架组件文案与业务文案语言一致——否则非中文系统
        // 下日期控件是英文、页面是中文的混杂体验（移动端审查 P1-4）。
        locale: const Locale('zh', 'CN'),
        supportedLocales: const [Locale('zh', 'CN'), Locale('en', 'US')],
        localizationsDelegates: const [
          GlobalMaterialLocalizations.delegate,
          GlobalWidgetsLocalizations.delegate,
          GlobalCupertinoLocalizations.delegate,
        ],
        theme: buildAppTheme(Brightness.light),
        darkTheme: buildAppTheme(Brightness.dark),
        themeMode: mode,
        // Apple HIG Dynamic Type：统一在此注入系统 textScaler（收敛到 1.0~3.0），
        // 全站 Text 自动跟随系统字号设置；各页不得再裸写固定字号/固定 maxLines。
        builder: (context, child) => PTDynamicType.apply(context, child),
        home: home,
      ),
      ),
    );
  }
}
