// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

package schemas

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/hxpt/ptpatronus/internal/httpclient"
	"github.com/hxpt/ptpatronus/internal/site"
)

// BitPorn（bitporn.eu）适配器：站点 2026-12-24 从 UNIT3D 迁移到自研 bpgo（Go 后端
// + SvelteKit SPA），页面路由只剩前端挂载壳，数据全走两套鉴权独立的 JSON 接口：
//   - Token 兼容接口（填了可选 API Token 时优先，Authorization: Bearer）：
//     搜索 GET /api/torrents/filter（行内可带 rsskey 免 Cookie 下载直链）、用户 GET /api/user；
//   - Cookie 原生接口（只配了会话 Cookie 时）：搜索 GET /api/torrents、
//     用户 /api/me + /api/profile/{name}；未登录返回 401 {"error":"no_session"}。
//
// Token/Cookie 都没配时按未登录处理（请求照发、401 归一 ErrNotLoggedIn）。凭据由
// chain 打包成 JSON 单串（BitPornCred 解包）；种子字节下载分流在 chain 层做，这里
// 只做行内下载链接补全。分类：引擎 Search.category 仅 movie/tv/music，对成人站无
// 意义、也不支持按站点分类过滤，故忽略（CATEGORY_MAP 只作行分类展示名翻译）。
type BitPorn struct {
	hc *httpclient.Client
}

// NewBitPorn 构造适配器，注入共享 httpclient。
func NewBitPorn(hc *httpclient.Client) *BitPorn {
	return &BitPorn{hc: hc}
}

func (b *BitPorn) Schema() string { return "bitporn" }
func (b *BitPorn) Name() string   { return "site.bitporn" }
func (b *BitPorn) Priority() int  { return 200 }

// errBitPornCred 凭据 JSON 损坏（解包失败必须报错，不能退化成空凭据继续）。
var errBitPornCred = errors.New(
	`bitporn: 凭据串不是合法 JSON（应为 {"token":"..","cookie":".."}）`)

// BitPornCred 从 chain 打包的凭据单串拆出 Token 与 Cookie（导出给下载分流复用）。
// 形状 {"token":"..","cookie":".."}，两列都可能为空：填 Token 走兼容接口、只有
// Cookie 走原生接口、两者都空按未登录处理（不在此报错）；裸串按 Token 兼容。
func BitPornCred(raw string) (token, cookie string, err error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", "", nil
	}
	if strings.HasPrefix(raw, "{") {
		var m map[string]string
		if json.Unmarshal([]byte(raw), &m) != nil {
			return "", "", errBitPornCred
		}
		return strings.TrimSpace(m["token"]), strings.TrimSpace(m["cookie"]), nil
	}
	return raw, "", nil
}

// bitPornGet 统一 GET：注入 Accept/鉴权头；401/403 归一 ErrNotLoggedIn（chain 据此
// 提示重新配置凭据），CF 盾与非 200 出声（不把错误页当数据解析）。
func (b *BitPorn) bitPornGet(ctx context.Context, rawURL, cookie string,
	auth map[string]string) (*httpclient.Response, error) {
	headers := map[string]string{"Accept": "application/json"}
	for k, v := range auth {
		headers[k] = v
	}
	resp, err := b.hc.GetWithHeaders(ctx, rawURL, cookie, headers, true)
	if err != nil {
		return nil, err
	}
	if resp.IsCloudflare() {
		return nil, fmt.Errorf("blocked by cloudflare on %s", rawURL)
	}
	if resp.StatusCode == http.StatusUnauthorized ||
		resp.StatusCode == http.StatusForbidden {
		return nil, site.ErrNotLoggedIn
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("bitporn: HTTP %d on %s", resp.StatusCode, rawURL)
	}
	return resp, nil
}

// Search 按凭据分流：有 Token 走兼容搜索（能直接拿到免 Cookie 下载直链），否则走
// 会话 Cookie 的原生搜索。page 无对应上游参数（固定 per/perPage=100 取最新）。
func (b *BitPorn) Search(ctx context.Context, def *site.SiteMetadata, baseURL,
	credRaw, keyword, category string, page int) ([]site.Torrent, error) {
	token, cookie, err := BitPornCred(credRaw)
	if err != nil {
		return nil, err
	}
	if token != "" {
		return b.searchCompat(ctx, def, baseURL, token, keyword)
	}
	return b.searchNative(ctx, def, baseURL, cookie, keyword)
}

