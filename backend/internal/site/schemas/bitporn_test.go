// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

package schemas

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/hxpt/ptpatronus/internal/httpclient"
	"github.com/hxpt/ptpatronus/internal/site"
)

var bitPornCtx = context.Background()

func bitPornAdapter() *BitPorn {
	hc, _ := httpclient.New(httpclient.Options{AllowPrivate: true})
	return NewBitPorn(hc)
}

// bitPornDef 测试用站点定义（schema 与线上 yaml 同口径）。
func bitPornDef() *site.SiteMetadata {
	return &site.SiteMetadata{ID: "bitporn", Schema: "bitporn"}
}

// bitPornRoutes 按路径返回预设响应体；未登记的路径 404（覆盖辅助接口静默失败）。
func bitPornRoutes(routes map[string]string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		body, ok := routes[r.URL.Path]
		if !ok {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		_, _ = w.Write([]byte(body))
	}
}

// TestBitPornCred 凭据解包：JSON 两列、缺列、坏 JSON 必须报错、裸串按 Token、空串
// 按未登录（两列都空，适配器照发请求由站点 401 判定）。
func TestBitPornCred(t *testing.T) {
	cases := []struct {
		raw           string
		token, cookie string
		wantErr       bool
	}{
		{`{"token":"t1","cookie":"c1"}`, "t1", "c1", false},
		{`{"token":"t2"}`, "t2", "", false},
		{`{"cookie":"c3"}`, "", "c3", false},
		{`{"token":123}`, "", "", true},
		{`{bad json`, "", "", true},
		{" bare-token ", "bare-token", "", false},
		{"", "", "", false},
	}
	for _, tc := range cases {
		tk, ck, err := BitPornCred(tc.raw)
		if tk != tc.token || ck != tc.cookie || (err != nil) != tc.wantErr {
			t.Errorf("BitPornCred(%q) = (%q,%q,%v), want (%q,%q,err=%v)",
				tc.raw, tk, ck, err, tc.token, tc.cookie, tc.wantErr)
		}
	}
}

// TestBitPornSearchCompat 兼容搜索：Bearer 头 + Accept + 固定参数；attributes 嵌
// 套行翻译：分辨率副标题/分类映射、freeleech 100% → 免费、featured/internal 标签、
// 行内下载直链。
func TestBitPornSearchCompat(t *testing.T) {
	var gotPath, gotAuth, gotAccept string
	var gotQuery url.Values
	srv := httptest.NewServer(http.HandlerFunc(func(
		w http.ResponseWriter, r *http.Request) {
		gotPath, gotAuth = r.URL.Path, r.Header.Get("Authorization")
		gotAccept, gotQuery = r.Header.Get("Accept"), r.URL.Query()
		_, _ = w.Write([]byte(`{"data":[
			{"attributes":{"id":101,"name":"嵌套行","category_id":6,
			 "resolution_id":13,"freeleech":"100%","featured":true,
			 "internal":true,"uploader":{"username":"up1"},
			 "download_link":"/dl/rss-101","details_link":"/torrents/101",
			 "size":1073741824,"created_at":"2026-12-24T10:00:00Z",
			 "seeders":5,"leechers":2,"times_completed":9}}]}`))
	}))
	defer srv.Close()
	got, err := bitPornAdapter().Search(bitPornCtx, bitPornDef(),
		srv.URL, `{"token":"tok","cookie":""}`, "关键词", "", 1)
	if err != nil {
		t.Fatalf("search: %v", err)
	}
	if gotPath != "/api/torrents/filter" || gotAuth != "Bearer tok" ||
		gotAccept != "application/json" {
		t.Errorf("path/headers: %s auth=%q accept=%q", gotPath, gotAuth, gotAccept)
	}
	for k, want := range map[string]string{
		"perPage": "100", "sortField": "created_at",
		"sortDirection": "desc", "name": "关键词",
	} {
		if gotQuery.Get(k) != want {
			t.Errorf("query %s = %q, want %q", k, gotQuery.Get(k), want)
		}
	}
	if len(got) != 1 {
		t.Fatalf("rows: %d", len(got))
	}
	row := got[0]
	if row.ID != "101" || row.Title != "嵌套行" || row.SubTitle != "1080p" ||
		row.Category != "Asian" ||
		row.DetailURL != srv.URL+"/torrents/101" ||
		row.DownloadURL != srv.URL+"/dl/rss-101" {
		t.Errorf("fields/urls: %+v", row)
	}
	if !row.Free || row.DownloadVolumeFactor != 0 || row.UploadVolumeFactor != 1 ||
		len(row.Tags) != 2 || row.Tags[0] != "精选" || row.Tags[1] != "官方" ||
		row.Size != site.FormatBytes(1073741824) || row.Seeders != 5 ||
		row.Leechers != 2 || row.Completed != 9 ||
		row.Time != "2026-12-24 10:00:00" {
		t.Errorf("promo/numeric/time: %+v", row)
	}
}

