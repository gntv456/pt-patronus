// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

package schemas

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"mime/multipart"
	"net"
	"net/url"
	"regexp"
	"strconv"
	"strings"

	"github.com/hxpt/ptpatronus/internal/httpclient"
	"github.com/hxpt/ptpatronus/internal/site"
)

// Cbg 藏宝阁适配器：站点 2027-01 由 NexusPHP 页面迁到自研系统，走与 M-Team 同款
// mTorrent JSON API（契约源 tmp/ptd-upstream defs/cbg.ts）。要点：API 只在 api. 子域
// （cangbao.ge → api.cangbao.ge，站点域名仅出 origin 头与深链）；请求全 POST、信封
// {code,data,message} 成功判定 message=="SUCCESS"；鉴权只认个人 API Token
// （x-api-key，存 API Key 列），无 cookie 通道；.torrent 直链由 genDlToken 现签。
type Cbg struct {
	hc *httpclient.Client
}

// NewCbg 构造适配器，注入共享 httpclient（与 NewMTeam 同形；注册接线在 app 层）。
func NewCbg(hc *httpclient.Client) *Cbg { return &Cbg{hc: hc} }

func (c *Cbg) Schema() string { return "cbg" }
func (c *Cbg) Name() string   { return "site.cbg" }
func (c *Cbg) Priority() int  { return 100 }

// CbgToken 从凭据串取 Token（裸 Token 或 JSON {token,api_key}，复用 StageAboveToken
// 同形解包）；空串报 cbg 专属缺凭据指引，绝不发匿名请求。导出给 chain 分流复用。
func CbgToken(raw string) (string, error) {
	tok, _ := StageAboveToken(raw)
	if tok != "" {
		return tok, nil
	}
	return "", errors.New(
		"cbg api token required（藏宝阁「个人主页 → 安全设置 → API Token」签发，" +
			"填入 API Key）")
}

// cbgHeaders 公共请求头：x-api-key 鉴权 + origin=站点根 URL（白名单校验依据）。
func cbgHeaders(baseURL, token string) map[string]string {
	return map[string]string{
		"x-api-key":    token,
		"origin":       cbgOrigin(baseURL),
		"Content-Type": "application/json",
		"Accept":       "application/json",
	}
}

// cbgEnvelope 统一响应信封。code 契约为字符串，json.Number 兼容数字/字符串形态。
type cbgEnvelope struct {
	Code    json.Number     `json:"code"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data"`
}

// cbgCheckEnvelope 统一信封判定：message=="SUCCESS" 才算成功；HTTP 401/403 与鉴权类
// 业务消息归一为 ErrNotLoggedIn（chain 据此提示重配凭据），其余按 message 报错。
func cbgCheckEnvelope(resp *httpclient.Response, api string) (
	json.RawMessage, error) {
	if resp.IsCloudflare() {
		return nil, fmt.Errorf("blocked by cloudflare on %s", api)
	}
	if resp.StatusCode == 401 || resp.StatusCode == 403 {
		return nil, site.ErrNotLoggedIn
	}
	var env cbgEnvelope
	if err := json.Unmarshal(resp.Body, &env); err != nil {
		return nil, fmt.Errorf("cbg: 响应不是合法 JSON（HTTP %d）: %w",
			resp.StatusCode, err)
	}
	if env.Message == "SUCCESS" {
		return env.Data, nil
	}
	if isMTAuthError(env.Code.String(), env.Message) {
		return nil, site.ErrNotLoggedIn
	}
	if env.Message != "" {
		return nil, fmt.Errorf("cbg: %s", env.Message)
	}
	return nil, fmt.Errorf("cbg: API 返回 code=%s", env.Code.String())
}

// cbgRequest 向 api 子域名 POST JSON 并校验信封，返回 data 原始 JSON。无实参的端点
// 发空对象 {}：同族 mTorrent 服务端按「无字段」处理，避免裸空 body。
func (c *Cbg) cbgRequest(ctx context.Context, baseURL, token, path string,
	body map[string]any) (json.RawMessage, error) {
	api := cbgAPIBase(baseURL)
	payload, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}
	hdrs := cbgHeaders(baseURL, token)
	resp, err := c.hc.Do(ctx, "POST", joinURL(api, path), payload, hdrs, "", true)
	if err != nil {
		return nil, err
	}
	return cbgCheckEnvelope(resp, api)
}

