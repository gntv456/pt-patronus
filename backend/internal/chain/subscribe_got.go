// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

package chain

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"sort"
	"strconv"
	"strings"

	"github.com/hxpt/ptpatronus/internal/db/models"
	"github.com/hxpt/ptpatronus/internal/transfer"
)

// 非洗版剧集订阅的「已获取集」追踪。
//
// 此前去重只认下载链接：整季包推过之后，搜索结果里同季的单集（第 3、7、12 集…）
// 看起来都是「没推过的新资源」，于是一集一集再推一遍——用户订了整季包，下载器里
// 却多出一堆单集。反过来也看不到进度：订阅了一张已完结的剧，不知道还差哪几集。
//
// 这里按订阅记一份「已有哪些集」：
//
//	{"S01":[1,2,5,6],"S02":"pack"}
//
// 数字=明确已有的集号；"pack"=推过整季包（视为该季全部已有）。两者可并存。
//
// 能可靠回答的问题只有一个：**已见过的集号范围里有没有空洞**。系统不知道一部剧
// 一共多少集（元数据源不提供），所以「应有 12 集、还差 4 集」这种绝对缺口报不出来；
// 「已有 E01、E02、E05，中间缺 E03、E04」这种相对缺口是确定的。

// gotEpisodes 是「已获取集」的内存形态：季号 → 集号集合（0 = 整季包标记）。
type gotEpisodes map[int]map[int]bool

// gotPackMark 整季包标记（存在即表示该季推过整季包）。
const gotPackMark = 0

// loadGotEpisodes 反序列化；空串/脏数据回退空集（不因历史数据坏掉而中断检查）。
func loadGotEpisodes(s string) gotEpisodes {
	g := gotEpisodes{}
	s = strings.TrimSpace(s)
	if s == "" {
		return g
	}
	var raw map[string]json.RawMessage
	if err := json.Unmarshal([]byte(s), &raw); err != nil {
		return g
	}
	for seasonKey, v := range raw {
		season, ok := parseSeasonKey(seasonKey)
		if !ok {
			continue
		}
		// 整季包："pack"
		var packStr string
		if json.Unmarshal(v, &packStr) == nil && packStr == "pack" {
			g.ensure(season)[gotPackMark] = true
			continue
		}
		var eps []int
		if json.Unmarshal(v, &eps) != nil {
			continue
		}
		// 先收集再落表：全部集号非法时不要留一个空季条目（否则空集判断失效）。
		valid := make([]int, 0, len(eps))
		for _, e := range eps {
			if e > 0 {
				valid = append(valid, e)
			}
		}
		if len(valid) == 0 {
			continue
		}
		set := g.ensure(season)
		for _, e := range valid {
			set[e] = true
		}
	}
	return g
}

// saveGotEpisodes 序列化；空集返回空串。输出按季、集排序，保证同状态同字符串。
func saveGotEpisodes(g gotEpisodes) string {
	if len(g) == 0 {
		return ""
	}
	out := map[string]any{}
	for season, set := range g {
		if len(set) == 0 {
			continue
		}
		eps := make([]int, 0, len(set))
		hasPack := false
		for e := range set {
			if e == gotPackMark {
				hasPack = true
			} else {
				eps = append(eps, e)
			}
		}
		sort.Ints(eps)
		key := fmt.Sprintf("S%02d", season)
		if hasPack {
			// 整季包已覆盖该季全部：单集不必再记（与内存形态一致，见 markGot）。
			out[key] = "pack"
		} else {
			out[key] = eps
		}
	}
	b, err := json.Marshal(out)
	if err != nil {
		return ""
	}
	return string(b)
}

func (g gotEpisodes) ensure(season int) map[int]bool {
	if g[season] == nil {
		g[season] = map[int]bool{}
	}
	return g[season]
}

// parseSeasonKey 解析 "S01" 形式的季键。
func parseSeasonKey(k string) (int, bool) {
	if len(k) < 2 || (k[0] != 'S' && k[0] != 's') {
		return 0, false
	}
	n, err := strconv.Atoi(k[1:])
	if err != nil || n <= 0 {
		return 0, false
	}
	return n, true
}

// torrentCovers 描述一个种子覆盖了哪些集。
type torrentCover struct {
	season int
	eps    []int // 明确覆盖的集号
	pack   bool  // 整季包
}

