// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

package v1

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/hxpt/ptpatronus/internal/scheduler"
)

// JobsHandler 定时任务运行状态（只读）。
//
// 与 ScheduleHandler（改两个任务的 cron 频率）是两件事：这里回答的是
// 「全部任务里哪一个没在跑、为什么没跑」——此前这个答案只存在于日志里。
type JobsHandler struct {
	sched *scheduler.Scheduler
}

// NewJobsHandler 构造。sched 为 nil（safe-mode 未起调度）时清单为空。
func NewJobsHandler(sched *scheduler.Scheduler) *JobsHandler {
	return &JobsHandler{sched: sched}
}

// jobRow 是单条任务状态，字段名对齐前端 JobState。
type jobRow struct {
	Name     string  `json:"name"`
	Spec     string  `json:"spec"`
	Running  bool    `json:"running"`
	LastRun  string  `json:"last_run,omitempty"`
	LastEnd  string  `json:"last_end,omitempty"`
	Duration float64 `json:"duration_ms"`
	Result   string  `json:"result"`
	Prev     string  `json:"prev,omitempty"`
	Next     string  `json:"next,omitempty"`
	Skips    int     `json:"skips"`
	// Attention 需要用户注意的原因（空=正常）。把几类「看着在跑其实没跑」的
	// 情况直接说成一句话，界面前端不必各自推导。
	Attention string `json:"attention,omitempty"`
}

// List 返回全部定时任务状态。GET /schedule/jobs
func (h *JobsHandler) List(c *gin.Context) {
	if h.sched == nil {
		c.JSON(http.StatusOK, gin.H{"jobs": []jobRow{}, "scheduler_running": false})
		return
	}
	states := h.sched.Jobs()
	out := make([]jobRow, 0, len(states))
	for _, st := range states {
		out = append(out, toJobRow(st))
	}
	c.JSON(http.StatusOK, gin.H{
		"jobs":              out,
		"scheduler_running": true,
		"server_time":       time.Now().Format(time.RFC3339),
	})
}

// fmtTime 统一时间格式（RFC3339，前端按本地时区展示）。
func fmtTime(t *time.Time) string {
	if t == nil || t.IsZero() {
		return ""
	}
	return t.Format(time.RFC3339)
}

// toJobRow 把调度器状态转成接口行，并推导「需要注意」的原因。
func toJobRow(st scheduler.JobState) jobRow {
	return jobRow{
		Name:      st.Name,
		Spec:      st.Spec,
		Running:   st.Running,
		LastRun:   fmtTime(st.LastRun),
		LastEnd:   fmtTime(st.LastEnd),
		Duration:  float64(st.Duration) / float64(time.Millisecond),
		Result:    st.Result,
		Prev:      fmtTime(st.Prev),
		Next:      fmtTime(st.Next),
		Skips:     st.Skips,
		Attention: attentionOf(st),
	}
}

// attentionOf 给出需要用户注意的原因。
//
// 判据来源：
//   - error：上次 panic，任务本身没有别的失败渠道；
//   - 累计跳过 ≥3 且仍在跑：这个任务经常跑不完（耗时超过触发周期），
//     每被跳过一次就少执行一轮；
//   - 已触发过却算不出下次执行：cron 条目异常（理论上不该发生，发生了要说）。
func attentionOf(st scheduler.JobState) string {
	switch {
	case st.Result == scheduler.ResultError:
		return "上次执行出错（panic），本轮未正常完成"
	case st.Skips >= 3 && st.Running:
		return "执行时间已超过触发周期，近期多次被跳过"
	case st.Next == nil && st.Result != scheduler.ResultNever:
		return "算不出下次执行时间，请检查该任务的 cron 表达式"
	default:
		return ""
	}
}
