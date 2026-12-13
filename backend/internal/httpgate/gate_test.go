// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

package httpgate

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/glebarez/sqlite"
	"github.com/hxpt/ptpatronus/internal/db/models"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func newTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	dsn := filepath.Join(t.TempDir(), "gate.db")
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatal(err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	// Windows 下不关连接会让 t.TempDir 清理失败（文件被占用）。
	t.Cleanup(func() { _ = sqlDB.Close() })
	if err := db.AutoMigrate(&models.HostThrottle{}); err != nil {
		t.Fatal(err)
	}
	return db
}

// TestReservePersistsAcrossRestart 验证窗口落库：新建 Gate（模拟进程重启）后，
// 同一 host 的下一次预约仍排在重启前预约的后面，而不是从零开始。
func TestReservePersistsAcrossRestart(t *testing.T) {
	db := newTestDB(t)
	ctx := context.Background()

	g1 := New(db)
	first, err := g1.Reserve(ctx, "site.example", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if !first.Before(time.Now().Add(time.Second)) {
		t.Fatalf("首个槽位应立即可用，got %v", first)
	}

	// 模拟重启：全新 Gate + 全新内存兜底窗口。
	g2 := New(db)
	second, err := g2.Reserve(ctx, "site.example", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if !second.After(first.Add(30 * time.Second)) {
		t.Fatalf("重启后窗口丢失：second=%v first=%v", second, first)
	}
}

// TestReleaseRollsBackTailOnly 验证只有队尾槽位可回滚，
// 前面已有别的预约时归还不能打乱排队顺序。
func TestReleaseRollsBackTailOnly(t *testing.T) {
	db := newTestDB(t)
	ctx := context.Background()
	g := New(db)

	s1, _ := g.Reserve(ctx, "h", time.Minute)
	s2, _ := g.Reserve(ctx, "h", time.Minute)

	// s1 不是队尾：归还后窗口不应退回 s1。
	g.Release(ctx, "h", s1)
	var row models.HostThrottle
	if err := db.Where("host = ?", "h").First(&row).Error; err != nil {
		t.Fatal(err)
	}
	if !row.NextAt.Equal(s2.Add(time.Minute)) {
		t.Fatalf("非队尾归还不应改变窗口，next_at=%v want=%v",
			row.NextAt, s2.Add(time.Minute))
	}

	// s2 是队尾：归还后窗口退回 s2。
	g.Release(ctx, "h", s2)
	if err := db.Where("host = ?", "h").First(&row).Error; err != nil {
		t.Fatal(err)
	}
	if !row.NextAt.Equal(s2) {
		t.Fatalf("队尾归还应回滚窗口，next_at=%v want=%v", row.NextAt, s2)
	}
}

// TestReserveSkipsWhenIntervalZero 验证 interval<=0 不占槽、不写库。
func TestReserveSkipsWhenIntervalZero(t *testing.T) {
	db := newTestDB(t)
	slot, err := New(db).Reserve(context.Background(), "h", 0)
	if err != nil {
		t.Fatal(err)
	}
	if !slot.IsZero() {
		t.Fatalf("不限流时应返回零值槽位，got %v", slot)
	}
	var n int64
	if err := db.Model(&models.HostThrottle{}).Count(&n).Error; err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("不限流时不应写库，rows=%d", n)
	}
}

// TestReserveFallsBackToMemory 验证 DB 不可用时退化为进程内窗口，限流仍生效。
func TestReserveFallsBackToMemory(t *testing.T) {
	g := New(nil) // nil DB：纯内存兜底
	ctx := context.Background()
	s1, err := g.Reserve(ctx, "h", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	s2, err := g.Reserve(ctx, "h", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if !s2.After(s1.Add(30 * time.Second)) {
		t.Fatalf("内存兜底窗口未生效：s1=%v s2=%v", s1, s2)
	}
}
