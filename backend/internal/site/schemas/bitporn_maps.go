// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

package schemas

import (
	"math"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/hxpt/ptpatronus/internal/site"
)

// 本文件照译上游契约 defs/bitporn.ts 的常量表与行 → Torrent/profile 翻译纯函数，
// 标识符统一加 bitPorn 前缀，避免与同包并行开发的其它站点适配器撞名。

// bitPornCategoryMap 站点分类 ID → 英文名（Jackett bitporn.yml 静态快照；catalog
// 动态补全未接入，取舍见 bitporn.go 顶部说明）。
var bitPornCategoryMap = map[int64]string{
	4: "Amateur", 5: "Anal", 6: "Asian", 7: "BBW", 8: "BDSM", 9: "Big Ass",
	10: "Big Tits", 11: "Black", 12: "Cartoon", 13: "Casting", 14: "Classic",
	15: "Collection", 16: "Creampie", 17: "Oral / Cumshot", 18: "Deepthroat",
	19: "Extreme", 20: "Fansite", 21: "Family", 22: "Feature", 23: "Fetish",
	24: "Fisting", 25: "Gangbang", 26: "Game", 27: "Gay / Bi", 28: "Hair",
	29: "Hardcore", 30: "HiddenCam", 31: "Homemade", 32: "Interracial",
	33: "Lesbian", 34: "Magyar", 35: "Masturbation", 36: "Mature", 37: "Milf",
	38: "Old and Young", 39: "Parody", 40: "Pictures", 41: "Pissing", 42: "POV",
	43: "Pregnant", 44: "Public", 45: "Shemale", 46: "Softcore", 47: "Squirt",
	48: "Scat", 49: "Teen", 50: "Threesome", 51: "VR", 52: "Uncategorized",
	53: "Movie", 54: "Ai Generated", 55: "PMV",
}

// bitPornResolutionMap 分辨率 ID → 展示名（照译 RESOLUTION_MAP）。
var bitPornResolutionMap = map[int64]string{
	11: "Other", 12: "SD", 13: "1080p", 14: "2048p (2K)", 15: "3160p (6K)",
	16: "4320p (8K)", 17: "720p", 18: "2160p (4K)",
}

// bitPornRankSlugMap 等级 slug → 标准等级名（来自站点前端 DqRK3W7z.js）。
var bitPornRankSlugMap = map[string]string{
	"user": "User", "poweruser": "PowerUser", "superuser": "SuperUser",
	"extremeuser": "ExtremeUser", "insaneuser": "InsaneUser", "veteran": "Veteran",
	"seeder": "Seeder", "archivist": "Archivist", "bitpornmaster": "BitPornMaster",
}

// bitPornMineState 一条种子在本人客户端里的状态（TS ETorrentStatus 口径）。
type bitPornMineState struct {
	Status   string
	Progress int
}

// bitPornMineStatusMap 照译 MINE_STATUS_MAP（引擎暂无落位字段，见报告取舍）。
var bitPornMineStatusMap = map[string]bitPornMineState{
	"seeding":  {Status: "seeding", Progress: 100},
	"leeching": {Status: "downloading", Progress: 0},
	"done":     {Status: "completed", Progress: 100},
	"partial":  {Status: "inactive", Progress: 0},
}

// bitPornNumericRe 下载链接按数值 id 补全的判据（TS /^\d+$/ 口径）。
var bitPornNumericRe = regexp.MustCompile(`^\d+$`)

// bitPornPick 行取值：先 attributes.<path> 再平铺 <path>（照译 pickField；null/缺
// 失视为没有；原生行无 attributes 层自然回落平铺）。
func bitPornPick(row map[string]any, path string) any {
	walk := func(m map[string]any, path string) any {
		node := m
		parts := strings.Split(path, ".")
		for i, p := range parts {
			v, ok := node[p]
			if !ok {
				return nil
			}
			if i == len(parts)-1 {
				return v
			}
			if node, ok = v.(map[string]any); !ok {
				return nil
			}
		}
		return nil
	}
	if v := walk(row, "attributes."+path); v != nil {
		return v
	}
	return walk(row, path)
}

