// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

package oper

import (
	"time"

	"github.com/hxpt/ptpatronus/internal/db/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// NoticeOutboxOper 通知外发队列（持久化投递）+ 静默期 CRUD。
type NoticeOutboxOper struct {
	db *gorm.DB
}

// NewNoticeOutboxOper 构造。
func NewNoticeOutboxOper(db *gorm.DB) *NoticeOutboxOper {
	return &NoticeOutboxOper{db: db}
}

// Enqueue 一条待外发通知入队。NextAt<=0 取当前时间（立即投递）。
func (o *NoticeOutboxOper) Enqueue(row *models.NoticeOutbox) error {
	if !row.NextAt.IsZero() && row.NextAt.Before(time.Now()) {
		row.NextAt = time.Now()
	}
	if row.Status == "" {
		row.Status = models.OutboxPending
	}
	return o.db.Create(row).Error
}

// Due 取到期的待投递条目（按 NextAt 升序；一次最多 limit 条，防一轮灌爆渠道）。
func (o *NoticeOutboxOper) Due(now time.Time,
	limit int) ([]models.NoticeOutbox, error) {
	var rows []models.NoticeOutbox
	err := o.db.Where("status = ? AND next_at <= ?", models.OutboxPending, now).
		Order("next_at asc").Limit(limit).Find(&rows).Error
	return rows, err
}

// MarkSent 标记投递成功。
func (o *NoticeOutboxOper) MarkSent(id uint) error {
	return o.db.Model(&models.NoticeOutbox{}).Where("id = ?", id).
		Updates(map[string]any{
			"status": models.OutboxSent, "attempts": gorm.Expr("attempts + 1"),
		}).Error
}

// MarkFailed 记一次失败并安排下次重试；attempts>=max 时标记 failed（不再重试）。
// 返回该条是否已终态失败。
func (o *NoticeOutboxOper) MarkFailed(id uint, attempts, max int,
	nextAt time.Time, lastErr string) (bool, error) {
	status := models.OutboxPending
	if attempts >= max {
		status = models.OutboxFailed
	}
	err := o.db.Model(&models.NoticeOutbox{}).Where("id = ?", id).
		Updates(map[string]any{
			"status": status, "attempts": attempts,
			"next_at": nextAt, "last_error": lastErr,
		}).Error
	return status == models.OutboxFailed, err
}

// Defer 只改 NextAt，不加 attempts、不改 status。静默命中后用它重查——
// 借 MarkFailed 推迟会把「用户让它别发」记成一次投递失败。
func (o *NoticeOutboxOper) Defer(id uint, nextAt time.Time) error {
	return o.db.Model(&models.NoticeOutbox{}).Where("id = ?", id).
		Update("next_at", nextAt).Error
}

// DeleteSent 清理已投递条目（保留 failed 供排查）。
func (o *NoticeOutboxOper) DeleteSent(before time.Time) (int64, error) {
	res := o.db.Where("status = ? AND updated_at < ?", models.OutboxSent, before).
		Delete(&models.NoticeOutbox{})
	return res.RowsAffected, res.Error
}

// ListFailed 列终态失败的条目（界面排查用），按时间倒序。
func (o *NoticeOutboxOper) ListFailed(
	limit int) ([]models.NoticeOutbox, error) {
	var rows []models.NoticeOutbox
	err := o.db.Where("status = ?", models.OutboxFailed).
		Order("updated_at desc").Limit(limit).Find(&rows).Error
	return rows, err
}

// PendingOldest 最老的 pending 条目年龄；无 pending 返回 false。
// 界面用它显示「有通知积压了多久」——渠道挂了却只显示 0 条失败时，
// 用户无从知道告警正躺在队列里没出去。
func (o *NoticeOutboxOper) PendingOldest() (time.Time, bool, error) {
	var row models.NoticeOutbox
	err := o.db.Where("status = ?", models.OutboxPending).
		Order("next_at asc").First(&row).Error
	if err == gorm.ErrRecordNotFound {
		return time.Time{}, false, nil
	}
	if err != nil {
		return time.Time{}, false, err
	}
	return row.CreatedAt, true, nil
}

// CountPending 待投递条数（含退避等待中的）。
func (o *NoticeOutboxOper) CountPending() (int64, error) {
	return o.countBy(models.OutboxPending)
}

// CountFailed 终态失败条数（界面提示「有告警没发出去」）。
func (o *NoticeOutboxOper) CountFailed() (int64, error) {
	return o.countBy(models.OutboxFailed)
}

func (o *NoticeOutboxOper) countBy(status string) (int64, error) {
	var n int64
	err := o.db.Model(&models.NoticeOutbox{}).
		Where("status = ?", status).Count(&n).Error
	return n, err
}

// SilenceAll 全局静默：until 之前所有来源暂停外发。reason 记原因供界面展示。
func (o *NoticeOutboxOper) SilenceAll(until time.Time, reason string) error {
	return o.silence("*", until, reason)
}

// SilenceSource 单来源静默。
func (o *NoticeOutboxOper) SilenceSource(source string,
	until time.Time, reason string) error {
	return o.silence(source, until, reason)
}

func (o *NoticeOutboxOper) silence(key string,
	until time.Time, reason string) error {
	return o.db.Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "source"}},
		DoUpdates: clause.AssignmentColumns(
			[]string{"until", "reason", "created_at"}),
	}).Create(&models.NoticeSilence{
		Source: key, Until: until, Reason: reason}).Error
}

// SilenceList 列出当前生效的静默（未到期）。
func (o *NoticeOutboxOper) SilenceList() ([]models.NoticeSilence, error) {
	var rows []models.NoticeSilence
	err := o.db.Where("until > ?", time.Now()).
		Order("until desc").Find(&rows).Error
	return rows, err
}

// SilenceClear 解除静默：key 传具体 source 或 "*"；不存在返回 ErrRecordNotFound。
func (o *NoticeOutboxOper) SilenceClear(key string) error {
	res := o.db.Where("source = ?", key).Delete(&models.NoticeSilence{})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

// IsSilenced 判断某 source 此刻是否被静默（全局或单来源命中均算）。
func (o *NoticeOutboxOper) IsSilenced(source string) (bool, error) {
	var n int64
	err := o.db.Model(&models.NoticeSilence{}).
		Where("until > ? AND (source = ? OR source = ?)", time.Now(), source, "*").
		Count(&n).Error
	return n > 0, err
}
