// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

package schemas

// 本文件承载 bitporn 行 → Torrent / profile 翻译的三个大函数，从 bitporn_maps.go
// 拆出以守住 400 行门禁；常量表与小工具仍在那边，标识符同带 bitPorn 前缀。

import (
	"strings"
	"time"

	"github.com/hxpt/ptpatronus/internal/site"
)

// bitPornCompatTorrent 兼容行 → Torrent：attributes.* 优先再平铺；freeleech 百分
// 比 → 下载系数、double_upload → 上传系数 2、featured/internal 落「精选/官方」。
func bitPornCompatTorrent(origin string, row map[string]any) site.Torrent {
	id := bitPornStr(bitPornPick(row, "id"))
	sub := bitPornStr(bitPornPick(row, "resolution"))
	if sub == "" {
		sub = bitPornResolutionMap[bitPornInt(bitPornPick(row, "resolution_id"))]
	}
	// 分辨率 Other 不作副标题（照译 resText !== 'other' 判定）。
	if strings.EqualFold(strings.TrimSpace(sub), "other") {
		sub = ""
	}
	category := bitPornStr(bitPornPick(row, "category"))
	if category == "" {
		category = bitPornCategoryText(bitPornInt(bitPornPick(row, "category_id")))
	}
	// freeleech 形如 "0%"/"100%"：去百分号取数值（缺失按 0%，即不打折）。
	pct, _ := bitPornFloat(strings.ReplaceAll(
		bitPornStr(bitPornPick(row, "freeleech")), "%", ""))
	down := bitPornFreeFactor(pct)
	dl := bitPornStr(bitPornPick(row, "download_link"))
	if dl == "" && bitPornNumericRe.MatchString(id) {
		dl = "/api/torrents/" + id + "/download"
	}
	detail := bitPornStr(bitPornPick(row, "details_link"))
	if detail == "" {
		detail = "/torrents/" + id
	}
	up := bitPornUploadFactor(bitPornBool(bitPornPick(row, "double_upload")))
	size := site.FormatBytes(bitPornParseSize(bitPornPick(row, "size")))
	seed := int(bitPornInt(bitPornPick(row, "seeders")))
	leech := int(bitPornInt(bitPornPick(row, "leechers")))
	snatch := int(bitPornInt(bitPornPick(row, "times_completed")))
	t := site.Torrent{
		ID: id, Title: bitPornStr(bitPornPick(row, "name")),
		SubTitle: sub, Category: category,
		DetailURL:   bitPornAbsURL(origin, detail),
		DownloadURL: bitPornAbsURL(origin, dl), Size: size,
		Seeders: seed, Leechers: leech, Completed: snatch,
		DownloadVolumeFactor: down, UploadVolumeFactor: up, Free: down == 0,
	}
	if tt, ok := bitPornParseIsoTime(bitPornPick(row, "created_at")); ok {
		t.Time, t.PubDate = tt.Format("2006-01-02 15:04:05"), tt
	}
	if bitPornBool(bitPornPick(row, "featured")) {
		t.Tags = append(t.Tags, "精选")
	}
	if bitPornBool(bitPornPick(row, "internal")) {
		t.Tags = append(t.Tags, "官方")
	}
	return t
}

// bitPornNativeTorrent 原生行 → Torrent：tags → 逗号串副标题、free_pct → 下载系
// 数、sticky/featured 落标签；行以 map 承接（cover/uploader/mine 无落位，见报告）。
func bitPornNativeTorrent(origin string, row map[string]any) site.Torrent {
	id := bitPornStr(bitPornPick(row, "id"))
	var sub []string
	if tags, ok := bitPornPick(row, "tags").([]any); ok {
		for _, tg := range tags {
			if m, ok := tg.(map[string]any); ok {
				if name := bitPornStr(m["name"]); name != "" {
					sub = append(sub, name)
				}
			}
		}
	}
	pct, _ := bitPornFloat(bitPornPick(row, "free_pct"))
	down := bitPornFreeFactor(pct)
	up := bitPornUploadFactor(bitPornBool(bitPornPick(row, "double_upload")))
	category := bitPornCategoryText(bitPornInt(bitPornPick(row, "category_id")))
	size := site.FormatBytes(bitPornParseSize(bitPornPick(row, "size")))
	seed := int(bitPornInt(bitPornPick(row, "seeders")))
	leech := int(bitPornInt(bitPornPick(row, "leechers")))
	snatch := int(bitPornInt(bitPornPick(row, "completed")))
	t := site.Torrent{
		ID: id, Title: bitPornStr(bitPornPick(row, "name")),
		SubTitle: strings.Join(sub, ", "), Category: category,
		DetailURL:   joinURL(origin, "/torrents/"+id),
		DownloadURL: joinURL(origin, "/api/torrents/"+id+"/download"),
		Size:        size, Seeders: seed, Leechers: leech, Completed: snatch,
		DownloadVolumeFactor: down, UploadVolumeFactor: up, Free: down == 0,
	}
	if tt, ok := bitPornParseIsoTime(bitPornPick(row, "created_at")); ok {
		t.Time, t.PubDate = tt.Format("2006-01-02 15:04:05"), tt
	}
	if bitPornBool(bitPornPick(row, "sticky")) {
		t.Tags = append(t.Tags, "置顶")
	}
	if bitPornBool(bitPornPick(row, "featured")) {
		t.Tags = append(t.Tags, "精选")
	}
	return t
}

