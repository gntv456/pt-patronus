// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

package chain

// 非洗版订阅的同轮去重（端到端，复用 subscribe_bestversion_e2e_test.go 的夹具）。
//
// 起因：推送循环里唯一的去重是 HitExists(订阅, 下载链接)。同一集在多个站点各是一条
// 不同链接，等于 N 个互不相干的键——一轮里全部推下去。洗版不受影响（那边靠
// 「严格更优才放行」的门控天然只推一个），所以既有端到端用例全是绿的这个缺陷没被发现：
// 它们测的都是洗版，或只有单个候选。

import (
	"context"
	"sync/atomic"
	"testing"

	"github.com/hxpt/ptpatronus/internal/db/models"
	"github.com/hxpt/ptpatronus/internal/site"
)

func seriesTorrent(name, hash string) site.Torrent {
	return site.Torrent{
		Title:       name,
		DownloadURL: "magnet:?xt=urn:btih:" + hash,
		SiteName:    "n",
	}
}

func newPlainSub(t *testing.T, env *subscribeE2E, typ, title string) *models.Subscription {
	t.Helper()
	dl, err := env.dlOp.List()
	if err != nil || len(dl) == 0 {
		t.Fatalf("downloader: %v err=%v", dl, err)
	}
	sub := &models.Subscription{
		Source: "tmdb", SourceID: "x:1", Title: title, Type: typ, Category: typ,
		Status: "subscribed", DownloaderID: dl[0].ID, // BestVersion=nil：非洗版
	}
	if err := env.subOp.Create(sub); err != nil {
		t.Fatal(err)
	}
	return sub
}

// TestPlainMoviePushesOnceAcrossCandidates 非洗版电影：同一部片在多个站点各有候选时
// 只推最优的一个。旧行为：全部推下去，用户一次下到 N 份同样的片。
func TestPlainMoviePushesOnceAcrossCandidates(t *testing.T) {
	env := newSubscribeE2E(t, []site.Torrent{
		movieTorrent("Some.Movie.2024.1080p.WEB-DL-A", "aaaa1111"),
		movieTorrent("Some.Movie.2024.1080p.WEB-DL-B", "bbbb2222"),
		movieTorrent("Some.Movie.2024.720p.WEB-DL-C", "cccc3333"),
	})
	sub := newPlainSub(t, env, "movie", "Some Movie")

	pushed, err := env.ch.checkWithDefaults(context.Background(), sub, GlobalDefaults{})
	if err != nil {
		t.Fatalf("checkWithDefaults: %v", err)
	}
	if pushed != 1 {
		t.Errorf("非洗版电影一轮只应推 1 条, pushed=%d（旧行为：每个站点各推一次）", pushed)
	}
	if got := atomic.LoadInt32(env.addCalls); got != 1 {
		t.Errorf("推给下载器次数=%d want 1", got)
	}
	got, err := env.subOp.Get(sub.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != "completed" {
		t.Errorf("非洗版电影推过即应 completed, got %q", got.Status)
	}
}

// TestPlainSeriesOnePerEpisode 非洗版剧集：同一集的多个站点候选只推一个；
// 不同集各推一个（不能为了去重把 E06、E07 也吞掉）。
func TestPlainSeriesOnePerEpisode(t *testing.T) {
	env := newSubscribeE2E(t, []site.Torrent{
		seriesTorrent("Some.Show.S01E05.1080p.WEB-DL-A", "aaaa1111"),
		seriesTorrent("Some.Show.S01E05.1080p.WEB-DL-B", "bbbb2222"),
		seriesTorrent("Some.Show.S01E05.720p.WEB-DL-C", "cccc3333"),
		seriesTorrent("Some.Show.S01E06.1080p.WEB-DL-A", "dddd4444"),
		seriesTorrent("Some.Show.S01E07.1080p.WEB-DL-A", "eeee5555"),
	})
	sub := newPlainSub(t, env, "tv", "Some Show")

	pushed, err := env.ch.checkWithDefaults(context.Background(), sub, GlobalDefaults{})
	if err != nil {
		t.Fatalf("checkWithDefaults: %v", err)
	}
	if pushed != 3 {
		t.Errorf("E05/E06/E07 各一条共 3 条, pushed=%d（旧行为：E05 推 3 次，共 5 条）", pushed)
	}
	if got := atomic.LoadInt32(env.addCalls); got != 3 {
		t.Errorf("推给下载器次数=%d want 3", got)
	}
}

// TestPlainSeriesOneSeasonPack 整季包同理：同一季的多个整季包只推一个。
func TestPlainSeriesOneSeasonPack(t *testing.T) {
	env := newSubscribeE2E(t, []site.Torrent{
		seriesTorrent("Some.Show.S01.1080p.WEB-DL-A", "aaaa1111"),
		seriesTorrent("Some.Show.S01.1080p.WEB-DL-B", "bbbb2222"),
	})
	sub := newPlainSub(t, env, "tv", "Some Show")

	pushed, err := env.ch.checkWithDefaults(context.Background(), sub, GlobalDefaults{})
	if err != nil {
		t.Fatalf("checkWithDefaults: %v", err)
	}
	if pushed != 1 {
		t.Errorf("整季包一轮只应推 1 条, pushed=%d", pushed)
	}
}

// TestRoundEpisodeKey 同轮去重用的集标识。端到端层面测不到「未识别集号的候选不被
// 吞掉」——这类候选在标题匹配环节就到不了推送循环——所以把这条保证钉在纯函数上。
func TestRoundEpisodeKey(t *testing.T) {
	cases := []struct{ title, want string }{
		{"Some.Show.S01E05.1080p", "S01E05"},
		{"Some.Show.S02E07.720p.WEB-DL", "S02E07"},
		{"Some.Show.E05.1080p", "E05"},
		{"Some.Show.S01.1080p", "season"}, // 整季包
		{"Some.Show.S02.720p", "season"},  // 与上一条同键：同一轮只推一个整季包
		{"Some.Movie.2024.1080p", ""},     // 电影：不参与
		{"Some.Show.1080p.WEB-DL-A", ""},  // 无季集标记：不参与（不能当成同一集）
	}
	for _, c := range cases {
		if got := roundEpisodeKey(c.title); got != c.want {
			t.Errorf("roundEpisodeKey(%q) = %q, want %q", c.title, got, c.want)
		}
	}
	// 不同集必须是不同的键，否则去重会把 E06 当成 E05 吞掉。
	if a, b := roundEpisodeKey("X.Show.S01E05.1080p"), roundEpisodeKey("X.Show.S01E06.1080p"); a == b || a == "" {
		t.Errorf("不同集应得到不同的非空键, got %q / %q", a, b)
	}
}
