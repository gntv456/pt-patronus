// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

package transfer

import (
	"strings"
	"unicode"

	"github.com/hxpt/ptpatronus/internal/media"
)

// 搜索结果的择优：不盲取 results[0]。
//
// 搜索接口按相关度排序，但「相关度」不等于「就是这部片」。同名作品很常见
// （翻拍、不同国家的同名剧、电影与衍生剧），results[0] 认错的后果是整部片
// 被整理进错误的媒体库目录、刮削成别人的元数据。
//
// 评分只看两样能确定的东西：
//
//	年份   文件名里解析出的年份与候选年份吻合得越近分越高（差 1 年内算吻合，
//	       发行年与制作年差一年是常态）。文件名没有年份时这一项不计。
//	标题   文件名解析出的片名与候选的标题/原名/别名做归一化比较：完全相等 >
//	       一方包含另一方 > 字符重合度。
//
// 两者都拉不开差距时保持搜索接口原本的顺序（下标小者优先）——搜索源的相关度
// 排序在信息不足时仍是最好的线索，这里不替它做决定。

// pickBestResult 从候选里挑出最匹配文件名元信息的一条。候选为空时返回 nil。
//
// 第 2 个返回值说明做了什么决定，进日志方便排查「为什么认成了这部」。
func pickBestResult(
	results []media.MediaInfo, meta Meta, keywords ...string,
) (*media.MediaInfo, string) {
	if len(results) == 0 {
		return nil, ""
	}
	titles := append([]string{meta.Title}, keywords...)
	bestIdx, bestScore := 0, candidateScore(results[0], meta, titles)
	for i := 1; i < len(results); i++ {
		if s := candidateScore(results[i], meta, titles); s > bestScore+scoreEpsilon {
			bestIdx, bestScore = i, s
		}
	}
	chosen := &results[bestIdx]
	why := "first result"
	if bestIdx != 0 {
		why = "better title/year match"
	}
	return chosen, why
}

// scoreEpsilon 两个分数相差小于它视为并列（浮点比较容差）。
const scoreEpsilon = 1e-9

// candidateScore 给单个候选打分。年份最多 1 分，标题最多 2 分。
func candidateScore(c media.MediaInfo, meta Meta, titles []string) float64 {
	return yearScore(c, meta) + titleScore(c, titles)
}

// yearScore 年份吻合度。文件名没有年份、或候选没有年份时返回 0（不参与比较）。
//
// 注意 0 分在「有年份信息」时意味着完全不吻合，在「没有年份信息」时意味着不计分——
// 两种情况对所有候选是一样的，所以比较结果不受影响。
func yearScore(c media.MediaInfo, meta Meta) float64 {
	if meta.Year <= 0 || c.Year <= 0 {
		return 0
	}
	d := absInt(c.Year - meta.Year)
	switch {
	case d == 0:
		return 1
	case d == 1:
		return 0.9
	default:
		return 0
	}
}

// titleScore 标题吻合度。比较的是归一化后的串（大小写、标点、空白全部抹平）。
// titleScore 取「候选的各个标题」与「文件的各个标题线索」之间吻合度最高的一对。
func titleScore(c media.MediaInfo, titles []string) float64 {
	have := make([]string, 0, len(c.Names)+2)
	for _, name := range c.Names {
		have = append(have, normalizeTitle(name))
	}
	have = append(have, normalizeTitle(c.Title), normalizeTitle(c.OriginalTitle))
	best := 0.0
	for _, w := range titles {
		want := normalizeTitle(w)
		for _, h := range have {
			best = max(best, titlePairScore(want, h))
		}
	}
	return best
}

// titlePairScore 两个归一化标题的吻合度：相等 2 分，包含 1.5 分，重合度 0~1 分。
func titlePairScore(a, b string) float64 {
	if a == "" || b == "" {
		return 0
	}
	if a == b {
		return 2
	}
	if strings.Contains(a, b) || strings.Contains(b, a) {
		return 1.5
	}
	return bigramOverlap(a, b)
}

// bigramOverlap 两个串的字符二元组重合度（Dice 系数，0~1）。
// 对中日韩标题同样适用：不按词切分，只看相邻字符。
func bigramOverlap(a, b string) float64 {
	ga, gb := bigrams(a), bigrams(b)
	if len(ga) == 0 || len(gb) == 0 {
		// 单字符标题：相等才算重合（上面已处理相等的情况）。
		return 0
	}
	shared := 0
	for g := range ga {
		if gb[g] {
			shared++
		}
	}
	return 2 * float64(shared) / float64(len(ga)+len(gb))
}

// bigrams 取字符串的字符二元组集合。
func bigrams(s string) map[string]bool {
	r := []rune(s)
	out := make(map[string]bool, len(r))
	for i := 0; i+1 < len(r); i++ {
		out[string(r[i:i+2])] = true
	}
	return out
}

// normalizeTitle 标题归一化：小写、去掉标点与空白（中英文标点都算）。
func normalizeTitle(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func absInt(n int) int {
	if n < 0 {
		return -n
	}
	return n
}
