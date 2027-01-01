// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

package chain

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/hxpt/ptpatronus/internal/db/models"
	"github.com/hxpt/ptpatronus/internal/db/oper"
	"github.com/hxpt/ptpatronus/internal/filter"
	"github.com/hxpt/ptpatronus/internal/site"
)

func TestSubscriptionRulePriorityBeatsSitePriority(t *testing.T) {
	store := filter.NewStore(newNotifyProviderDB(t))
	if _, err := store.AddGroup(filter.RuleGroupInput{Name: "画质", RuleString: "4K > 1080P"}); err != nil {
		t.Fatal(err)
	}
	torrents := []site.Torrent{
		{Title: "Movie.1080p", SitePriority: 99},
		{Title: "Movie.2160p.A", SitePriority: 1},
		{Title: "Movie.2160p.B", SitePriority: 3},
	}
	ranked, err := rankSubscription(context.Background(), filter.NewEngine(store), "画质", false, false, torrents, &filter.MediaInfo{Type: "movie"})
	if err != nil || len(ranked) != 3 || ranked[0].Torrent.Title != "Movie.2160p.B" || ranked[2].Torrent.Title != "Movie.1080p" {
		t.Fatalf("先按规则分层，同层站点优先：%+v err=%v", ranked, err)
	}
}

func TestSubscriptionRejectedTorrentsStayRejected(t *testing.T) {
	tor := movieTorrent("Some.Movie.2024.1080p.WEB-DL", "aaaa1111")
	env := newSubscribeE2E(t, []site.Torrent{tor})
	sub := newPlainSub(t, env, "movie", "Some Movie")
	store := filter.NewStore(oper.NewSystemConfigOper(env.db))
	env.ch.filterEng = filter.NewEngine(store)
	if _, err := store.AddGroup(filter.RuleGroupInput{Name: "仅免费", RuleString: "FREE"}); err != nil {
		t.Fatal(err)
	}
	sub.FilterGroups = "仅免费"
	if n := runGotRound(t, env, sub); n != 0 || atomic.LoadInt32(env.addCalls) != 0 {
		t.Fatalf("仅免费规则未命中时仍推送了 %d 条", n)
	}
	stored, err := env.subOp.Get(sub.ID)
	if err != nil || stored.Status != "subscribed" {
		t.Fatalf("未命中不应完成订阅：%+v, err=%v", stored, err)
	}
	tor.Free = true
	env.adp.torrents = []site.Torrent{tor}
	if n := runGotRound(t, env, sub); n != 1 || atomic.LoadInt32(env.addCalls) != 1 {
		t.Fatalf("进入免费期后应推送一次，实际 %d", n)
	}
}

func TestSubscriptionUnavailableRulesBlockDownloads(t *testing.T) {
	for _, tc := range []struct{ name, key, groups string }{
		{"规则组已删除", "", "已删除"},
		{"规则组损坏", filter.KeyUserFilterRuleGroups, "仅免费"},
		{"全局绑定损坏", filter.KeySubscribeFilterRuleGroups, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			env := newSubscribeE2E(t, []site.Torrent{movieTorrent("Some.Movie.2024.1080p", "aaaa1111")})
			sub := newPlainSub(t, env, "movie", "Some Movie")
			cfg := oper.NewSystemConfigOper(env.db)
			env.ch.filterEng = filter.NewEngine(filter.NewStore(cfg))
			sub.FilterGroups = tc.groups
			if tc.key != "" {
				if err := cfg.Set(tc.key, "{"); err != nil {
					t.Fatal(err)
				}
			}
			n, err := env.ch.checkWithDefaults(context.Background(), sub, GlobalDefaults{})
			if err == nil || n != 0 || atomic.LoadInt32(env.addCalls) != 0 {
				t.Fatalf("规则不可用时应暂停本轮自动下载，pushed=%d err=%v", n, err)
			}
			stored, err := env.subOp.Get(sub.ID)
			if err != nil || stored.LastCheckError == "" || stored.Status != "subscribed" {
				t.Fatalf("未记录失败或误标完成：%+v, err=%v", stored, err)
			}
		})
	}
}

