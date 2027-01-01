// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

package chain

// API 直连下载分流表 —— 从 site_torrent.go 抽出（该文件顶 400 行门禁，加分支必超）。
// 这些站的 .torrent 接口要么只认 Token/签名会话，要么要专用会话 Cookie，下载器
// 直连拿不到，统一由后端带凭据拉取。表按 schema 索引；sunnypt 按 ID 特判
// （历史上只对该站走直连）。

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"mime/multipart"
	"net/url"
	"regexp"
	"strings"

	"github.com/hxpt/ptpatronus/internal/site"
	"github.com/hxpt/ptpatronus/internal/site/schemas"
)

// apiTorrentFetch 统一分流签名；baseURL 供同站校验与 api 子域名推导使用。
type apiTorrentFetch func(ctx context.Context, c *SiteChain,
	baseURL, downloadURL, cred string) ([]byte, string, error)

var apiTorrentFetchBySchema = map[string]apiTorrentFetch{
	// piggo：签名会话 POST download-link 换直链。
	"piggo": func(ctx context.Context, c *SiteChain, _, downloadURL,
		cred string) ([]byte, string, error) {
		return c.fetchPiggoTorrentFile(ctx, downloadURL, cred)
	},
	// stageabove：下载接口只认个人 API Token（Bearer）。
	"stageabove": func(ctx context.Context, c *SiteChain, baseURL, downloadURL,
		cred string) ([]byte, string, error) {
		return c.fetchStageAboveTorrentFile(ctx, baseURL, downloadURL, cred)
	},
	// cbg：搜索行只给详情页锚点，直链要 POST genDlToken 现签。
	"cbg": fetchCbgTorrentFile,
	// bitporn：下载接口认浏览器会话 Cookie；兼容通道签发的 rsskey 直链免凭据。
	"bitporn": fetchBitPornTorrentFile,
}

var apiTorrentFetchByID = map[string]apiTorrentFetch{
	// sunnypt：下载走 Bearer 直连 api.sunnypt.top（主站 cookie 会话层对后端不可用）。
	"sunnypt": func(ctx context.Context, c *SiteChain, _, downloadURL,
		cred string) ([]byte, string, error) {
		return c.fetchSunnyptTorrentFile(ctx, downloadURL, cred)
	},
}

// apiTorrentFetcherFor 返回该站的 API 直连下载函数；nil 表示走通用 cookie 路径。
func apiTorrentFetcherFor(def *site.SiteMetadata) apiTorrentFetch {
	if def == nil {
		return nil
	}
	if fn, ok := apiTorrentFetchByID[def.ID]; ok {
		return fn
	}
	return apiTorrentFetchBySchema[def.Schema]
}

// cbgDetailIDRe 从下载占位 URL 提种子 id（站点详情页 /#/detail/{id} 或旧 details.php）。
var cbgDetailIDRe = regexp.MustCompile(
	`(?:#/detail/|/detail/|details\.php\?id=)(\d+)`)

