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

const stageAboveSearchBody = `{"code":0,"data":{"items":[
 {"id":7,"name":"种子七","small_descr":"副标题","category_name":"剧集",
  "download_url":"/api/torrents/7/download","added":"2026-12-01 10:00:00",
  "size":1073741824,"seeders":3,"leechers":1,"times_completed":9},
 {"id":8,"name":"种子八","size":"5368709120","promotion_active":true,
  "promotion":{"text":"Free","up_multiplier":1,"down_multiplier":0}},
 {"name":"","size":1}
]},"message":"ok"}`

const stageAboveMeBody = `{"code":0,"data":{"user":{"id":42,"username":"alice"}}}`

const stageAboveUserBody = `{"code":0,"data":{"id":42,"username":"alice",
 "added":"2025-01-02 03:04:05","uploaded":1099511627776,"downloaded":4398046511104,
 "ratio":2.5,"seedbonus":1234.5,"seed_points":40000,"seeding_count":10,
 "leeching_count":3,"seedtime":98765,"invites":2,"class":5,"snatches":7,
 "stats":{"seeding":12,"snatches":8}}}`

func stageAboveAdapter() *GenericJSON {
	hc, _ := httpclient.New(httpclient.Options{AllowPrivate: true})
	return NewGenericJSON(hc, "stageabove")
}

func stageAboveDef() *site.SiteMetadata {
	return &site.SiteMetadata{ID: "ptskit", Schema: "stageabove"}
}

// TestStageAboveSearch 带上 Bearer 与约定的查询参数，并按 data.items 组装：
// 旧 /api/ 下载前缀改写到 /api/v1/、缺省下载地址按 id 补、促销倍率落到 Free 标记、空行丢弃。
func TestStageAboveSearch(t *testing.T) {
	var gotAuth, gotAccept string
	var gotQuery url.Values
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth, gotAccept = r.Header.Get("Authorization"), r.Header.Get("Accept")
		gotQuery = r.URL.Query()
		_, _ = w.Write([]byte(stageAboveSearchBody))
	}))
	defer srv.Close()

	got, err := stageAboveAdapter().Search(context.Background(), stageAboveDef(),
		srv.URL, "sta_good", "关键词", "", 2)
	if err != nil {
		t.Fatalf("search: %v", err)
	}
	if gotAuth != "Bearer sta_good" || gotAccept != "application/json" {
		t.Errorf("headers: auth=%q accept=%q", gotAuth, gotAccept)
	}
	for k, want := range map[string]string{
		"search": "关键词", "page": "2", "per_page": "100", "sort": "id", "order": "desc",
	} {
		if gotQuery.Get(k) != want {
			t.Errorf("query %s = %q, want %q", k, gotQuery.Get(k), want)
		}
	}
	if len(got) != 2 {
		t.Fatalf("items: got %d want 2（空行应丢弃）", len(got))
	}
	first := got[0]
	if first.ID != "7" || first.DetailURL != srv.URL+"/torrents/7" {
		t.Errorf("id/detail: %+v", first)
	}
	if first.DownloadURL != srv.URL+"/api/v1/torrents/7/download" {
		t.Errorf("下载地址应把旧 /api/ 前缀改写到 /api/v1/：%q", first.DownloadURL)
	}
	if first.Size != site.FormatBytes(1073741824) || first.Seeders != 3 ||
		first.Leechers != 1 || first.Completed != 9 {
		t.Errorf("numeric fields: %+v", first)
	}
	if first.SubTitle != "副标题" || first.Category != "剧集" ||
		first.Time != "2026-12-01 10:00:00" {
		t.Errorf("text fields: %+v", first)
	}
	second := got[1]
	if !second.Free || second.DownloadVolumeFactor != 0 || second.UploadVolumeFactor != 1 {
		t.Errorf("free promotion: %+v", second)
	}
	if second.Size != site.FormatBytes(5368709120) {
		t.Errorf("字符串形态的 size 也应按字节解析：%q", second.Size)
	}
	if second.DownloadURL != srv.URL+"/api/v1/torrents/8/download" {
		t.Errorf("缺省下载地址应按 id 补：%q", second.DownloadURL)
	}
}

