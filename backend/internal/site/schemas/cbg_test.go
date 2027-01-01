// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

package schemas

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/hxpt/ptpatronus/internal/httpclient"
	"github.com/hxpt/ptpatronus/internal/site"
)

const cbgSearchBody = `{"code":"0","data":{"data":[
 {"id":"101","name":"电影A","smallDescr":"副标题A","category":"401",
  "size":"1073741824","createdDate":"2026-12-01 10:00:00","status":{
  "discount":"FREE","seeders":"12","leechers":"3","timesCompleted":"45"}},
 {"id":"102","name":"剧集B","category":"402","size":5368709120,
  "status":{"discount":"_2X_PERCENT_50","seeders":"5","leechers":"1",
  "timesCompleted":"8","toppingLevel":2}},
 {"id":"103","name":"综艺C","category":"999",
  "status":{"discount":"PERCENT_30","seeders":"1","leechers":"0"}},
 {"name":"","status":{}}
]},"message":"SUCCESS"}`

const cbgProfileBody = `{"code":"0","data":{"id":42,"username":"cbg-user",
 "createdDate":"2025-06-01 08:00:00","level":"Nexus Master",
 "lastModifiedDate":"2027-01-01 09:30:00",
 "memberCount":{"uploaded":2199023255552,"downloaded":1099511627776,
 "bonus":12345.5}},"message":"SUCCESS"}`

func cbgAdapter() *Cbg {
	hc, _ := httpclient.New(httpclient.Options{AllowPrivate: true})
	return NewCbg(hc)
}

func cbgDef() *site.SiteMetadata {
	return &site.SiteMetadata{ID: "cbg", Schema: "cbg"}
}

// TestCbgAPIBaseRewrite api 子域名推导：裸域与 www 都落到 api.；已是 api./IP 主机
// （测试服务器）不误伤。
func TestCbgAPIBaseRewrite(t *testing.T) {
	for in, want := range map[string]string{
		"https://cangbao.ge/":      "https://api.cangbao.ge",
		"https://www.cangbao.ge/":  "https://api.cangbao.ge",
		"https://api.cangbao.ge/":  "https://api.cangbao.ge",
		"http://127.0.0.1:12345/":  "http://127.0.0.1:12345",
		"https://cangbao.ge:8443/": "https://api.cangbao.ge:8443",
	} {
		if got := cbgAPIBase(in); got != want {
			t.Errorf("cbgAPIBase(%q) = %q, want %q", in, got, want)
		}
	}
}

// TestCbgToken 裸 Token 与 JSON 凭据都能解出；缺失时报缺凭据指引而非发匿名请求。
func TestCbgToken(t *testing.T) {
	for raw, want := range map[string]string{
		" tok_raw ":                           "tok_raw",
		`{"token":"tok_j","api_key":"other"}`: "tok_j",
		`{"api_key":"tok_k"}`:                 "tok_k",
		"":                                    "",
	} {
		got, err := CbgToken(raw)
		if got != want {
			t.Errorf("CbgToken(%q) = %q, want %q", raw, got, want)
		}
		if want == "" && (err == nil || !strings.Contains(err.Error(), "token")) {
			t.Errorf("CbgToken(%q) err = %v, want 缺凭据指引", raw, err)
		}
	}
}

// TestCbgTorrentIDFromURL SPA 深链与旧 NexusPHP 链接都能抽 id。
func TestCbgTorrentIDFromURL(t *testing.T) {
	for in, want := range map[string]string{
		"https://cangbao.ge/#/detail/123":       "123",
		"https://cangbao.ge/detail/456":         "456",
		"https://cangbao.ge/details.php?id=789": "789",
	} {
		if got := CbgTorrentIDFromURL(in); got != want {
			t.Errorf("CbgTorrentIDFromURL(%q) = %q, want %q", in, got, want)
		}
	}
}