// searchCompat 照译 searchWithCompatApi：固定 perPage=100 / sortField=created_at /
// sortDirection=desc；固定过滤（cat/res 逗号串、fl/du/featured 开关）经
// def.ExtraParam 传入。数组参数按 axios 默认序列化发 key[]=v（Laravel 兼容口径）。
func (b *BitPorn) searchCompat(ctx context.Context, def *site.SiteMetadata,
	baseURL, token, keyword string) ([]site.Torrent, error) {
	q := url.Values{}
	q.Set("perPage", "100")
	q.Set("sortField", "created_at")
	q.Set("sortDirection", "desc")
	if kw := strings.TrimSpace(keyword); kw != "" {
		q.Set("name", kw)
	}
	if cat := bitPornExtraParam(def, "cat"); cat != "" {
		for _, v := range bitPornSplitCSV(cat) {
			q.Add("categories[]", v)
		}
	}
	if res := bitPornExtraParam(def, "res"); res != "" {
		for _, v := range bitPornSplitCSV(res) {
			q.Add("resolutions[]", v)
		}
	}
	if bitPornExtraParam(def, "fl") != "" {
		q.Add("free[]", "100")
	}
	if bitPornExtraParam(def, "du") != "" {
		q.Set("doubleup", "1")
	}
	if bitPornExtraParam(def, "featured") != "" {
		q.Set("featured", "1")
	}
	resp, err := b.bitPornGet(ctx,
		joinURL(baseURL, "/api/torrents/filter?"+q.Encode()), "",
		map[string]string{"Authorization": "Bearer " + token})
	if err != nil {
		return nil, err
	}
	rows, err := bitPornCompatRows(resp.Body)
	if err != nil {
		return nil, err
	}
	origin := strings.TrimRight(baseURL, "/")
	out := make([]site.Torrent, 0, len(rows))
	for _, row := range rows {
		out = append(out, bitPornCompatTorrent(origin, row))
	}
	return out, nil
}

// bitPornCompatRows 解行：响应体是 {"data":[...]} 或顶层 [...]（照译
// Array.isArray(data?.data) ? data.data : Array.isArray(data) 的两种形状）。
func bitPornCompatRows(body []byte) ([]map[string]any, error) {
	var wrapped struct {
		Data json.RawMessage `json:"data"`
	}
	if json.Unmarshal(body, &wrapped) == nil && len(wrapped.Data) > 0 {
		body = wrapped.Data
	}
	var rows []map[string]any
	if err := json.Unmarshal(body, &rows); err != nil {
		return nil, fmt.Errorf("bitporn: 兼容搜索响应不是种子数组: %w", err)
	}
	return rows, nil
}

// bitPornNativeSwitch 原生搜索的开关型参数（线上口径 =1，照译
// generateRequestConfig 逐项 params[key]=1）。
var bitPornNativeSwitch = []string{
	"fl", "du", "featured", "bookmarked", "favorites",
}

// searchNative 照译原生搜索：GET /api/torrents?q=..&per=100&sort=created（依赖会
// 话 Cookie）；cat/res 逗号串与 seed/mine 原样、开关型 =1，均经 def.ExtraParam 传
// 入。响应行在 items[]。
func (b *BitPorn) searchNative(ctx context.Context, def *site.SiteMetadata,
	baseURL, cookie, keyword string) ([]site.Torrent, error) {
	q := url.Values{}
	if kw := strings.TrimSpace(keyword); kw != "" {
		q.Set("q", kw)
	}
	q.Set("per", "100")
	q.Set("sort", "created")
	for _, k := range []string{"cat", "res", "seed", "mine"} {
		if v := bitPornExtraParam(def, k); v != "" {
			q.Set(k, v)
		}
	}
	for _, k := range bitPornNativeSwitch {
		if bitPornExtraParam(def, k) != "" {
			q.Set(k, "1")
		}
	}
	resp, err := b.bitPornGet(ctx,
		joinURL(baseURL, "/api/torrents?"+q.Encode()), cookie, nil)
	if err != nil {
		return nil, err
	}
	var list struct {
		Items []map[string]any `json:"items"`
	}
	if err := json.Unmarshal(resp.Body, &list); err != nil {
		return nil, fmt.Errorf("bitporn: 原生搜索响应无法解析: %w", err)
	}
	origin := strings.TrimRight(baseURL, "/")
	out := make([]site.Torrent, 0, len(list.Items))
	for _, row := range list.Items {
		out = append(out, bitPornNativeTorrent(origin, row))
	}
	return out, nil
}

