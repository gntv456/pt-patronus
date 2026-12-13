// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

// 本文件实现任务运行状态：每次触发是「跑了 / 被跳过 / 出错」，以及上次耗时。
// 用户问「保号任务怎么没执行」时，答案从这里查，而不是去翻日志。

package scheduler

import (
	"sync"
	"time"
)

// 运行结果分类。
const (
	// ResultOK 上次触发正常跑完。
	ResultOK = "ok"
	// ResultError 上次触发 panic 被 Recover 链接住。
	ResultError = "error"
	// ResultSkipped 上次触发被跳过：上一轮还没跑完。
	ResultSkipped = "skipped"
	// ResultNever 注册后从未触发。
	ResultNever = "never"
)

// JobState 是一个任务的可观测状态快照。
type JobState struct {
	Name    string `json:"name"`
	Spec    string `json:"spec"`
	Running bool   `json:"running"`
	// LastRun / LastEnd：最近一次执行的开始/结束时刻（零值=从未执行）。
	LastRun *time.Time `json:"last_run,omitempty"`
	LastEnd *time.Time `json:"last_end,omitempty"`
	// Duration：最近一次执行耗时。
	Duration time.Duration `json:"duration"`
	// Result：ok | error | skipped | never（见文件头常量）。
	Result string `json:"result"`
	// Prev / Next：cron 的上次/下次触发时刻（Prev 含被跳过的那些次）。
	Prev *time.Time `json:"prev,omitempty"`
	Next *time.Time `json:"next,omitempty"`
	// Skips：累计被跳过次数（进程生命周期内）。
	Skips int `json:"skips"`
}

// jobRecord 是一个任务的运行账本。
type jobRecord struct {
	name     string
	spec     string
	running  bool
	lastRun  time.Time
	lastEnd  time.Time
	duration time.Duration
	result   string
	skips    int
}

// tracker 记录全部任务的运行账本，按任务名索引。
//
// 为什么按名字而不是 EntryID：cron 的 JobWrapper 只拿得到 Job、拿不到 EntryID，
// 而 FuncJob 是函数类型、不可比较，没法反查。所以把「报告」这件事交给任务
// 自己的闭包（它天然知道自己的名字），wrapper 只负责串行化。
type tracker struct {
	mu     sync.Mutex
	byName map[string]*jobRecord
}

func newTracker() *tracker {
	return &tracker{byName: map[string]*jobRecord{}}
}

// put 登记一个任务（同名重注册时沿用旧账本——换频率不该抹掉运行历史）。
func (t *tracker) put(name, spec string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if rec, ok := t.byName[name]; ok {
		rec.spec = spec
		return
	}
	t.byName[name] = &jobRecord{name: name, spec: spec, result: ResultNever}
}

// remove 删除账本。
func (t *tracker) remove(name string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	delete(t.byName, name)
}

// tryBegin 尝试开始一轮执行。返回 false 表示上一轮还没跑完（本轮应跳过）。
func (t *tracker) tryBegin(name string) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	rec := t.byName[name]
	if rec == nil {
		return true // 未登记的任务：不拦，照常跑
	}
	if rec.running {
		rec.skips++
		rec.result = ResultSkipped
		return false
	}
	rec.running = true
	rec.lastRun = time.Now()
	rec.result = ResultOK
	return true
}

// finish 收尾：记结束时刻、耗时与结果。
func (t *tracker) finish(name string, err error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	rec := t.byName[name]
	if rec == nil {
		return
	}
	rec.running = false
	rec.lastEnd = time.Now()
	rec.duration = rec.lastEnd.Sub(rec.lastRun)
	if err != nil {
		rec.result = ResultError
	} else {
		rec.result = ResultOK
	}
}

// prevNextOf 取某任务的 cron 上次/下次触发时刻。
type prevNextOf func(name string) (prev, next time.Time)

// snapshot 导出全部任务状态。prevNext 由调用方提供（它持有 cron.Cron）。
func (t *tracker) snapshot(prevNext prevNextOf) []JobState {
	t.mu.Lock()
	defer t.mu.Unlock()
	out := make([]JobState, 0, len(t.byName))
	for name, rec := range t.byName {
		st := JobState{
			Name: rec.name, Spec: rec.spec, Running: rec.running,
			Duration: rec.duration, Result: rec.result, Skips: rec.skips,
		}
		if !rec.lastRun.IsZero() {
			lr := rec.lastRun
			st.LastRun = &lr
		}
		if !rec.lastEnd.IsZero() {
			le := rec.lastEnd
			st.LastEnd = &le
		}
		if prevNext != nil {
			prev, next := prevNext(name)
			// 分别判空：任务从未触发时 prev 是零值，输出 "0001-01-01" 对用户是噪音。
			if !prev.IsZero() {
				st.Prev = &prev
			}
			if !next.IsZero() {
				st.Next = &next
			}
		}
		out = append(out, st)
	}
	return out
}
