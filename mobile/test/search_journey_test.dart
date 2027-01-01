// SPDX-License-Identifier: AGPL-3.0-or-later
import 'dart:async';
import 'dart:convert';

import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:ptpatronus/core/api_client.dart';
import 'package:ptpatronus/features/home/home_controller.dart';
import 'package:ptpatronus/features/search/search_page.dart';

http.Response _reply(Object data, [int status = 200]) => http.Response(
  jsonEncode(data),
  status,
  headers: {'content-type': 'application/json; charset=utf-8'},
);

http.Response _hit(String title) => _reply({
  'results': [
    {
      'site_id': 42,
      'site_name': '示例站',
      'torrents': [
        {'title': title, 'download_url': 'https://sample.invalid/file'},
      ],
    },
  ],
});

Future<void> _open(
  WidgetTester tester,
  Future<http.Response> Function(Uri) search, {
  bool inShell = false,
  void Function(http.Request)? record,
}) async {
  ApiClient.testClient = MockClient((req) async {
    record?.call(req);
    if (req.url.path.endsWith('/sites')) {
      return _reply({
        'sites': [
          {'id': 42, 'name': '示例站', 'is_active': true},
        ],
      });
    }
    return search(req.url);
  });
  addTearDown(() {
    ApiClient.testClient?.close();
    ApiClient.testClient = null;
  });
  final controller = HomeController()..assistantIndex = 1;
  addTearDown(controller.dispose);
  await tester.pumpWidget(
    MaterialApp(
      home: inShell
          ? HomeShellScope(controller: controller, child: const SearchPage())
          : const SearchPage(),
    ),
  );
  await tester.pump();
  await tester.tap(find.byTooltip('搜索'));
  await tester.pump();
  await tester.pump(const Duration(milliseconds: 300));
}

Future<void> _submit(WidgetTester tester, String keyword) async {
  await tester.enterText(find.byType(TextField), keyword);
  await tester.testTextInput.receiveAction(TextInputAction.search);
  await tester.pump();
  await tester.pump(const Duration(milliseconds: 500));
}

