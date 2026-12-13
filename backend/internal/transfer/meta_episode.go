// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

package transfer

import (
	"regexp"
	"strings"
)

// 集数识别（ParseMeta 的季集部分抽到这里，meta.go 只做调用）。
//
// 支持的写法，按优先级：
//
//	S01E02  S02E01E03  S02E01-E03   标准季集（含多集/区间）
//	S01                              季包
//	E05  EP05  E05-E06  E05E06       无季的集号（含 EP 前缀、多集/区间）
//	第05集  第05-06集  第5集           中文集号（含区间）
//	标题 - 12                          动漫绝对集数
//
// EpEnd 是多集/区间的末集（单集为 0）。Episodes 是给用户看的展示串。

// epTail 是首集之后的「末集」写法，二选一且分隔符不可省略：
//
//	区间：E01-E03 / E01-03 / E01~03      多集：E05E06
//
// 两道校验，缺一不可：
//
//   - 分隔符不可省略——否则紧跟着的 1080p 里的 108 会被当成末集
//     （S02E05.1080p → S02E05-E108）；
//   - 末集必须是完整数字（后面不能再接字母）——否则编码标记会被当成末集：
//     S02E05-10bit / S02E05 - 10 bit 里的 10 是色深不是集号。
//
// 三个捕获组按「带 E 的区间 / 不带 E 的区间 / 多集」排列，同一时刻只有一个非空。
//
// 末集「必须是完整数字」不在这里做（10bit 里的 10 不是集号）：往正则里加约束
// 会连同「没有末集」的情形一起约束，S02E05、E05E06 这类最常见的写法反而不识别。
// 这道校验放在 epEnd 里后验。
const epTail = `(?:\s*[-~]\s*(?:E(\d{1,3})|(\d{1,3}))|E(\d{1,3}))?`

var (
	// reTVEpisode 标准季集：S(季)E(首集)。
	reTVEpisode = regexp.MustCompile(`(?i)S(\d{1,2})\s*E(\d{1,3})` + epTail)
	// reBareEpisode 无季集号：E 或 EP 前缀。
	reBareEpisode = regexp.MustCompile(`(?i)\bEP?(\d{1,3})` + epTail)
	// zhEpHead / zhEpTail 中文集号的「首集」「到末集」两个片段：
	//   首集：第 05 集        到末集：- 第 06 集 / ~06 集 / 至第06集
	zhEpHead = `第\s*(\d{1,4})\s*(?:集)?`
	zhEpTail = `(?:\s*[-~至到]\s*第?\s*(\d{1,4})\s*(?:集)?)?`
	// reZhEpisode 中文集号（宽松）：「第5集」「第05集」「第05-06集」「第05集至第06集」。
	reZhEpisode = regexp.MustCompile(zhEpHead + zhEpTail)
	// reZhEpisodeUnit 中文集号（严格）：后面必须紧跟「集」或到另一个「第N集」的区间。
	// 单独的「第5」不算——可能是「第5季」「第5期」。
	reZhEpisodeUnit = regexp.MustCompile(
		`第\s*\d{1,4}\s*(?:集|[-~至到]\s*第?\s*\d{1,4}\s*集)`)
)

// epMatch 是一次集数识别的结果。
type epMatch struct {
	season int
	first  int
	last   int // 0 = 单集
}

// findEpisode 从（已把 . _ 换成空格的）标题里识别季集。ok=false 表示没识别到。
func findEpisode(stem string) (epMatch, bool) {
	if g := reTVEpisode.FindStringSubmatchIndex(stem); g != nil {
		li := lastIdx(g, 3)
		first := sub(stem, g, 2)
		m := epMatch{season: atoiSafe(sub(stem, g, 1)), first: atoiSafe(first)}
		m.last = epEnd(sub(stem, g, li), first, tailCh(stem, g, li))
		return m, true
	}
	if g := reSeasonPack.FindStringSubmatch(stem); g != nil {
		return epMatch{season: atoiSafe(g[1])}, true
	}
	if g := reBareEpisode.FindStringSubmatchIndex(stem); g != nil &&
		!digitsRunOn(stem, g[3]) {
		li := lastIdx(g, 2)
		first := sub(stem, g, 1)
		m := epMatch{first: atoiSafe(first)}
		m.last = epEnd(sub(stem, g, li), first, tailCh(stem, g, li))
		return m, true
	}
	if reZhEpisodeUnit.MatchString(stem) {
		if g := reZhEpisode.FindStringSubmatch(stem); g != nil {
			m := epMatch{first: atoiSafe(g[1])}
			m.last = epEnd(g[2], g[1], 0) // 中文末集后是「集」字，不是 ASCII 字母
			return m, true
		}
	}
	if g := reEpisodeAbsolute.FindStringSubmatch(stem); g != nil {
		return epMatch{first: atoiSafe(g[1])}, true
	}
	return epMatch{}, false
}

