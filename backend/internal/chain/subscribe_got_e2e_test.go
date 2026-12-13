// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

package chain

// 「已获取集」追踪的端到端用例（复用 subscribe_bestversion_e2e_test.go 的夹具）。

import (
	"context"
	"sync/atomic"
	"testing"

	"github.com/hxpt/ptpatronus/internal/db/models"
	"github.com/hxpt/ptpatronus/internal/site"
)

// runGotRound 跑一轮检查并返回推送条数。
func runGotRound(t *testing.T, env *subscribeE2E, sub *models.Subscription) int {
	t.Helper()
	pushed, err := env.ch.checkWithDefaults(
		context.Background(), sub, GlobalDefaults{})
	if err != nil {
		t.Fatalf("checkWithDefaults: %v", err)
	}
	return pushed
}

// gotOf 读取订阅当前持久化的「已获取集」。
func gotOf(t *testing.T, env *subscribeE2E, sub *models.Subscription) string {
	t.Helper()
	got, err := env.subOp.Get(sub.ID)
	if err != nil {
		t.Fatal(err)
	}
	return got.GotEpisodes
}

// 整季包推过之后，同季的单集不再逐集重推。
//
// 这是「订了整季包，下载器里却又多出一堆单集」的回归：旧实现只按下载链接去重，
// 单集与整季包是两条不同的链接，每轮检查都会把搜到的单集再推一遍。
func TestPlainSeriesSeasonPackThenSinglesNotRepushed(t *testing.T) {
	env := newSubscribeE2E(t, []site.Torrent{
		seriesTorrent("Some.Show.S01.1080p.WEB-DL", "aaaa1111"),
	})
	sub := newPlainSub(t, env, "tv", "Some Show")

	if pushed := runGotRound(t, env, sub); pushed != 1 {
		t.Fatalf("第 1 轮应推整季包 1 条, pushed=%d", pushed)
	}
	if got := gotOf(t, env, sub); got != `{"S01":"pack"}` {
		t.Fatalf("推过整季包应记为 pack, got %s", got)
	}

	// 第 2 轮：站点又搜出同季的单集（与整季包是不同的下载链接）。
	env.adp.torrents = []site.Torrent{
		seriesTorrent("Some.Show.S01E03.1080p.WEB-DL", "dddd4444"),
		seriesTorrent("Some.Show.S01E07.1080p.WEB-DL", "eeee5555"),
	}
	before := atomic.LoadInt32(env.addCalls)
	if pushed := runGotRound(t, env, sub); pushed != 0 {
		t.Errorf("整季包已推过，同季单集不应再推: pushed=%d", pushed)
	}
	if atomic.LoadInt32(env.addCalls) != before {
		t.Errorf("不应调用下载器, 多推了 %d 次", atomic.LoadInt32(env.addCalls)-before)
	}
}

// 单集跨轮累积：已获取的集不重复推，新的集照推。
func TestPlainSeriesTracksEpisodesAcrossRounds(t *testing.T) {
	env := newSubscribeE2E(t, []site.Torrent{
		seriesTorrent("Some.Show.S01E01.1080p.WEB-DL", "aaaa1111"),
		seriesTorrent("Some.Show.S01E02.1080p.WEB-DL", "bbbb2222"),
	})
	sub := newPlainSub(t, env, "tv", "Some Show")

	if pushed := runGotRound(t, env, sub); pushed != 2 {
		t.Fatalf("首轮应推两集, pushed=%d", pushed)
	}
	if got := gotOf(t, env, sub); got != `{"S01":[1,2]}` {
		t.Fatalf("应记下两集, got %s", got)
	}

	// 第 2 轮：E02 换了个站点（新链接）+ 新的 E05。E02 已有 → 不推；E05 → 推。
	env.adp.torrents = []site.Torrent{
		seriesTorrent("Some.Show.S01E02.1080p.WEB-DL-OTHER", "cccc3333"),
		seriesTorrent("Some.Show.S01E05.1080p.WEB-DL", "dddd4444"),
	}
	before := atomic.LoadInt32(env.addCalls)
	if pushed := runGotRound(t, env, sub); pushed != 1 {
		t.Fatalf("第二轮只应推新的 E05, pushed=%d", pushed)
	}
	if atomic.LoadInt32(env.addCalls) != before+1 {
		t.Errorf("应只调用下载器 1 次, 实际 %d 次", atomic.LoadInt32(env.addCalls)-before)
	}
	if got := gotOf(t, env, sub); got != `{"S01":[1,2,5]}` {
		t.Fatalf("应累积到三集, got %s", got)
	}

	// 第 3 轮：没有任何新资源 → 不推，集合保持不变（幂等）。
	env.adp.torrents = []site.Torrent{
		seriesTorrent("Some.Show.S01E02.1080p.WEB-DL-OTHER", "cccc3333"),
	}
	if pushed := runGotRound(t, env, sub); pushed != 0 {
		t.Errorf("第三轮无新资源不应推送, pushed=%d", pushed)
	}
	if got := gotOf(t, env, sub); got != `{"S01":[1,2,5]}` {
		t.Errorf("无新资源时集合应保持不变, got %s", got)
	}
}

