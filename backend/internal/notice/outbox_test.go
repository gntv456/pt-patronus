// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

// 外部测试包：outbox 走真实 SQLite + oper.NoticeOutboxOper，oper 依赖链上含 notice，
// 包内测试无法反向引入 oper。
package notice_test

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/glebarez/sqlite"
	"github.com/hxpt/ptpatronus/internal/db/models"
	"github.com/hxpt/ptpatronus/internal/db/oper"
	"github.com/hxpt/ptpatronus/internal/notice"
	"github.com/hxpt/ptpatronus/internal/notification"
	"gorm.io/gorm"
)

// recordingChannel 记录收到的每条消息；fail=true 时每次都失败。
type recordingChannel struct {
	name string
	fail bool

	mu   sync.Mutex
	got  []notification.Message
	sent int
}

func (c *recordingChannel) Name() string { return c.name }

func (c *recordingChannel) Send(_ context.Context, msg notification.Message) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.sent++
	if c.fail {
		return errors.New("dial tcp: no such host")
	}
	c.got = append(c.got, msg)
	return nil
}

func (c *recordingChannel) messages() []notification.Message {
	c.mu.Lock()
	defer c.mu.Unlock()
	return append([]notification.Message(nil), c.got...)
}

func (c *recordingChannel) attempts() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.sent
}

// outboxFixture 建真实 SQLite（notices + outbox + silence）、真实 oper、接好队列的 Service。
type outboxFixture struct {
	db  *gorm.DB
	svc *notice.Service
	ch  *recordingChannel
}

func newOutboxFixture(t *testing.T, fail bool) *outboxFixture {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(t.TempDir()+"/outbox.db"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if sqlDB, e := db.DB(); e == nil {
			_ = sqlDB.Close()
		}
	})
	if err := db.AutoMigrate(&models.Notice{}, &models.NoticeOutbox{}, &models.NoticeSilence{}); err != nil {
		t.Fatal(err)
	}
	ch := &recordingChannel{name: "tg", fail: fail}
	svc := notice.NewService(oper.NewNoticeOper(db), nil, notification.NewManager(ch))
	svc.SetQueue(oper.NewNoticeOutboxOper(db))
	return &outboxFixture{db: db, svc: svc, ch: ch}
}

// makeDue 让所有 pending 条目立即到期（跳过摘要窗口与退避等待）。
func (f *outboxFixture) makeDue(t *testing.T) {
	t.Helper()
	if err := f.db.Model(&models.NoticeOutbox{}).
		Where("status = ?", models.OutboxPending).
		Update("next_at", time.Now().Add(-time.Second)).Error; err != nil {
		t.Fatal(err)
	}
}

func (f *outboxFixture) countByStatus(t *testing.T, status string) int64 {
	t.Helper()
	var n int64
	if err := f.db.Model(&models.NoticeOutbox{}).
		Where("status = ?", status).Count(&n).Error; err != nil {
		t.Fatal(err)
	}
	return n
}

// TestOutboxDeliversAndMarksSent danger 级立即入队；投递成功后出队。
func TestOutboxDeliversAndMarksSent(t *testing.T) {
	f := newOutboxFixture(t, false)
	ctx := context.Background()
	if err := f.svc.Notice(ctx, notice.Input{
		Source: notice.SourceSiteOffline, Title: "站点掉线：A", Level: "danger",
	}, false); err != nil {
		t.Fatal(err)
	}
	if got := f.countByStatus(t, models.OutboxPending); got != 1 {
		t.Fatalf("danger 应立即入队待投递，pending=%d", got)
	}
	if n := f.svc.Flush(ctx); n != 1 {
		t.Fatalf("Flush 应发出 1 条，got %d", n)
	}
	if got := f.countByStatus(t, models.OutboxPending); got != 0 {
		t.Fatalf("投递成功后应出队，pending=%d", got)
	}
	if got := len(f.ch.messages()); got != 1 {
		t.Fatalf("渠道应收到 1 条，got %d", got)
	}
}