// TestBitPornSearchCompatFlat 顶层数组 + 平铺字段：freeleech 50% → 0.5、
// double_upload → 上传系数 2、下载/详情链接缺省按 id 补全、无时区时间按 UTC。
func TestBitPornSearchCompatFlat(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(
		w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`[{"id":102,"name":"平铺行","category_id":53,
			"freeleech":"50%","double_upload":true,"uploader":"str-up",
			"size":5368709120,"created_at":"2026-12-24 09:00:00","seeders":1}]`))
	}))
	defer srv.Close()
	got, err := bitPornAdapter().Search(bitPornCtx, bitPornDef(),
		srv.URL, `{"token":"tok"}`, "", "", 1)
	if err != nil {
		t.Fatalf("search: %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("rows: %d", len(got))
	}
	row := got[0]
	if row.SubTitle != "" || row.Category != "Movie" ||
		row.Free || row.DownloadVolumeFactor != 0.5 ||
		row.UploadVolumeFactor != 2 {
		t.Errorf("freeleech 50%%/double_upload：%+v", row)
	}
	if row.DetailURL != srv.URL+"/torrents/102" ||
		row.DownloadURL != srv.URL+"/api/torrents/102/download" ||
		row.Time != "2026-12-24 09:00:00" || row.Seeders != 1 ||
		row.Size != site.FormatBytes(5368709120) {
		t.Errorf("链接补全/time/numeric: %+v", row)
	}
}

// TestBitPornSearchNative 原生搜索：q/per/sort + ExtraParam 的 cat/res/fl；
// items 行翻译：tags 逗号串副标题、free_pct 100 → 免费、sticky 置顶、未知分类兜
// id 原值（契约 author 无落位字段，另经 bitPornAuthorText 纯函数覆盖）。
func TestBitPornSearchNative(t *testing.T) {
	var gotPath, gotCookie string
	var gotQuery url.Values
	srv := httptest.NewServer(http.HandlerFunc(func(
		w http.ResponseWriter, r *http.Request) {
		gotPath, gotQuery = r.URL.Path, r.URL.Query()
		gotCookie = r.Header.Get("Cookie")
		_, _ = w.Write([]byte(`{"items":[
			{"id":201,"name":"原生行","tags":[{"name":"tagA"},{"name":"tagB"}],
			 "category_id":37,"size":1024,
			 "created_at":"2026-12-24T08:30:00Z","seeders":1,
			 "free_pct":100,"double_upload":true,"sticky":true},
			{"id":999,"name":"未知分类","category_id":999,"free_pct":50}]}`))
	}))
	defer srv.Close()
	def := bitPornDef()
	def.ExtraParam = map[string]string{"cat": "6,37", "res": "13,17", "fl": "1"}
	got, err := bitPornAdapter().Search(bitPornCtx, def,
		srv.URL, `{"cookie":"sid=1"}`, "关键词", "", 1)
	if err != nil {
		t.Fatalf("search: %v", err)
	}
	if gotPath != "/api/torrents" || !strings.Contains(gotCookie, "sid=1") {
		t.Errorf("path/cookie: %s %q", gotPath, gotCookie)
	}
	for k, want := range map[string]string{
		"q": "关键词", "per": "100", "sort": "created",
		"cat": "6,37", "res": "13,17", "fl": "1",
	} {
		if gotQuery.Get(k) != want {
			t.Errorf("query %s = %q, want %q", k, gotQuery.Get(k), want)
		}
	}
	if len(got) != 2 {
		t.Fatalf("rows: %d", len(got))
	}
	first := got[0]
	second := got[1]
	if first.SubTitle != "tagA, tagB" || first.Category != "Milf" ||
		!first.Free || first.DownloadVolumeFactor != 0 ||
		first.UploadVolumeFactor != 2 || len(first.Tags) != 1 ||
		first.Tags[0] != "置顶" || first.Time != "2026-12-24 08:30:00" ||
		second.Category != "999" || second.Free ||
		second.DownloadVolumeFactor != 0.5 || second.UploadVolumeFactor != 1 {
		t.Errorf("行翻译：%+v %+v", first, second)
	}
}

// TestBitPornAuthorText 原生行上传者口径：匿名带/不带用户名、不匿名、空名。
func TestBitPornAuthorText(t *testing.T) {
	for _, tc := range []struct {
		name, username, want string
		anonymous            bool
	}{
		{"plain", "native", "native", false},
		{"anon with name", "ghost", "ghost (Anonymous)", true},
		{"anon no name", "", "Anonymous", true},
		{"empty", "", "", false},
	} {
		if got := bitPornAuthorText(tc.username, tc.anonymous); got != tc.want {
			t.Errorf("%s: got %q, want %q", tc.name, got, tc.want)
		}
	}
}

