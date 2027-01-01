// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

package schemas

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"

	"github.com/hxpt/ptpatronus/internal/site"
)

// StageAbove（戏台之上，原拾刻）：前后端分离站点，外部客户端统一走 /api/v1，
// 鉴权只用站点签发的个人 API Token（sta_ 开头）——请求头 Authorization: Bearer，
// 没有 cookie 通道。响应信封 {code, data, message}：code=0 成功、401 为登录态失效、
// 其余按 message 报错。搜索与下载都必须带 Token，下载器不能直连，chain 侧另行分流。
const stageAboveAPI = "/api/v1"

// errStageAboveToken 未配置个人 API Token 时的可执行指引。
var errStageAboveToken = errors.New(
	"stageabove api token required（站点「个人资料 → API Token」签发，" +
		"sta_ 开头，填入 API Key）")

// StageAboveToken 从凭据串取 Token：裸 Token，或 JSON {token,api_key}（与其它 Token 站
// 同形）。导出给 chain 的下载分流复用，避免两处各解一遍。
func StageAboveToken(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if strings.HasPrefix(raw, "{") {
		var m map[string]string
		if json.Unmarshal([]byte(raw), &m) == nil {
			raw = firstNonEmptyF3NIX(m["token"], m["api_key"], m["apikey"])
		}
	}
	if raw == "" {
		return "", errStageAboveToken
	}
	return raw, nil
}

// stageAboveEnvelope 是 /api/v1 的统一响应信封。
type stageAboveEnvelope struct {
	Code    int             `json:"code"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data"`
}

// stageAboveGet 带 Bearer 鉴权 GET /api/v1 下的路径并校验信封，返回 data 原始 JSON。
// 信封 code=401 与 HTTP 401/403 同样归一为 ErrNotLoggedIn（chain 据此提示重新配置凭据）。
func (g *GenericJSON) stageAboveGet(ctx context.Context, baseURL, token,
	path string) (json.RawMessage, error) {
	target := joinURL(baseURL, stageAboveAPI+path)
	resp, err := g.hc.GetWithHeaders(ctx, target, "", map[string]string{
		"Authorization": "Bearer " + token,
		"Accept":        "application/json",
	}, true)
	if err != nil {
		return nil, err
	}
	if resp.IsCloudflare() {
		return nil, fmt.Errorf("blocked by cloudflare on %s", baseURL)
	}
	if resp.StatusCode == 401 || resp.StatusCode == 403 {
		return nil, site.ErrNotLoggedIn
	}
	var env stageAboveEnvelope
	if err := json.Unmarshal(resp.Body, &env); err != nil {
		return nil, fmt.Errorf("stageabove: 响应不是合法 JSON（HTTP %d）: %w",
			resp.StatusCode, err)
	}
	switch env.Code {
	case 0:
		return env.Data, nil
	case 401:
		return nil, site.ErrNotLoggedIn
	}
	if env.Message != "" {
		return nil, fmt.Errorf("stageabove: %s", env.Message)
	}
	return nil, fmt.Errorf("stageabove: API 返回 code=%d", env.Code)
}

// stageAbovePromo 促销倍率；down_multiplier=0 即免费。
type stageAbovePromo struct {
	Text string  `json:"text"`
	Up   float64 `json:"up_multiplier"`
	Down float64 `json:"down_multiplier"`
}

// stageAboveTorrent 搜索列表的一条种子（GET /api/v1/torrents → data.items[]）。
type stageAboveTorrent struct {
	ID              int64            `json:"id"`
	Name            string           `json:"name"`
	SmallDescr      string           `json:"small_descr"`
	CategoryName    string           `json:"category_name"`
	DownloadURL     string           `json:"download_url"`
	Added           string           `json:"added"`
	Size            json.Number      `json:"size"`
	Seeders         int              `json:"seeders"`
	Leechers        int              `json:"leechers"`
	TimesCompleted  int              `json:"times_completed"`
	PromotionActive bool             `json:"promotion_active"`
	Promotion       *stageAbovePromo `json:"promotion"`
}

