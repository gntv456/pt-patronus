// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

// 三个新补入口页的状态分支：求种 / 适配器健康 / 运维。
//
// 这些页最容易犯的错是「读失败画成没问题」——空列表与读取失败长得一样，
// 用户会以为一切正常。这里逐页锁住三条：失败必须说出来、空数据要区分原因、
// 正控（有数据）真的渲染。

import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:ptpatronus/api/site.dart';
import 'package:ptpatronus/api/site_request.dart';
import 'package:ptpatronus/api/system.dart';
import 'package:ptpatronus/core/api_client.dart';
import 'package:ptpatronus/features/adapter_health/adapter_health_page.dart';
import 'package:ptpatronus/features/ops/ops_page.dart';
import 'package:ptpatronus/features/site_requests/site_requests_page.dart';

class _FakeRequestApi extends SiteRequestApi {
  _FakeRequestApi({this.results = const [], this.throwError = false});
  final List<SiteRequestResult> results;
  final bool throwError;

  @override
  Future<List<SiteRequestResult>> all({bool filled = false}) async {
    if (throwError) throw ApiException(502, '网络断开');
    return results;
  }
}

class _CountingRequestApi extends SiteRequestApi {
  final List<bool> calls = [];

  @override
  Future<List<SiteRequestResult>> all({bool filled = false}) async {
    calls.add(filled);
    return const [SiteRequestResult(siteId: 1, siteName: '示例站')];
  }
}

class _FakeSiteApi extends SiteApi {
  @override
  Future<List<Site>> list() async => const [];
}

class _FakeHealthApi extends SiteApi {
  _FakeHealthApi({
    this.rows = const [],
    this.diag = const DefinitionDiagnostics(),
    this.throwError = false,
  });
  final List<SiteConnectivityStatus> rows;
  final DefinitionDiagnostics diag;
  final bool throwError;

  @override
  Future<List<SiteConnectivityStatus>> statuses() async {
    if (throwError) throw ApiException(500, '状态接口 500');
    return rows;
  }

  @override
  Future<DefinitionDiagnostics> definitionDiagnostics() async => diag;
}

Future<void> _pump(WidgetTester t, Widget page) async {
  await t.pumpWidget(MaterialApp(home: page));
  await t.pump();
  await t.pump(const Duration(milliseconds: 60));
}