// TestBitPornUnauthorized 未登录口径归一：无凭据搜索走原生接口、Token 模式 403、
// Cookie userinfo 401（no_session）→ 一律 ErrNotLoggedIn。
func TestBitPornUnauthorized(t *testing.T) {
	cases := []struct {
		name, cred, wantPath string
		search               bool
	}{
		{"search no cred 走原生", "", "/api/torrents", true},
		{"search token 403", `{"token":"bad"}`, "/api/torrents/filter", true},
		{"userinfo no session", "", "/api/me", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var gotPath string
			srv := httptest.NewServer(http.HandlerFunc(func(
				w http.ResponseWriter, r *http.Request) {
				gotPath = r.URL.Path
				w.WriteHeader(http.StatusUnauthorized)
				_, _ = w.Write([]byte(`{"error":"no_session"}`))
			}))
			defer srv.Close()
			var err error
			if tc.search {
				_, err = bitPornAdapter().Search(bitPornCtx, bitPornDef(),
					srv.URL, tc.cred, "x", "", 1)
			} else {
				_, err = bitPornAdapter().FetchUserInfo(bitPornCtx, bitPornDef(),
					srv.URL, tc.cred)
			}
			if !errors.Is(err, site.ErrNotLoggedIn) || gotPath != tc.wantPath {
				t.Fatalf("want ErrNotLoggedIn @ %s, got %v (path %s)",
					tc.wantPath, err, gotPath)
			}
		})
	}
}

// TestBitPornUserInfoCompat Token 路径 /api/user：parseSize 字符串口径、ratio=null
// 跳过；无 Cookie 时辅助接口不应发起。
func TestBitPornUserInfoCompat(t *testing.T) {
	var paths []string
	srv := httptest.NewServer(http.HandlerFunc(func(
		w http.ResponseWriter, r *http.Request) {
		paths = append(paths, r.URL.Path)
		if r.Header.Get("Authorization") != "Bearer tok" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		_, _ = w.Write([]byte(`{"username":"alice","group":"PowerUser",
			"uploaded":"1.5 TB","downloaded":4398046511104,"ratio":null,
			"seedbonus":1234.5,"seeding":10,"leeching":3}`))
	}))
	defer srv.Close()
	ui, err := bitPornAdapter().FetchUserInfo(bitPornCtx, bitPornDef(),
		srv.URL, `{"token":"tok"}`)
	if err != nil {
		t.Fatalf("userinfo: %v", err)
	}
	if len(paths) != 1 || paths[0] != "/api/user" {
		t.Fatalf("无 Cookie 不应发辅助请求：%v", paths)
	}
	if ui.Name != "alice" || ui.Level != "PowerUser" ||
		ui.Uploaded != 1649267441664 || ui.Downloaded != 4398046511104 {
		t.Errorf("identity/parseSize: %+v", ui)
	}
	if ui.Ratio != 0 || ui.Bonus != 1234.5 || ui.Seeding != 10 ||
		ui.Leeching != 3 {
		t.Errorf("ratio=null 跳过 / stats: %+v", ui)
	}
}

// TestBitPornUserInfoCompatWithCookie Token 主路径 + 会话 Cookie：并行静默补齐
// 时魔/邀请数，/api/me + /api/profile 扩展统计并入（me role_name=supporter → donor）。
func TestBitPornUserInfoCompatWithCookie(t *testing.T) {
	srv := httptest.NewServer(bitPornRoutes(map[string]string{
		"/api/user":                      `{"username":"alice","group":"User"}`,
		"/api/profile/alice/bon/earning": `{"per_hour":88.5}`,
		"/api/invites":                   `{"left":7}`,
		"/api/me": `{"username":"alice",
			"role_name":"supporter"}`,
		"/api/profile/alice": `{"profile":{"user":{"id":42},
			"joined":"2025-06-01T00:00:00Z","last_seen":"2026-12-30T12:00:00Z",
			"stats":{"real_uploaded":300,"real_downloaded":150,"real_ratio":2,
			 "uploads":5,"forum_posts":9,"seeding_size":8192,"seedtime":3600}}}`,
	}))
	defer srv.Close()
	ui, err := bitPornAdapter().FetchUserInfo(bitPornCtx, bitPornDef(),
		srv.URL, `{"token":"tok","cookie":"sid=1"}`)
	if err != nil {
		t.Fatalf("userinfo: %v", err)
	}
	if ui.BonusPerHour != 88.5 || ui.Invited != 7 ||
		ui.ID != "42" || ui.JoinDate != "2025-06-01" ||
		ui.LastAccessAt != "2026-12-30 12:00:00" {
		t.Errorf("辅助字段/profile 扩展：%+v", ui)
	}
	if ui.TrueUploaded != 300 || ui.TrueDownloaded != 150 || ui.TrueRatio != 2 ||
		ui.Uploads != 5 || ui.Posts != 9 || ui.SeedingSize != 8192 ||
		ui.SeedingTime != 3600 || !ui.IsDonor {
		t.Errorf("真实量/社区统计/donor：%+v", ui)
	}
}