// TestCbgSearchRequest 全 POST + x-api-key/origin 头 + 分类筛选接 categories。
func TestCbgSearchRequest(t *testing.T) {
	var gotMethod, gotPath, gotKey, gotOrigin string
	var gotBody map[string]any
	srv := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			gotMethod, gotPath = r.Method, r.URL.Path
			gotKey = r.Header.Get("x-api-key")
			gotOrigin = r.Header.Get("origin")
			_ = json.NewDecoder(r.Body).Decode(&gotBody)
			_, _ = w.Write([]byte(`{"code":"0","data":{"data":[]},
			 "message":"SUCCESS"}`))
		}))
	defer srv.Close()
	def := cbgDef()
	def.SearchCategories = map[string][]string{"movie": {"401"}}
	_, err := cbgAdapter().Search(context.Background(), def, srv.URL,
		"tok_1", "关键词", "movie", 1)
	if err != nil {
		t.Fatalf("search: %v", err)
	}
	if gotMethod != "POST" || gotPath != "/api/torrent/search" ||
		gotKey != "tok_1" || gotOrigin != srv.URL+"/" {
		t.Errorf("request/headers: %s %s key=%q origin=%q",
			gotMethod, gotPath, gotKey, gotOrigin)
	}
	if gotBody["pageNumber"] != float64(1) ||
		gotBody["pageSize"] != float64(100) ||
		gotBody["keyword"] != "关键词" {
		t.Errorf("body: %+v", gotBody)
	}
	cats, _ := gotBody["categories"].([]any)
	if len(cats) != 1 || cats[0] != "401" {
		t.Errorf("categories = %v, want [401]", gotBody["categories"])
	}
}

// TestCbgSearchRows 行映射/促销系数/置顶标签/分类名映射（未知留原值）/空行丢弃。
func TestCbgSearchRows(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, _ *http.Request) {
			_, _ = w.Write([]byte(cbgSearchBody))
		}))
	defer srv.Close()
	got, err := cbgAdapter().Search(context.Background(), cbgDef(), srv.URL,
		"tok_1", "", "", 1)
	if err != nil {
		t.Fatalf("search: %v", err)
	}
	if len(got) != 3 {
		t.Fatalf("rows = %d, want 3（空行丢弃）", len(got))
	}
	first := got[0]
	if first.ID != "101" || first.Title != "电影A" || first.SubTitle != "副标题A" ||
		first.Category != "电影" || first.Time != "2026-12-01 10:00:00" ||
		first.DetailURL != srv.URL+"/#/detail/101" {
		t.Errorf("row1 text: %+v", first)
	}
	if first.Size != site.FormatBytes(1073741824) || first.Seeders != 12 ||
		first.Leechers != 3 || first.Completed != 45 || !first.Free ||
		first.DownloadVolumeFactor != 0 || first.UploadVolumeFactor != 1 {
		t.Errorf("row1 numeric/FREE: %+v", first)
	}
	second := got[1]
	if second.DownloadVolumeFactor != 0.5 || second.UploadVolumeFactor != 2 ||
		second.Free {
		t.Errorf("row2 2X 50%%: %+v", second)
	}
	if len(second.Tags) != 1 || second.Tags[0] != "置顶" {
		t.Errorf("row2 置顶: %v", second.Tags)
	}
	if got[2].Category != "999" || got[2].DownloadVolumeFactor != 0.3 ||
		got[2].UploadVolumeFactor != 1 {
		t.Errorf("row3 未知分类留原值/30%%: %+v", got[2])
	}
}

// TestCbgSearchErrors 鉴权/信封/结构三类失败都必须出声，不得退化成「无结果」。
func TestCbgSearchErrors(t *testing.T) {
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
		{name: "非 SUCCESS", cred: "tok_1",
			handler: write(`{"code":"500","message":"INTERNAL_ERROR"}`, 200),
			wantSub: "INTERNAL_ERROR"},
		{name: "token 失效归一未登录", cred: "tok_1",
			handler: write(`{"code":"401","message":"INVALID_TOKEN"}`, 200),
			wantErr: site.ErrNotLoggedIn},
		{name: "结构不符", cred: "tok_1",
			handler: write(`{"code":"0","data":{"foo":[]},"message":"SUCCESS"}`, 200),
			wantSub: "结构"},
		{name: "缺凭据不发请求", cred: "",
			handler: http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				t.Error("空凭据不应发出请求")
			}),
			wantSub: "token"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(tc.handler)
			defer srv.Close()
			_, err := cbgAdapter().Search(context.Background(), cbgDef(),
				srv.URL, tc.cred, "", "", 1)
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