// 区间种子一次覆盖多集：推了 E01-E12 之后，其中的单集不再重推。
func TestPlainSeriesRangeCoversEpisodes(t *testing.T) {
	env := newSubscribeE2E(t, []site.Torrent{
		seriesTorrent("Some.Show.S01E01-E12.1080p.WEB-DL", "aaaa1111"),
	})
	sub := newPlainSub(t, env, "tv", "Some Show")

	if pushed := runGotRound(t, env, sub); pushed != 1 {
		t.Fatalf("应推区间包 1 条, pushed=%d", pushed)
	}
	if got := gotOf(t, env, sub); len(got) == 0 {
		t.Fatal("应记下区间覆盖的集")
	}

	env.adp.torrents = []site.Torrent{
		seriesTorrent("Some.Show.S01E04.1080p.WEB-DL", "bbbb2222"),
	}
	before := atomic.LoadInt32(env.addCalls)
	if pushed := runGotRound(t, env, sub); pushed != 0 {
		t.Errorf("区间已覆盖 E04，单集不应再推: pushed=%d", pushed)
	}
	if atomic.LoadInt32(env.addCalls) != before {
		t.Error("不应调用下载器")
	}
}

// 零散单集先到、更完整的整季包后到：包照推（比已有的更全），之后该季记为 pack。
func TestPlainSeriesPackAfterSinglesIsPushed(t *testing.T) {
	env := newSubscribeE2E(t, []site.Torrent{
		seriesTorrent("Some.Show.S01E01.1080p.WEB-DL", "aaaa1111"),
		seriesTorrent("Some.Show.S01E02.1080p.WEB-DL", "bbbb2222"),
	})
	sub := newPlainSub(t, env, "tv", "Some Show")
	if pushed := runGotRound(t, env, sub); pushed != 2 {
		t.Fatalf("首轮应推两集, pushed=%d", pushed)
	}
	env.adp.torrents = []site.Torrent{
		seriesTorrent("Some.Show.S01.1080p.WEB-DL", "cccc3333"),
	}
	if pushed := runGotRound(t, env, sub); pushed != 1 {
		t.Fatalf("更完整的整季包应照推, pushed=%d", pushed)
	}
	if got := gotOf(t, env, sub); got != `{"S01":"pack"}` {
		t.Errorf("推过整季包后应记为 pack, got %s", got)
	}
}

// 同一轮里既有区间包又有整季包：两者覆盖重叠，不应都推（用户会同时下两份）。
func TestPlainSeriesPackAndRangeInOneRoundPushOnce(t *testing.T) {
	env := newSubscribeE2E(t, []site.Torrent{
		seriesTorrent("Some.Show.S01E01-E12.1080p.WEB-DL", "aaaa1111"),
		seriesTorrent("Some.Show.S01.1080p.WEB-DL", "bbbb2222"),
	})
	sub := newPlainSub(t, env, "tv", "Some Show")
	if pushed := runGotRound(t, env, sub); pushed != 1 {
		t.Errorf("重叠的区间包与整季包应只推 1 条, pushed=%d", pushed)
	}
}

// 顺序反过来也一样：整季包在前、区间包在后，同季一轮仍只推一个。
func TestPlainSeriesPackThenRangeInOneRoundPushOnce(t *testing.T) {
	env := newSubscribeE2E(t, []site.Torrent{
		seriesTorrent("Some.Show.S01.1080p.WEB-DL", "bbbb2222"),
		seriesTorrent("Some.Show.S01E01-E12.1080p.WEB-DL", "aaaa1111"),
	})
	sub := newPlainSub(t, env, "tv", "Some Show")
	if pushed := runGotRound(t, env, sub); pushed != 1 {
		t.Errorf("整季包与区间包应只推 1 条, pushed=%d", pushed)
	}
}