func TestSubscriptionBestVersionSeasonAndEpisodeProgress(t *testing.T) {
	env := newSubscribeE2E(t, []site.Torrent{
		seriesTorrent("Some.Show.S01.1080p.WEB-DL-A", "aaaa1111"),
		seriesTorrent("Some.Show.S01.1080p.WEB-DL-B", "bbbb2222"),
		seriesTorrent("Some.Show.S01E02.1080p.WEB-DL", "cccc3333"),
		seriesTorrent("Some.Show.S02E01-E05.1080p.WEB-DL", "dddd4444"),
		seriesTorrent("Some.Show.S02E03.1080p.WEB-DL", "eeee5555"),
	})
	sub := newPlainSub(t, env, "tv", "Some Show")
	best := true
	sub.BestVersion = &best
	sub.BestVersionFull = true
	if err := env.subOp.Update(sub); err != nil {
		t.Fatal(err)
	}
	// 定时任务和手动检查在同一把锁外读取订阅，第二轮可能拿到旧快照。
	again, err := env.subOp.Get(sub.ID)
	if err != nil {
		t.Fatal(err)
	}
	if n := runGotRound(t, env, sub); n != 2 {
		t.Fatalf("应只推第一季整包和第二季区间包，实际 %d", n)
	}
	env.adp.torrents = []site.Torrent{
		seriesTorrent("Some.Show.S01.1080p.WEB-DL-C", "ffff6666"),
		seriesTorrent("Some.Show.S01E06.1080p.WEB-DL", "aaaa7777"),
		seriesTorrent("Some.Show.S02E04.1080p.WEB-DL", "bbbb8888"),
		seriesTorrent("Some.Show.S02E06.1080p.WEB-DL", "cccc9999"),
	}
	if n := runGotRound(t, env, again); n != 1 || atomic.LoadInt32(env.addCalls) != 3 {
		t.Fatalf("次轮只应推第二季新增集，实际 %d", n)
	}
}

func TestRSSLegacyEnclosureHistory(t *testing.T) {
	const feed = `<rss version="2.0"><channel><title>Test</title>
	<item><title>One</title><enclosure url="https://site/download.php?id=1&amp;passkey=new" type="application/x-bittorrent" length="512"/></item>
	<item><title>Two</title><enclosure url="https://site/download.php?id=2&amp;passkey=new" type="application/x-bittorrent" length="512"/></item>
	</channel></rss>`
	ch, items, url := newRssTestChain(t, feed)
	sub := &models.RssSubscription{ID: 1, Name: "feed", URL: url}
	if err := items.Create(&models.RssItem{
		SubscriptionID: sub.ID, ItemKey: rssItemKey(""), Title: "One",
		TorrentURL: "https://site/download.php?id=1&passkey=old", Downloaded: true,
	}); err != nil {
		t.Fatal(err)
	}
	for i, want := range []int{1, 0} {
		res, err := ch.Check(context.Background(), sub)
		if err != nil || res.New != want {
			t.Fatalf("第 %d 轮预期新增 %d 条，实际 %+v, err=%v", i+1, want, res, err)
		}
	}
	if n, err := items.CountBySubscription(sub.ID); err != nil || n != 2 {
		t.Fatalf("旧版记录应当保留且不重复导入，实际 %d, err=%v", n, err)
	}
}

func TestRSSEnclosuresWithoutGUIDOrLink(t *testing.T) {
	const feed = `<rss version="2.0"><channel><title>Test</title>
	<item><title>One</title><enclosure url="https://site/download.php?id=1" type="application/x-bittorrent" length="512"/></item>
	<item><title>Two</title><enclosure url="https://site/download.php?id=2" type="application/x-bittorrent" length="512"/></item>
	</channel></rss>`
	ch, items, url := newRssTestChain(t, feed)
	sub := &models.RssSubscription{ID: 1, Name: "feed", URL: url}
	for i, want := range []int{2, 0} {
		res, err := ch.Check(context.Background(), sub)
		if err != nil || res.New != want {
			t.Fatalf("第 %d 轮预期新增 %d 条，实际 %+v, err=%v", i+1, want, res, err)
		}
	}
	if n, err := items.CountBySubscription(sub.ID); err != nil || n != 2 {
		t.Fatalf("两个独立下载链接应有两个条目，实际 %d, err=%v", n, err)
	}
}