// FetchUserInfo 按凭据分流：有 Token 走 GET /api/user（Bearer），有会话 Cookie 再
// 并行静默补齐时魔/邀请数与扩展统计；没 Token 走 /api/me + /api/profile/{name}
// 的 Cookie 全量流程（未登录 → ErrNotLoggedIn）。
func (b *BitPorn) FetchUserInfo(ctx context.Context, def *site.SiteMetadata,
	baseURL, credRaw string) (*site.UserInfo, error) {
	token, cookie, err := BitPornCred(credRaw)
	if err != nil {
		return nil, err
	}
	if token != "" {
		u, ferr := b.fetchCompatUser(ctx, baseURL, token)
		if ferr != nil {
			return nil, ferr
		}
		b.enrichAux(ctx, baseURL, cookie, u, true)
		return u, nil
	}
	return b.fetchCookieUser(ctx, baseURL, cookie)
}

// fetchCompatUser GET /api/user（Bearer）：上传/下载量兼容数字与 "1.5 TB" 字符串
// （parseSize）；ratio=null（下载量为 0）跳过不写；group → 等级。
func (b *BitPorn) fetchCompatUser(ctx context.Context, baseURL,
	token string) (*site.UserInfo, error) {
	resp, err := b.bitPornGet(ctx, joinURL(baseURL, "/api/user"), "",
		map[string]string{"Authorization": "Bearer " + token})
	if err != nil {
		return nil, err
	}
	var u map[string]any
	if err := json.Unmarshal(resp.Body, &u); err != nil {
		return nil, fmt.Errorf("bitporn: /api/user 响应无法解析: %w", err)
	}
	name := bitPornStr(u["username"])
	if name == "" {
		// TS NoUserInputError 口径：Token 查无此人 = 凭据失效。
		return nil, fmt.Errorf(
			"bitporn: /api/user 未返回用户名（Token 可能失效）: %w",
			site.ErrNotLoggedIn)
	}
	ui := &site.UserInfo{
		Name:       name,
		Level:      bitPornStr(u["group"]),
		Uploaded:   bitPornParseSize(u["uploaded"]),
		Downloaded: bitPornParseSize(u["downloaded"]),
	}
	ui.Bonus, _ = bitPornFloat(u["seedbonus"])
	ui.Seeding = int(bitPornInt(u["seeding"]))
	ui.Leeching = int(bitPornInt(u["leeching"]))
	if r, ok := bitPornFloat(u["ratio"]); ok {
		ui.Ratio = r
	}
	return ui, nil
}