void main() {
  for (final width in [320.0, 1200.0]) {
    testWidgets('$width px 从种子详情推送时使用详情里的有效链接', (tester) async {
      tester.view.devicePixelRatio = 1;
      tester.view.physicalSize = Size(width, 800);
      addTearDown(tester.view.resetDevicePixelRatio);
      addTearDown(tester.view.resetPhysicalSize);
      final pushes = <http.Request>[];
      await _open(
        tester,
        (url) async {
          if (url.path.endsWith('/search')) {
            return _reply({
              'results': [
                {
                  'site_id': 42,
                  'site_name': '示例站',
                  'torrents': [
                    {
                      'title': '测试资源',
                      'detail_url': 'https://sample.invalid/detail',
                    },
                  ],
                },
              ],
            });
          }
          if (url.path.endsWith('/torrent/detail')) {
            return _reply({
              'detail': {
                'title': '种子详情',
                'download_url': 'https://sample.invalid/file',
              },
            });
          }
          if (url.path.endsWith('/downloaders')) {
            return _reply({
              'downloaders': [
                {'id': 7, 'name': '下载器一'},
              ],
            });
          }
          return _reply({'ok': true});
        },
        record: (req) {
          if (req.url.path.endsWith('/torrents')) pushes.add(req);
        },
      );
      await _submit(tester, '资源');
      await tester.tap(
        width < 600 ? find.byTooltip('推送下载') : find.text('测试资源'),
      );
      await tester.pumpAndSettle();
      await tester.tap(find.text('下载'));
      await tester.pumpAndSettle();
      await tester.tap(find.text('下载器一'));
      await tester.pumpAndSettle();
      expect(pushes.single.url.path, '/api/v1/downloaders/7/torrents');
      expect(
        jsonDecode(pushes.single.body)['url'],
        'https://sample.invalid/file',
      );
    });
  }

  testWidgets('快慢两次搜索只显示新结果，失败后不能误推旧种子', (tester) async {
    final slow = Completer<http.Response>();
    await _open(tester, (url) async {
      return switch (url.queryParameters['keyword']) {
        '慢' => slow.future,
        '断线' => _reply({'error': '站点暂不可用'}, 503),
        _ => _hit('新资源'),
      };
    });
    await _submit(tester, '慢');
    await _submit(tester, '快');
    expect(find.text('新资源'), findsOneWidget);
    slow.complete(_hit('过期资源'));
    await tester.pump();
    expect(find.text('新资源'), findsOneWidget);
    expect(find.text('过期资源'), findsNothing);
    await _submit(tester, '断线');
    expect(find.textContaining('站点暂不可用'), findsOneWidget);
    expect(find.byTooltip('推送下载'), findsNothing);
    expect(find.text('重试'), findsOneWidget);
  });

  testWidgets('切换到影视后忽略迟到的种子响应，影视失败可重试', (tester) async {
    final slow = Completer<http.Response>();
    var attempts = 0;
    await _open(tester, (url) async {
      if (!url.path.endsWith('/media/search')) return slow.future;
      if (++attempts == 1) return _reply({'error': '媒体源不可用'}, 503);
      return _reply({
        'results': [
          {'title': '示例影片', 'type': 'movie', 'year': 2026, 'rating': 8.5},
        ],
      });
    });
    await _submit(tester, '影片');
    await tester.tap(find.text('影视'));
    await tester.pump();
    expect(find.byType(LinearProgressIndicator), findsNothing);
    await _submit(tester, '影片');
    slow.complete(_hit('旧种子'));
    await tester.pump();
    expect(find.textContaining('媒体源不可用'), findsOneWidget);
    await tester.tap(find.text('重试'));
    await tester.pump();
    expect(find.text('示例影片'), findsOneWidget);
    await tester.tap(find.byTooltip('清空'));
    await tester.pump();
    expect(find.text('示例影片'), findsNothing);
  });

  testWidgets('分类筛选和清除立即刷新，慢站点搜索支持超过 20 秒', (tester) async {
    final calls = <Uri>[];
    await _open(tester, (url) async {
      calls.add(url);
      if (calls.length == 1) {
        await Future<void>.delayed(const Duration(seconds: 25));
      }
      return _hit(url.queryParameters['category'] ?? '全部资源');
    });
    await _submit(tester, '关键词');
    await tester.pump(const Duration(seconds: 26));
    expect(find.text('全部资源'), findsOneWidget);
    await tester.tap(find.byTooltip('筛选'));
    await tester.pump();
    await tester.pump(const Duration(milliseconds: 500));
    await tester.tap(find.text('电影'));
    await tester.pump();
    expect(calls.last.queryParameters['category'], 'movie');
    await tester.tap(find.text('清除全部'));
    await tester.pump();
    expect(calls, hasLength(3));
    expect(calls.last.queryParameters.containsKey('category'), isFalse);
  });

  testWidgets('320px 带站点的主壳搜索能切换种子和影视并展开多站错误', (tester) async {
    tester.view.devicePixelRatio = 1;
    tester.view.physicalSize = const Size(320, 640);
    addTearDown(tester.view.resetDevicePixelRatio);
    addTearDown(tester.view.resetPhysicalSize);
    await _open(
      tester,
      (_) async => _reply({
        'results': List.generate(
          25,
          (i) => {
            'site_id': i,
            'site_name': '名字非常长的站点名称示例$i',
            'error': '请求超时，请稍后再试',
          },
        ),
      }),
      inShell: true,
    );
    expect(find.text('种子').hitTestable(), findsOneWidget);
    await _submit(tester, '示例');
    await tester.tap(find.text('25 个站点搜索失败'));
    await tester.pump();
    expect(find.textContaining('请求超时'), findsWidgets);
    await tester.tap(find.text('影视'));
    await tester.pump();
    expect(find.byTooltip('媒体源设置').hitTestable(), findsOneWidget);
  });

  testWidgets('搜索中离开页面，晚到的错误不会更新已销毁的页面', (tester) async {
    final slow = Completer<http.Response>();
    await _open(tester, (_) => slow.future);
    await _submit(tester, '例子');
    await tester.pumpWidget(const SizedBox.shrink());
    slow.complete(_reply({'error': '连接中断'}, 503));
    await tester.pump();
    expect(tester.takeException(), isNull);
  });
}