// TestOutboxDigestsSameSource warning 级同 source 多条合并成一条摘要，
// 发出后整组一起出队。
func TestOutboxDigestsSameSource(t *testing.T) {
	f := newOutboxFixture(t, false)
	ctx := context.Background()
	for _, title := range []string{"H&R 告警：A", "H&R 告警：B", "H&R 告警：C"} {
		if err := f.svc.Notice(ctx, notice.Input{
			Source: notice.SourceContract, Title: title, Level: "warning",
		}, false); err != nil {
			t.Fatal(err)
		}
	}
	// 摘要窗口内先不投递（Flush 不到期条目）。
	if n := f.svc.Flush(ctx); n != 0 {
		t.Fatalf("摘要窗口内不应投递，got %d", n)
	}
	f.makeDue(t)
	if n := f.svc.Flush(ctx); n != 1 {
		t.Fatalf("3 条同 source 应合并成 1 条，got %d", n)
	}
	msgs := f.ch.messages()
	if len(msgs) != 1 {
		t.Fatalf("渠道应只收到 1 条摘要，got %d", len(msgs))
	}
	if !strings.Contains(msgs[0].Title, "等 3 条") {
		t.Errorf("摘要标题应标注条数，got %q", msgs[0].Title)
	}
	for _, want := range []string{"H&R 告警：A", "H&R 告警：B", "H&R 告警：C"} {
		if !strings.Contains(msgs[0].Body, want) {
			t.Errorf("摘要正文应包含 %q，got %q", want, msgs[0].Body)
		}
	}
	if got := f.countByStatus(t, models.OutboxPending); got != 0 {
		t.Fatalf("摘要发出后整组应出队，pending=%d", got)
	}
}

// TestOutboxKeepsDangerSeparate danger 级不合并，逐条到达。
func TestOutboxKeepsDangerSeparate(t *testing.T) {
	f := newOutboxFixture(t, false)
	for _, title := range []string{"站点掉线：A", "站点掉线：B"} {
		if err := f.svc.Notice(context.Background(), notice.Input{
			Source: notice.SourceSiteOffline, Title: title, Level: "danger",
		}, false); err != nil {
			t.Fatal(err)
		}
	}
	if n := f.svc.Flush(context.Background()); n != 2 {
		t.Fatalf("danger 应逐条发出 2 条，got %d", n)
	}
	if got := len(f.ch.messages()); got != 2 {
		t.Fatalf("渠道应收到 2 条独立消息，got %d", got)
	}
}

// TestOutboxRetriesWithBackoffThenFails 渠道持续失败：每轮只加一次 attempts，
// 到上限后标 failed 停止重试（留在队列里供界面排查）。
func TestOutboxRetriesWithBackoffThenFails(t *testing.T) {
	f := newOutboxFixture(t, true)
	ctx := context.Background()
	if err := f.svc.Notice(ctx, notice.Input{
		Source: notice.SourceAssessFail, Title: "考核失败：X", Level: "danger",
	}, false); err != nil {
		t.Fatal(err)
	}

	for round := 1; round <= 6; round++ {
		f.makeDue(t)
		if n := f.svc.Flush(ctx); n != 0 {
			t.Fatalf("第 %d 轮渠道失败不应计成功", round)
		}
	}
	if got := f.countByStatus(t, models.OutboxFailed); got != 1 {
		t.Fatalf("6 次全失败后应标 failed，failed=%d", got)
	}
	if got := f.ch.attempts(); got != 6 {
		t.Fatalf("应恰好尝试 6 次，got %d", got)
	}
	// 终态后不再投递。
	f.makeDue(t)
	_ = f.svc.Flush(ctx)
	if got := f.ch.attempts(); got != 6 {
		t.Fatalf("failed 后不应再投递，got %d", got)
	}
}

// TestOutboxSurvivesRestart 入队后进程重启（新建 Service，同一 DB）条目仍在且可投递。
func TestOutboxSurvivesRestart(t *testing.T) {
	f := newOutboxFixture(t, false)
	ctx := context.Background()
	if err := f.svc.Notice(ctx, notice.Input{
		Source: notice.SourceBackupDone, Title: "定时备份失败", Level: "danger",
	}, false); err != nil {
		t.Fatal(err)
	}

	// 模拟重启：全新 Service 指向同一库，旧实例的内存状态一概不带。
	restarted := notice.NewService(oper.NewNoticeOper(f.db), nil,
		notification.NewManager(f.ch))
	restarted.SetQueue(oper.NewNoticeOutboxOper(f.db))
	if n := restarted.Flush(ctx); n != 1 {
		t.Fatalf("重启后积压条目应仍可投递，got %d", n)
	}
	if got := f.countByStatus(t, models.OutboxPending); got != 0 {
		t.Fatalf("重启后投递完应出队，pending=%d", got)
	}
}