func TestRSSBadHTTPStatusDoesNotImportOrDownload(t *testing.T) {
	env := newRssAutoDLEnv(t, rssAutoDLFeed, 0, true)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		_, _ = w.Write([]byte(rssAutoDLFeed))
	}))
	defer srv.Close()
	sub := &models.RssSubscription{ID: 1, URL: srv.URL, AutoDownload: true}
	if _, err := env.ch.Check(context.Background(), sub); err == nil || !strings.Contains(err.Error(), "403") {
		t.Fatalf("HTTP 403 不应被解析为正常 feed：%v", err)
	}
	if n, err := env.itemOp.CountBySubscription(sub.ID); err != nil || n != 0 || atomic.LoadInt32(env.addCalls) != 0 {
		t.Fatalf("错误响应不应产生条目和下载：items=%d err=%v", n, err)
	}
}

func TestRSSMissingRuleGroupRetriesAfterRecovery(t *testing.T) {
	env := newRssAutoDLEnv(t, rssAutoDLFeed, 0, true)
	store := filter.NewStore(newNotifyProviderDB(t))
	env.ch.filterEng = filter.NewEngine(store)
	sub := &models.RssSubscription{ID: 1, URL: env.feedURL, AutoDownload: true, FilterGroups: "高清"}
	if _, err := env.ch.Check(context.Background(), sub); err == nil || atomic.LoadInt32(env.addCalls) != 0 {
		t.Fatalf("规则缺失时不应推送：%v", err)
	}
	if _, err := store.AddGroup(filter.RuleGroupInput{Name: "高清", RuleString: "1080P"}); err != nil {
		t.Fatal(err)
	}
	res, err := env.ch.Check(context.Background(), sub)
	if err != nil || res.New != 1 || atomic.LoadInt32(env.addCalls) != 1 {
		t.Fatalf("恢复规则后应重试：%+v err=%v", res, err)
	}
}

func TestBrushFlowCombinedRulesAndRecovery(t *testing.T) {
	torrents := []site.Torrent{
		bfTorrent("Paid.1080p", 1), bfTorrent("TooBig.1080p", 5),
		bfTorrent("TooManySeeds.1080p", 1), bfTorrent("Other.720p", 1), bfTorrent("Good.1080p", 1),
	}
	for i := 1; i < len(torrents); i++ {
		torrents[i].Free = true
	}
	torrents[2].Seeders = 100
	env := newBrushDiskEnv(t, 100*gibI, torrents)
	store := filter.NewStore(newNotifyProviderDB(t))
	env.ch.filterEng = filter.NewEngine(store)
	task, err := env.ch.GetTask(1)
	if err != nil {
		t.Fatal(err)
	}
	task.FilterGroups, task.FreeOnly, task.MaxSizeMB, task.MaxSeeders = "高清", true, 2048, 10
	if err := env.ch.UpdateTask(task); err != nil {
		t.Fatal(err)
	}
	if err := env.ch.RunSelect(context.Background(), 1); err == nil || atomic.LoadInt32(env.addCalls) != 0 {
		t.Fatalf("规则缺失时不能继续刷流：%v", err)
	}
	if _, err := store.AddGroup(filter.RuleGroupInput{Name: "高清", RuleString: "1080P"}); err != nil {
		t.Fatal(err)
	}
	if err := env.ch.RunSelect(context.Background(), 1); err != nil {
		t.Fatal(err)
	}
	seeds, err := env.ch.ListSeeds(1)
	if err != nil || len(seeds) != 1 || !strings.Contains(seeds[0].Title, "Good") || atomic.LoadInt32(env.addCalls) != 1 {
		t.Fatalf("绑定规则组仍须满足仅免费、大小、做种人数限制：%+v err=%v", seeds, err)
	}
}
