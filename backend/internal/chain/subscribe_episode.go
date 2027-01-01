// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

package chain

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/hxpt/ptpatronus/internal/transfer"
)

// loadEpisodePriority 反序列化按集 PriOrder（{"S01E02":80}）；脏数据/空回退空 map。
func loadEpisodePriority(s string) map[string]int {
	m := map[string]int{}
	if strings.TrimSpace(s) == "" {
		return m
	}
	if err := json.Unmarshal([]byte(s), &m); err != nil || m == nil {
		return map[string]int{}
	}
	// 旧版无季号的单集用 E05 作键。coverOf 统一将这类资源归入第一季，
	// 合并时保留更高画质，避免升级后把已获取的集再下一遍。
	for key, pri := range m {
		if strings.HasPrefix(key, "E") {
			first := "S01" + key
			if cur, ok := m[first]; !ok || pri > cur {
				m[first] = pri
			}
			delete(m, key)
		}
	}
	return m
}

// saveEpisodePriority 序列化按集 PriOrder；空 map 返回 ""。
func saveEpisodePriority(m map[string]int) string {
	if len(m) == 0 {
		return ""
	}
	b, err := json.Marshal(m)
	if err != nil {
		return ""
	}
	return string(b)
}

// roundEpisodeKey 给「本轮已推」去重用的集标识：整季包→"season"，单集→其 SxxExx，
// 识别不出（电影 / 无季集）→""。返回空串表示该候选不参与同轮去重。
func roundEpisodeKey(title string) string {
	keys, seasonPack := episodeKeys(title)
	if seasonPack {
		return "season"
	}
	if len(keys) == 0 {
		return ""
	}
	return keys[0]
}

// episodeKeys 从种子标题解析其覆盖的集（SxxExx 形式）。
// 返回 (keys, seasonPack)：单集→keys=["S01E02"]；整季包（S01 或仅有季号）→seasonPack=true；
// 电影/不可解析→keys=nil, seasonPack=false。
func episodeKeys(title string) (keys []string, seasonPack bool) {
	m := transfer.ParseMeta(title)
	se := m.SeasonEpisode
	if se == "" {
		if m.Season > 0 {
			return nil, true
		}
		return nil, false
	}
	// 纯季号（"S01" 无 E 部分）= 整季包
	if !strings.Contains(se, "E") {
		return nil, true
	}
	return []string{se}, false
}

// isSeasonPackTitle 标题是否为整季包（S01 无集号或仅有季号），复用 episodeKeys。
// BestVersionFull 整季包优先排序用。
func isSeasonPackTitle(title string) bool {
	_, pack := episodeKeys(title)
	return pack
}

// interestedMovie 电影洗版门控（与剧集的「未记录过 → 放行首版」同语义）。
//   - pri>0：候选画质等级须严格优于已记录的最优 currentPriority；
//   - pri<=0：没有画质信息（未配过滤规则组时 ranked 的 PriOrder 全为 0）——此时只有该订阅
//     还没推过任何种子才放行首版建立基线。旧实现只有 `pri <= currentPriority → continue`，
//     于是勾了「优先最佳版本」却没配规则组的电影订阅一条都不下、也不通知。
func interestedMovie(currentPriority, pri int, hasBaseline bool) bool {
	if pri <= 0 {
		return !hasBaseline
	}
	return pri > currentPriority
}

// 整季包以 S01 为该季画质基线，单集和区间包用 S01E01 等键记录更高画质。
// 不能用 pri > 0 判断是否推过：没配规则时首版的优先级就是 0。
func (c torrentCover) improves(epPri map[string]int, pri int) bool {
	season := fmt.Sprintf("S%02d", c.season)
	if base, ok := epPri[season]; ok {
		if c.pack {
			return pri > base
		}
		if pri <= base {
			return false
		}
	}
	if c.pack {
		seen := false
		for k, cur := range epPri {
			if !strings.HasPrefix(k, season+"E") {
				continue
			}
			seen = true
			if pri > cur {
				return true
			}
		}
		return !seen
	}
	for _, ep := range c.eps {
		if cur, ok := epPri[fmt.Sprintf("%sE%02d", season, ep)]; !ok || pri > cur {
			return true
		}
	}
	return false
}

// 只更新当前季，且不降低已有的单集画质。
func (c torrentCover) recordPriority(epPri map[string]int, pri int) {
	season := fmt.Sprintf("S%02d", c.season)
	if c.pack {
		if base, ok := epPri[season]; !ok || pri > base {
			epPri[season] = pri
		}
		for k, cur := range epPri {
			if strings.HasPrefix(k, season+"E") && pri > cur {
				epPri[k] = pri
			}
		}
		return
	}
	for _, ep := range c.eps {
		k := fmt.Sprintf("%sE%02d", season, ep)
		if cur, ok := epPri[k]; !ok || pri > cur {
			epPri[k] = pri
		}
	}
}
