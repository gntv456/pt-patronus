// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

package chain

import (
	"reflect"
	"testing"
)

// 序列化往返：同一状态写出同一字符串；"pack" 与单集列表两种形态都能读回。
func TestGotEpisodes_RoundTrip(t *testing.T) {
	g := gotEpisodes{}
	g.markGot(torrentCover{season: 1, eps: []int{1, 2, 5}})
	g.markGot(torrentCover{season: 2, pack: true})
	s := saveGotEpisodes(g)
	want := `{"S01":[1,2,5],"S02":"pack"}`
	if s != want {
		t.Fatalf("save: got %s, want %s", s, want)
	}
	back := loadGotEpisodes(s)
	if !reflect.DeepEqual(g, back) {
		t.Errorf("round trip: got %#v, want %#v", back, g)
	}
	if saveGotEpisodes(gotEpisodes{}) != "" {
		t.Error("空集应序列化为空串")
	}
}

// 脏数据不 panic，回退空集。
func TestGotEpisodes_LoadDirty(t *testing.T) {
	dirty := []string{
		"", "  ", "not json", `{"S01":"whatever"}`, `{"X1":[1]}`, `{"S01":[0,-3]}`,
	}
	for _, s := range dirty {
		g := loadGotEpisodes(s)
		if len(g) != 0 {
			t.Errorf("loadGotEpisodes(%q) 应为空，got %#v", s, g)
		}
	}
}

// 整季包吸收单集：之后同一季的单集不再单独记录。
func TestGotEpisodes_PackAbsorbsSingles(t *testing.T) {
	g := gotEpisodes{}
	g.markGot(torrentCover{season: 1, eps: []int{3}})
	g.markGot(torrentCover{season: 1, pack: true})
	g.markGot(torrentCover{season: 1, eps: []int{7}})
	if s := saveGotEpisodes(g); s != `{"S01":"pack"}` {
		t.Errorf("整季包应吸收单集，got %s", s)
	}
	if len(g[1]) != 1 || !g[1][gotPackMark] {
		t.Errorf("内存形态应只剩 pack 标记，got %#v", g[1])
	}
}

// 从真实标题解析覆盖范围：单集、区间、多集、整季包、非剧集。
func TestCoverOf(t *testing.T) {
	cases := []struct {
		title  string
		ok     bool
		season int
		eps    []int
		pack   bool
	}{
		{"Show.S01E05.1080p.mkv", true, 1, []int{5}, false},
		{"Show.S02E01-E12.1080p.mkv", true, 2, epsRange(1, 12), false},
		{"Show.S01E05E06.1080p.mkv", true, 1, []int{5, 6}, false},
		{"Show.E07.1080p.mkv", true, 1, []int{7}, false}, // 无季号按第 1 季
		{"进击的巨人.第05集.1080p.mp4", true, 1, []int{5}, false},
		{"Show.S01.1080p.mkv", true, 1, nil, true},
		{"Inception.2010.1080p.mkv", false, 0, nil, false},
	}
	for _, c := range cases {
		got, ok := coverOf(c.title)
		if ok != c.ok {
			t.Errorf("%q: ok=%v, want %v", c.title, ok, c.ok)
			continue
		}
		if !ok {
			continue
		}
		same := got.season == c.season && got.pack == c.pack &&
			reflect.DeepEqual(got.eps, c.eps)
		if !same {
			t.Errorf("%q: got %+v", c.title, got)
		}
	}
}

// alreadyGot：覆盖的集全部已有才算「已有」；有任何一集没有就还要推。
func TestGotEpisodes_AlreadyGot(t *testing.T) {
	g := gotEpisodes{}
	g.markGot(torrentCover{season: 1, eps: []int{1, 2, 5, 6}})

	if !g.alreadyGot(torrentCover{season: 1, eps: []int{2}}) {
		t.Error("已有的单集应判为已获取")
	}
	if g.alreadyGot(torrentCover{season: 1, eps: []int{2, 3}}) {
		t.Error("部分新（含缺的 E03）的候选不应判为已获取")
	}
	if g.alreadyGot(torrentCover{season: 1, eps: []int{9}}) {
		t.Error("没见过的集不应判为已获取")
	}
	if g.alreadyGot(torrentCover{season: 1, pack: true}) {
		t.Error("已有零散单集时，整季包不应判为已获取（不知道包覆盖到哪）")
	}
	if g.alreadyGot(torrentCover{season: 2, eps: []int{1}}) {
		t.Error("别的季不应判为已获取")
	}

	// 推过整季包后：该季的单集与整季包都算已有。
	g.markGot(torrentCover{season: 1, pack: true})
	if !g.alreadyGot(torrentCover{season: 1, eps: []int{3}}) {
		t.Error("推过整季包后，同季单集应判为已获取")
	}
	if !g.alreadyGot(torrentCover{season: 1, pack: true}) {
		t.Error("推过整季包后，同季整季包应判为已获取")
	}
}

// 相对缺集：只在已见过的集号范围里找空洞；整季包的季不报缺。
func TestMissingEpisodes(t *testing.T) {
	g := gotEpisodes{}
	g.markGot(torrentCover{season: 1, eps: []int{1, 2, 5, 6}})
	g.markGot(torrentCover{season: 2, pack: true})
	g.markGot(torrentCover{season: 3, eps: []int{4}})

	got := missingEpisodes(g)
	want := []missingInfo{
		{Season: 1, Have: 4, Gaps: []int{3, 4}},
		{Season: 3, Have: 1, Gaps: []int{1, 2, 3}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("missing: got %#v, want %#v", got, want)
	}

	// 连续无缺口的季：Gaps 为空。
	g2 := gotEpisodes{}
	g2.markGot(torrentCover{season: 1, eps: []int{1, 2, 3}})
	m := missingEpisodes(g2)
	if len(m) != 1 || len(m[0].Gaps) != 0 || m[0].Have != 3 {
		t.Errorf("连续无缺口: got %#v", m)
	}
}

// epsRange 生成 [a,b] 的连续整数（测试字面量用）。
func epsRange(a, b int) []int {
	out := make([]int, 0, b-a+1)
	for i := a; i <= b; i++ {
		out = append(out, i)
	}
	return out
}