// TestBitPornUserInfoCookiePath Cookie 路径：/api/me + /api/profile/{name} 合并；
// badge "role~rank" 置 donor；me 已有统计不被 profile.stats 覆盖；头像补全绝对地址。
func TestBitPornUserInfoCookiePath(t *testing.T) {
	srv := httptest.NewServer(bitPornRoutes(map[string]string{
		"/api/me": `{"username":"bob","avatar":"/img/a.png","uploaded":100,
			"downloaded":200,"ratio":0.5,"bon":50,"seeding":1,"leeching":2,
			"rank_name":"Veteran"}`,
		"/api/profile/bob": `{"profile":{"user":{"id":77,
			"badge":"supporter~poweruser"},"rank":"","roles":["moderator"],
			"joined":"2025-06-01T00:00:00Z","last_seen":"2026-12-30T12:00:00Z",
			"stats":{"uploaded":999,"seeding":7,"real_uploaded":300,
			 "real_downloaded":400,"real_ratio":0.75,"uploads":5,
			 "forum_posts":9,"seeding_size":8192,"seedtime":3600}}}`,
		"/api/profile/bob/bon/earning": `{"per_hour":3.5}`,
		"/api/invites":                 `{"left":2}`,
	}))
	defer srv.Close()
	ui, err := bitPornAdapter().FetchUserInfo(bitPornCtx, bitPornDef(),
		srv.URL, `{"cookie":"sid=1"}`)
	if err != nil {
		t.Fatalf("userinfo: %v", err)
	}
	if ui.ID != "77" || ui.Name != "bob" || ui.Level != "Veteran" ||
		ui.Avatar != srv.URL+"/img/a.png" {
		t.Errorf("identity/avatar: %+v", ui)
	}
	if ui.Uploaded != 100 || ui.Seeding != 1 || ui.TrueUploaded != 300 ||
		ui.TrueDownloaded != 400 || ui.TrueRatio != 0.75 || ui.Uploads != 5 ||
		ui.Posts != 9 || ui.SeedingSize != 8192 || ui.SeedingTime != 3600 ||
		!ui.IsDonor || ui.BonusPerHour != 3.5 || ui.Invited != 2 {
		t.Errorf("me 统计不覆盖/真实量/donor/辅助字段：%+v", ui)
	}
}

// TestBitPornUserInfoCookieStatsBackfill /api/me 缺统计时从 profile.stats 回填；
// badge rank slug 回填等级名（me 未返回 rank/role 时）；辅助 404 静默。
func TestBitPornUserInfoCookieStatsBackfill(t *testing.T) {
	srv := httptest.NewServer(bitPornRoutes(map[string]string{
		"/api/me": `{"username":"carl"}`,
		"/api/profile/carl": `{"profile":{"user":{"id":9,
			"badge":"uploader~extremeuser"},"stats":{"uploaded":111,
			"downloaded":222,"ratio":1.5,"bon":33,"seeding":4,"leeching":5}}}`,
	}))
	defer srv.Close()
	ui, err := bitPornAdapter().FetchUserInfo(bitPornCtx, bitPornDef(),
		srv.URL, `{"cookie":"sid=1"}`)
	if err != nil {
		t.Fatalf("userinfo: %v", err)
	}
	if ui.Uploaded != 111 || ui.Downloaded != 222 || ui.Ratio != 1.5 ||
		ui.Bonus != 33 || ui.Seeding != 4 || ui.Leeching != 5 ||
		ui.Level != "ExtremeUser" {
		t.Errorf("stats 回填/badge 等级：%+v", ui)
	}
}

// TestBitPornUserInfoAuxSilentFail 辅助接口失败必须静默：主资料照常返回、辅助留空。
func TestBitPornUserInfoAuxSilentFail(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(
		w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/user" {
			_, _ = w.Write([]byte(`{"username":"dave","group":"User"}`))
			return
		}
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()
	ui, err := bitPornAdapter().FetchUserInfo(bitPornCtx, bitPornDef(),
		srv.URL, `{"token":"tok","cookie":"sid=1"}`)
	if err != nil || ui.Name != "dave" || ui.BonusPerHour != 0 ||
		ui.Invited != 0 {
		t.Fatalf("辅助接口失败应静默：%v %+v", err, ui)
	}
}