// TestCbgUserInfo 三连聚合（全 POST）：profile 主体 + peer/时魔力辅助，level 英→中。
func TestCbgUserInfo(t *testing.T) {
	var paths, methods []string
	srv := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("x-api-key") != "tok_1" {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			paths = append(paths, r.URL.Path)
			methods = append(methods, r.Method)
			switch r.URL.Path {
			case "/api/member/profile":
				_, _ = w.Write([]byte(cbgProfileBody))
			case "/api/tracker/myPeerStatus":
				_, _ = w.Write([]byte(`{"code":"0","data":{"seedingCount":"14",
				 "seedingSize":"4294967296","leechingCount":"2"},
				 "message":"SUCCESS"}`))
			case "/api/tracker/mybonus":
				_, _ = w.Write([]byte(`{"code":"0","data":{"bonusPerHour":36.5},
				 "message":"SUCCESS"}`))
			}
		}))
	defer srv.Close()
	ui, err := cbgAdapter().FetchUserInfo(context.Background(), cbgDef(),
		srv.URL, "tok_1")
	if err != nil {
		t.Fatalf("userinfo: %v", err)
	}
	want := "/api/member/profile,/api/tracker/myPeerStatus,/api/tracker/mybonus"
	if len(paths) != 3 || strings.Join(paths, ",") != want {
		t.Fatalf("request sequence: %v", paths)
	}
	if strings.Join(methods, ",") != "POST,POST,POST" {
		t.Errorf("methods = %v, want 全 POST", methods)
	}
	if ui.ID != "42" || ui.Name != "cbg-user" || ui.Level != "殿堂尊者" ||
		ui.LevelID != 9 || ui.JoinDate != "2025-06-01 08:00:00" ||
		ui.LastAccessAt != "2027-01-01 09:30:00" {
		t.Errorf("identity: %+v", ui)
	}
	if ui.Uploaded != 2199023255552 || ui.Downloaded != 1099511627776 ||
		ui.Bonus != 12345.5 || ui.Seeding != 14 || ui.Leeching != 2 ||
		ui.SeedingSize != 4294967296 || ui.BonusPerHour != 36.5 {
		t.Errorf("traffic/peer/bonus: %+v", ui)
	}
}

// TestCbgUserInfoLevelFallback 未知 level 留原值，序号按契约缺省 1（新手）。
func TestCbgUserInfoLevelFallback(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/api/member/profile" {
				w.WriteHeader(http.StatusNotFound)
				return
			}
			_, _ = w.Write([]byte(`{"code":"0","data":{"id":7,
			 "username":"u7","level":"Mystery"},"message":"SUCCESS"}`))
		}))
	defer srv.Close()
	ui, err := cbgAdapter().FetchUserInfo(context.Background(), cbgDef(),
		srv.URL, "tok_1")
	if err != nil {
		t.Fatalf("userinfo: %v", err)
	}
	if ui.Level != "Mystery" || ui.LevelID != 1 {
		t.Errorf("未知等级应留原值且按新手计: %+v", ui)
	}
}

// TestCbgUserInfoNoID profile 拿不到用户 id 时报错，不返回全 0 资料。
func TestCbgUserInfoNoID(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, _ *http.Request) {
			_, _ = w.Write([]byte(`{"code":"0","data":{"username":"ghost"},
			 "message":"SUCCESS"}`))
		}))
	defer srv.Close()
	ui, err := cbgAdapter().FetchUserInfo(context.Background(), cbgDef(),
		srv.URL, "tok_1")
	if err == nil || !strings.Contains(err.Error(), "id") || ui != nil {
		t.Errorf("want error without id, got ui=%+v err=%v", ui, err)
	}
}

