// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

package notice

import (
	"context"
	"log/slog"
	"strconv"
	"strings"
	"time"

	"github.com/hxpt/ptpatronus/internal/core/safego"
	"github.com/hxpt/ptpatronus/internal/db/models"
	"github.com/hxpt/ptpatronus/internal/notification"
)

// QueueStore 抽象 oper.NoticeOutboxOper 的方法（oper 依赖链上含 notice，不能反向引用）。
// oper.NoticeOutboxOper 隐式实现本接口。
type QueueStore interface {
	Enqueue(row *models.NoticeOutbox) error
	Due(now time.Time, limit int) ([]models.NoticeOutbox, error)
	MarkSent(id uint) error
	// MarkFailed 记一次失败并安排重试；attempts>=max 时标 failed（不再重试）。
	MarkFailed(id uint, attempts, max int,
		nextAt time.Time, lastErr string) (bool, error)
	// Defer 只改 NextAt（不加 attempts），用于静默命中后的重查。
	Defer(id uint, nextAt time.Time) error
	// DeleteSent 清理 before 之前已投递的条目。
	DeleteSent(before time.Time) (int64, error)
	// CountPending / CountFailed 队列账面（界面用）。
	CountPending() (int64, error)
	CountFailed() (int64, error)
	// PendingOldest 最老 pending 条目的创建时间；无 pending 时 ok=false。
	PendingOldest() (time.Time, bool, error)
	// 静默期管理。
	SilenceAll(until time.Time, reason string) error
	SilenceSource(source string, until time.Time, reason string) error
	SilenceClear(key string) error
	SilenceList() ([]models.NoticeSilence, error)
	IsSilenced(source string) (bool, error)
}

// 投递策略：
//   - 指数退避 30s→1m→2m→4m→8m→8m，共 6 次；全失败标 failed 留在队列里供界面排查。
//   - 每条通知入队时都落库（outbox 一行对一条通知，不丢）。
//   - danger 级立即投递、一条一条到达（掉线/考核失败不能被合并 bury）；
//     warning/success 延后一个摘要窗口，同 source 的条目在同一轮里拼成一条发出。
//   - 一轮最多取 batchLimit 条：渠道刚恢复时积压几百条，一次性全发等于二次风暴。
const (
	outboxMaxAttempts = 6
	outboxBatchLimit  = 50
	digestWindow      = 2 * time.Minute
	// digestMaxLines 摘要正文最多列这么多条，其余折叠成「…」。
	digestMaxLines = 10
	// silenceDefer 静默命中时的重查间隔。
	silenceDefer = time.Minute
)

// outboxBackoff 第 attempt 次失败（1 起）后的等待时长。
func outboxBackoff(attempt int) time.Duration {
	d := 30 * time.Second
	for i := 1; i < attempt && d < 8*time.Minute; i++ {
		d *= 2
	}
	if d > 8*time.Minute {
		d = 8 * time.Minute
	}
	return d
}

// SetQueue 注入持久化外发队列。注入后 Notice 的外发改为入队（不再进程内重试一次），
// 由 Flush 定时投递。传 nil 恢复「直接外发、不排队」。
func (s *Service) SetQueue(q QueueStore) { s.queue = q }

// SetImmediateFlush 开启「入队后立即异步投递」（生产装配用，默认关）。
// 关闭时外发完全由 cron 的 Flush 驱动——单测据此拿到确定性的队列状态，
// 不必与后台 goroutine 赛跑。
func (s *Service) SetImmediateFlush(on bool) { s.immediate = on }

// Close 等待在途的立即投递 goroutine 结束。停机关库前必须调用，
// 否则 goroutine 会在已关闭的连接上写库。
func (s *Service) Close() { s.flushWG.Wait() }

// PruneOutbox 清理 before 之前已投递的外发条目，返回删除条数。
// 未接队列返回 0。failed 条目不在此清理——它们是「告警没发出去」的唯一凭证。
func (s *Service) PruneOutbox(before time.Time) (int64, error) {
	if s.queue == nil {
		return 0, nil
	}
	return s.queue.DeleteSent(before)
}

// Enqueue 把一条通知排入外发队列。由 Notice 在落库后调用。
// 入队失败只记日志：站内收件箱与 WS 已经送达，外发队列写不进去不该让业务调用方失败。
func (s *Service) Enqueue(n *models.Notice) {
	if s.queue == nil || !shouldSendExternal(n.Level) {
		return
	}
	row := &models.NoticeOutbox{
		NoticeID: n.ID, Source: n.Source, Title: n.Title,
		Body: n.Body, Level: n.Level, Status: models.OutboxPending,
		NextAt: time.Now(),
	}
	// 可合并级别延后一个窗口：给同 source 的后续条目留出攒批的时间。
	if digestible(n.Level) {
		row.NextAt = time.Now().Add(digestWindow)
	}
	if err := s.queue.Enqueue(row); err != nil {
		slog.Error("通知入外发队列失败：这条提醒只到达了站内收件箱",
			"notice_id", n.ID, "source", n.Source, "title", n.Title,
			"level", n.Level, "err", err)
		return
	}
	// 入队后立刻异步试投一次：danger 级保持秒级到达（与旧的直接外发一致），
	// 失败不重试——交给 cron 按退避继续。可合并级别此刻还没到期，Flush 取不到，
	// 正好留给摘要窗口攒批。
	if s.immediate && !digestible(n.Level) {
		s.flushWG.Add(1)
		safego.Go("notice:outbox-flush", func() {
			defer s.flushWG.Done()
			s.Flush(context.Background())
		})
	}
}