// lastIdx 返回从第 from 个捕获组起、第一个已匹配（非空）的那一个的下标。
// 越界即停：reTVEpisode 的末集组是 3/4/5，reBareEpisode 没有季号组，是 2/3/4。
// 都未匹配返回 0（调用方按「没有末集」处理）。
func lastIdx(g []int, from int) int {
	for i := from; 2*i+1 < len(g); i++ {
		if g[2*i] >= 0 {
			return i
		}
	}
	return 0
}

// sub 取第 i 个捕获组的文本（未匹配则空串）。
func sub(s string, g []int, i int) string {
	if i == 0 || g[2*i] < 0 {
		return ""
	}
	return s[g[2*i]:g[2*i+1]]
}

// tailCh 返回第 i 个捕获组结束处的「后随形态」：
//
//	tailNone   行尾，或后面不是「编码标记 / 下一个集号」
//	tailWord   编码标记——紧跟字母（10bit / 8bit / 6ch），或跳过空格后紧跟 bit
//	           （"10 bit"）
//	tailNextEp 字母 E 且其后是数字——下一个集号（S01E01E02E03 里的 E02 之后是 E03）
//
// 未匹配返回 tailNone（调用方按「没有末集」处理）。
func tailCh(s string, g []int, i int) byte {
	if i == 0 || g[2*i] < 0 {
		return tailNone
	}
	end := g[2*i+1]
	if end >= len(s) {
		return tailNone
	}
	if (s[end] == 'E' || s[end] == 'e') && end+1 < len(s) && isDigit(s[end+1]) {
		return tailNextEp
	}
	if isASCIILetter(s[end]) {
		return tailWord
	}
	// "10 bit"：末集数字与 bit 之间隔了空格。只认 bit 这一个词——
	// "10 x264" 之类不会走到这里（x 不是数字，正则不会把 264 当末集）。
	if rest := strings.TrimLeft(s[end:], " "); len(rest) >= 3 {
		if strings.EqualFold(rest[:3], "bit") {
			return tailWord
		}
	}
	return tailNone
}

func isDigit(b byte) bool { return b >= '0' && b <= '9' }

// digitsRunOn 报告串在 end 处是否还是数字——即「end 之前的那串数字没在这里结束」。
// 裸 E 分支用它守住首集数字的边界：E051080p 读成 E051、E1080p 读成 E108、
// E1234 读成 E123，都是数字被截断。旧正则的尾部 \b 就是这个语义，换成可选的
// epTail 之后丢了。S01E05 有季号锚定，不存在这种粘连，不用管。
func digitsRunOn(s string, end int) bool {
	return end < len(s) && isDigit(s[end])
}

// isASCIILetter 报告字节是否为英文字母。
func isASCIILetter(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z')
}

// 后随形态的三个取值（见 tailCh）。
const (
	tailNone   = 0
	tailWord   = 1
	tailNextEp = 2
)

// epEnd 把「末集」捕获组换算成数字。三种情况视为单集（返回 0）：
//
//   - 没有末集；
//   - 末集不大于首集——旧实现把单个 E05 开头的 E0 当成「第一集」，展示成 E0E5；
//   - 末集后面紧跟着编码标记（tailWord）：S02E05-10bit / S02E05 - 10 bit 里的
//     10 是色深不是集号。当成末集的话，这一颗种子会被当成「已有第 5~10 集」，
//     真正的 E06~E10 就此漏推。
//
// 末集后面紧跟另一个集号（tailNextEp，连续多集）不算编码标记。
func epEnd(raw, firstRaw string, tail byte) int {
	if raw == "" {
		return 0
	}
	last, first := atoiSafe(raw), atoiSafe(firstRaw)
	if last <= first || tail == tailWord {
		return 0
	}
	return last
}

// applyEpisode 把识别结果写进 Meta（含展示串）。
func (m *Meta) applyEpisode(e epMatch) {
	m.Season, m.Episode, m.EpEnd = e.season, e.first, e.last
	m.IsTV = true
	m.SeasonEpisode = formatSeasonEpisode(e.season, e.first)
	m.Seasons = formatSeason(e.season)
	switch {
	case e.first <= 0:
		m.Episodes = m.SeasonEpisode // 季包 → S01
	case e.last > 0:
		m.Episodes = epRangeLabel(e.season, e.first, e.last)
	default:
		m.Episodes = m.SeasonEpisode
	}
}

// epRangeLabel 生成多集/区间的展示串：S02E01-E03 / E05-E06。
func epRangeLabel(season, first, last int) string {
	head := "E"
	if season > 0 {
		head = "S" + pad2(season) + "E"
	}
	return head + pad2(first) + "-E" + pad2(last)
}

// episodeCutPatterns 返回「片名到此为止」的各标记（标题清洗时逐个截断）。
func episodeCutPatterns() []*regexp.Regexp {
	return []*regexp.Regexp{
		reTVEpisode, reSeasonPack, reBareEpisode, reEpisodeAbsolute,
	}
}

// zhEpisodeCut 返回中文集号在标题里的起始位置（-1 = 没有），供标题清洗截断片名。
// 用严格模式定位：「第5季」不是集号，不能从片名里切掉。
func zhEpisodeCut(stem string) int {
	if loc := reZhEpisodeUnit.FindStringIndex(stem); loc != nil {
		return loc[0]
	}
	return -1
}