// cbgAPIBase 推 API 子域名：主机第一段换成 api（cangbao.ge / www.cangbao.ge 都落
// 到 api.cangbao.ge）。IP/localhost（测试 httptest）与已是 api. 主机原样返回——
// 对它们改写只会产出无效主机名。
func cbgAPIBase(baseURL string) string {
	u, err := url.Parse(strings.TrimSpace(baseURL))
	if err != nil || u.Scheme == "" || u.Host == "" {
		return baseURL
	}
	host := strings.ToLower(u.Hostname())
	if net.ParseIP(host) != nil || host == "localhost" || host == "api" ||
		strings.HasPrefix(host, "api.") {
		return strings.TrimRight(baseURL, "/")
	}
	parts := strings.Split(host, ".")
	if len(parts) > 2 {
		parts[0] = "api" // www.cangbao.ge → api.cangbao.ge
	} else {
		parts = append([]string{"api"}, parts...) // cangbao.ge → api.…
	}
	port := u.Port() // 先取端口再覆盖 u.Host，否则端口随 Host 一起丢
	u.Host = strings.Join(parts, ".")
	if port != "" {
		u.Host += ":" + port
	}
	u.Path, u.RawQuery, u.Fragment = "", "", ""
	return strings.TrimRight(u.String(), "/")
}

// cbgOrigin 站点根 URL（清掉路径/参数/锚点）：origin 头与详情深链共用基准。
func cbgOrigin(baseURL string) string {
	u, err := url.Parse(strings.TrimSpace(baseURL))
	if err != nil || u.Scheme == "" || u.Host == "" {
		return strings.TrimRight(baseURL, "/") + "/"
	}
	u.Path, u.RawQuery, u.Fragment = "/", "", ""
	return u.String()
}

// Search POST /api/torrent/search 按 data.data[] 组装种子。每页固定 pageSize=100
// （契约值）；keyword 可选；促销 discount 无引擎传参入口，不接。分类筛选接引擎
// 媒体类型通道：category 命中 def.SearchCategories（yaml search_categories）带 categories。
func (c *Cbg) Search(ctx context.Context, def *site.SiteMetadata, baseURL,
	token, keyword, category string, page int) ([]site.Torrent, error) {
	tok, err := CbgToken(token)
	if err != nil {
		return nil, err
	}
	body := map[string]any{"pageNumber": max(page, 1), "pageSize": 100}
	if kw := strings.TrimSpace(keyword); kw != "" {
		body["keyword"] = kw
	}
	// 引擎媒体类型 → 站点分类 id（NexusPHP cat[] 同通道）；空=综合不过滤。
	if ids := def.SearchCategories[category]; len(ids) > 0 {
		body["categories"] = ids
	}
	data, err := c.cbgRequest(ctx, baseURL, tok, "/api/torrent/search", body)
	if err != nil {
		return nil, err
	}
	var pageData struct {
		Items []map[string]any `json:"data"`
	}
	if err := json.Unmarshal(data, &pageData); err != nil {
		return nil, fmt.Errorf("cbg: 搜索结果无法解析: %w", err)
	}
	// 行数组缺失=结构与定义不符，报错而非伪装成「无结果」（stageabove 同口径）。
	if pageData.Items == nil {
		return nil, fmt.Errorf("cbg: 搜索结果结构不符（data.data 缺失）")
	}
	out := make([]site.Torrent, 0, len(pageData.Items))
	// 空行（无 id 且无标题）丢弃；「无字段结构」不属于种子行。
	for _, it := range pageData.Items {
		if t := parseCbgTorrent(it, baseURL); t.ID != "" || t.Title != "" {
			out = append(out, t)
		}
	}
	return out, nil
}

// cbgCategoryNames 站点 category 字符串 id → 中文名（契约 siteCategory 十类）。
var cbgCategoryNames = map[string]string{
	"401": "电影", "402": "剧集", "403": "短剧", "404": "动画", "405": "动漫",
	"406": "儿童", "407": "综艺", "408": "纪录", "409": "音乐", "410": "书籍",
}

// cbgDownFactors 剥掉 2X 前缀后的枚举 → 下载系数；未命中按普通 1（含缺省 NORMAL）。
var cbgDownFactors = map[string]float64{
	"FREE": 0, "PERCENT_50": 0.5, "PERCENT_30": 0.3,
}