// 不同季的整季包：既有的本轮去重对所有季包用同一个键（见 roundEpisodeKey），
// 所以同轮只推一个、另一季留到下一轮。这是既有设计，这里只钉住「不会丢」。
func TestPlainSeriesTwoSeasonPacksAcrossRounds(t *testing.T) {
	env := newSubscribeE2E(t, []site.Torrent{
		seriesTorrent("Some.Show.S01.1080p.WEB-DL", "aaaa1111"),
		seriesTorrent("Some.Show.S02.1080p.WEB-DL", "bbbb2222"),
	})
	sub := newPlainSub(t, env, "tv", "Some Show")
	if pushed := runGotRound(t, env, sub); pushed != 1 {
		t.Fatalf("首轮应推 1 个整季包, pushed=%d", pushed)
	}
	if pushed := runGotRound(t, env, sub); pushed != 1 {
		t.Errorf("次轮应补推另一季, pushed=%d", pushed)
	}
	got := gotOf(t, env, sub)
	if got != `{"S01":"pack","S02":"pack"}` {
		t.Errorf("两季都应记为 pack, got %s", got)
	}
}

// 区间先到、同季单集在后：单集已被区间覆盖，不推。这是顺序有利的一侧。
func TestPlainSeriesRangeFirstAbsorbsLaterSingle(t *testing.T) {
	env := newSubscribeE2E(t, []site.Torrent{
		seriesTorrent("Some.Show.S01E05E06.1080p.WEB-DL", "bbbb2222"),
		seriesTorrent("Some.Show.S01E05.1080p.WEB-DL", "aaaa1111"),
	})
	sub := newPlainSub(t, env, "tv", "Some Show")
	if pushed := runGotRound(t, env, sub); pushed != 1 {
		t.Errorf("单集已被区间覆盖，不应再推: pushed=%d", pushed)
	}
	if got := gotOf(t, env, sub); got != `{"S01":[5,6]}` {
		t.Errorf("应记下区间覆盖的两集, got %s", got)
	}
}

// 单集先到、含它的区间在后：区间里还有没获取的集（E06），照推。
//
// 这是顺序不利的一侧——系统没法预知后面有更全的资源，E05 会下两份。
// 结果仍然正确（E06 到手），这里钉住「不会因为已有一集就把整个区间判为已有」。
func TestPlainSeriesSingleFirstRangeStillPushedForNewEpisodes(t *testing.T) {
	env := newSubscribeE2E(t, []site.Torrent{
		seriesTorrent("Some.Show.S01E05.1080p.WEB-DL", "aaaa1111"),
		seriesTorrent("Some.Show.S01E05E06.1080p.WEB-DL", "bbbb2222"),
	})
	sub := newPlainSub(t, env, "tv", "Some Show")
	runGotRound(t, env, sub)
	if pushed := runGotRound(t, env, sub); pushed != 1 {
		t.Errorf("区间含未获取的 E06，应照推: pushed=%d", pushed)
	}
	if got := gotOf(t, env, sub); got != `{"S01":[5,6]}` {
		t.Errorf("应累积到两集, got %s", got)
	}
}

// 同一轮里同季的多个单集照常各推各的：多集去重不影响零散追更。
func TestPlainSeriesSinglesInOneRoundAllPushed(t *testing.T) {
	env := newSubscribeE2E(t, []site.Torrent{
		seriesTorrent("Some.Show.S01E05.1080p.WEB-DL", "aaaa1111"),
		seriesTorrent("Some.Show.S01E06.1080p.WEB-DL", "bbbb2222"),
		seriesTorrent("Some.Show.S01E07.1080p.WEB-DL", "cccc3333"),
	})
	sub := newPlainSub(t, env, "tv", "Some Show")
	if pushed := runGotRound(t, env, sub); pushed != 3 {
		t.Errorf("同轮三个单集应各推 1 条, pushed=%d", pushed)
	}
}

// 同季两个多集资源同轮出现：后一个留到下一轮推（下一轮它仍未被覆盖）。
//
// 这是「同季一轮只推一个多集资源」的已知代价：包到底覆盖到哪无法判定，
// 与其冒同时下两份的风险，不如分两轮。这里钉住「下一轮会补上、不会丢」。
func TestPlainSeriesSecondMultiEpGoesNextRound(t *testing.T) {
	env := newSubscribeE2E(t, []site.Torrent{
		seriesTorrent("Some.Show.S01E01-E06.1080p.WEB-DL", "aaaa1111"),
		seriesTorrent("Some.Show.S01E07-E12.1080p.WEB-DL", "bbbb2222"),
	})
	sub := newPlainSub(t, env, "tv", "Some Show")
	if pushed := runGotRound(t, env, sub); pushed != 1 {
		t.Fatalf("首轮同季应只推 1 个多集资源, pushed=%d", pushed)
	}
	if pushed := runGotRound(t, env, sub); pushed != 1 {
		t.Errorf("次轮应补推另一个多集资源, pushed=%d", pushed)
	}
	if pushed := runGotRound(t, env, sub); pushed != 0 {
		t.Errorf("两个都推过后不应再推, pushed=%d", pushed)
	}
}
