// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

// Package models defines GORM models for the persistence layer.
package models

import "time"

// HostThrottle — per-host 抓取限流窗口。
// 只存"下一个可放行时刻"，落库是为了跨重启保留：进程重启后若窗口清零，
// 各站点会在同一秒内被连续请求，正是站点风控最敏感的行为。
type HostThrottle struct {
	Host      string    `gorm:"primaryKey;size:255" json:"host"`
	NextAt    time.Time `json:"next_at"`   // 下一个可放行时刻
	LastSlot  time.Time `json:"last_slot"` // 最近一次预约的槽位（回滚判定用）
	UpdatedAt time.Time `json:"updated_at"`
}
