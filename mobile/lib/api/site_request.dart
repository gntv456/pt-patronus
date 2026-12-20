// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

import '../core/api_client.dart';

/// 一条站点求种（对齐后端 internal/site.SiteRequest）。
class SiteRequestItem {
  final String id;
  final String title;
  final String category;
  final int comments;
  final int votes;
  final bool filled;
  final String createdBy;
  final String timeAdded;
  final String detailUrl;

  const SiteRequestItem({
    this.id = '',
    this.title = '',
    this.category = '',
    this.comments = 0,
    this.votes = 0,
    this.filled = false,
    this.createdBy = '',
    this.timeAdded = '',
    this.detailUrl = '',
  });

  factory SiteRequestItem.fromJson(Map<String, dynamic> j) => SiteRequestItem(
    id: (j['id'] ?? '').toString(),
    title: (j['title'] ?? '').toString(),
    category: (j['category'] ?? '').toString(),
    comments: (j['comments'] as num?)?.toInt() ?? 0,
    votes: (j['votes'] as num?)?.toInt() ?? 0,
    filled: j['filled'] as bool? ?? false,
    createdBy: (j['created_by'] ?? '').toString(),
    timeAdded: (j['time_added'] ?? '').toString(),
    detailUrl: (j['detail_url'] ?? '').toString(),
  );
}

/// 单站求种结果（对齐后端 chain.RequestResult）。
class SiteRequestResult {
  final int siteId;
  final String siteName;
  final List<SiteRequestItem> requests;
  final String error;

  const SiteRequestResult({
    required this.siteId,
    required this.siteName,
    this.requests = const [],
    this.error = '',
  });

  factory SiteRequestResult.fromJson(
    Map<String, dynamic> j,
  ) => SiteRequestResult(
    siteId: (j['site_id'] as num?)?.toInt() ?? 0,
    siteName: (j['site_name'] ?? '').toString(),
    requests: ((j['requests'] as List?) ?? const [])
        .map((e) => SiteRequestItem.fromJson(e as Map<String, dynamic>))
        .toList(),
    error: (j['error'] ?? '').toString(),
  );
}

class SiteRequestApi {
  final _api = ApiClient();

  /// 跨站聚合求种。filled=true 取「已满足」段。
  Future<List<SiteRequestResult>> all({bool filled = false}) async {
    final r = await _api.get('/site-requests${filled ? '?filled=1' : ''}');
    final list = (r['sites'] as List?) ?? const [];
    return list
        .map((e) => SiteRequestResult.fromJson(e as Map<String, dynamic>))
        .toList();
  }
}