// searchStageAbove GET /api/v1/torrents，按 data.items 组装种子。每页固定取 100 条、
// 按 id 倒序；关键词为空即列最新种子。
func (g *GenericJSON) searchStageAbove(ctx context.Context, baseURL, credRaw,
	keyword string, page int) ([]site.Torrent, error) {
	token, err := StageAboveToken(credRaw)
	if err != nil {
		return nil, err
	}
	if page < 1 {
		page = 1
	}
	q := url.Values{}
	if kw := strings.TrimSpace(keyword); kw != "" {
		q.Set("search", kw)
	}
	q.Set("page", strconv.Itoa(page))
	q.Set("per_page", "100")
	q.Set("sort", "id")
	q.Set("order", "desc")
	data, err := g.stageAboveGet(ctx, baseURL, token, "/torrents?"+q.Encode())
	if err != nil {
		return nil, err
	}
	items, err := stageAboveItems(data)
	if err != nil {
		return nil, err
	}
	out := make([]site.Torrent, 0, len(items))
	for _, it := range items {
		// 下载地址缺省会按 id 补，所以「空行」的判据是无 id 且无标题。
		if it.ID == 0 && strings.TrimSpace(it.Name) == "" {
			continue
		}
		out = append(out, stageAboveItem(baseURL, it))
	}
	return out, nil
}

// stageAboveItems 解 data：标准形态是 {items: [...]}，兼容直接给数组。两种都不是就报错——
// 不把「结构与定义不符」伪装成「无结果」（ParseJSONSearch 的同一口径）。
func stageAboveItems(data json.RawMessage) ([]stageAboveTorrent, error) {
	var payload struct {
		Items []stageAboveTorrent `json:"items"`
	}
	if err := json.Unmarshal(data, &payload); err == nil && payload.Items != nil {
		return payload.Items, nil
	}
	var arr []stageAboveTorrent
	if err := json.Unmarshal(data, &arr); err != nil {
		return nil, fmt.Errorf("stageabove: 种子列表结构不符（data.items 缺失）")
	}
	return arr, nil
}

// stageAboveItem 把一条种子组装成 Torrent。详情页是 <base>/torrents/<id>；下载地址接口
// 可能仍给旧的 /api/ 前缀（外部客户端只有 /api/v1 可用），统一改写，缺省时补默认路径。
func stageAboveItem(baseURL string, it stageAboveTorrent) site.Torrent {
	origin := strings.TrimRight(baseURL, "/")
	id := strconv.FormatInt(it.ID, 10)
	size, _ := it.Size.Float64()
	t := site.Torrent{
		ID:          id,
		Title:       it.Name,
		SubTitle:    it.SmallDescr,
		Category:    it.CategoryName,
		Time:        it.Added,
		Seeders:     it.Seeders,
		Leechers:    it.Leechers,
		Completed:   it.TimesCompleted,
		Size:        site.FormatBytes(int64(size)),
		DetailURL:   origin + "/torrents/" + id,
		DownloadURL: origin + stageAboveAPI + "/torrents/" + id + "/download",
	}
	if dl := strings.TrimSpace(it.DownloadURL); dl != "" {
		t.DownloadURL = stageAboveDownloadURL(origin, dl)
	}
	if it.PromotionActive && it.Promotion != nil {
		t.DownloadVolumeFactor = it.Promotion.Down
		t.UploadVolumeFactor = it.Promotion.Up
		t.Free = it.Promotion.Down == 0
	}
	return t
}

// stageAboveDownloadURL 把接口给的下载地址解析成绝对地址，并把旧 /api/ 前缀改写到
// /api/v1/（/api/v1/ 开头的原样保留，不会被改两次）。
func stageAboveDownloadURL(origin, dl string) string {
	u, err := url.Parse(dl)
	if err != nil {
		return dl
	}
	if !u.IsAbs() {
		ref, rerr := url.Parse(origin)
		if rerr != nil {
			return dl
		}
		u = ref.ResolveReference(u)
	}
	if strings.HasPrefix(u.Path, "/api/") &&
		!strings.HasPrefix(u.Path, stageAboveAPI+"/") {
		u.Path = stageAboveAPI + strings.TrimPrefix(u.Path, "/api")
	}
	return u.String()
}

// stageAboveUser 是 GET /api/v1/users/<id> 的 data。做种/下载/完成/发布数的顶层字段
// 可能滞后，优先取实时聚合 stats.*，缺失再回落顶层。
type stageAboveUser struct {
	Username      string      `json:"username"`
	Added         string      `json:"added"`
	ClassName     string      `json:"class_name"`
	Class         json.Number `json:"class"`
	Uploaded      json.Number `json:"uploaded"`
	Downloaded    json.Number `json:"downloaded"`
	Ratio         json.Number `json:"ratio"`
	SeedBonus     json.Number `json:"seedbonus"`
	SeedPoints    json.Number `json:"seed_points"`
	SeedingCount  json.Number `json:"seeding_count"`
	LeechingCount json.Number `json:"leeching_count"`
	SeedTime      json.Number `json:"seedtime"`
	Snatches      json.Number `json:"snatches"`
	Uploads       json.Number `json:"uploads"`
	Invites       json.Number `json:"invites"`
	Stats         struct {
		Seeding  json.Number `json:"seeding"`
		Leeching json.Number `json:"leeching"`
		Snatches json.Number `json:"snatches"`
		Uploads  json.Number `json:"uploads"`
	} `json:"stats"`
}