// fetchCbgTorrentFile 藏宝阁下载：POST /api/torrent/genDlToken 现签直链（x-api-key +
// multipart id），再 GET 直链取种子字节。占位 URL 是站点域详情锚点，同站守卫已过；
// 现签出的直链可能在 api 子域，是我们自己换来的，不再过同站守卫。
func fetchCbgTorrentFile(ctx context.Context, c *SiteChain,
	baseURL, downloadURL, cred string) ([]byte, string, error) {
	token, err := schemas.CbgToken(cred)
	if err != nil {
		return nil, "", err
	}
	m := cbgDetailIDRe.FindStringSubmatch(downloadURL)
	if m == nil {
		return nil, "", fmt.Errorf("cbg download url has no torrent id: %s",
			sanitizeURLSecrets(downloadURL))
	}
	apiBase, err := cbgAPIBase(baseURL)
	if err != nil {
		return nil, "", err
	}
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	_ = w.WriteField("id", m[1])
	_ = w.Close()
	genURL := apiBase + "/api/torrent/genDlToken"
	resp, err := c.hc.Do(ctx, "POST", genURL, buf.Bytes(),
		map[string]string{
			"Content-Type": w.FormDataContentType(),
			"x-api-key":    token,
			"origin":       baseURL,
		}, "", true)
	if err != nil {
		return nil, "", fmt.Errorf("cbg genDlToken: %s",
			sanitizeURLSecrets(err.Error()))
	}
	if resp.StatusCode == 401 || resp.StatusCode == 403 {
		return nil, "", site.ErrNotLoggedIn
	}
	var envelope struct {
		Code    string `json:"code"`
		Data    string `json:"data"`
		Message string `json:"message"`
	}
	if jerr := json.Unmarshal(resp.Body, &envelope); jerr != nil ||
		envelope.Message != "SUCCESS" || envelope.Data == "" {
		msg := envelope.Message
		if msg == "" {
			msg = sanitizeURLSecrets(string(resp.Body))
		}
		return nil, "", fmt.Errorf("cbg genDlToken failed: %s", msg)
	}
	link := envelope.Data
	if !strings.HasPrefix(link, "http") {
		link = apiBase + link
	}
	dlResp, derr := c.hc.Get(ctx, link, "", true)
	if derr != nil {
		return nil, "", fmt.Errorf("fetch torrent: %s",
			sanitizeURLSecrets(derr.Error()))
	}
	if dlResp.StatusCode == 401 || dlResp.StatusCode == 403 {
		return nil, "", site.ErrNotLoggedIn
	}
	content, err := c.classifyAndConfirm(ctx, dlResp, baseURL, link, "")
	if err != nil {
		return nil, "", err
	}
	return content, torrentFileName(dlResp, link), nil
}

// cbgAPIBase 由站点根 URL 推 API 域（cangbao.ge → https://api.cangbao.ge）。
// 与上游契约一致：API 与页面分域，主机名首段换成 api。
func cbgAPIBase(baseURL string) (string, error) {
	u, err := url.Parse(baseURL)
	if err != nil || u.Host == "" {
		return "", fmt.Errorf("cbg site base url invalid: %q", baseURL)
	}
	parts := strings.Split(u.Hostname(), ".")
	if len(parts) > 2 {
		parts[0] = "api"
	} else {
		parts = append([]string{"api"}, parts...)
	}
	u.Host = strings.Join(parts, ".")
	u.Path = ""
	u.RawQuery = ""
	u.Fragment = ""
	return strings.TrimRight(u.String(), "/"), nil
}

// fetchBitPornTorrentFile BitPorn 下载：链接认浏览器会话 Cookie（兼容通道签发的
// rsskey 直链免凭据）。有 Cookie 用 Cookie，有 Token 加 Bearer，两者皆无交回下载器
// 直连（rsskey 链接可直连，原生链接届时失败原因也更贴近现场）。
func fetchBitPornTorrentFile(ctx context.Context, c *SiteChain,
	baseURL, downloadURL, cred string) ([]byte, string, error) {
	token, cookie, err := schemas.BitPornCred(cred)
	if err != nil {
		return nil, "", err
	}
	if cookie == "" && token == "" {
		return nil, "", ErrDelegatedToDownloader
	}
	headers := map[string]string{}
	if token != "" {
		headers["Authorization"] = "Bearer " + token
	}
	resp, err := c.hc.GetWithHeaders(ctx, downloadURL, cookie, headers, true)
	if err != nil {
		return nil, "", fmt.Errorf("fetch torrent: %s",
			sanitizeURLSecrets(err.Error()))
	}
	if resp.StatusCode == 401 || resp.StatusCode == 403 {
		return nil, "", site.ErrNotLoggedIn
	}
	content, err := c.classifyAndConfirm(ctx, resp, baseURL, downloadURL, cookie)
	if err != nil {
		return nil, "", err
	}
	return content, torrentFileName(resp, downloadURL), nil
}