// TestOutboxSilenceDefersWithoutBurningRetries 静默期间不投递，且不消耗重试额度：
// 解除静默后条目仍能正常发出（而不是已被标成 failed）。
func TestOutboxSilenceDefersWithoutBurningRetries(t *testing.T) {
	f := newOutboxFixture(t, false)
	ctx := context.Background()
	q := oper.NewNoticeOutboxOper(f.db)
	if err := q.SilenceAll(time.Now().Add(time.Hour), "夜间免打扰"); err != nil {
		t.Fatal(err)
	}
	if err := f.svc.Notice(ctx, notice.Input{
		Source: notice.SourceSiteOffline, Title: "站点掉线：A", Level: "danger",
	}, false); err != nil {
		t.Fatal(err)
	}

	// 静默期间反复 Flush：一次都不该发出去。
	for i := 0; i < 8; i++ {
		f.makeDue(t)
		if n := f.svc.Flush(ctx); n != 0 {
			t.Fatalf("静默期间不应投递，第 %d 轮发出 %d 条", i, n)
		}
	}
	if got := f.ch.attempts(); got != 0 {
		t.Fatalf("静默期间渠道不应被调用，got %d", got)
	}
	var row models.NoticeOutbox
	if err := f.db.First(&row).Error; err != nil {
		t.Fatal(err)
	}
	if row.Attempts != 0 || row.Status != models.OutboxPending {
		t.Fatalf("静默不应消耗重试额度：attempts=%d status=%s", row.Attempts, row.Status)
	}

	// 解除静默：下一条到期即正常发出。
	if err := q.SilenceClear("*"); err != nil {
		t.Fatal(err)
	}
	f.makeDue(t)
	if n := f.svc.Flush(ctx); n != 1 {
		t.Fatalf("解除静默后应正常投递，got %d", n)
	}
	if got := len(f.ch.messages()); got != 1 {
		t.Fatalf("渠道应收到 1 条，got %d", got)
	}
}

// TestOutboxSilenceSourceScoped 单来源静默只拦该来源，其它来源照常投递。
func TestOutboxSilenceSourceScoped(t *testing.T) {
	f := newOutboxFixture(t, false)
	ctx := context.Background()
	q := oper.NewNoticeOutboxOper(f.db)
	if err := q.SilenceSource(notice.SourceContract, time.Now().Add(time.Hour), "契约告警太吵"); err != nil {
		t.Fatal(err)
	}
	for _, in := range []notice.Input{
		{Source: notice.SourceContract, Title: "契约违约：A", Level: "danger"},
		{Source: notice.SourceSiteOffline, Title: "站点掉线：B", Level: "danger"},
	} {
		if err := f.svc.Notice(ctx, in, false); err != nil {
			t.Fatal(err)
		}
	}
	if n := f.svc.Flush(ctx); n != 1 {
		t.Fatalf("只应投递未静默的那条，got %d", n)
	}
	msgs := f.ch.messages()
	if len(msgs) != 1 || !strings.Contains(msgs[0].Title, "站点掉线：B") {
		t.Fatalf("应只收到未静默来源的消息，got %+v", msgs)
	}
}

// TestOutboxImmediateFlushDeliversOnce 生产装配开启「入队后立即投递」：danger 入队后
// 无需等 cron 即发出，且与随后的 cron Flush 并发时不得重复投递（flushMu 串行化）。
func TestOutboxImmediateFlushDeliversOnce(t *testing.T) {
	f := newOutboxFixture(t, false)
	f.svc.SetImmediateFlush(true)
	ctx := context.Background()

	if err := f.svc.Notice(ctx, notice.Input{
		Source: notice.SourceSiteOffline, Title: "站点掉线：A", Level: "danger",
	}, false); err != nil {
		t.Fatal(err)
	}
	// 立即投递是异步的：等它落地。
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) && len(f.ch.messages()) == 0 {
		time.Sleep(5 * time.Millisecond)
	}
	if got := len(f.ch.messages()); got != 1 {
		t.Fatalf("立即投递应发出 1 条，got %d", got)
	}
	f.svc.Close()

	// cron 这一轮不得重发。
	f.makeDue(t)
	if n := f.svc.Flush(ctx); n != 0 {
		t.Fatalf("已投递的条目不应被 cron 重发，got %d", n)
	}
	if got := len(f.ch.messages()); got != 1 {
		t.Fatalf("渠道不得重复收到同一条告警，got %d", got)
	}
}

// TestOutboxCloseWaitsForInFlightFlush Close 返回后在途投递已结束：
// 关库不再撞上后台 goroutine 的写入。
func TestOutboxCloseWaitsForInFlightFlush(t *testing.T) {
	f := newOutboxFixture(t, false)
	f.svc.SetImmediateFlush(true)
	for _, title := range []string{"掉线：A", "掉线：B", "掉线：C", "掉线：D"} {
		if err := f.svc.Notice(context.Background(), notice.Input{
			Source: notice.SourceSiteOffline, Title: title, Level: "danger",
		}, false); err != nil {
			t.Fatal(err)
		}
	}
	f.svc.Close()
	if got := len(f.ch.messages()); got != 4 {
		t.Fatalf("Close 后 4 条应全部投递完毕，got %d", got)
	}
}