// cbgDiscountFactors 促销枚举 → 量系数（契约 mapDiscountToFactors，大小写归一）：
// 下载 FREE/_2X_FREE→0、PERCENT_50/_2X_PERCENT_50→0.5、PERCENT_30→0.3、其余 1；
// 上传枚举带 2X 前缀（_2X/_2X_FREE/_2X_PERCENT_50）→2，其余 1。
func cbgDiscountFactors(discount string) (down, up float64) {
	norm := strings.ToUpper(strings.TrimSpace(discount))
	if norm == "" {
		norm = "NORMAL" // 缺省按普通促销计，与契约 discount ?? "NORMAL" 一致
	}
	up = 1.0
	base := norm
	// 剥 2X 前缀（_2X_/2X_/_2X/2X）再查下载系数，与契约正则 ^_?2X_? 等价。
	for _, p := range []string{"_2X_", "2X_", "_2X", "2X"} {
		if strings.HasPrefix(base, p) {
			base = strings.TrimPrefix(base, p)
			up = 2
			break
		}
	}
	down, ok := cbgDownFactors[base]
	if !ok {
		down = 1
	}
	return down, up
}

// parseCbgTorrent 一条搜索行 → Torrent。详情页是 SPA hash 路由 <origin>#/detail/<id>；
// 下载直链不落地（genDlToken 现签现用），DownloadURL 填 /detail/<id> 路径占位：
// 推种/订阅/刷流链按非空 URL 起步，chain 分流取 id 现签直链；不用 hash 锚点是
// 为了订阅去重按 fragment 归一后仍逐种子唯一。封面/评论/作者契约里有、
// site.Torrent 无对应字段，不落。
func parseCbgTorrent(it map[string]any, baseURL string) site.Torrent {
	status, _ := it["status"].(map[string]any)
	id := strings.TrimSpace(getString(it, "id"))
	// id → 中文名；查不到留原值（新分类上线前不至于显示空白）。
	cat := getString(it, "category")
	if name, ok := cbgCategoryNames[strings.TrimSpace(cat)]; ok {
		cat = name
	}
	origin := cbgOrigin(baseURL)
	t := site.Torrent{
		ID:        id,
		Title:     getString(it, "name"),
		SubTitle:  getString(it, "smallDescr"),
		Time:      getString(it, "createdDate"),
		Category:  cat,
		Size:      site.FormatBytes(toInt64(it["size"])),
		Seeders:   int(toInt64(getAny(status, "seeders"))),
		Leechers:  int(toInt64(getAny(status, "leechers"))),
		Completed: int(toInt64(getAny(status, "timesCompleted"))),
		// 占位链路见 fetchCbgTorrentFile（chain/site_torrent_apidl.go）。
		DownloadURL: origin + "/detail/" + id,
		DetailURL:   origin + "#/detail/" + id,
	}
	t.DownloadVolumeFactor, t.UploadVolumeFactor =
		cbgDiscountFactors(getString(status, "discount"))
	t.Free = t.DownloadVolumeFactor == 0
	if toInt64(getAny(status, "toppingLevel")) > 0 {
		t.Tags = []string{"置顶"}
	}
	return t
}

// FetchUserInfo 三连聚合：/api/member/profile（身份/流量/等级）为主，做种统计与
// 时魔力两个辅助端点 best-effort（失败归零不拖垮主资料）。profile 缺用户 id 时
// 报错：不返回全 0 资料（chain 会把空快照当有效结果落库，同 stageabove 口径）。
func (c *Cbg) FetchUserInfo(ctx context.Context, def *site.SiteMetadata,
	baseURL, token string) (*site.UserInfo, error) {
	tok, err := CbgToken(token)
	if err != nil {
		return nil, err
	}
	data, err := c.cbgRequest(ctx, baseURL, tok, "/api/member/profile",
		map[string]any{})
	if err != nil {
		return nil, err
	}
	var prof struct {
		ID               any    `json:"id"`
		Username         string `json:"username"`
		CreatedDate      string `json:"createdDate"`
		Level            string `json:"level"`
		LastModifiedDate string `json:"lastModifiedDate"`
		MemberCount      struct {
			Uploaded   any `json:"uploaded"`
			Downloaded any `json:"downloaded"`
			Bonus      any `json:"bonus"`
		} `json:"memberCount"`
	}
	if err := json.Unmarshal(data, &prof); err != nil {
		return nil, fmt.Errorf("cbg: profile 响应无法解析: %w", err)
	}
	uid := strconv.FormatInt(toInt64(prof.ID), 10)
	if uid == "0" {
		return nil, fmt.Errorf("cbg: profile 未返回用户 id")
	}
	seed, leech, seedSize, bonusPH := c.fetchCbgAux(ctx, baseURL, tok)
	levelName, levelID := cbgLevel(prof.Level)
	return &site.UserInfo{
		ID:           uid,
		Name:         prof.Username,
		Level:        levelName,
		LevelID:      levelID,
		JoinDate:     prof.CreatedDate,
		LastAccessAt: prof.LastModifiedDate,
		Uploaded:     toInt64(prof.MemberCount.Uploaded),
		Downloaded:   toInt64(prof.MemberCount.Downloaded),
		Bonus:        toFloat64(prof.MemberCount.Bonus),
		Seeding:      seed,
		Leeching:     leech,
		SeedingSize:  seedSize,
		BonusPerHour: bonusPH,
	}, nil
}

