// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

package chain

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"github.com/hxpt/ptpatronus/internal/filter"
	"github.com/hxpt/ptpatronus/internal/site"
)

// 洗版绑定优先，其次是订阅单独指定的组，最后才是全局订阅绑定。
// 读取失败不能被当成「未配置」，否则会绕过自动下载限制。
func resolveFilterGroups(
	eng *filter.Engine, raw string, bestVersion bool,
) ([]string, error) {
	if bestVersion && eng != nil {
		names, err := eng.Store().GetBindings(filter.KeyBestVersionFilterRuleGroups)
		if err != nil || len(names) > 0 {
			return names, err
		}
	}
	if groups := parsePipeList(raw); len(groups) > 0 || eng == nil {
		return groups, nil
	}
	return eng.Store().GetBindings(filter.KeySubscribeFilterRuleGroups)
}

// 自动下载前检查绑定是否仍然有效。引擎会忽略不适用的媒体类型，这是正常行为；
// 但已删除或改名的规则组不是「不适用」，此时不能丢掉用户的限制继续推种。
func filterForDownload(
	ctx context.Context, eng *filter.Engine, groups []string,
	torrents []site.Torrent, media *filter.MediaInfo,
) ([]filter.MatchedTorrent, error) {
	if eng == nil {
		return nil, fmt.Errorf("过滤规则服务不可用")
	}
	defs, err := eng.Store().GetGroups()
	if err != nil {
		return nil, err
	}
	known := make(map[string]bool, len(defs))
	for _, g := range defs {
		known[g.Name] = true
	}
	for _, name := range groups {
		if !known[strings.TrimSpace(name)] {
			return nil, fmt.Errorf("规则组 %q 不存在，请重新选择过滤规则组", name)
		}
	}
	return eng.Filter(ctx, groups, torrents, media)
}

func rankSubscription(
	ctx context.Context, eng *filter.Engine, groups string,
	bestVersion, preferPack bool, all []site.Torrent, media *filter.MediaInfo,
) ([]filter.MatchedTorrent, error) {
	names, err := resolveFilterGroups(eng, groups, bestVersion)
	if err != nil {
		return nil, err
	}
	var ranked []filter.MatchedTorrent
	if len(names) > 0 {
		ranked, err = filterForDownload(ctx, eng, names, all, media)
		if err != nil {
			return nil, err
		}
	} else {
		// 只有完全没绑定规则时才保留全部；规则零命中就是零候选。
		for _, tor := range all {
			ranked = append(ranked, filter.MatchedTorrent{Torrent: tor})
		}
	}
	// 整季包优先时仍保留同类内的规则排序，站点优先级只在同层打破平局。
	sort.SliceStable(ranked, func(i, j int) bool {
		a, b := ranked[i], ranked[j]
		if preferPack && media.Type == "tv" {
			aPack := isSeasonPackTitle(a.Torrent.Title)
			bPack := isSeasonPackTitle(b.Torrent.Title)
			if aPack != bPack {
				return aPack
			}
		}
		if a.PriOrder != b.PriOrder {
			return a.PriOrder > b.PriOrder
		}
		return a.Torrent.SitePriority > b.Torrent.SitePriority
	})
	return ranked, nil
}
