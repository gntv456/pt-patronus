// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

package transfer

import "testing"

// epCase 是一条集数识别用例：文件名 → 季、首集、末集、是否剧集、展示串、片名。
type epCase struct {
	name  string
	file  string
	s, e  int // 季、首集
	end   int // 末集（0=单集）
	tv    bool
	eps   string
	title string
}

// 集数识别的行为表。
//
// 其中「E05 单集」是回归：旧的多集正则会把 E05 开头的 E0 当成第一集，
// 单集种子的通知里一直显示着 E0E5 这串乱码。
var epCases = []epCase{
	// —— 标准季集 ——
	{"单集", "Show.Name.S02E05.1080p.mkv", 2, 5, 0, true, "S02E05", "Show Name"},
	{"多集 E05E06", "Show.Name.S01E05E06.1080p.mkv",
		1, 5, 6, true, "S01E05-E06", "Show Name"},
	{"区间 E01-E03", "Show.Name.S02E01-E03.1080p.mkv",
		2, 1, 3, true, "S02E01-E03", "Show Name"},
	{"区间末集无 E", "Show.Name.S02E01-03.1080p.mkv",
		2, 1, 3, true, "S02E01-E03", "Show Name"},
	{"末集=首集算单集", "Show.Name.S01E05-E05.1080p.mkv",
		1, 5, 0, true, "S01E05", "Show Name"},
	// 回归：编码标记曾被当成末集（S02E05-10bit → S02E05-E10）。展示错只是表象，
	// 更糟的是这颗种子会被当成「已有第 5~10 集」，真正的 E06~E10 就此漏推。
	{"10bit 紧贴不是末集", "Show.Name.S02E05-10bit.1080p.mkv",
		2, 5, 0, true, "S02E05", "Show Name"},
	{"10bit 带空格不是末集", "Show.Name.S02E05 - 10bit.1080p.mkv",
		2, 5, 0, true, "S02E05", "Show Name"},
	{"10 bit 中间有空格也不是末集", "Show.Name.S02E05 - 10 bit.1080p.mkv",
		2, 5, 0, true, "S02E05", "Show Name"},
	{"8bit / 6ch 同理", "Show.Name.S01E05-6ch.1080p.mkv",
		1, 5, 0, true, "S01E05", "Show Name"},
	{"带空格的真区间照常识别", "Show.Name.S02E05 - 12.1080p.mkv",
		2, 5, 12, true, "S02E05-E12", "Show Name"},
	// 回归：末集后验曾误伤连续多集（E02 后面紧跟 E03 的 E，被当成编码标记）。
	{"连续多集 E01E02E03", "Show.Name.S01E01E02E03.1080p.mkv",
		1, 1, 2, true, "S01E01-E02", "Show Name"},
	{"区间后接编码", "Show.Name.S01E05-E06-x264.1080p.mkv",
		1, 5, 6, true, "S01E05-E06", "Show Name"},
	// —— 季包 ——
	{"季包", "Show.Name.S01.1080p.mkv", 1, 0, 0, true, "S01", "Show Name"},
	// —— 无季集号 ——
	{"E05 单集（曾显示 E0E5）", "Show.Name.E05.1080p.mkv",
		0, 5, 0, true, "E05", "Show Name"},
	{"EP05 前缀", "Show.Name.EP05.1080p.mkv", 0, 5, 0, true, "E05", "Show Name"},
	{"E01-E12 区间", "Show.Name.E01-E12.1080p.mkv",
		0, 1, 12, true, "E01-E12", "Show Name"},
	{"E05E06 多集", "Show.Name.E05E06.1080p.mkv",
		0, 5, 6, true, "E05-E06", "Show Name"},
	// 回归：裸 E 的首集数字必须到此为止。旧的尾部 \b 换成可选末集之后丢了这道边界，
	// E051080p 被读成第 51 集、E1080p 读成第 108 集、E1234 读成第 123 集。
	// 片名仍在该处截断：残片不属于片名，留着会拿它去搜元数据。
	{"E 与分辨率粘连不是集号", "Show.Name.E051080p.mkv", 0, 0, 0, false, "", "Show Name"},
	{"E1080p 不是集号", "Show.Name.E1080p.mkv", 0, 0, 0, false, "", "Show Name"},
	{"E 加四位数不是集号", "Show.Name.2008.E1234.mkv", 0, 0, 0, false, "", "Show Name"},
	{"裸 E 后接编码算集号", "Show.Name.E05x264.1080p.mkv",
		0, 5, 0, true, "E05", "Show Name"},
	// —— 中文集号 ——
	{"第05集", "进击的巨人.第05集.1080p.mp4", 0, 5, 0, true, "E05", "进击的巨人"},
	{"第5集", "进击的巨人.第5集.1080p.mp4", 0, 5, 0, true, "E05", "进击的巨人"},
	{"第05-06集", "进击的巨人.第05-06集.1080p.mp4",
		0, 5, 6, true, "E05-E06", "进击的巨人"},
	{"第05集至第06集", "进击的巨人.第05集至第06集.1080p.mp4",
		0, 5, 6, true, "E05-E06", "进击的巨人"},
	{"中文集号带年份", "斗破苍穹.第12集.2022.1080p.mkv",
		0, 12, 0, true, "E12", "斗破苍穹"},
	// —— 动漫绝对集数 ——
	{"绝对集数", "[SubsPlease] Show - 12 (1080p) [ABCD1234].mkv",
		0, 12, 0, true, "E12", "Show"},
	// —— 不该被识别成剧集 ——
	{"电影", "Inception.2010.2160p.UHD.BluRay.mkv", 0, 0, 0, false, "", "Inception"},
	{"电影标题里的数字", "Death.Race.2.2008.1080p.BluRay.x264-GROUP",
		0, 0, 0, false, "", "Death Race 2"},
	{"第5季不是集", "Show.Name.第5季.1080p.mkv",
		0, 0, 0, false, "", "Show Name 第5季"},
}

func TestParseMeta_Episodes(t *testing.T) {
	for _, c := range epCases {
		t.Run(c.name, func(t *testing.T) {
			m := ParseMeta(c.file)
			if m.Season != c.s || m.Episode != c.e || m.EpEnd != c.end {
				t.Errorf("季集: got S%dE%d-%d, want S%dE%d-%d",
					m.Season, m.Episode, m.EpEnd, c.s, c.e, c.end)
			}
			if m.IsTV != c.tv {
				t.Errorf("IsTV: got %v, want %v", m.IsTV, c.tv)
			}
			if m.Episodes != c.eps {
				t.Errorf("展示串: got %q, want %q", m.Episodes, c.eps)
			}
			if m.Title != c.title {
				t.Errorf("片名: got %q, want %q", m.Title, c.title)
			}
		})
	}
}
