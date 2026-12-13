// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

package scheduler

import (
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// stateOf 取指定任务的当前状态。
func stateOf(t *testing.T, s *Scheduler, name string) JobState {
	t.Helper()
	for _, st := range s.Jobs() {
		if st.Name == name {
			return st
		}
	}
	t.Fatalf("任务 %q 不在状态清单里", name)
	return JobState{}
}

// 等到条件成立或超时。
func waitUntil(t *testing.T, cond func() bool, why string) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		time.Sleep(2 * time.Millisecond)
	}
	t.Fatalf("等不到：%s", why)
}

// TestJobStateLifecycle 从未触发 → 运行中 → 正常跑完，每一步的账面都要对得上。
func TestJobStateLifecycle(t *testing.T) {
	s := New()
	release := make(chan struct{})
	var runs atomic.Int32
	if err := s.AddFunc("slow", "@every 1s", func() {
		runs.Add(1)
		<-release
	}); err != nil {
		t.Fatal(err)
	}

	// 注册后未启动：never，且没有下次执行时刻。
	if st := stateOf(t, s, "slow"); st.Result != ResultNever || st.Next != nil {
		t.Fatalf("未触发应为 never 且 next 为空，got %+v", st)
	}

	s.Start()
	t.Cleanup(func() { <-s.Stop().Done() })
	waitUntil(t, func() bool { return runs.Load() == 1 }, "任务首次触发")

	// 运行中：running=true，有开始时刻，尚无结束时刻。
	st := stateOf(t, s, "slow")
	if !st.Running || st.LastRun == nil || st.LastEnd != nil {
		t.Fatalf("运行中状态不符：%+v", st)
	}
	if st.Next == nil {
		t.Fatalf("调度器已启动，应给出下次执行时刻：%+v", st)
	}

	close(release)
	waitUntil(t, func() bool { return !stateOf(t, s, "slow").Running }, "任务跑完")
	st = stateOf(t, s, "slow")
	if st.Result != ResultOK || st.LastEnd == nil || st.Duration <= 0 {
		t.Fatalf("跑完应为 ok 且有结束时刻与耗时：%+v", st)
	}
}

// TestJobSkippedWhenStillRunning 上一轮没跑完时本轮必须跳过（不重叠执行），
// 且这次跳过要留痕（result=skipped），而不是只进日志。
//
// 只等 1 次跳过：cron 的实际触发节奏受平台 timer 影响（本机实测 @every 100ms
// 约 1 秒才多触发一次），断言「攒够 N 次」会让测试对环境敏感、动辄跑满超时。
func TestJobSkippedWhenStillRunning(t *testing.T) {
	s := New()
	release := make(chan struct{})
	var runs atomic.Int32
	if err := s.AddFunc("overlap", "@every 100ms", func() {
		runs.Add(1)
		<-release
	}); err != nil {
		t.Fatal(err)
	}
	s.Start()
	t.Cleanup(func() { <-s.Stop().Done() })

	waitUntil(t, func() bool { return stateOf(t, s, "overlap").Skips >= 1 }, "至少跳过 1 次")
	if got := runs.Load(); got != 1 {
		t.Fatalf("任务仍在跑第一轮，不得重叠进入：实际进入 %d 次", got)
	}
	if st := stateOf(t, s, "overlap"); st.Result != ResultSkipped || !st.Running {
		t.Fatalf("跳过时应仍在运行且 result=skipped：%+v", st)
	}

	// 放行后账面回到 ok，但 skips 历史保留。
	stopCtx := s.Stop()
	close(release)
	waitUntil(t, func() bool { return stateOf(t, s, "overlap").Result == ResultOK }, "跑完回到 ok")
	<-stopCtx.Done()
	if got := stateOf(t, s, "overlap").Skips; got < 1 {
		t.Fatalf("跑完后 skips 历史应保留，got %d", got)
	}
}

