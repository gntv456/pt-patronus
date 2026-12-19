// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

package notice

import (
	"errors"
	"time"

	"gorm.io/gorm"
)

// OutboxStatus 外发队列状态快照（界面用）。
// pending>0 且最老一条已躺了很久 = 渠道挂了，告警正堆在队列里没出去——
// 这正是「有通知发不出去」唯一能被看见的地方。
type OutboxStatus struct {
	Pending       int64      `json:"pending"`
	Failed        int64      `json:"failed"`
	OldestPending *time.Time `json:"oldest_pending,omitempty"` // 为空=无积压
	Silenced      []Silence  `json:"silenced"`
}

// Silence 一条生效中的静默。
type Silence struct {
	Source string    `json:"source"` // "*" 表示全部来源
	Until  time.Time `json:"until"`
	Reason string    `json:"reason"`
}

// 队列管理类错误。
var (
	// ErrQueueNotConfigured 未接持久化队列（单测/旧装配）时调用了仅队列支持的管理操作。
	ErrQueueNotConfigured = errors.New("notice: 外发队列未启用")
	// ErrSilenceNotFound 要解除的静默规则不存在（多半已到期或已被解除）。
	ErrSilenceNotFound = errors.New("notice: 静默规则不存在")
)

// SilenceAll 全局静默到 until：站内收件箱照常落库，仅暂停外发。
func (s *Service) SilenceAll(until time.Time, reason string) error {
	if s.queue == nil {
		return ErrQueueNotConfigured
	}
	return s.queue.SilenceAll(until, reason)
}

// SilenceSource 单来源静默到 until。
func (s *Service) SilenceSource(source string,
	until time.Time, reason string) error {
	if s.queue == nil {
		return ErrQueueNotConfigured
	}
	return s.queue.SilenceSource(source, until, reason)
}

// Unsilence 解除静默。source 传具体来源或 "*"。不存在返回 ErrSilenceNotFound。
func (s *Service) Unsilence(source string) error {
	if s.queue == nil {
		return ErrQueueNotConfigured
	}
	if err := s.queue.SilenceClear(source); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrSilenceNotFound
		}
		return err
	}
	return nil
}

// OutboxStatus 返回队列状态。未接队列返回零值。
func (s *Service) OutboxStatus() (OutboxStatus, error) {
	if s.queue == nil {
		return OutboxStatus{Silenced: []Silence{}}, nil
	}
	// Silenced 预置为空切片：nil 会被 encoding/json 序列化成 null，
	// 前端按数组读 .length 会直接抛错（通知中心整页白屏）。
	out := OutboxStatus{Silenced: []Silence{}}
	var err error
	if out.Pending, err = s.queue.CountPending(); err != nil {
		return out, err
	}
	if out.Failed, err = s.queue.CountFailed(); err != nil {
		return out, err
	}
	if oldest, ok, e := s.queue.PendingOldest(); e != nil {
		return out, e
	} else if ok {
		out.OldestPending = &oldest
	}
	rows, err := s.queue.SilenceList()
	if err != nil {
		return out, err
	}
	for _, r := range rows {
		out.Silenced = append(out.Silenced, Silence{
			Source: r.Source, Until: r.Until, Reason: r.Reason})
	}
	return out, nil
}
