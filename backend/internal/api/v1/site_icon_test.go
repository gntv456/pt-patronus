// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

package v1

// 站点图标端点的接口层用例：按 id 取、不收 URL、取不到回 404、未装配回 503。

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"github.com/hxpt/ptpatronus/internal/core/security"
	"github.com/hxpt/ptpatronus/internal/db/models"
	"github.com/hxpt/ptpatronus/internal/db/oper"
	"github.com/hxpt/ptpatronus/internal/httpclient"
	"github.com/hxpt/ptpatronus/internal/siteicon"
	"gorm.io/gorm"
)

// iconFetcher 记录被请求的 URL，并按是否成功返回图标。
type iconFetcher struct {
	requested []string
	fail      bool
}

func (f *iconFetcher) Get(_ context.Context, rawURL, _ string, _ bool) (
	*httpclient.Response, error,
) {
	f.requested = append(f.requested, rawURL)
	if f.fail {
		return nil, errTestFetch
	}
	return &httpclient.Response{
		StatusCode: 200,
		Header:     http.Header{"Content-Type": []string{"image/x-icon"}},
		Body:       []byte{1, 2, 3, 4},
	}, nil
}

var errTestFetch = &testErr{}

type testErr struct{}

func (*testErr) Error() string { return "fetch failed" }

func newIconEnv(t *testing.T, fail bool) (*gin.Engine, *iconFetcher, uint) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	db, err := gorm.Open(sqlite.Open(t.TempDir()+"/site-icon.db"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if sqlDB, e := db.DB(); e == nil {
			_ = sqlDB.Close()
		}
	})
	if err := db.AutoMigrate(&models.Site{}); err != nil {
		t.Fatal(err)
	}
	siteOp := oper.NewSiteOper(db, security.NewCrypto("site-icon-seed"))
	st, err := siteOp.Create(oper.SiteInput{
		Name: "s", BaseURL: "https://pt.example.com/torrents", IsActive: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	f := &iconFetcher{fail: fail}
	svc := newIconService(t, f)
	h := NewSiteHandler(siteOp, nil, nil, nil)
	h.SetIconService(svc)
	r := gin.New()
	r.GET("/sites/:id/icon", h.Icon)
	r.GET("/sites/icon-by-url", h.IconByURL)
	return r, f, st.ID
}

// newIconService 构造测试用的图标服务（缓存目录用 t.TempDir）。
// 放在测试文件里：生产代码不需要暴露「指定缓存目录」的入口。
func newIconService(t *testing.T, f siteicon.Fetcher) *siteicon.Service {
	t.Helper()
	svc, err := siteicon.New(t.TempDir(), f)
	if err != nil {
		t.Fatal(err)
	}
	return svc
}

func iconPath(id uint) string {
	return "/sites/" + strconv.FormatUint(uint64(id), 10) + "/icon"
}

func getIcon(r *gin.Engine, path string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, path, nil)
	r.ServeHTTP(w, req)
	return w
}

// 正常路径：返回图标本体、上游的内容类型与长缓存头。
func TestSiteIcon_ServesImage(t *testing.T) {
	r, f, id := newIconEnv(t, false)
	w := getIcon(r, iconPath(id))
	if w.Code != http.StatusOK {
		t.Fatalf("code=%d body=%s", w.Code, w.Body.String())
	}
	if w.Header().Get("Content-Type") != "image/x-icon" {
		t.Errorf("Content-Type: %q", w.Header().Get("Content-Type"))
	}
	if w.Body.Len() != 4 {
		t.Errorf("body len=%d", w.Body.Len())
	}
	if cc := w.Header().Get("Cache-Control"); cc != "private, max-age=86400" {
		t.Errorf("Cache-Control: %q", cc)
	}
	// 代取目标只能来自站点记录：全部落在该站点自己的域名下。
	for _, u := range f.requested {
		if !strings.HasPrefix(u, "https://pt.example.com/") {
			t.Errorf("请求了站点之外的地址: %s", u)
		}
	}
	// 再请求一次：命中缓存，不再代取。
	n := len(f.requested)
	getIcon(r, iconPath(id))
	if len(f.requested) != n {
		t.Errorf("命中缓存不应再代取: %d → %d", n, len(f.requested))
	}
}

