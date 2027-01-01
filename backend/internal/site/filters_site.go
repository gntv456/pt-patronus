// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

package site

import (
	"encoding/json"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

func hdbitsTitle(raw string) string {
	dec := json.NewDecoder(strings.NewReader(raw))
	dec.UseNumber()
	var node map[string]any
	if err := dec.Decode(&node); err != nil {
		return ""
	}
	name := jsonStringify(node["name"])
	filename := strings.TrimSuffix(jsonStringify(node["filename"]), ".torrent")
	typeCategory := fmt.Sprint(node["type_category"])
	typeMedium := fmt.Sprint(node["type_medium"])
	if typeCategory != "7" && typeMedium != "1" && filename != "" {
		return filename
	}
	return name
}

func karagargaSubtitle(raw string) string {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader("<table><tbody><tr>" + raw + "</tr></tbody></table>"))
	if err != nil {
		return ""
	}
	row := doc.Find("tr").First()
	cell := func(i int) string {
		return strings.Join(strings.Fields(row.Find("td:nth-child("+strconv.Itoa(i)+")").Text()), " ")
	}
	parts := []string{
		cell(3),
		cell(4),
		strings.Join(strings.Fields(row.Find(`a[href^="browse.php?country="] img`).AttrOr("title", "")), " "),
		cell(5),
		strings.Join(strings.Fields(row.Find("td:nth-child(2) span").Text()), " "),
	}
	return joinNonEmpty(parts, " / ")
}

func retroflixSubtitle(raw string) string {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader("<div>" + raw + "</div>"))
	if err != nil {
		return ""
	}
	var genres []string
	doc.Find(`div[class]:contains("Genre:") > a[href^="/browse"]`).Each(func(_ int, s *goquery.Selection) {
		if txt := strings.Join(strings.Fields(s.Text()), " "); txt != "" {
			genres = append(genres, txt)
		}
	})
	var props []string
	doc.Find(`a[href^="/browse/t/"]`).First().NextAllFiltered("a").Each(func(_ int, s *goquery.Selection) {
		if txt := strings.Join(strings.Fields(s.Text()), " "); txt != "" {
			props = append(props, txt)
		}
	})
	parts := append(genres, props...)
	out := joinNonEmpty(parts, " / ")
	if out != "" && len(genres) > 0 {
		return "Genres: " + out
	}
	return out
}

func bitptSubtitle(raw string) string {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader("<div>" + raw + "</div>"))
	if err != nil {
		return ""
	}
	var parts []string
	doc.Find("span.t_t_d, span.t_t_d_n").Each(func(_ int, s *goquery.Selection) {
		txt := strings.TrimSpace(strings.ReplaceAll(s.Text(), "**", ""))
		txt = strings.Trim(txt, "* \t\r\n")
		if txt = strings.Join(strings.Fields(txt), " "); txt != "" {
			parts = append(parts, txt)
		}
	})
	return strings.Join(parts, " ")
}

func hdhomeBonusPerHour(raw string) float64 {
	nums := numericTokens(raw)
	if len(nums) == 0 {
		return 0
	}
	if len(nums) == 10 {
		return nums[0] + nums[5] + nums[8]
	}
	return nums[0]
}

var labelledBonusPerHourRe = regexp.MustCompile("(?i)(?:\u6bcf\u5c0f\u65f6\u83b7\u5f97\u7684\u5408\u8ba1\u9b54\u529b\u503c|\u6bcf\u5c0f\u6642\u7372\u5f97\u7684\u5408\u8a08\u9b54\u529b\u503c|\u4f60\u5f53\u524d\u6bcf\u5c0f\u65f6\u80fd\u83b7\u53d6|\u4f60\u7576\u524d\u6bcf\u5c0f\u6642\u80fd\u7372\u53d6|currently\\s+getting)[^0-9+.-]{0,1000}([-+]?[\\d,]+\\.?\\d*)")

func labelledBonusPerHour(raw string) float64 {
	raw = strings.ReplaceAll(raw, ",", "")
	if m := labelledBonusPerHourRe.FindStringSubmatch(raw); len(m) > 1 {
		if f, err := strconv.ParseFloat(m[1], 64); err == nil {
			return f
		}
	}
	nums := numericTokens(raw)
	if len(nums) == 0 {
		return 0
	}
	return nums[0]
}

func hhanclubRescueBonusPerHour(raw string) float64 {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(raw))
	if err != nil {
		return 0
	}
	var out float64
	doc.Find("tr").Each(func(_ int, row *goquery.Selection) {
		rowHTML, _ := row.Html()
		if !strings.Contains(rowHTML, "userdetails.php") {
			return
		}
		cells := row.Find("td")
		if cells.Length() < 6 {
			return
		}
		cell := cells.Eq(5)
		text := cell.Text()
		if strings.TrimSpace(text) == "" {
			text, _ = cell.Html()
		}
		value := ToFloat64(extractNumber(text))
		if value > 0 {
			out = math.Round((value/24)*1000) / 1000
		}
	})
	return out
}