// stageAboveLevelNames data.class 沿用站点的原始等级常量；接口偶尔不带 class_name，
// 按常量映射回等级名。
var stageAboveLevelNames = map[int64]string{
	0: "布衣", 1: "看客", 2: "熟客", 3: "雅士", 4: "戏痴", 5: "戏狂", 6: "老票友",
	7: "名票", 8: "名角", 9: "台柱", 10: "贵宾", 11: "养老族", 12: "发布员", 13: "组长",
	14: "总版主", 15: "管理员", 16: "系统管理员", 17: "站长",
}

// fetchStageAboveUserInfo 两步：/auth/me 取当前用户 id（data.user.id），再 /users/<id>
// 取统计。id 取不到时直接报错，不返回全 0 资料（chain 会把它当有效快照落库）。
func (g *GenericJSON) fetchStageAboveUserInfo(ctx context.Context, baseURL,
	credRaw string) (*site.UserInfo, error) {
	token, err := StageAboveToken(credRaw)
	if err != nil {
		return nil, err
	}
	data, err := g.stageAboveGet(ctx, baseURL, token, "/auth/me")
	if err != nil {
		return nil, err
	}
	var me struct {
		User struct {
			ID       json.Number `json:"id"`
			Username string      `json:"username"`
		} `json:"user"`
	}
	if err := json.Unmarshal(data, &me); err != nil {
		return nil, fmt.Errorf("stageabove: /auth/me 响应无法解析: %w", err)
	}
	uid := strings.TrimSpace(me.User.ID.String())
	if uid == "" {
		return nil, fmt.Errorf("stageabove: /auth/me 未返回用户 id")
	}
	data, err = g.stageAboveGet(ctx, baseURL, token, "/users/"+url.PathEscape(uid))
	if err != nil {
		return nil, err
	}
	var u stageAboveUser
	if err := json.Unmarshal(data, &u); err != nil {
		return nil, fmt.Errorf("stageabove: /users 响应无法解析: %w", err)
	}
	return stageAboveUserInfo(uid, me.User.Username, u), nil
}

// stageAboveNum 把接口里的数值（数字或数字串）转成 int64；缺失/非数值按 0。
func stageAboveNum(n json.Number) int64 {
	f, err := n.Float64()
	if err != nil {
		return 0
	}
	return int64(f)
}

// stageAboveFloat 同 stageAboveNum，保留小数（分享率/魔粒）。
func stageAboveFloat(n json.Number) float64 {
	f, err := n.Float64()
	if err != nil {
		return 0
	}
	return f
}

// pickStats 聚合字段存在（哪怕为 0）即优先，缺失才回落顶层字段。
func pickStats(stats, top json.Number) int {
	if stats != "" {
		return int(stageAboveNum(stats))
	}
	return int(stageAboveNum(top))
}

// stageAboveUserInfo 把 /users/<id> 的 data 组装成 UserInfo。
func stageAboveUserInfo(uid, fallback string, u stageAboveUser) *site.UserInfo {
	ui := &site.UserInfo{
		ID:       uid,
		Name:     firstNonEmptyF3NIX(u.Username, fallback),
		JoinDate: u.Added,
		Level: firstNonEmptyF3NIX(u.ClassName,
			stageAboveLevelNames[stageAboveNum(u.Class)]),
		LevelID:      int(stageAboveNum(u.Class)),
		Uploaded:     stageAboveNum(u.Uploaded),
		Downloaded:   stageAboveNum(u.Downloaded),
		Ratio:        stageAboveFloat(u.Ratio),
		Bonus:        stageAboveFloat(u.SeedBonus),
		SeedingBonus: stageAboveFloat(u.SeedPoints),
		SeedingTime:  stageAboveNum(u.SeedTime),
		Seeding:      pickStats(u.Stats.Seeding, u.SeedingCount),
		Leeching:     pickStats(u.Stats.Leeching, u.LeechingCount),
		Snatches:     pickStats(u.Stats.Snatches, u.Snatches),
		Uploads:      pickStats(u.Stats.Uploads, u.Uploads),
		Invited:      int(stageAboveNum(u.Invites)),
	}
	return ui
}
