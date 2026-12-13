// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

// Package models defines GORM models for the persistence layer.
package models

import "time"

// NoticeOutbox — 待外发的通知（持久化投递队列）。
// 外发不再靠进程内 goroutine：进程重启、渠道临时不可用都会让告警永久丢失。
// 落库后由 Dispatcher 定时投递，失败按指数退避重试，超次数标记 failed 供界面排查。
type NoticeOutbox struct {
	ID       uint   `gorm:"primaryKey" json:"id"`
	NoticeID uint   `gorm:"index" json:"notice_id"`
	Source   string `gorm:"size:64;index" json:"source"`
	Title    string `gorm:"size:255" json:"title"`
	Body     string `gorm:"type:text" json:"body"`
	Level    string `gorm:"size:16" json:"level"`
	// Status：pending（待投递/退避中）| sent（已送达）| failed（重试用尽）
	Status    string    `gorm:"size:16;index" json:"status"`
	Attempts  int       `json:"attempts"`
	NextAt    time.Time `gorm:"index" json:"next_at"`
	LastError string    `gorm:"type:text" json:"last_error"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// NoticeSilence — 通知静默：命中期间该 source 暂停外发（站内收件箱照常落库）。
// Source="*" 表示全部来源。静默期内积压的条目在静默结束后按摘要合并投递。
type NoticeSilence struct {
	Source    string    `gorm:"primaryKey;size:64" json:"source"`
	Until     time.Time `json:"until"`
	Reason    string    `gorm:"size:255" json:"reason"`
	CreatedAt time.Time `json:"created_at"`
}

// NoticeOutbox 状态枚举。
const (
	OutboxPending = "pending"
	OutboxSent    = "sent"
	OutboxFailed  = "failed"
)
