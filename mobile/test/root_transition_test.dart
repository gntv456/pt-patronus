// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

// 根路由切换回归：保存后端地址 / 会话过期后，页面必须立刻换成新的根目的地。
//
// 实测缺陷（模拟器 1080x2400，Android 15）：登录页「后端：…」按钮 push 出配置页，
// 保存成功后只调 PTPatronusApp.reload()（重建 MaterialApp），而 Navigator 栈里的配置页路由
// 不会被换掉——用户点完「保存并进入」仍停在配置页，只能杀进程重启。
import 'package:flutter_test/flutter_test.dart';
import 'package:ptpatronus/core/api_client.dart';
import 'package:ptpatronus/core/ws_client.dart';
import 'package:ptpatronus/features/login/login_page.dart';
import 'package:ptpatronus/features/login/server_config_page.dart';
import 'package:ptpatronus/main.dart';
import 'package:shared_preferences/shared_preferences.dart';

void main() {
  setUp(() {
    SharedPreferences.setMockInitialValues({});
  });

  tearDown(() async {
    WsClient().disconnect();
    await ApiClient().setBaseUrl(null);
    ApiClient().token = null;
  });

  testWidgets('首次启动：配好地址后根页面换成登录页', (tester) async {
    await tester.pumpWidget(PTPatronusApp(key: appRootKey));
    await tester.pump();
    expect(find.byType(ServerConfigPage), findsOneWidget);

    await ApiClient().setBaseUrl('http://localhost:8088');
    PTPatronusApp.reload();
    await tester.pumpAndSettle();

    expect(find.byType(ServerConfigPage), findsNothing);
    expect(find.byType(LoginPage), findsOneWidget);
  });

  testWidgets('从登录页进配置页保存后，要能回到登录页', (tester) async {
    await ApiClient().setBaseUrl('http://localhost:8088');
    await tester.pumpWidget(PTPatronusApp(key: appRootKey));
    await tester.pumpAndSettle();
    expect(find.byType(LoginPage), findsOneWidget);

    // 登录页底部「后端：…」按钮：push 出配置页。
    await tester.tap(find.textContaining('后端：'));
    await tester.pumpAndSettle();
    expect(find.byType(ServerConfigPage), findsOneWidget);

    // 配置页保存成功后的行为：走真实的保存入口。
    await ApiClient().setBaseUrl('http://localhost:8088');
    PTPatronusApp.reload();
    await tester.pumpAndSettle();

    expect(
      find.byType(ServerConfigPage),
      findsNothing,
      reason: '保存后配置页还挂在栈顶，用户看不到已保存的结果',
    );
    expect(find.byType(LoginPage), findsOneWidget);
  });
}