// cbgLevels profile.level 英文键 →（序号, 中文等级名）。契约 levelNameMap，与
// level_requirements v2 十级一致；查不到名字留原值、序号缺省 1（新手，契约口径）。
var cbgLevels = map[string]struct {
	id   int
	name string
}{
	"Peasant": {0, "待改善"}, "User": {1, "新手"}, "Power User": {2, "进阶用户"},
	"Elite": {3, "资深用户"}, "Crazy": {4, "精英用户"}, "Insane": {5, "核心用户"},
	"Veteran": {6, "元老用户"}, "Extreme": {7, "长老用户"},
	"Ultimate": {8, "宗师用户"}, "Nexus Master": {9, "殿堂尊者"},
}

func cbgLevel(level string) (string, int) {
	if lv, ok := cbgLevels[strings.TrimSpace(level)]; ok {
		return lv.name, lv.id
	}
	return level, 1
}

// fetchCbgAux 聚合 myPeerStatus（做种统计）与 mybonus（时魔力），best-effort 失败归零。
func (c *Cbg) fetchCbgAux(ctx context.Context, baseURL, token string) (
	seed, leech int, seedSize int64, bonusPH float64) {
	data, err := c.cbgRequest(ctx, baseURL, token, "/api/tracker/myPeerStatus",
		map[string]any{})
	if err != nil {
		return 0, 0, 0, 0
	}
	var peer map[string]any
	if json.Unmarshal(data, &peer) == nil {
		seed = int(toInt64(peer["seedingCount"]))
		leech = int(toInt64(peer["leechingCount"]))
		seedSize = toInt64(peer["seedingSize"])
	}
	if data, err = c.cbgRequest(ctx, baseURL, token, "/api/tracker/mybonus",
		map[string]any{}); err == nil {
		var bonus struct {
			BonusPerHour any `json:"bonusPerHour"`
		}
		if json.Unmarshal(data, &bonus) == nil {
			bonusPH = toFloat64(bonus.BonusPerHour)
		}
	}
	return seed, leech, seedSize, bonusPH
}

// GenDlToken 签发 .torrent 直链：multipart/form-data POST /api/torrent/genDlToken
// （仅 id 一个表单字段，契约如此）。直链有时效，chain 分流现取现用，勿入库缓存。
func (c *Cbg) GenDlToken(ctx context.Context, baseURL, apiKey,
	torrentID string) (string, error) {
	token, err := CbgToken(apiKey)
	if err != nil {
		return "", err
	}
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	_ = w.WriteField("id", torrentID)
	_ = w.Close() // bytes.Buffer 写手不会失败
	hdrs := cbgHeaders(baseURL, token)
	hdrs["Content-Type"] = w.FormDataContentType()
	api := cbgAPIBase(baseURL)
	resp, err := c.hc.Do(ctx, "POST", joinURL(api, "/api/torrent/genDlToken"),
		buf.Bytes(), hdrs, "", true)
	if err != nil {
		return "", err
	}
	data, err := cbgCheckEnvelope(resp, api)
	if err != nil {
		return "", err
	}
	var dlURL string
	if err := json.Unmarshal(data, &dlURL); err != nil {
		return "", fmt.Errorf("cbg: genDlToken data 不是字符串: %w", err)
	}
	if dlURL == "" {
		return "", fmt.Errorf("cbg: genDlToken 返回空链接 (id=%s)", torrentID)
	}
	return dlURL, nil
}

// cbgTorrentIDRe 契约 extractTorrentIdFromUrl：#/detail/、/detail/ 与旧 NexusPHP
// details.php?id= 三种形态。CbgTorrentIDFromURL 供 chain 分流取 id 调 genDlToken。
var cbgTorrentIDRe = regexp.MustCompile(
	`(?:#/detail/|/detail/|details\.php\?id=)(\d+)`)

func CbgTorrentIDFromURL(rawURL string) string {
	if m := cbgTorrentIDRe.FindStringSubmatch(rawURL); len(m) > 1 {
		return m[1]
	}
	return ""
}