// bitPornFill 零值回填：dst 为零时取 v（/api/me 缺统计的 stats 兜底口径）。
func bitPornFill[T int | int64 | float64](dst *T, v T) {
	var zero T
	if *dst == zero {
		*dst = v
	}
}

// bitPornApplyProfile 把 /api/profile/{name} 数据并入 UserInfo（两条路径共用）：
// id/入站/活跃/真实量/发布数/论坛帖/做种体积时长 + roles/badge 推断 + stats 回填。
func bitPornApplyProfile(u *site.UserInfo, p map[string]any, baseURL string,
	now time.Time) {
	// profile 响应无 attributes 层，bitPornPick 会自然回落平铺路径。
	pr, _ := bitPornPick(p, "profile").(map[string]any)
	user, _ := bitPornPick(pr, "user").(map[string]any)
	if id := bitPornStr(user["id"]); id != "" {
		u.ID = id
	}
	if u.Name == "" && bitPornStr(user["username"]) != "" {
		u.Name = bitPornStr(user["username"])
	}
	if u.Avatar == "" && bitPornStr(user["avatar"]) != "" {
		u.Avatar = bitPornAbsURL(baseURL, bitPornStr(user["avatar"]))
	}
	if u.Level == "" && bitPornStr(pr["rank"]) != "" {
		u.Level = bitPornStr(pr["rank"])
	}
	if roles, ok := pr["roles"].([]any); ok && bitPornRolesSupporter(roles) {
		u.IsDonor = true
	}
	// badge 形如 "role~rank"：role=supporter 即 donor；rank slug 回填等级名。
	badge := bitPornStr(user["badge"])
	if role, rank, _ := strings.Cut(badge, "~"); role != "" {
		if strings.EqualFold(strings.TrimSpace(role), "supporter") {
			u.IsDonor = true
		}
		if u.Level == "" {
			u.Level = bitPornRankSlugMap[strings.ToLower(strings.TrimSpace(rank))]
		}
	}
	if jt, ok := bitPornParseIsoTime(pr["joined"]); ok {
		u.JoinDate = jt.Format("2006-01-02")
	}
	if ls, ok := bitPornParseIsoTime(pr["last_seen"]); ok {
		u.LastAccessAt = ls.Format("2006-01-02 15:04:05")
	} else if bitPornBool(pr["online"]) {
		u.LastAccessAt = now.Format("2006-01-02 15:04:05")
	}
	stats, _ := bitPornPick(pr, "stats").(map[string]any)
	u.TrueUploaded = bitPornParseSize(stats["real_uploaded"])
	u.TrueDownloaded = bitPornParseSize(stats["real_downloaded"])
	if r, ok := bitPornFloat(stats["real_ratio"]); ok {
		u.TrueRatio = r
	}
	u.Uploads = int(bitPornInt(stats["uploads"]))
	u.Posts = int(bitPornInt(stats["forum_posts"]))
	u.SeedingSize = bitPornParseSize(stats["seeding_size"])
	u.SeedingTime = bitPornInt(stats["seedtime"])
	// /api/me 缺的统计从 profile.stats 回填（uploaded/downloaded/ratio/bonus/做种）。
	bitPornFill(&u.Uploaded, bitPornParseSize(stats["uploaded"]))
	bitPornFill(&u.Downloaded, bitPornParseSize(stats["downloaded"]))
	if r, ok := bitPornFloat(stats["ratio"]); ok {
		bitPornFill(&u.Ratio, r)
	}
	if r, ok := bitPornFloat(stats["bon"]); ok {
		bitPornFill(&u.Bonus, r)
	}
	bitPornFill(&u.Seeding, int(bitPornInt(stats["seeding"])))
	bitPornFill(&u.Leeching, int(bitPornInt(stats["leeching"])))
}
