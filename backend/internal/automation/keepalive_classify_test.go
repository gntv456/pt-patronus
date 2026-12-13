// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

package automation

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/hxpt/ptpatronus/internal/chain"
	"github.com/hxpt/ptpatronus/internal/core/event"
	"github.com/hxpt/ptpatronus/internal/core/module"
	"github.com/hxpt/ptpatronus/internal/core/security"
	"github.com/hxpt/ptpatronus/internal/db/models"
	"github.com/hxpt/ptpatronus/internal/db/oper"
	"github.com/hxpt/ptpatronus/internal/httpclient"
	"github.com/hxpt/ptpatronus/internal/notice"
	"github.com/hxpt/ptpatronus/internal/site"
	"gorm.io/gorm"
)

// fakeErrKeepAliveAdapter 保活固定返回指定错误的假适配器（按 schema 区分站点）。
type fakeErrKeepAliveAdapter struct {
	schema string
	err    error
}

func (f *fakeErrKeepAliveAdapter) Name() string  { return "fake-err-keepalive" }
func (f *fakeErrKeepAliveAdapter) Priority() int { return 100 }
func (f *fakeErrKeepAliveAdapter) Schema() string {
	return f.schema
}
func (f *fakeErrKeepAliveAdapter) Search(context.Context, *site.SiteMetadata, string, string, string, string, int) ([]site.Torrent, error) {
	return nil, nil
}
func (f *fakeErrKeepAliveAdapter) FetchUserInfo(context.Context, *site.SiteMetadata, string, string) (*site.UserInfo, error) {
	return &site.UserInfo{}, nil
}
func (f *fakeErrKeepAliveAdapter) KeepAlive(context.Context, *site.SiteMetadata, string, string) (*site.KeepAliveResult, error) {
	return nil, f.err
}

// runKeepAliveWithSites 建若干站（platform 指定假适配器返回的错误），跑一轮保活，
// 返回日志与落到通知中心的掉线告警条数（真实 SQLite + NoticeOper）。
func runKeepAliveWithSites(t *testing.T, errs map[string]error) (string, int64) {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(t.TempDir()+"/ka.db"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if sqlDB, e := db.DB(); e == nil {
			_ = sqlDB.Close()
		}
	})
	if err := db.AutoMigrate(&models.Site{}, &models.Notice{}); err != nil {
		t.Fatal(err)
	}
	siteOp := oper.NewSiteOper(db, security.NewCrypto("ka-classify-seed"))
	mm := module.New()
	for platform, keepErr := range errs {
		if _, err := siteOp.Create(oper.SiteInput{
			Name: platform + "站", Platform: platform,
			BaseURL: "https://" + platform + ".example", IsActive: true,
		}); err != nil {
			t.Fatal(err)
		}
		mm.Register(&fakeErrKeepAliveAdapter{schema: platform, err: keepErr})
	}
	siteCh := chain.NewSiteChain(chain.NewBase(mm, event.New()), siteOp, site.NewRegistry())

	var buf bytes.Buffer
	old := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&buf, nil)))
	t.Cleanup(func() { slog.SetDefault(old) })

	svc := notice.NewService(oper.NewNoticeOper(db), nil, nil)
	s := &Service{siteCh: siteCh, siteOp: siteOp, rootCtx: context.Background(), notice: svc}
	s.runCookieKeepAlive()

	var alerted int64
	if err := db.Model(&models.Notice{}).
		Where("source = ? AND level = ?", notice.SourceSiteOffline, "danger").
		Count(&alerted).Error; err != nil {
		t.Fatal(err)
	}
	return buf.String(), alerted
}

// TestRunCookieKeepAliveAlertsOnCredentialError 适配器直接抛「未登录」而不是回
// LoggedIn=false（两种写法在各 schema 里并存）：以前它落进 failed，站点明明已掉线
// 却只涨失败指标、不发掉线告警。现在归一到与 LoggedIn=false 同一条告警路径。
func TestRunCookieKeepAliveAlertsOnCredentialError(t *testing.T) {
	logs, alerted := runKeepAliveWithSites(t, map[string]error{
		"nexusphp": fmt.Errorf("usercp: %w", site.ErrNotLoggedIn),
	})
	if alerted != 1 {
		t.Errorf("凭证失效应发且只发一条掉线告警，got %d 条", alerted)
	}
	if strings.Contains(logs, "cookie-keepalive failed") {
		t.Errorf("凭证失效不是抓取失败，不应计 failed: %s", logs)
	}
	if !strings.Contains(logs, "loggedOut=1") {
		t.Errorf("凭证失效应计入 loggedOut: %s", logs)
	}
}

// TestRunCookieKeepAliveSkipsCircuitOpen 熔断冷却/限流拒发：本轮没发出请求，
// 既不是站点故障也不是掉线——计跳过，不涨失败指标、不发告警。
func TestRunCookieKeepAliveSkipsCircuitOpen(t *testing.T) {
	logs, alerted := runKeepAliveWithSites(t, map[string]error{
		"nexusphp": fmt.Errorf("%w: host=a.example retry_after=5m0s", httpclient.ErrCircuitOpen),
		"unit3d":   httpclient.ErrThrottled,
	})
	if strings.Contains(logs, "cookie-keepalive failed") {
		t.Errorf("熔断/限流不应计失败: %s", logs)
	}
	if !strings.Contains(logs, "failed=0") || !strings.Contains(logs, "skipped=2") {
		t.Errorf("熔断/限流应计跳过: %s", logs)
	}
	if alerted != 0 {
		t.Errorf("熔断/限流不是掉线，不应发掉线告警: %d 条", alerted)
	}
}

// TestRunCookieKeepAliveStillCountsRealFailures 划界：分类不得把真实抓取失败也吞成
// 跳过——5xx、连接失败必须继续计失败，否则站点坏了一周指标上全是绿的。
func TestRunCookieKeepAliveStillCountsRealFailures(t *testing.T) {
	logs, alerted := runKeepAliveWithSites(t, map[string]error{
		"nexusphp": errors.New("站点返回 HTTP 502（服务器错误页）"),
		"unit3d":   errors.New("dial tcp: connection refused"),
	})
	if !strings.Contains(logs, "failed=2") || !strings.Contains(logs, "skipped=0") {
		t.Errorf("真实抓取失败应继续计失败: %s", logs)
	}
	if alerted != 0 {
		t.Errorf("普通抓取失败不是掉线，不应发掉线告警: %d 条", alerted)
	}
}