// TestTrackerSkipAccounting 纯账本层（确定性，不依赖调度节奏）：连续跳过逐次计数，
// 跑完后回到 ok，再跑一轮不重置 skips。
func TestTrackerSkipAccounting(t *testing.T) {
	tr := newTracker()
	tr.put("j", "* * * * *")
	if !tr.tryBegin("j") {
		t.Fatal("首轮应可开始")
	}
	for i := 1; i <= 5; i++ {
		if tr.tryBegin("j") {
			t.Fatalf("上一轮未结束，第 %d 次不应进入", i)
		}
	}
	st := tr.snapshot(nil)[0]
	if st.Skips != 5 || st.Result != ResultSkipped || !st.Running {
		t.Fatalf("5 次跳过应全部计数：%+v", st)
	}

	tr.finish("j", nil)
	st = tr.snapshot(nil)[0]
	if st.Result != ResultOK || st.Running || st.Skips != 5 {
		t.Fatalf("跑完应回到 ok 且保留 skips 历史：%+v", st)
	}
	if !tr.tryBegin("j") {
		t.Fatal("跑完后应可再次开始")
	}
	if st = tr.snapshot(nil)[0]; st.Result != ResultOK || st.Skips != 5 {
		t.Fatalf("新一轮开始时 result 应为 ok（尚未出错）：%+v", st)
	}
	tr.finish("j", nil)
}

// TestTrackerPanicSetsError 账本层：以错误收尾时 result=error 并解锁。
func TestTrackerPanicSetsError(t *testing.T) {
	tr := newTracker()
	tr.put("j", "* * * * *")
	tr.tryBegin("j")
	tr.finish("j", errors.New("panic: boom"))
	st := tr.snapshot(nil)[0]
	if st.Result != ResultError || st.Running {
		t.Fatalf("以错误收尾应为 error 且解锁：%+v", st)
	}
}

// TestJobPanicRecordedAndUnlocked 任务 panic：记 error、解除 running 锁（否则此后
// 每一轮都被当成「上一轮还在跑」而永久跳过），且调度器存活。
func TestJobPanicRecordedAndUnlocked(t *testing.T) {
	s := New()
	var runs atomic.Int32
	if err := s.AddFunc("boom", "@every 150ms", func() {
		runs.Add(1)
		panic("explode")
	}); err != nil {
		t.Fatal(err)
	}
	s.Start()
	t.Cleanup(func() { <-s.Stop().Done() })

	waitUntil(t, func() bool { return runs.Load() >= 2 }, "panic 后应能再次触发")
	st := stateOf(t, s, "boom")
	if st.Result != ResultError {
		t.Fatalf("panic 应记为 error，got %q", st.Result)
	}
	if st.Running {
		t.Fatal("panic 后 running 必须解锁，否则后续每轮都被跳过")
	}
	if st.LastEnd == nil {
		t.Fatal("panic 也应有结束时刻（否则算不出耗时）")
	}
}

// TestReRegisterKeepsHistory 同名重注册（改频率）：运行历史不该被抹掉，
// spec 换成新的。
func TestReRegisterKeepsHistory(t *testing.T) {
	tr := newTracker()
	tr.put("job", "* * * * *")
	if !tr.tryBegin("job") {
		t.Fatal("首次应可开始")
	}
	tr.finish("job", nil)
	tr.put("job", "*/5 * * * * *") // 模拟 AddFunc 重注册时的 put

	rec := tr.byName["job"]
	if rec.spec != "*/5 * * * * *" {
		t.Fatalf("重注册应更新 spec，got %q", rec.spec)
	}
	if rec.lastRun.IsZero() || rec.result != ResultOK {
		t.Fatalf("重注册不应抹掉运行历史：%+v", rec)
	}
}

// TestTrackerConcurrentAccess 账本在多任务并发下无数据竞争（-race 下生效）。
func TestTrackerConcurrentAccess(t *testing.T) {
	s := New()
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		name := "job"
		if err := s.AddFunc(name, "@every 50ms", func() {
			time.Sleep(time.Millisecond)
		}); err != nil {
			t.Fatal(err)
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			for k := 0; k < 50; k++ {
				_ = s.Jobs()
			}
		}()
	}
	s.Start()
	time.Sleep(120 * time.Millisecond)
	<-s.Stop().Done()
	wg.Wait()
}
