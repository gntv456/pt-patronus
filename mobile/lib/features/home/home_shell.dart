// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

import 'dart:async';
import 'package:flutter/material.dart';
import 'package:ptpatronus/api/notice.dart';
import 'package:ptpatronus/core/update_checker.dart';
import 'package:ptpatronus/core/ws_client.dart';
import 'package:ptpatronus/features/notice/notice_page.dart';
import 'package:ptpatronus/theme/glass.dart';
import 'home_controller.dart';
import 'home_drawer.dart';
import 'home_nav_items.dart';
import 'command_palette.dart';
import 'home_sidebar.dart';

/// 登录后的主壳：响应式导航容器（对齐 Docker 端 Web 布局）。
///
/// - 宽屏（≥ [kHomeWideBreakpoint]，桌面/大平板）：常驻左侧栏 + 内容区；侧栏可隐藏，
///   隐藏后左缘出现「展开」按钮——主菜单可隐藏、可重新钉住。
/// - 窄屏（手机）：仅内容区；任意页面顶栏 ☰ 或左缘拖拽侧滑出主菜单抽屉（重构前交互复刻）。
///
/// 主菜单目的地统一来自 [navItems]（与 Docker Web 侧栏顺序对齐），抽屉与侧栏共用。
class HomeShell extends StatefulWidget {
  const HomeShell({super.key});
  @override
  State<HomeShell> createState() => _HomeShellState();
}

class _HomeShellState extends State<HomeShell> with WidgetsBindingObserver {
  final HomeController _controller = HomeController();
  StreamSubscription<Notice>? _noticeSub;
  // 各 tab 的页面 GlobalKey：窄↔宽屏切换时 page 树位置变（body ↔ Row 内 Expanded），
  // 挂 key 让 Element 复用、State 保活（否则 bigsmall 下注中等状态因重建丢失——审计 P2）。
  // key 按 index 区分，切 tab 才换 key→重建；同 tab 宽窄切换 key 不变→保活。
  final Map<int, GlobalKey> _pageKeys = {};
  // 已访问过的 tab index 集合：配合 IndexedStack 实现「访问后常驻保活 + 未访问懒加载」。
  final Set<int> _visited = {};
  GlobalKey _pageKey(int i) =>
      _pageKeys.putIfAbsent(i, () => GlobalKey(debugLabel: 'home-page-$i'));