// fetchCookieUser Cookie 通道：/api/me 取基础资料与用户名，/api/profile/{name} 取
// id/入站/活跃/真实量等扩展统计；最后并行静默补时魔/邀请数。
func (b *BitPorn) fetchCookieUser(ctx context.Context, baseURL,
	cookie string) (*site.UserInfo, error) {
	resp, err := b.bitPornGet(ctx, joinURL(baseURL, "/api/me"), cookie, nil)
	if err != nil {
		return nil, err
	}
	var me map[string]any
	if err := json.Unmarshal(resp.Body, &me); err != nil {
		return nil, fmt.Errorf("bitporn: /api/me 响应无法解析: %w", err)
	}
	name := bitPornStr(me["username"])
	if name == "" {
		// TS NeedLoginError 口径：/api/me 解析不出用户名 = 会话失效。
		return nil, fmt.Errorf(
			"bitporn: /api/me 未返回用户名（会话可能过期）: %w",
			site.ErrNotLoggedIn)
	}
	ui := &site.UserInfo{
		Name:       name,
		Uploaded:   bitPornParseSize(me["uploaded"]),
		Downloaded: bitPornParseSize(me["downloaded"]),
	}
	ui.Bonus, _ = bitPornFloat(me["bon"])
	ui.Seeding = int(bitPornInt(me["seeding"]))
	ui.Leeching = int(bitPornInt(me["leeching"]))
	if r, ok := bitPornFloat(me["ratio"]); ok {
		ui.Ratio = r
	}
	ui.Level = bitPornStr(me["rank_name"])
	if ui.Level == "" {
		ui.Level = bitPornStr(me["role_name"])
	}
	if strings.EqualFold(bitPornStr(me["role_name"]), "supporter") {
		ui.IsDonor = true
	}
	if avatar := bitPornStr(me["avatar"]); avatar != "" {
		ui.Avatar = bitPornAbsURL(baseURL, avatar)
	}
	resp, err = b.bitPornGet(ctx,
		joinURL(baseURL, "/api/profile/"+url.PathEscape(name)), cookie, nil)
	if err != nil {
		return nil, err
	}
	var prof map[string]any
	if err := json.Unmarshal(resp.Body, &prof); err != nil {
		return nil, fmt.Errorf("bitporn: /api/profile 响应无法解析: %w", err)
	}
	bitPornApplyProfile(ui, prof, baseURL, time.Now())
	b.enrichAux(ctx, baseURL, cookie, ui, false)
	return ui, nil
}

// enrichAux 有 Cookie 时并行补时魔（profile/{name}/bon/earning）与邀请数
// （invites），best-effort 失败静默跳过；includeProfile 时（Token 主路径）再补
// /api/me 头像与 /api/profile 扩展统计。未读通知（notifications/unread）引擎无
// 落位字段，不取。
func (b *BitPorn) enrichAux(ctx context.Context, baseURL, cookie string,
	u *site.UserInfo, includeProfile bool) {
	if u.Name == "" || cookie == "" {
		return
	}
	profilePath := "/api/profile/" + url.PathEscape(u.Name)
	var (
		earn, invites          map[string]float64
		me, prof               map[string]any
		okE, okI, okMe, okProf bool
	)
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		earn, okE = bitPornGetJSON[map[string]float64](ctx, b,
			joinURL(baseURL, profilePath+"/bon/earning"), cookie)
	}()
	go func() {
		defer wg.Done()
		invites, okI = bitPornGetJSON[map[string]float64](ctx, b,
			joinURL(baseURL, "/api/invites"), cookie)
	}()
	if includeProfile {
		wg.Add(2)
		go func() {
			defer wg.Done()
			me, okMe = bitPornGetJSON[map[string]any](ctx, b,
				joinURL(baseURL, "/api/me"), cookie)
		}()
		go func() {
			defer wg.Done()
			prof, okProf = bitPornGetJSON[map[string]any](ctx, b,
				joinURL(baseURL, profilePath), cookie)
		}()
	}
	wg.Wait()
	if okE && earn["per_hour"] > 0 {
		u.BonusPerHour = earn["per_hour"]
	}
	if okI && invites["left"] > 0 {
		u.Invited = int(invites["left"])
	}
	if okMe {
		if avatar := bitPornStr(me["avatar"]); u.Avatar == "" && avatar != "" {
			u.Avatar = bitPornAbsURL(baseURL, avatar)
		}
		if strings.EqualFold(bitPornStr(me["role_name"]), "supporter") {
			u.IsDonor = true
		}
	}
	if okProf {
		bitPornApplyProfile(u, prof, baseURL, time.Now())
	}
}

// bitPornGetJSON GET 并解 JSON 的 best-effort 小工具：任何失败返回零值与 false。
func bitPornGetJSON[T any](ctx context.Context, b *BitPorn,
	target, cookie string) (T, bool) {
	var out T
	resp, err := b.bitPornGet(ctx, target, cookie, nil)
	if err != nil {
		return out, false
	}
	if json.Unmarshal(resp.Body, &out) != nil {
		return out, false
	}
	return out, true
}
