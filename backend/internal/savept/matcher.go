// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

package savept

import (
	"net/url"
	"strings"

	"github.com/hxpt/ptpatronus/internal/db/models"
)

// matchCards 把监护室卡片与用户本地已配置站点比对，标注 MatchType（已绑定/可添加/未收录）。
// 已绑定（URL/域名匹配）回填 LocalSiteID/Name。优先级：URL > 域名 > 名称精确 > 名称模糊。
func matchCards(cards []SaveptSiteCard, sites []models.Site) {
	for i := range cards {
		c := &cards[i]
		best := MatchNone
		var bestID uint
		var bestName string
		for j := range sites {
			s := &sites[j]
			mt := matchOne(c, s)
			if matchRank(mt) > matchRank(best) {
				best = mt
				bestID = s.ID
				bestName = s.Name
			}
		}
		c.MatchType = best
		if best == MatchURLExact || best == MatchDomainExact {
			c.LocalSiteID = bestID
			c.LocalSiteName = bestName
		}
	}
}

func matchOne(c *SaveptSiteCard, s *models.Site) MatchType {
	// URL 完全匹配
	if c.URL != "" && s.BaseURL != "" && normURL(c.URL) == normURL(s.BaseURL) {
		return MatchURLExact
	}
	// 域名匹配
	if c.Domain != "" && extractHost(s.BaseURL) != "" && c.Domain == extractHost(s.BaseURL) {
		return MatchDomainExact
	}
	ln, cn := strings.ToLower(strings.TrimSpace(s.Name)), strings.ToLower(strings.TrimSpace(c.Name))
	if ln != "" && cn != "" {
		if ln == cn {
			return MatchNameExact
		}
		// 模糊匹配须双方都 ≥ fuzzyMinLen：PT 站名大量用「HD」「PT」「UHD」等
		// 两三字母缩写，短名 Contains 长名会把「HD」「HDT」误判成「HDHome」
		// （回归：卡名 "HD" 命中本地 "HDHome" 被标「可添加」）；双方都够长时
		// Contains 才有区分度。
		if len(ln) >= fuzzyMinLen && len(cn) >= fuzzyMinLen &&
			(strings.Contains(ln, cn) || strings.Contains(cn, ln)) {
			return MatchNameFuzzy
		}
	}
	return MatchNone
}

// fuzzyMinLen 名称模糊匹配的最短名长（字节数；中文名 2 字即 6 字节达标）。
// 低于此值的双方 Contains 判定一律不作数。
const fuzzyMinLen = 4

func matchRank(m MatchType) int {
	switch m {
	case MatchURLExact:
		return 4
	case MatchDomainExact:
		return 3
	case MatchNameExact:
		return 2
	case MatchNameFuzzy:
		return 1
	}
	return 0
}

func normURL(raw string) string {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return strings.TrimRight(strings.ToLower(raw), "/")
	}
	return strings.ToLower(u.Scheme + "://" + u.Host)
}

func extractHost(raw string) string {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return ""
	}
	return normalizeHost(u.Host)
}

// summarize 按匹配后状态汇总。
func summarize(cards []SaveptSiteCard) SaveptSummary {
	var s SaveptSummary
	seenYears := make(map[string]struct{})
	s.Total = len(cards)
	for _, c := range cards {
		switch c.Status {
		case HealthHealthy:
			s.Healthy++
		case HealthCritical:
			s.Critical++
		case HealthClosed:
			s.Closed++
		default:
			// 探测不明（probeOne 失败/上游没给状态）也必须进汇总：
			// 只数三类会让 healthy+critical+closed < total，用户看到对不上的数字
			// 却不知道为什么少——「判不出来」的量同样是要显式呈现的信息。
			s.Unknown++
		}
		switch c.MatchType {
		case MatchURLExact, MatchDomainExact:
			s.Bound++
		case MatchNameExact, MatchNameFuzzy:
			s.Available++
		case MatchNone:
			s.MpUnsupported++
		}
		switch c.SiteType {
		case TypeInternal:
			s.Internal++
		case TypeExternal:
			s.External++
		}
		if c.Status != HealthClosed && isTodayAnniversary(c.AnniversaryText) {
			s.TodayAnniv++
		}
		if c.Year != "" {
			seenYears[c.Year] = struct{}{}
		}
	}
	s.MpOwned = s.Bound
	s.MpAvailable = s.Available
	s.Years = len(seenYears)
	return s
}

// isTodayAnniversary 判断站庆文案是否表示「今天站庆」。
// 仅接受完整 token："今天站庆" 子串，或恰好为 "0天" —— 用 Contains 匹配 "0天" 会把
// 「还有10天站庆」「距站庆20天」误判成今日站庆（实测），导致头部 today_anniv 虚高。
func isTodayAnniversary(text string) bool {
	return strings.Contains(text, "今天") || strings.TrimSpace(text) == "0天"
}