// coverOf 从种子标题解析覆盖范围。ok=false 表示不是可识别的剧集资源。
//
// 区间（E01-E12）与多集（E05E06）会展开成逐集——这正是「推了全集包却只记下第一集」
// 的反面。
func coverOf(title string) (torrentCover, bool) {
	m := transfer.ParseMeta(title)
	_, pack := episodeKeys(title)
	if pack {
		if m.Season <= 0 {
			return torrentCover{}, false // 认不出季号的「整季包」无法归季
		}
		return torrentCover{season: m.Season, pack: true}, true
	}
	if m.Episode <= 0 {
		return torrentCover{}, false
	}
	season := m.Season
	if season <= 0 {
		season = 1 // 无季号的单集按第 1 季记
	}
	eps := []int{m.Episode}
	for e := m.Episode + 1; e <= m.EpEnd && e < m.Episode+500; e++ {
		eps = append(eps, e)
	}
	return torrentCover{season: season, eps: eps}, true
}

// markGot 把种子覆盖的集并入「已获取」。整季包一旦出现就吸收该季的全部单集
// （序列化时同样只留 "pack"，两边形态一致）。
func (g gotEpisodes) markGot(c torrentCover) {
	if c.pack {
		g[c.season] = map[int]bool{gotPackMark: true}
		return
	}
	if g[c.season][gotPackMark] {
		return // 已有整季包，单集不必再记
	}
	set := g.ensure(c.season)
	for _, e := range c.eps {
		set[e] = true
	}
}

// alreadyGot 报告种子覆盖的集是否已经全部获取（= 不必再推）。
// 只要有任何一集还没有，就返回 false——部分新的资源照常推送。
func (g gotEpisodes) alreadyGot(c torrentCover) bool {
	set := g[c.season]
	if set == nil {
		return false
	}
	if set[gotPackMark] {
		return true // 推过整季包：该季视为全部已有
	}
	if c.pack {
		// 候选是整季包、已有的是零散单集：不知道包覆盖到哪，不能判定为「已有」。
		return false
	}
	for _, e := range c.eps {
		if !set[e] {
			return false
		}
	}
	return len(c.eps) > 0
}

// multiEp 报告该种子是否为「覆盖多集的资源」：整季包，或展开后超过一集的区间包。
// 单集不算。
func (c torrentCover) multiEp() bool {
	return c.pack || len(c.eps) > 1
}

// missing 描述一季里的相对缺集。
type missingInfo struct {
	Season int    `json:"season"`
	Have   int    `json:"have"`
	Gaps   []int  `json:"gaps"`
	Note   string `json:"note,omitempty"`
}

// missingEpisodes 计算相对缺集：对每一季，在 1..最大已有集号 之间找空洞。
// 推过整季包的季不报缺（视为完整）；没有任何集的季不出现。
func missingEpisodes(g gotEpisodes) []missingInfo {
	var out []missingInfo
	for season, set := range g {
		if set[gotPackMark] {
			continue
		}
		max := 0
		for e := range set {
			if e != gotPackMark && e > max {
				max = e
			}
		}
		if max == 0 {
			continue
		}
		var gaps []int
		for e := 1; e <= max; e++ {
			if !set[e] {
				gaps = append(gaps, e)
			}
		}
		out = append(out, missingInfo{
			Season: season, Have: max - len(gaps), Gaps: gaps,
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Season < out[j].Season })
	return out
}

// freshGot 读取该订阅当前持久化的「已获取集」。
//
// 不直接用调用方传入的 sub.GotEpisodes：那是调用方手里的对象，可能已经陈旧
// （拿着上一轮的指针再调一次）。这里以库里的为准，调用方传新传旧都不影响判断。
// 读失败时回退到传入值——宁可按旧记录多判，也不丢掉已获取的信息。
func (c *SubscribeChain) freshGot(sub *models.Subscription) gotEpisodes {
	if cur, err := c.op.Get(sub.ID); err == nil && cur != nil {
		sub.GotEpisodes = cur.GotEpisodes
	}
	return loadGotEpisodes(sub.GotEpisodes)
}

// saveGotIfChanged 持久化「已获取集」。只在确有变化时写——
// 每轮检查都会走到这里，没新推送时不该产生写库。
func (c *SubscribeChain) saveGotIfChanged(
	subID uint, before string, g gotEpisodes,
) {
	s := saveGotEpisodes(g)
	if s == before {
		return
	}
	if err := c.op.SetGotEpisodes(subID, s); err != nil {
		slog.Warn("subscribe SetGotEpisodes failed", "sub", subID, "err", err)
	}
}