// TestCbgUserInfoPeerBestEffort peer/bonus 端点失败不拖垮主资料（归零不报错）。
func TestCbgUserInfoPeerBestEffort(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/api/member/profile" {
				w.WriteHeader(http.StatusInternalServerError)
				return
			}
			_, _ = w.Write([]byte(`{"code":"0","data":{"id":9,
			 "username":"u9"},"message":"SUCCESS"}`))
		}))
	defer srv.Close()
	ui, err := cbgAdapter().FetchUserInfo(context.Background(), cbgDef(),
		srv.URL, "tok_1")
	if err != nil {
		t.Fatalf("userinfo: %v", err)
	}
	if ui.ID != "9" || ui.Seeding != 0 || ui.SeedingSize != 0 ||
		ui.BonusPerHour != 0 {
		t.Errorf("辅助端点失败应归零: %+v", ui)
	}
}

// TestCbgGenDlToken multipart 表单字段 id + x-api-key/origin 头，取 data.data 直链。
func TestCbgGenDlToken(t *testing.T) {
	var gotID, gotKey, gotOrigin, gotCT, gotMethod, gotPath string
	srv := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			gotMethod, gotPath = r.Method, r.URL.Path
			gotKey = r.Header.Get("x-api-key")
			gotOrigin = r.Header.Get("origin")
			gotCT = r.Header.Get("Content-Type")
			_ = r.ParseMultipartForm(1 << 20)
			gotID = r.FormValue("id")
			_, _ = w.Write([]byte(`{"code":"0",
			 "data":"https://dl.cangbao.ge/t/abc.torrent","message":"SUCCESS"}`))
		}))
	defer srv.Close()
	link, err := cbgAdapter().GenDlToken(context.Background(), srv.URL,
		"tok_1", "1001")
	if err != nil {
		t.Fatalf("genDlToken: %v", err)
	}
	if link != "https://dl.cangbao.ge/t/abc.torrent" ||
		gotMethod != "POST" || gotPath != "/api/torrent/genDlToken" ||
		gotID != "1001" || gotKey != "tok_1" || gotOrigin != srv.URL+"/" ||
		!strings.HasPrefix(gotCT, "multipart/form-data") {
		t.Errorf("link/form/headers: %q %s %s id=%q key=%q origin=%q ct=%q",
			link, gotMethod, gotPath, gotID, gotKey, gotOrigin, gotCT)
	}
}

// TestCbgGenDlTokenErrors 直链缺失/鉴权失效/缺凭据都必须出声。
func TestCbgGenDlTokenErrors(t *testing.T) {
	cases := []struct {
		name    string
		status  int
		body    string
		key     string
		wantErr error // errors.Is 判定的哨兵；nil 表示只要求有错误
		wantSub string
	}{
		{name: "空链接", status: 200,
			body: `{"code":"0","data":"","message":"SUCCESS"}`, wantSub: "空链接"},
		{name: "token 失效归一未登录", status: 200,
			body:    `{"code":"401","message":"INVALID_TOKEN"}`,
			wantErr: site.ErrNotLoggedIn},
		{name: "http 401", status: 401, wantErr: site.ErrNotLoggedIn},
		{name: "缺凭据", status: 200, key: "",
			body: `{"code":"0","data":"x","message":"SUCCESS"}`, wantSub: "token"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(
				func(w http.ResponseWriter, _ *http.Request) {
					w.WriteHeader(tc.status)
					_, _ = w.Write([]byte(tc.body))
				}))
			defer srv.Close()
			key := tc.key
			if key == "" && tc.name != "缺凭据" {
				key = "tok_1"
			}
			_, err := cbgAdapter().GenDlToken(context.Background(), srv.URL,
				key, "1001")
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
