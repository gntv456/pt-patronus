// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

// Package httpgate 提供落库的 per-host 限流窗口（httpclient.HostGate 实现）。
// 限流窗口若只存在进程内存里，重启后清零，各站点会在同一秒内被连续请求——
// 正是站点风控最敏感的行为。落库后窗口跨重启保留。
package httpgate

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/hxpt/ptpatronus/internal/db/models"
	"github.com/hxpt/ptpatronus/internal/httpclient"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// 编译期断言：方法签名必须与 httpclient.HostGate 一致。
var _ httpclient.HostGate = (*Gate)(nil)

// Gate 是 httpclient.HostGate 的落库实现；DB 故障时退化为进程内窗口，
// 保证限流永远生效（不能因为存储抖动就放开对站点的请求节奏）。
type Gate struct {
	db *gorm.DB

	mu   sync.Mutex
	next map[string]time.Time // 降级窗口：host → 下一个可放行时刻
	last map[string]time.Time // 降级窗口：host → 最近一次预约的槽位
}

// New 构造落库限流窗口。
func New(db *gorm.DB) *Gate {
	return &Gate{
		db:   db,
		next: map[string]time.Time{},
		last: map[string]time.Time{},
	}
}

// Reserve 为 host 预约一个发送槽位，返回该槽位的放行时刻。
// interval<=0 不占槽（返回零值时间）。
func (g *Gate) Reserve(ctx context.Context, host string, interval time.Duration,
) (time.Time, error) {
	if host == "" || interval <= 0 {
		return time.Time{}, nil
	}
	if g.db == nil {
		return g.reserveMem(host, interval), nil
	}
	now := time.Now()
	var slot time.Time
	err := g.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var row models.HostThrottle
		if err := tx.Where("host = ?", host).First(&row).Error; err != nil &&
			!errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		slot = row.NextAt
		if !slot.After(now) {
			slot = now // 队列已排空：本次立即放行
		}
		return tx.Clauses(clause.OnConflict{
			Columns: []clause.Column{{Name: "host"}},
			DoUpdates: clause.AssignmentColumns(
				[]string{"next_at", "last_slot", "updated_at"}),
		}).Create(&models.HostThrottle{
			Host:      host,
			NextAt:    slot.Add(interval),
			LastSlot:  slot,
			UpdatedAt: now,
		}).Error
	})
	if err != nil {
		// 落库失败（DB 抖动/迁移未就绪）：退化到进程内窗口，限流照常生效。
		return g.reserveMem(host, interval), nil
	}
	return slot, nil
}

// Release 归还一个未被使用的槽位：仅当它仍是队尾（last_slot 命中）时回滚，
// 前面已有别的预约时不动，避免打乱既有排队顺序。
func (g *Gate) Release(ctx context.Context, host string, slot time.Time) {
	if host == "" || slot.IsZero() {
		return
	}
	g.releaseMem(host, slot)
	if g.db == nil {
		return
	}
	g.db.WithContext(ctx).Model(&models.HostThrottle{}).
		Where("host = ? AND last_slot = ?", host, slot).
		Updates(map[string]any{"next_at": slot, "last_slot": time.Time{}})
}

// reserveMem 是 DB 不可用时的进程内兜底预约。
func (g *Gate) reserveMem(host string, interval time.Duration) time.Time {
	now := time.Now()
	g.mu.Lock()
	defer g.mu.Unlock()
	slot := g.next[host]
	if !slot.After(now) {
		slot = now
	}
	g.next[host] = slot.Add(interval)
	g.last[host] = slot
	return slot
}

// releaseMem 回滚进程内兜底窗口的队尾槽位。
func (g *Gate) releaseMem(host string, slot time.Time) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.last[host].Equal(slot) {
		g.next[host] = slot
		g.last[host] = time.Time{}
	}
}