func pterUploadSearchCount(raw string) int {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(raw))
	if err != nil {
		return 0
	}
	text := strings.TrimSpace(doc.Text())
	if regexp.MustCompile(`(?i)No record|没有种子|没有记录|沒有記錄`).MatchString(text) {
		return 0
	}
	pager := doc.Find("p.np-pager").First().Find("b").Last()
	if pager.Length() > 0 {
		if n := ToInt(pager.Text()); n > 0 {
			return n
		}
	}
	table := doc.Find("table.torrents").Last()
	if table.Length() == 0 {
		return 0
	}
	rows := table.Find("tbody > tr")
	if rows.Length() == 0 {
		rows = table.Find("tr")
	}
	if rows.Length() <= 1 {
		return 0
	}
	return rows.Length() - 1
}

// myanonamouseLoadItem 是 snatch_summary 单条聚合。上游按 Number(value) 处理
// count/size：数字字面量与数字字符串都收，故用 RawMessage 延迟解析——某个字段
// 是字符串时整条解码不会失败。
type myanonamouseLoadItem struct {
	Count json.RawMessage `json:"count"`
	Size  json.RawMessage `json:"size"`
}

// mamRawNumber 对应上游 Number(value ?? 0) 语义：JSON 数字/数字字符串 → 数值，
// 其余（缺键、null、非数字文本）→ 0。整数优先走 Int64，避免大字节经 float64
// 掉精度。
func mamRawNumber(raw json.RawMessage) float64 {
	var v any
	dec := json.NewDecoder(strings.NewReader(string(raw)))
	dec.UseNumber()
	if err := dec.Decode(&v); err != nil {
		return 0
	}
	switch x := v.(type) {
	case json.Number:
		if i, err := x.Int64(); err == nil {
			return float64(i)
		}
		if f, err := x.Float64(); err == nil {
			return f
		}
	case string:
		if f, err := strconv.ParseFloat(strings.TrimSpace(x), 64); err == nil {
			return f
		}
	}
	return 0
}

// myanonamouseLoadMap 解析 /jsonLoad.php?snatch_summary&notif 响应里的聚合键。
// 上游新契约把 seedUnsat 等聚合嵌在 snatch_summary 子对象下，旧响应平铺在顶层；
// 子对象存在且是 JSON 对象（null/非对象不算，与上游 getSnatchSummary 判型一致）
// 时优先采用子对象，否则回退顶层，保住旧形状响应与既有调用方。
func myanonamouseLoadMap(raw string) map[string]myanonamouseLoadItem {
	var nodes map[string]json.RawMessage
	dec := json.NewDecoder(strings.NewReader(raw))
	if err := dec.Decode(&nodes); err != nil {
		return nil
	}
	if sub, ok := nodes["snatch_summary"]; ok {
		var nested map[string]json.RawMessage
		if err := json.Unmarshal(sub, &nested); err == nil && nested != nil {
			nodes = nested
		}
	}
	out := make(map[string]myanonamouseLoadItem, len(nodes))
	for key, body := range nodes {
		var item myanonamouseLoadItem
		if err := json.Unmarshal(body, &item); err != nil {
			continue
		}
		out[key] = item
	}
	return out
}

func myanonamouseCountSum(raw string, keys ...string) int {
	items := myanonamouseLoadMap(raw)
	var total float64
	for _, key := range keys {
		total += mamRawNumber(items[key].Count)
	}
	return int(total)
}

func myanonamouseSizeSum(raw string, keys ...string) int64 {
	items := myanonamouseLoadMap(raw)
	var total float64
	for _, key := range keys {
		total += mamRawNumber(items[key].Size)
	}
	return int64(total)
}

// myanonamouseMessagesSum 对应上游 sumNotifs：notifs 对象各键值（数字或数字
// 字符串）求和，嵌套对象/布尔等非数值键跳过；坏 JSON 或非对象 → 0。
func myanonamouseMessagesSum(raw string) int {
	var node any
	dec := json.NewDecoder(strings.NewReader(raw))
	dec.UseNumber()
	if err := dec.Decode(&node); err != nil {
		return 0
	}
	obj, ok := node.(map[string]any)
	if !ok {
		return 0
	}
	var total float64
	for _, v := range obj {
		switch x := v.(type) {
		case json.Number:
			if i, err := x.Int64(); err == nil {
				total += float64(i)
			} else if f, ferr := x.Float64(); ferr == nil {
				total += f
			}
		case string:
			if f, err := strconv.ParseFloat(strings.TrimSpace(x), 64); err == nil {
				total += f
			}
		}
	}
	return int(total)
}

// relativeTimeTokenRe 英文相对时间片段：N min(s)/hour(s)/day(s)/week(s)。
// 支持 "1.5 hours ago"、"1 hour and 50 minutes ago" 等 常见相对时间输出。