  /// H1（HIG `tab-bars.md`）：iPhone 顶层导航必须有 3–5 个可见的固定 tab，
  /// 让「我在哪 / 能去哪」一眼可见；37 项抽屉退化为顶栏 ☰ 的「更多」。
  /// tab 仍复用 [navItems] 的索引，保持 IndexedStack 保活与深链不变。
  int? _navIndex(String label) {
    final i = navItems.indexWhere((n) => n.label == label && !n.hidden);
    return i >= 0 ? i : null;
  }

  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addObserver(this); // 监听前后台：后台断 WS 省电省流量
    refreshNoticeUnread();
    _noticeSub = WsClient().notices.listen((_) => refreshNoticeUnread());
    // AI 助手已移出抽屉/侧栏（NavItem.hidden），顶栏常驻按钮凭此索引 select。
    final ai = navItems.indexWhere((n) => n.glyph == 'bot');
    _controller.assistantIndex = ai >= 0 ? ai : null;
    // P3：搜索移出抽屉（hidden），顶栏/FAB 入口用此索引 select。
    final si = navItems.indexWhere((n) => n.glyph == 'search');
    _controller.searchIndex = si >= 0 ? si : null;
    // 启动后台检查更新（silent：仅在有新版时弹对话框，不打扰已是最新版本的用户）
    checkAndPromptUpdate(context, silent: true);
  }

  @override
  void dispose() {
    WidgetsBinding.instance.removeObserver(this);
    _noticeSub?.cancel();
    _controller.dispose();
    super.dispose();
  }

  @override
  void didChangeAppLifecycleState(AppLifecycleState state) {
    // 后台断 WS（停指数退避重连循环）；回前台重连。各页轮询 timer 由页面自管（审计 P1-6）
    if (state == AppLifecycleState.paused ||
        state == AppLifecycleState.hidden) {
      WsClient().disconnect();
    } else if (state == AppLifecycleState.resumed) {
      WsClient().connect();
    }
  }

  void _openNotices() {
    Navigator.push(
      context,
      MaterialPageRoute(
        builder: (_) => NoticePage(onOpenSource: _openNoticeSource),
      ),
    );
  }

  void _openNoticeSource(String source) {
    final label = switch (source) {
      'new_mail' => '消息',
      'announce' => '公告',
      'assess_pass' || 'assess_fail' => '考核',
      'site_anniv' || 'freeleech' => '站免',
      'reseed_done' => '辅种',
      'dl_done' => '下载器',
      'host_offline' || 'nas_offline' => 'NAS',
      'site_offline' => '监护室',
      'backup_done' || 'backup_import' => '备份',
      _ => '',
    };
    if (label.isEmpty) return;
    final idx = navItems.indexWhere((item) => item.label == label);
    if (idx >= 0) _controller.select(idx);
  }

  @override
  Widget build(BuildContext context) {
    return HomeShellScope(
      controller: _controller,
      child: GlassBackground(
        child: ListenableBuilder(
          listenable: _controller,
          builder: (context, _) {
            final wide = MediaQuery.widthOf(context) >= kHomeWideBreakpoint;
            final isIOS = Theme.of(context).platform == TargetPlatform.iOS;
            // IndexedStack 保活已访问的 tab：切 tab 不重建页面，滚动位置 / 表单 / 下注中途状态都保留
            // （修此前 KeyedSubtree「切 tab 必重建丢状态」问题）。懒加载：仅已访问的 index 才真正构建，
            // 未访问给空占位，避免 25 页全量初始化（各自 onInit 拉数据 / 起 timer）的负担。
            _visited.add(_controller.index);
            final pages = IndexedStack(
              index: _controller.index,
              children: List.generate(navItems.length, (i) {
                if (!_visited.contains(i)) return const SizedBox.shrink();
                return KeyedSubtree(
                  key: _pageKey(i),
                  child: navItems[i].builder(context),
                );
              }),
            );
            // 窄屏使用最大宽度限制的内容卡片化体验（页面自带 Scaffold/AppBar）。
            final Widget body;
            if (wide) {
              if (_controller.sidebarVisible) {
                body = Row(
                  children: [
                    const HomeSidebar(),
                    Expanded(child: pages),
                  ],
                );
              } else {
                body = Row(
                  children: [
                    const HomeSidebarReveal(),
                    Expanded(child: pages),
                  ],
                );
              }
            } else {
              body = pages;
            }
            // 四个常用目的地和一个更多入口。其他页面归在更多，避免误标概览。
            // 每项都指向真实 navItems 索引；找不到时安全回落到仪表盘。
            const tabDefs =
                <
                  (
                    String navLabel,
                    String label,
                    IconData icon,
                    IconData activeIcon,
                  )
                >[
                  ('仪表盘', '概览', Icons.dashboard_outlined, Icons.dashboard),
                  ('消息', '消息', Icons.mail_outline, Icons.mail),
                  ('站点', '站点', Icons.public_outlined, Icons.public),
                  ('用户中心', '我的', Icons.person_outline, Icons.person),
                ];
            final tabIndices = [for (final t in tabDefs) _navIndex(t.$1) ?? 0];
            final selectedTab = tabIndices.indexOf(_controller.index);
            return Scaffold(
              key: _controller.scaffoldKey,
              backgroundColor: Colors.transparent,
              drawer: const HomeDrawer(),
              // H2（HIG `gestures.md`）：iOS 左缘侧滑是系统返回手势，
              // 48px 拖抽屉会抢手势。iOS 禁用边缘拖拽，仅顶栏 ☰ 打开抽屉；
              // Android/桌面保留边缘拖拽。
              drawerEdgeDragWidth: isIOS ? 0 : 48,
              body: body,
              bottomNavigationBar: wide
                  ? null
                  : NavigationBar(
                      height: 64,
                      selectedIndex: selectedTab < 0 ? tabDefs.length : selectedTab,
                      onDestinationSelected: (i) {
                        if (i == tabDefs.length) {
                          _controller.openDrawer();
                        } else {
                          _controller.select(tabIndices[i]);
                        }
                      },
                      destinations: [
                        for (final t in tabDefs)
                          NavigationDestination(
                            icon: Icon(t.$3),
                            selectedIcon: Icon(t.$4),
                            label: t.$2,
                          ),
                        const NavigationDestination(
                          icon: Icon(Icons.more_horiz),
                          label: '更多',
                        ),
                      ],
                    ),
              // AI 助手页有底部输入框，左下通知 FAP 会遮挡输入框 → 该页隐藏
              // （通知中心入口从其它页/抽屉进；AI 页对话期间不打断）。
              floatingActionButton:
                  _controller.index == _controller.assistantIndex
                  ? null
                  : ValueListenableBuilder<int>(
                      valueListenable: noticeUnread,
                      builder: (_, n, _) => Column(
                        mainAxisSize: MainAxisSize.min,
                        children: [
                          FloatingActionButton(
                            mini: true,
                            heroTag: 'home-search-fab',
                            tooltip: '命令面板 / 搜索',
                            backgroundColor: Theme.of(
                              context,
                            ).colorScheme.secondaryContainer,
                            onPressed: () =>
                                CommandPaletteSheet.open(context, _controller),
                            child: const Icon(Icons.search),
                          ),
                          const SizedBox(height: 8),
                          FloatingActionButton(
                            mini: true,
                            heroTag: 'home-notice-fab',
                            tooltip: '通知中心',
                            backgroundColor: Theme.of(
                              context,
                            ).colorScheme.primaryContainer,
                            onPressed: _openNotices,
                            // 角标里的数字会被合并进按钮的可访问名：模拟器实测
                            // 有 2 条未读时这个按钮在无障碍树里就叫「2」，
                            // 读屏用户听到的是「2，按钮」，完全不知道它是什么。
                            // excludeSemantics 去掉数字文本，改用整句播报。
                            child: Semantics(
                              label: n > 0 ? '通知中心，$n 条未读' : '通知中心',
                              excludeSemantics: true,
                              child: Badge(
                                isLabelVisible: n > 0,
                                label: Text(
                                  n > 99 ? '99+' : '$n',
                                  style: const TextStyle(
                                    fontSize: 11,
                                    fontWeight: FontWeight.w700,
                                  ),
                                ),
                                child: const Icon(Icons.notifications),
                              ),
                            ),
                          ),
                        ],
                      ),
                    ),
              floatingActionButtonLocation:
                  FloatingActionButtonLocation.endFloat,
            );
          },
        ),
      ),
    );
  }
}
