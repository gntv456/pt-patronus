// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

package chain

// 刷流加种的磁盘闸门（端到端）：真 SiteChain（假适配器）+ 真 DownloadChain（假 qB，
// 可配 free_space_on_disk）+ 真刷流表，跑 RunSelect 验证「盘满 → 不加种，且原因留在任务页」。
// 决策逻辑本身的用例在 brushflow_disk_test.go；这里证明它真的接进了加种循环。

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/hxpt/ptpatronus/internal/core/event"
	"github.com/hxpt/ptpatronus/internal/core/module"
	"github.com/hxpt/ptpatronus/internal/core/security"
	"github.com/hxpt/ptpatronus/internal/db/models"
	"github.com/hxpt/ptpatronus/internal/db/oper"
	"github.com/hxpt/ptpatronus/internal/downloader/manager"
	"github.com/hxpt/ptpatronus/internal/site"
	"gorm.io/gorm"
)

type brushDiskEnv struct {
	ch       *BrushFlowChain
	op       *oper.BrushFlowOper
	addCalls *int32
	free     *int64 // 假 qB 上报的剩余空间（字节），测试可在轮次之间改
}

const gibI = int64(1) << 30

func newBrushDiskEnv(t *testing.T, free int64, torrents []site.Torrent) *brushDiskEnv {
	t.Helper()
	var addCalls int32
	freeNow := free
	qbSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/v2/auth/login":
			_, _ = w.Write([]byte("Ok."))
		case "/api/v2/torrents/add":
			atomic.AddInt32(&addCalls, 1)
			w.WriteHeader(http.StatusOK)
		case "/api/v2/sync/maindata":
			body, _ := json.Marshal(map[string]any{
				"rid":          1,
				"torrents":     map[string]any{},
				"server_state": map[string]any{"free_space_on_disk": atomic.LoadInt64(&freeNow)},
			})
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write(body)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(qbSrv.Close)

	db, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "brush-disk.db")+
		"?_pragma=busy_timeout(5000)"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if sqlDB, e := db.DB(); e == nil {
			_ = sqlDB.Close()
		}
	})
	if err := db.AutoMigrate(&models.BrushFlowTask{}, &models.BrushFlowSeed{},
		&models.Downloader{}, &models.Site{}, &models.SystemConfig{}); err != nil {
		t.Fatal(err)
	}

	crypto := security.NewCrypto("brush-disk-seed")
	siteOp := oper.NewSiteOper(db, crypto)
	st, err := siteOp.Create(oper.SiteInput{
		Name: "n", Platform: "nexusphp", BaseURL: "https://n.example", IsActive: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	dlOp := oper.NewDownloaderOper(db, crypto)
	dl, err := dlOp.Create(oper.DownloaderInput{
		Name: "qb", Type: "qb", URL: qbSrv.URL, Username: "u", Password: "p", IsDefault: true,
	})
	if err != nil {
		t.Fatal(err)
	}

	mm := module.New()
	mm.Register(&fakeAdapter{schema: "nexusphp", torrents: torrents})
	base := NewBase(mm, event.New())
	siteCh := NewSiteChain(base, siteOp, site.NewRegistry())
	dlCh := NewDownloadChain(base, manager.NewManager(dlOp), dlOp, nil)
	bfOp := oper.NewBrushFlowOper(db)
	ch := NewBrushFlowChain(base, siteOp, siteCh, dlCh, bfOp, nil, nil)

	task := &models.BrushFlowTask{
		Name: "t", Enabled: true, SiteID: st.ID, DownloaderID: dl.ID, MaxSeeds: 100,
	}
	if err := ch.CreateTask(task); err != nil {
		t.Fatal(err)
	}
	return &brushDiskEnv{ch: ch, op: bfOp, addCalls: &addCalls, free: &freeNow}
}

// bfTorrent 造一个候选：sizeGB 用站点常见的 "N GB" 写法（bfParseSize 按 1024 换算）。
func bfTorrent(name string, sizeGB int64) site.Torrent {
	return site.Torrent{
		Title: name, Size: fmt.Sprintf("%d GB", sizeGB), Seeders: 5, SiteName: "n",
		DownloadURL: "https://n.example/download.php?id=" + name,
	}
}

// TestBrushFlowDiskFullStopsAdding 盘只剩 3GiB、候选是 4GiB 的包：一个都不该加。
// 旧行为：只看种子数上限（100），会把 3 个全推进去，把盘写满。
func TestBrushFlowDiskFullStopsAdding(t *testing.T) {
	env := newBrushDiskEnv(t, 3*gibI, []site.Torrent{
		bfTorrent("a", 4), bfTorrent("b", 4), bfTorrent("c", 4),
	})
	if err := env.ch.RunSelect(context.Background(), 1); err != nil {
		t.Fatalf("RunSelect: %v", err)
	}
	if got := atomic.LoadInt32(env.addCalls); got != 0 {
		t.Errorf("盘放不下时不应加种, adds=%d", got)
	}
	// 原因必须留在任务页，不能只是一条日志。
	task, err := env.ch.GetTask(1)
	if err != nil {
		t.Fatal(err)
	}
	if task.LastError == "" || !strings.Contains(task.LastError, "磁盘剩余空间不足") {
		t.Errorf("任务页应写明磁盘不足, last_error(select)=%q", task.LastError)
	}
}

// TestBrushFlowDiskFullSkipsBigKeepsSmall 候选按做种数排序、体积与顺序无关：
// 放不下的大包跳过，后面放得下的小包照常加。
func TestBrushFlowDiskFullSkipsBigKeepsSmall(t *testing.T) {
	env := newBrushDiskEnv(t, 6*gibI, []site.Torrent{
		bfTorrent("big", 8),   // 8GiB：放不下
		bfTorrent("small", 1), // 1GiB：放得下
	})
	if err := env.ch.RunSelect(context.Background(), 1); err != nil {
		t.Fatalf("RunSelect: %v", err)
	}
	if got := atomic.LoadInt32(env.addCalls); got != 1 {
		t.Errorf("应只加那个放得下的小包, adds=%d", got)
	}
	task, _ := env.ch.GetTask(1)
	if !strings.Contains(task.LastError, "跳过 1 个种子") {
		t.Errorf("任务页应写明跳过了 1 个, got %q", task.LastError)
	}
}

// TestBrushFlowDiskUnknownStillAdds 下载器不报剩余空间（TR/Aria2 等协议，上报 0）：
// 闸门必须放行，否则这些下载器的刷流会被整个拦死。
func TestBrushFlowDiskUnknownStillAdds(t *testing.T) {
	env := newBrushDiskEnv(t, 0, []site.Torrent{
		bfTorrent("a", 4), bfTorrent("b", 4),
	})
	if err := env.ch.RunSelect(context.Background(), 1); err != nil {
		t.Fatalf("RunSelect: %v", err)
	}
	if got := atomic.LoadInt32(env.addCalls); got != 2 {
		t.Errorf("余量未知时不应拦, adds=%d want 2", got)
	}
	task, _ := env.ch.GetTask(1)
	if task.LastError != "" {
		t.Errorf("余量未知时任务页不该报磁盘问题, got %q", task.LastError)
	}
}

// TestBrushFlowDiskPlenty 正控：盘很空时闸门完全不干预。
func TestBrushFlowDiskPlenty(t *testing.T) {
	env := newBrushDiskEnv(t, 500*gibI, []site.Torrent{
		bfTorrent("a", 4), bfTorrent("b", 4),
	})
	if err := env.ch.RunSelect(context.Background(), 1); err != nil {
		t.Fatalf("RunSelect: %v", err)
	}
	if got := atomic.LoadInt32(env.addCalls); got != 2 {
		t.Errorf("盘够时应全部加上, adds=%d want 2", got)
	}
}

// TestBrushFlowDiskRecovers 盘清出来之后下一轮照常加种（闸门不是一次触发永久生效）。
func TestBrushFlowDiskRecovers(t *testing.T) {
	env := newBrushDiskEnv(t, 1*gibI, []site.Torrent{bfTorrent("a", 4)})
	ctx := context.Background()
	if err := env.ch.RunSelect(ctx, 1); err != nil {
		t.Fatal(err)
	}
	if got := atomic.LoadInt32(env.addCalls); got != 0 {
		t.Fatalf("盘满时不该加, adds=%d", got)
	}
	atomic.StoreInt64(env.free, 100*gibI) // 用户删了东西
	if err := env.ch.RunSelect(ctx, 1); err != nil {
		t.Fatal(err)
	}
	if got := atomic.LoadInt32(env.addCalls); got != 1 {
		t.Errorf("盘恢复后应正常加种, adds=%d want 1", got)
	}
	task, _ := env.ch.GetTask(1)
	if task.LastError != "" {
		t.Errorf("恢复后应清掉上一轮的磁盘告警, got %q", task.LastError)
	}
}
