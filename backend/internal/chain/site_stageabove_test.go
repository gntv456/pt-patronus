// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

package chain

// stageabove（戏台之上）在 chain 侧的两处接线：凭据只取 APIKey（site_credential.go）、
// .torrent 下载带 Bearer 由后端拉取（site_torrent_stageabove.go）。

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/hxpt/ptpatronus/internal/core/event"
	"github.com/hxpt/ptpatronus/internal/core/module"
	"github.com/hxpt/ptpatronus/internal/core/security"
	"github.com/hxpt/ptpatronus/internal/db/models"
	"github.com/hxpt/ptpatronus/internal/db/oper"
	"github.com/hxpt/ptpatronus/internal/httpclient"
	"github.com/hxpt/ptpatronus/internal/site"
)

// stageAboveChain 造一个只配了 APIKey 的 stageabove 站。站点用 "seed" 写入，链用 chainKey
// 读——两者不同即等价于「主密钥换过」（与 rotatedSiteChain 同法）。
func stageAboveChain(t *testing.T, baseURL, apiKey, chainKey string) (*SiteChain, *models.Site) {
	t.Helper()
	db := newChainDB(t)
	s, err := oper.NewSiteOper(db, security.NewCrypto("seed")).Create(oper.SiteInput{
		Name: "t", Platform: "stageabove", BaseURL: baseURL, APIKey: apiKey,
	})
	if err != nil {
		t.Fatal(err)
	}
	mm := module.New()
	ch := NewSiteChain(NewBase(mm, event.New()),
		oper.NewSiteOper(db, security.NewCrypto(chainKey)), site.NewRegistry())
	hc, _ := httpclient.New(httpclient.Options{AllowPrivate: true})
	ch.SetHTTPClient(hc)
	return ch, s
}

// TestCredentialStageAbove 凭据只取 APIKey；解不开时必须报错而不是给空串。
func TestCredentialStageAbove(t *testing.T) {
	def := &site.SiteMetadata{ID: "ptskit", Schema: "stageabove"}
	ch, s := stageAboveChain(t, "https://x.test", "sta_abc", "seed")
	got, err := ch.credentialWithErr(s, def)
	if err != nil || got != "sta_abc" {
		t.Fatalf("credential = %q, err = %v; want sta_abc", got, err)
	}

	rotated, s2 := stageAboveChain(t, "https://x.test", "sta_abc", "rotated-key")
	if got, err := rotated.credentialWithErr(s2, def); err == nil || got != "" {
		t.Errorf("rotated key: credential = %q err = %v, want unreadable error", got, err)
	}
}

// TestFetchTorrentFileStageAbove 下载请求带 Bearer Token 且不带 cookie；401 归一为未登录。
func TestFetchTorrentFileStageAbove(t *testing.T) {
	var gotAuth, gotCookie string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth, gotCookie = r.Header.Get("Authorization"), r.Header.Get("Cookie")
		if gotAuth != "Bearer sta_abc" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		w.Header().Set("Content-Type", "application/x-bittorrent")
		_, _ = w.Write(validTorrentFixture)
	}))
	defer srv.Close()

	ch, s := stageAboveChain(t, srv.URL, "sta_abc", "seed")
	content, _, err := ch.FetchTorrentFileByID(context.Background(), s.ID,
		srv.URL+"/api/v1/torrents/1/download")
	if err != nil {
		t.Fatalf("fetch: %v", err)
	}
	if string(content) != string(validTorrentFixture) {
		t.Errorf("content mismatch")
	}
	if gotAuth != "Bearer sta_abc" || gotCookie != "" {
		t.Errorf("headers: auth=%q cookie=%q", gotAuth, gotCookie)
	}

	bad, s2 := stageAboveChain(t, srv.URL, "sta_wrong", "seed")
	_, _, err = bad.FetchTorrentFileByID(context.Background(), s2.ID,
		srv.URL+"/api/v1/torrents/1/download")
	if !errors.Is(err, site.ErrNotLoggedIn) {
		t.Errorf("wrong token: err = %v, want ErrNotLoggedIn", err)
	}
}
