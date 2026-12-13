// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

// Package scheduler 封装 robfig/cron，注册定时任务并内置 panic 恢复与运行状态追踪。
package scheduler

import (
	"context"
	"fmt"
	"log/slog"
	"sort"
	"sync"
	"time"

	"github.com/robfig/cron/v3"
)

// Scheduler 包装 cron.Cron。
type Scheduler struct {
	c    *cron.Cron
	mu   sync.Mutex
	jobs map[string]cron.EntryID // name → EntryID（Remove/重注册用）

	tr *tracker // 运行状态账本（见 tracker.go）
}

// New 构造调度器。
//
// 不重叠执行（上一轮没跑完时跳过本轮）不用 cron.SkipIfStillRunning：它跳过时
// 只往日志写一行，用户问「任务怎么没跑」无从查证。改由 tracker 在任务闭包里
// 判定并记账，语义相同但可观测。Recover 仍挂在链上兜住 panic。
func New() *Scheduler {
	return &Scheduler{
		c: cron.New(cron.WithChain(
			cron.Recover(cron.PrintfLogger(slogLogger{})),
		)),
		jobs: make(map[string]cron.EntryID),
		tr:   newTracker(),
	}
}

// AddFunc 注册一个定时任务。同名任务先移除旧的（幂等替换语义），便于工作流启用/更新重注册。
func (s *Scheduler) AddFunc(name, spec string, fn func()) error {
	id, err := s.c.AddFunc(spec, func() {
		// 上一轮还没跑完：跳过本轮。记 skips 而不是默默丢弃——连续被跳过
		// 说明任务耗时已超过触发周期，是需要被看见的信号。
		if !s.tr.tryBegin(name) {
			slog.Warn("cron job skipped: previous run still in progress",
				"job", name, "spec", spec)
			return
		}
		defer func() {
			if r := recover(); r != nil {
				s.tr.finish(name, fmt.Errorf("panic: %v", r))
				panic(r) // 交给 Recover 链打日志；这里只负责记账
			}
		}()
		slog.Info("cron job start", "job", name)
		fn()
		s.tr.finish(name, nil)
	})
	if err != nil {
		return fmt.Errorf("add cron %q: %w", name, err)
	}
	s.mu.Lock()
	if old, ok := s.jobs[name]; ok {
		s.c.Remove(old) // 重注册：移除旧 EntryID（cron.Cron.Remove 对 stale id 安全）
	}
	s.jobs[name] = id
	s.mu.Unlock()
	s.tr.put(name, spec)
	slog.Info("cron registered", "job", name, "spec", spec)
	return nil
}

// Remove 按名称移除定时任务；不存在则无操作（幂等）。
func (s *Scheduler) Remove(name string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if id, ok := s.jobs[name]; ok {
		s.c.Remove(id)
		delete(s.jobs, name)
	}
	s.tr.remove(name)
}

// Jobs 返回全部任务状态，按名称排序。
// Prev/Next 取自 cron 条目；调度器未启动时 Next 为零值（界面据此显示「未启动」）。
func (s *Scheduler) Jobs() []JobState {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := s.tr.snapshot(func(name string) (time.Time, time.Time) {
		id, ok := s.jobs[name]
		if !ok {
			return time.Time{}, time.Time{}
		}
		e := s.c.Entry(id)
		return e.Prev, e.Next
	})
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// Start 启动调度。
func (s *Scheduler) Start() {
	s.c.Start()
	slog.Info("scheduler started")
}

// Stop 停止调度，返回等待上下文。
func (s *Scheduler) Stop() context.Context {
	return s.c.Stop()
}

// slogLogger 适配 cron 的 PrintfLogger 接口。
type slogLogger struct{}

func (slogLogger) Printf(format string, args ...interface{}) {
	slog.Info("cron: " + fmt.Sprintf(format, args...))
}