void main() {
  tearDown(() => ApiClient().user = null);

  group('求种页', () {
    testWidgets('读失败说原因，不说「暂无数据」', (t) async {
      await _pump(
        t,
        SiteRequestsPage(api: _FakeRequestApi(throwError: true)),
      );
      expect(find.textContaining('网络断开'), findsOneWidget);
      expect(find.text('暂无数据'), findsNothing);
    });

    testWidgets('没有站点：空态指向「先添加站点」，不是含糊的暂无数据', (t) async {
      await _pump(t, SiteRequestsPage(api: _FakeRequestApi()));
      expect(find.text('请先添加并登录支持求种的站点'), findsOneWidget);
    });

    testWidgets('正控：有求种就渲染标题、票数与「已满足」标记', (t) async {
      await _pump(
        t,
        SiteRequestsPage(
          api: _FakeRequestApi(
            results: const [
              SiteRequestResult(
                siteId: 1,
                siteName: '示例站',
                requests: [
                  SiteRequestItem(
                    title: '求《某部电影》原盘',
                    votes: 7,
                    filled: true,
                    detailUrl: '/requests.php?id=9',
                  ),
                ],
              ),
            ],
          ),
          siteApi: _FakeSiteApi(),
        ),
      );
      expect(find.text('示例站'), findsOneWidget);
      expect(find.text('求《某部电影》原盘'), findsOneWidget);
      expect(find.textContaining('7 票'), findsOneWidget);
      expect(find.text('已满足'), findsOneWidget);
    });

    testWidgets('「只看已满足」是筛选维度，不是顶栏方框图标', (t) async {
      // HIG：同一个顶栏里的开关要看得出开/关。方框图标（check_box_outline_blank）
      // 与选中态（task_alt）形状不同源，读不出状态；改用项目统一的筛选维度（tune + 角标）。
      await _pump(
        t,
        SiteRequestsPage(
          api: _FakeRequestApi(
            results: const [
              SiteRequestResult(siteId: 1, siteName: '示例站'),
            ],
          ),
          siteApi: _FakeSiteApi(),
        ),
      );
      expect(find.byIcon(Icons.tune), findsOneWidget);
      expect(find.byIcon(Icons.check_box_outline_blank), findsNothing);
      expect(find.byIcon(Icons.task_alt), findsNothing);
      expect(find.byTooltip('筛选'), findsOneWidget);
    });

    testWidgets('切开「只看已满足」会带 filled=true 重新取数', (t) async {
      final api = _CountingRequestApi();
      await _pump(t, SiteRequestsPage(api: api, siteApi: _FakeSiteApi()));
      expect(api.calls, [false]);
      await t.tap(find.byIcon(Icons.tune));
      await t.pumpAndSettle();
      await t.tap(find.text('只看已满足').last);
      await t.pumpAndSettle();
      expect(api.calls, [false, true]);
    });
  });

  group('适配器健康页', () {
    testWidgets('状态读失败说原因，不画成「没有站点」', (t) async {
      await _pump(
        t,
        AdapterHealthPage(siteApi: _FakeHealthApi(throwError: true)),
      );
      expect(find.textContaining('状态接口 500'), findsOneWidget);
      expect(find.text('暂无站点'), findsNothing);
    });

    testWidgets('定义诊断「读不到」必须说出来，不能讲成没问题', (t) async {
      await _pump(
        t,
        AdapterHealthPage(
          siteApi: _FakeHealthApi(
            rows: const [
              SiteConnectivityStatus(
                siteId: 1,
                siteName: '示例站',
                state: SiteConnectivityState.connected,
              ),
            ],
            diag: const DefinitionDiagnostics(readError: '诊断接口 500'),
          ),
        ),
      );
      expect(find.textContaining('站点定义诊断读取失败'), findsOneWidget);
      expect(find.textContaining('没有发现未生效的配置'), findsNothing);
    });

    testWidgets('正控：连通正常 + 诊断为空，两个结论分别说清楚', (t) async {
      await _pump(
        t,
        AdapterHealthPage(
          siteApi: _FakeHealthApi(
            rows: const [
              SiteConnectivityStatus(
                siteId: 1,
                siteName: '示例站',
                state: SiteConnectivityState.connected,
              ),
            ],
          ),
        ),
      );
      expect(find.text('示例站'), findsOneWidget);
      expect(find.text('正常'), findsOneWidget);
      expect(find.textContaining('没有发现未生效的配置'), findsOneWidget);
    });

    testWidgets('域名解析失败给出「域名/DNS」方向，而不是网络方向', (t) async {
      // 模拟器实测：E2E 测试站返回
      // "unreachable: resolve e2e-mock.example.org: lookup ... no such host"，
      // 旧写法把这串原文直接贴到卡片上。这里锁住它要翻成可执行的下一步。
      await _pump(
        t,
        AdapterHealthPage(
          siteApi: _FakeHealthApi(
            rows: const [
              SiteConnectivityStatus(
                siteId: 1,
                siteName: '示例站',
                state: SiteConnectivityState.disconnected,
                error: 'unreachable: resolve e2e-mock.example.org: '
                    'lookup e2e-mock.example.org: no such host',
              ),
            ],
          ),
        ),
      );
      expect(find.textContaining('域名解析失败'), findsOneWidget);
      expect(find.textContaining('网络/连接问题'), findsNothing);
    });

    testWidgets('Cookie 失效错误翻成下一步动作，而不是只丢原始错误', (t) async {
      await _pump(
        t,
        AdapterHealthPage(
          siteApi: _FakeHealthApi(
            rows: const [
              SiteConnectivityStatus(
                siteId: 1,
                siteName: '示例站',
                state: SiteConnectivityState.disconnected,
                error: '401 unauthorized: cookie expired',
              ),
            ],
          ),
        ),
      );
      expect(find.textContaining('疑似 Cookie 失效'), findsOneWidget);
      expect(find.text('失败'), findsOneWidget);
    });
  });

  group('运维页', () {
    testWidgets('非管理员：只说「仅管理员可访问」，不画指标', (t) async {
      ApiClient().user = {'is_admin': false};
      await _pump(
        t,
        OpsPage(
          loadMetrics: () async => const SystemMetrics(),
          loadAlerts: () async => const [],
        ),
      );
      expect(find.text('仅管理员可访问'), findsOneWidget);
      expect(find.text('本机资源'), findsNothing);
    });

    testWidgets('指标读失败说原因，不画成 0%', (t) async {
      ApiClient().user = {'is_admin': true};
      await _pump(
        t,
        OpsPage(
          loadMetrics: () async => throw ApiException(500, '指标接口 500'),
          loadAlerts: () async => const [],
        ),
      );
      expect(find.textContaining('指标接口 500'), findsOneWidget);
      expect(find.text('本机资源'), findsNothing);
    });

    testWidgets('告警读失败不拖垮整页，但必须说明告警没读到', (t) async {
      ApiClient().user = {'is_admin': true};
      await _pump(
        t,
        OpsPage(
          loadMetrics: () async =>
              const SystemMetrics(cpuUsage: 42, cpuCores: 8),
          loadAlerts: () async => throw ApiException(500, '告警接口 500'),
        ),
      );
      expect(find.text('本机资源'), findsOneWidget);
      expect(find.textContaining('42%'), findsOneWidget);
      expect(find.textContaining('告警接口 500'), findsOneWidget);
      expect(find.text('暂无告警'), findsNothing);
    });

    testWidgets('正控：告警为空时说「暂无告警」，与读失败可区分', (t) async {
      ApiClient().user = {'is_admin': true};
      await _pump(
        t,
        OpsPage(
          loadMetrics: () async =>
              const SystemMetrics(cpuUsage: 10, cpuCores: 4),
          loadAlerts: () async => const [],
        ),
      );
      expect(find.text('暂无告警'), findsOneWidget);
    });
  });
}
