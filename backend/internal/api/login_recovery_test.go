// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/hxpt/ptpatronus/internal/auth"
	"github.com/hxpt/ptpatronus/internal/db/models"
	"github.com/hxpt/ptpatronus/internal/db/oper"
)

func TestLoginDiscoveryWithOldCookie(t *testing.T) {
	d := newTestDeps(t)
	d.Cfg.DemoMode = true
	u := models.User{Username: "demo", HxptUID: "demo", TokenVersion: 1}
	if err := d.DB.Create(&u).Error; err != nil {
		t.Fatal(err)
	}
	valid, err := d.JWT.Issue(u.ID, u.Username, false, 1, 0, time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	old, err := d.JWT.Issue(u.ID, u.Username, false, 0, 0, time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	router := Build(d)
	for _, tc := range []struct {
		path, cookie, bearer string
		code                 int
		authed               bool
	}{
		{"/auth/status", old, "", 200, false},
		{"/auth/status", "invalid", "", 200, false},
		{"/system/info", old, "", 200, false},
		{"/system/info", "invalid", "", 200, false},
		{"/auth/status", valid, "", 200, true},
		{"/system/info", valid, "", 200, true},
		{"/auth/status", valid, old, 401, false},
		{"/system/info", valid, old, 401, false},
		{"/sites", old, "", 401, false},
		{"/auth/oidc/config", old, "", 401, false},
		{"/auth/refresh", old, "", 401, false},
	} {
		method := http.MethodGet
		if tc.path == "/auth/refresh" {
			method = http.MethodPost
		}
		req := httptest.NewRequest(method, "/api/v1"+tc.path, nil)
		req.AddCookie(&http.Cookie{Name: "ptp_token", Value: tc.cookie})
		if tc.bearer != "" {
			req.Header.Set("Authorization", "Bearer "+tc.bearer)
		}
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		if w.Code != tc.code {
			t.Errorf("%s: got HTTP %d, want %d", tc.path, w.Code, tc.code)
			continue
		}
		if w.Code != http.StatusOK {
			continue
		}
		var body map[string]any
		if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
			t.Fatal(err)
		}
		if tc.path == "/auth/status" {
			if body["authenticated"] != tc.authed || (body["user"] != nil) != tc.authed || body["demo_mode"] != true {
				t.Errorf("登录方式或身份错误：auth=%v, hasUser=%v", body["authenticated"], body["user"] != nil)
			}
		} else if _, hasVersion := body["version"]; hasVersion != tc.authed {
			t.Errorf("系统版本仅对已登录用户可见：authenticated=%v", tc.authed)
		}
	}
}

func TestOIDCLoginReplacesStaleBrowserCookie(t *testing.T) {
	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/.well-known/openid-configuration":
			fmt.Fprintf(w, `{"authorization_endpoint":"http://%[1]s/auth","token_endpoint":"http://%[1]s/token","userinfo_endpoint":"http://%[1]s/user"}`, r.Host)
		case "/token":
			if r.FormValue("code") != "test-code" || r.FormValue("code_verifier") == "" {
				http.Error(w, "missing code or verifier", http.StatusBadRequest)
				return
			}
			fmt.Fprint(w, `{"access_token":"test-token"}`)
		case "/user":
			fmt.Fprint(w, `{"sub":"user1","preferred_username":"oidc-user"}`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer provider.Close()
	d := newTestDeps(t)
	d.OIDC = auth.NewOIDCService(oper.NewSystemConfigOper(d.DB))
	if err := d.OIDC.SaveSettings(auth.OIDCSettings{Enabled: true, Issuer: provider.URL, ClientID: "client"}); err != nil {
		t.Fatal(err)
	}
	router := Build(d)
	old := &http.Cookie{Name: "ptp_token", Value: "stale"}
	start := httptest.NewRequest(http.MethodGet, "/api/v1/auth/oidc/start", nil)
	start.AddCookie(old)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, start)
	dest, err := url.Parse(w.Header().Get("Location"))
	if err != nil || w.Code != http.StatusFound || dest.Query().Get("state") == "" {
		t.Fatalf("残留 cookie 阻止进入 SSO：status=%d", w.Code)
	}
	callback := httptest.NewRequest(http.MethodGet, "/api/v1/auth/oidc/callback?code=test-code&state="+url.QueryEscape(dest.Query().Get("state")), nil)
	callback.AddCookie(old)
	for _, ck := range w.Result().Cookies() {
		callback.AddCookie(ck)
	}
	w = httptest.NewRecorder()
	router.ServeHTTP(w, callback)
	if w.Code != http.StatusFound || !strings.HasPrefix(w.Header().Get("Location"), "/login#oidc_token=") {
		t.Fatalf("SSO 回调未完成：status=%d", w.Code)
	}
	probe := httptest.NewRequest(http.MethodGet, "/api/v1/auth/status", nil)
	for _, ck := range w.Result().Cookies() {
		if ck.Name == "ptp_token" && ck.HttpOnly && ck.Path == "/api/v1" {
			probe.AddCookie(ck)
		}
	}
	w = httptest.NewRecorder()
	router.ServeHTTP(w, probe)
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"authenticated":true`) {
		t.Fatalf("SSO 回调后浏览器应已有可用会话：status=%d", w.Code)
	}
}