// digestible 该级别是否参与摘要合并。danger 一条一条发。
func digestible(level string) bool {
	return level == "warning" || level == "success"
}

// Flush 投递一轮到期条目。由 cron 调用；返回本轮发出的消息条数
// （合并后的摘要算一条）。
//
// 静默命中的条目不投递也不消耗重试次数——把 NextAt 推到稍后再试，
// 否则夜间静默 8 小时会把积压条目的 6 次重试额度烧光，解除静默时告警已成 failed。
func (s *Service) Flush(ctx context.Context) int {
	if s.queue == nil {
		return 0
	}
	// 进程内串行化：入队后的立即投递与 cron 的定时投递会并发进来，
	// Due 的读与 MarkSent 的写不是原子的——两个 Flush 会读到同一行并重复投递。
	s.flushMu.Lock()
	defer s.flushMu.Unlock()
	rows, err := s.queue.Due(time.Now(), outboxBatchLimit)
	if err != nil {
		slog.Warn("notice outbox read failed", "err", err)
		return 0
	}
	// 按 source 分组：同 source 的可合并条目拼成一条。danger 各自成组。
	groups := make(map[string][]models.NoticeOutbox, len(rows))
	order := make([]string, 0, len(rows))
	for _, row := range rows {
		key := row.Source
		if !digestible(row.Level) {
			key = "\x00" + strconv.FormatUint(uint64(row.ID), 10) // danger 独立成组
		}
		if _, ok := groups[key]; !ok {
			order = append(order, key)
		}
		groups[key] = append(groups[key], row)
	}

	sent := 0
	for _, key := range order {
		if ctx.Err() != nil {
			return sent
		}
		group := groups[key]
		// 静默命中：整组推迟，不加 attempts（静默是用户意图，不是投递失败）。
		if silenced, serr := s.queue.IsSilenced(group[0].Source); serr != nil {
			slog.Warn("notice silence lookup failed",
				"source", group[0].Source, "err", serr)
		} else if silenced {
			s.deferGroup(group)
			continue
		}
		if s.deliverGroup(ctx, group) {
			sent++
		}
	}
	return sent
}

// deferGroup 把整组推到稍后重查（静默期间不消耗重试额度）。
func (s *Service) deferGroup(group []models.NoticeOutbox) {
	for i := range group {
		next := time.Now().Add(silenceDefer)
		if err := s.queue.Defer(group[i].ID, next); err != nil {
			slog.Warn("notice outbox defer failed", "id", group[i].ID, "err", err)
		}
	}
}

// deliverGroup 投递一组：单条原样发，多条拼摘要。成功则整组标 sent，失败逐行退避。
// 返回是否全部渠道成功。
func (s *Service) deliverGroup(ctx context.Context,
	group []models.NoticeOutbox) bool {
	results := []notification.SendResult{{Ok: true}}
	if s.outbox != nil {
		results = s.outbox.Notify(ctx, digestMessage(group))
	}
	failed := failedChannels(results)
	if len(failed) == 0 {
		s.markSent(group)
		return true
	}
	s.markFailed(group, len(failed), firstSendError(results))
	return false
}

// markSent 整组标投递成功。
func (s *Service) markSent(group []models.NoticeOutbox) {
	for i := range group {
		if err := s.queue.MarkSent(group[i].ID); err != nil {
			slog.Warn("notice outbox mark sent failed", "id", group[i].ID, "err", err)
		}
	}
}

// markFailed 逐行记一次失败并安排退避；首行保留渠道明细，其余只记同批条数。
// 终态失败只对首行出一条 Error（同批摘要是一条消息，不必逐行刷屏）。
func (s *Service) markFailed(group []models.NoticeOutbox,
	failedN int, detail string) {
	for i := range group {
		row := &group[i]
		attempts := row.Attempts + 1
		reason := detail
		if i > 0 {
			reason = "与同批 " + strconv.Itoa(len(group)) + " 条摘要同发失败"
		}
		terminal, err := s.queue.MarkFailed(row.ID, attempts, outboxMaxAttempts,
			time.Now().Add(outboxBackoff(attempts)), reason)
		if err != nil {
			slog.Warn("notice outbox mark failed", "id", row.ID, "err", err)
			continue
		}
		if terminal && i == 0 {
			slog.Error("通知外发最终失败：这条告警没有送达任何外部渠道，已停止重试",
				"notice_id", row.NoticeID, "source", row.Source, "title", row.Title,
				"level", row.Level, "attempts", attempts,
				"failed_channels", failedN, "err", detail)
		}
	}
}

// digestMessage 单条原样发；多条拼成「首条标题（等 N 条）」+ 逐条标题列表。
func digestMessage(group []models.NoticeOutbox) notification.Message {
	head := group[0]
	msg := notification.Message{
		Title: head.Title, Body: head.Body, Level: mapLevel(head.Level)}
	if len(group) == 1 {
		return msg
	}
	var b strings.Builder
	for i, r := range group {
		if i >= digestMaxLines {
			b.WriteString("…")
			break
		}
		b.WriteString("• ")
		b.WriteString(r.Title)
		b.WriteString("\n")
	}
	msg.Title = head.Title + "（等 " + strconv.Itoa(len(group)) + " 条）"
	msg.Body = strings.TrimRight(b.String(), "\n")
	return msg
}