// TestStageAboveErrors 鉴权/信封/结构三类失败都必须出声，不得退化成「无结果」。
func TestStageAboveErrors(t *testing.T) {
	write := func(body string, status int) http.HandlerFunc {
		return func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(status)
			_, _ = w.Write([]byte(body))
		}
	}
	cases := []struct {
		name    string
		handler http.HandlerFunc
		cred    string
		wantErr error // errors.Is 判定的哨兵；nil 表示只要求有错误
		wantSub string
	}{
		{name: "http 401", cred: "sta_bad", handler: write("", 401),
			wantErr: site.ErrNotLoggedIn},
		{name: "envelope 401", cred: "sta_good",
			handler: write(`{"code":401,"message":"token expired"}`, 200),
			wantErr: site.ErrNotLoggedIn},
		{name: "envelope business error", cred: "sta_good",
			handler: write(`{"code":500,"message":"rate limited"}`, 200),
			wantSub: "rate limited"},
		{name: "not json", cred: "sta_good", handler: write("<html>", 200),
			wantSub: "JSON"},
		{name: "unexpected shape", cred: "sta_good",
			handler: write(`{"code":0,"data":{"foo":[]}}`, 200),
			wantSub: "结构"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(tc.handler)
			defer srv.Close()
			_, err := stageAboveAdapter().Search(context.Background(), stageAboveDef(),
				srv.URL, tc.cred, "x", "", 1)
			if err == nil {
				t.Fatal("want error, got nil")
			}
			if tc.wantErr != nil && !errors.Is(err, tc.wantErr) {
				t.Errorf("err = %v, want %v", err, tc.wantErr)
			}
			if tc.wantSub != "" && !strings.Contains(err.Error(), tc.wantSub) {
				t.Errorf("err = %v, want substring %q", err, tc.wantSub)
			}
		})
	}
}

// TestStageAboveToken 裸 Token 与 JSON 凭据都能解出；缺失时给出可执行指引。
func TestStageAboveToken(t *testing.T) {
	for raw, want := range map[string]string{
		" sta_raw ":                           "sta_raw",
		`{"token":"sta_j","api_key":"other"}`: "sta_j",
		`{"api_key":"sta_k"}`:                 "sta_k",
		`{}`:                                  "",
		"":                                    "",
	} {
		got, err := StageAboveToken(raw)
		if got != want {
			t.Errorf("StageAboveToken(%q) = %q, want %q", raw, got, want)
		}
		if want == "" && (err == nil || !strings.Contains(err.Error(), "token")) {
			t.Errorf("StageAboveToken(%q) err = %v, want token guidance", raw, err)
		}
	}
}

// TestStageAboveUserInfo /auth/me 取 id → /users/<id> 取统计：两步都带 Token；
// 聚合 stats.* 优先于顶层字段，缺失回落；class_name 缺省时按等级常量映射。
func TestStageAboveUserInfo(t *testing.T) {
	var paths []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer sta_good" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		paths = append(paths, r.URL.Path)
		switch r.URL.Path {
		case "/api/v1/auth/me":
			_, _ = w.Write([]byte(stageAboveMeBody))
		case "/api/v1/users/42":
			_, _ = w.Write([]byte(stageAboveUserBody))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	ui, err := stageAboveAdapter().FetchUserInfo(context.Background(), stageAboveDef(),
		srv.URL, "sta_good")
	if err != nil {
		t.Fatalf("userinfo: %v", err)
	}
	if len(paths) != 2 || paths[0] != "/api/v1/auth/me" || paths[1] != "/api/v1/users/42" {
		t.Fatalf("request sequence: %v", paths)
	}
	if ui.ID != "42" || ui.Name != "alice" || ui.Level != "戏狂" || ui.LevelID != 5 {
		t.Errorf("identity: %+v", ui)
	}
	if ui.JoinDate != "2025-01-02 03:04:05" || ui.Uploaded != 1099511627776 ||
		ui.Downloaded != 4398046511104 || ui.Ratio != 2.5 || ui.Bonus != 1234.5 {
		t.Errorf("stats: %+v", ui)
	}
	if ui.SeedingBonus != 40000 || ui.SeedingTime != 98765 || ui.Invited != 2 {
		t.Errorf("bonus/seed fields: %+v", ui)
	}
	if ui.Seeding != 12 || ui.Snatches != 8 {
		t.Errorf("stats.* 应优先于顶层字段：seeding=%d snatches=%d", ui.Seeding, ui.Snatches)
	}
	if ui.Leeching != 3 {
		t.Errorf("stats.leeching 缺失应回落顶层：%d", ui.Leeching)
	}
}

// TestStageAboveUserInfoNoID /auth/me 取不到用户 id 时报错，不返回全 0 资料。
func TestStageAboveUserInfoNoID(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"code":0,"data":{"user":{"username":"ghost"}}}`))
	}))
	defer srv.Close()
	ui, err := stageAboveAdapter().FetchUserInfo(context.Background(), stageAboveDef(),
		srv.URL, "sta_good")
	if err == nil || !strings.Contains(err.Error(), "id") || ui != nil {
		t.Errorf("want error without user id, got ui=%+v err=%v", ui, err)
	}
}

// TestStageAboveDownloadURL 旧前缀改写一次且只一次；相对地址按站点 origin 补全。
func TestStageAboveDownloadURL(t *testing.T) {
	origin := "https://www.stageabove.top"
	cases := map[string]string{
		"/api/torrents/5/download":     origin + "/api/v1/torrents/5/download",
		"/api/v1/torrents/5/download":  origin + "/api/v1/torrents/5/download",
		"torrents/5/download":          origin + "/torrents/5/download",
		"/api/torrents/5/dl?passkey=p": origin + "/api/v1/torrents/5/dl?passkey=p",
	}
	for in, want := range cases {
		if got := stageAboveDownloadURL(origin, in); got != want {
			t.Errorf("%q = %q, want %q", in, got, want)
		}
	}
}