// bitPornStr/Float/Int/Bool：JSON 值四种读取（字符串/数字/缺失按零值；布尔照译）。
func bitPornStr(v any) string {
	if s, ok := v.(string); ok {
		return strings.TrimSpace(s)
	}
	if f, ok := v.(float64); ok {
		return strconv.FormatFloat(f, 'f', -1, 64)
	}
	return ""
}
func bitPornFloat(v any) (float64, bool) {
	if f, ok := v.(float64); ok {
		return f, true
	}
	if s, ok := v.(string); ok {
		f, err := strconv.ParseFloat(
			strings.TrimSpace(strings.ReplaceAll(s, ",", "")), 64)
		return f, err == nil
	}
	return 0, false
}
func bitPornInt(v any) int64 {
	f, _ := bitPornFloat(v)
	return int64(f)
}
func bitPornBool(v any) bool {
	if b, ok := v.(bool); ok {
		return b
	}
	if f, ok := v.(float64); ok {
		return f != 0
	}
	if s, ok := v.(string); ok {
		return strings.EqualFold(strings.TrimSpace(s), "true") || s == "1"
	}
	return false
}

// bitPornParseIsoTime 照译 parseIsoTime：ISO/RFC3339 先归一为绝对时间再转 UTC，
// 避免按本地时区二次叠加 timezoneOffset（+0000）；数字按契约是毫秒时间戳。
func bitPornParseIsoTime(v any) (time.Time, bool) {
	if ms, ok := v.(float64); ok {
		return time.UnixMilli(int64(ms)).UTC(), true
	}
	if s, ok := v.(string); ok {
		for _, layout := range []string{time.RFC3339Nano, time.RFC3339,
			"2006-01-02T15:04:05", "2006-01-02 15:04:05", "2006-01-02"} {
			if tt, err := time.Parse(layout, strings.TrimSpace(s)); err == nil {
				return tt.UTC(), true
			}
		}
	}
	return time.Time{}, false
}

// bitPornParseSize 照译 parseSize：数字即字节；字符串兼容 "1.5 TB" 与纯数字。
func bitPornParseSize(v any) int64 {
	if f, ok := bitPornFloat(v); ok {
		return int64(f)
	}
	if s, ok := v.(string); ok {
		return site.ParseBytes(s)
	}
	return 0
}

// bitPornFreeFactor 免费百分比 → 下载系数（1 - min(100,max(0,pct))/100）。
func bitPornFreeFactor(pct float64) float64 {
	if pct < 0 {
		return 1
	}
	return 1 - math.Min(100, pct)/100
}

// bitPornUploadFactor 双倍上传 → 2，否则 1（照译 uploadVolumeFactor）。
func bitPornUploadFactor(double bool) float64 {
	if double {
		return 2
	}
	return 1
}

// bitPornSplitCSV 逗号串 → 去空格去空项（分类/分辨率多选的线上口径）。
func bitPornSplitCSV(raw string) []string {
	var out []string
	for _, p := range strings.Split(raw, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

// bitPornAbsURL 相对地址按站点 origin 补全为绝对地址（fixLink 的 URL 口径）。
func bitPornAbsURL(origin, raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	base, err := url.Parse(strings.TrimRight(origin, "/"))
	if err != nil {
		return raw
	}
	return site.ResolveURL(base, raw)
}

// bitPornCategoryText 分类展示名：静态映射兜 id 原值（catalog 动态补全未接入）。
func bitPornCategoryText(catID int64) string {
	if name := bitPornCategoryMap[catID]; name != "" {
		return name
	}
	if catID != 0 {
		return strconv.FormatInt(catID, 10)
	}
	return ""
}

// bitPornExtraParam 取站点定义的固定额外参数（yaml extra_param），nil 安全。
func bitPornExtraParam(def *site.SiteMetadata, key string) string {
	if def == nil {
		return ""
	}
	return strings.TrimSpace(def.ExtraParam[key])
}

// bitPornAuthorText 匿名 → "xxx (Anonymous)" / "Anonymous"（契约 author 无引擎
// 落位字段，同 cbg.go 口径不落，留纯函数）。
func bitPornAuthorText(username string, anonymous bool) string {
	username = strings.TrimSpace(username)
	switch {
	case anonymous && username != "":
		return username + " (Anonymous)"
	case anonymous:
		return "Anonymous"
	}
	return username
}

// bitPornRolesSupporter roles 元素是字符串或 {slug,name} 对象，含 supporter 即 donor。
func bitPornRolesSupporter(roles []any) bool {
	for _, r := range roles {
		var text string
		switch t := r.(type) {
		case string:
			text = t
		case map[string]any:
			text = bitPornStr(t["slug"])
			if text == "" {
				text = bitPornStr(t["name"])
			}
		}
		if strings.Contains(strings.ToLower(text), "supporter") {
			return true
		}
	}
	return false
}
