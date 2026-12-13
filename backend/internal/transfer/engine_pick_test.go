// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

package transfer

import (
	"context"
	"testing"

	"github.com/hxpt/ptpatronus/internal/media"
)

func cand(title string, year int, names ...string) media.MediaInfo {
	return media.MediaInfo{Title: title, Year: year, Names: names}
}

// 信息不足（没有年份、标题也分不出高下）时保持搜索接口原本的顺序。
func TestPickBestResult_KeepsFirstWhenTied(t *testing.T) {
	results := []media.MediaInfo{cand("Alpha", 0), cand("Beta", 0)}
	got, why := pickBestResult(results, Meta{Title: "Gamma"})
	if got != &results[0] {
		t.Errorf("并列时应保持原顺序，选了 %q", got.Title)
	}
	if why != "first result" {
		t.Errorf("why: got %q", why)
	}
}

// 年份把同名翻拍区分开：1988 年的文件不该认成 2018 年的那部。
func TestPickBestResult_YearDisambiguatesRemake(t *testing.T) {
	results := []media.MediaInfo{
		cand("The House", 2018), // 搜索接口排第一，但年份不对
		cand("The House", 1988),
	}
	got, why := pickBestResult(results, Meta{Title: "The House", Year: 1988})
	if got != &results[1] {
		t.Errorf("应按年份选 1988 那部，选了 %d 年的", got.Year)
	}
	if why != "better title/year match" {
		t.Errorf("why: got %q", why)
	}
}

// 差一年算吻合：发行年与制作年差一年是常态，不该因此翻盘。
func TestPickBestResult_YearWithinOneIsFine(t *testing.T) {
	results := []media.MediaInfo{cand("The House", 1989), cand("The House", 2001)}
	got, _ := pickBestResult(results, Meta{Title: "The House", Year: 1988})
	if got != &results[0] {
		t.Errorf("差一年应算吻合，选了 %d 年的", got.Year)
	}
}

// 标题把同名不同片区分开：文件名是中文译名时，靠别名对上。
func TestPickBestResult_TitleViaAlias(t *testing.T) {
	results := []media.MediaInfo{
		cand("Journey to the West", 0), // 同名但不是这部
		cand("西游降魔篇", 0, "Journey to the West"),
	}
	got, _ := pickBestResult(results, Meta{Title: "西游降魔篇"})
	if got != &results[1] {
		t.Errorf("应按标题/别名选第二部，选了 %q", got.Title)
	}
}

// 年份与标题意见相左时标题权重大（年份可能解析自发行年份，标题更可信）。
func TestPickBestResult_TitleOutweighsYear(t *testing.T) {
	results := []media.MediaInfo{
		cand("Other Movie", 2010), // 年份对，标题完全不对
		cand("Inception", 2012),   // 标题完全对，年份差 2
	}
	got, _ := pickBestResult(results, Meta{Title: "Inception", Year: 2010})
	if got != &results[1] {
		t.Errorf("标题完全吻合应优先，选了 %q", got.Title)
	}
}

// 候选为空返回 nil，不 panic。
func TestPickBestResult_Empty(t *testing.T) {
	got, why := pickBestResult(nil, Meta{Title: "x"})
	if got != nil || why != "" {
		t.Errorf("空候选应返回 nil, got %v %q", got, why)
	}
}

// 归一化：大小写、标点、空白不影响比较。
func TestNormalizeTitle(t *testing.T) {
	cases := map[string]string{
		"Spider-Man: No Way Home": "spidermannowayhome",
		"SPIDER-MAN  No Way Home": "spidermannowayhome",
		"西游·降魔篇":                  "西游降魔篇",
		"  ":                      "",
	}
	for in, want := range cases {
		if got := normalizeTitle(in); got != want {
			t.Errorf("normalizeTitle(%q)=%q, want %q", in, got, want)
		}
	}
}

// 二元组重合度：相同串为 1，完全不同为 0，单字符不 panic。
func TestBigramOverlap(t *testing.T) {
	if got := bigramOverlap("abcd", "abcd"); got != 1 {
		t.Errorf("相同串应为 1, got %v", got)
	}
	if got := bigramOverlap("abcd", "wxyz"); got != 0 {
		t.Errorf("完全不同应为 0, got %v", got)
	}
	if got := bigramOverlap("a", "a"); got != 0 {
		t.Errorf("单字符应为 0, got %v", got)
	}
}

// multiRecognizer 是返回多个候选的搜索源（Detail 原样返回指定那一条）。
type multiRecognizer struct {
	results []media.MediaInfo
}

func (m multiRecognizer) Search(context.Context, string, int, string) ([]media.MediaInfo, error) {
	return m.results, nil
}

func (m multiRecognizer) Detail(_ context.Context, _, id string) (*media.MediaInfo, error) {
	for i := range m.results {
		if m.results[i].SourceID == id {
			return &m.results[i], nil
		}
	}
	return nil, nil
}

// TestRecognizeMedia_PicksByYearNotFirstResult 走真实的识别路径：
// 搜索接口把同名的 2018 版排在第一个，文件名是 1988 年的——必须认成 1988 版。
//
// 这条测试守的是接线：把 recognizeMedia 改回 results[0] 它必须失败
// （只测 pickBestResult 函数本身的话，接线丢了也不会有人发现）。
func TestRecognizeMedia_PicksByYearNotFirstResult(t *testing.T) {
	results := []media.MediaInfo{
		{Source: "tmdb", SourceID: "new", Title: "The House", Year: 2018},
		{Source: "tmdb", SourceID: "old", Title: "The House", Year: 1988},
	}
	eng := NewEngine(multiRecognizer{results: results}, nil, nil, nil, nil)

	// 文件名带 1988 年：择优靠的就是从文件名解析出的年份。
	videos := []FileInput{{Path: "/downloads/The.House.1988.1080p.BluRay.mkv"}}
	mi := eng.recognizeMedia(context.Background(), ProcessInput{}, videos)

	if mi == nil {
		t.Fatal("应识别出媒体")
	}
	if mi.SourceID != "old" {
		t.Errorf("应按年份认成 1988 版，got %q（%d 年）", mi.SourceID, mi.Year)
	}
}