// 取不到图标：404（前端据此回落到首字母色块），不是 5xx。
func TestSiteIcon_NotFoundIs404(t *testing.T) {
	r, _, id := newIconEnv(t, true)
	if w := getIcon(r, iconPath(id)); w.Code != http.StatusNotFound {
		t.Errorf("取不到应 404, got %d", w.Code)
	}
}

// 站点不存在 / id 非法：不发起任何代取。
func TestSiteIcon_BadOrMissingSite(t *testing.T) {
	r, f, _ := newIconEnv(t, false)
	if w := getIcon(r, "/sites/9999/icon"); w.Code != http.StatusNotFound {
		t.Errorf("不存在的站点应 404, got %d", w.Code)
	}
	if w := getIcon(r, "/sites/abc/icon"); w.Code != http.StatusBadRequest {
		t.Errorf("非法 id 应 400, got %d", w.Code)
	}
	if len(f.requested) != 0 {
		t.Errorf("不应发起代取, got %v", f.requested)
	}
}

// 服务未装配：503，而不是 panic。
func TestSiteIcon_NotConfigured(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db, err := gorm.Open(sqlite.Open(t.TempDir()+"/s.db"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if sqlDB, e := db.DB(); e == nil {
			_ = sqlDB.Close()
		}
	})
	if err := db.AutoMigrate(&models.Site{}); err != nil {
		t.Fatal(err)
	}
	op := oper.NewSiteOper(db, security.NewCrypto("x"))
	h := NewSiteHandler(op, nil, nil, nil)
	r := gin.New()
	r.GET("/sites/:id/icon", h.Icon)
	if w := getIcon(r, "/sites/1/icon"); w.Code != http.StatusServiceUnavailable {
		t.Errorf("未装配应 503, got %d", w.Code)
	}
}

// 按地址取：地址只用来查库（按注册域匹配到已配置的站点），命中有缓存。
func TestSiteIcon_ByURLResolvesConfiguredSite(t *testing.T) {
	r, f, id := newIconEnv(t, false)
	// 库里配的是 https://pt.example.com/torrents；传入的是同一注册域下的另一个路径。
	const clientURL = "https://pt.example.com/other/path"
	q := "/sites/icon-by-url?url=" + url.QueryEscape(clientURL)
	w := getIcon(r, q)
	if w.Code != http.StatusOK || w.Body.Len() != 4 {
		t.Fatalf("code=%d len=%d", w.Code, w.Body.Len())
	}
	// 代取目标是库里记录的 base_url，不是客户端传的路径。
	const libBase = "https://pt.example.com/torrents/"
	if len(f.requested) == 0 || !strings.HasPrefix(f.requested[0], libBase) {
		t.Errorf("应代取库里记录的地址, got %v", f.requested)
	}
	// 与按 id 取共用同一份缓存（同站点）：按 id 再取一次不应再代取。
	before := len(f.requested)
	if getIcon(r, iconPath(id)).Code != http.StatusOK {
		t.Error("按 id 取应成功")
	}
	if len(f.requested) != before {
		t.Errorf("与按地址取应共用缓存, 代取次数 %d → %d", before, len(f.requested))
	}
}

// 没配置过的地址：404，且不对外发任何请求（不是开放代理）。
func TestSiteIcon_ByURLUnknownSiteNoFetch(t *testing.T) {
	r, f, _ := newIconEnv(t, false)
	for _, raw := range []string{
		"https://evil.example.net/favicon.ico",
		"http://169.254.169.254/latest/meta-data/",
		"file:///etc/passwd",
		"",
	} {
		q := "/sites/icon-by-url?url=" + url.QueryEscape(raw)
		if w := getIcon(r, q); w.Code != http.StatusNotFound {
			t.Errorf("%q 应 404, got %d", raw, w.Code)
		}
	}
	if len(f.requested) != 0 {
		t.Errorf("未配置的地址不应触发任何代取, got %v", f.requested)
	}
}
