// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

package v1

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/hxpt/ptpatronus/internal/scheduler"
)

func callJobs(t *testing.T, h *JobsHandler) (int, map[string]any) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/schedule/jobs", h.List)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/schedule/jobs", nil))
	var out map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	return rec.Code, out
}

// TestJobsListNilScheduler safe-mode 下不起调度：返回空清单并明说调度器没在跑，
// 而不是 500 或一个看起来正常的空数组（「没有任务」和「调度器没开」是两回事）。
func TestJobsListNilScheduler(t *testing.T) {
	code, body := callJobs(t, NewJobsHandler(nil))
	if code != http.StatusOK {
		t.Fatalf("status=%d body=%v", code, body)
	}
	if body["scheduler_running"] != false {
		t.Errorf("未起调度时应明示 scheduler_running=false，got %v", body["scheduler_running"])
	}
	if jobs, ok := body["jobs"].([]any); !ok || len(jobs) != 0 {
		t.Errorf("jobs 应为空数组（非 null），got %v", body["jobs"])
	}
}

// TestJobsListWithRealScheduler 真调度器：注册两个任务，清单含名称、表达式与状态，
// 并按名称排序（界面稳定，不随 map 遍历顺序跳动）。
func TestJobsListWithRealScheduler(t *testing.T) {
	s := scheduler.New()
	if err := s.AddFunc("zeta-job", "@hourly", func() {}); err != nil {
		t.Fatal(err)
	}
	if err := s.AddFunc("alpha-job", "*/5 * * * *", func() {}); err != nil {
		t.Fatal(err)
	}
	code, body := callJobs(t, NewJobsHandler(s))
	if code != http.StatusOK {
		t.Fatalf("status=%d body=%v", code, body)
	}
	if body["scheduler_running"] != true {
		t.Errorf("调度器存在时应报 running=true，got %v", body["scheduler_running"])
	}
	jobs, _ := body["jobs"].([]any)
	if len(jobs) != 2 {
		t.Fatalf("应有 2 个任务，got %d", len(jobs))
	}
	first, _ := jobs[0].(map[string]any)
	second, _ := jobs[1].(map[string]any)
	if first["name"] != "alpha-job" || second["name"] != "zeta-job" {
		t.Errorf("清单应按名称排序，got %v / %v", first["name"], second["name"])
	}
	if first["spec"] != "*/5 * * * *" {
		t.Errorf("应带回表达式，got %v", first["spec"])
	}
	if first["result"] != scheduler.ResultNever {
		t.Errorf("未触发应为 never，got %v", first["result"])
	}
	// 未启动：没有下次执行时刻，且不该被误判成「算不出下次执行」的异常。
	if _, has := first["next"]; has {
		t.Errorf("调度器未启动时不应有 next，got %v", first["next"])
	}
	if att, _ := first["attention"].(string); att != "" {
		t.Errorf("从未触发的任务不应报异常，got %q", att)
	}
}

// TestAttentionOf 「需要注意」的判据：三类异常各说一句话，正常与「从未触发」不出声。
func TestAttentionOf(t *testing.T) {
	past := time.Now().Add(-time.Hour)
	future := time.Now().Add(time.Hour)
	cases := []struct {
		name string
		st   scheduler.JobState
		want string
	}{
		{"正常", scheduler.JobState{Result: scheduler.ResultOK, Next: &future}, ""},
		{"从未触发", scheduler.JobState{Result: scheduler.ResultNever}, ""},
		{"单次跳过", scheduler.JobState{Result: scheduler.ResultSkipped,
			Running: true, Skips: 1, Next: &future}, ""},
		{"panic", scheduler.JobState{Result: scheduler.ResultError,
			LastRun: &past, Next: &future}, "上次执行出错（panic）"},
		{"频繁跳过", scheduler.JobState{Result: scheduler.ResultSkipped,
			Running: true, Skips: 3, Next: &future}, "执行时间已超过触发周期"},
		{"算不出下次", scheduler.JobState{Result: scheduler.ResultOK, LastRun: &past},
			"算不出下次执行时间"},
	}
	for _, tc := range cases {
		got := attentionOf(tc.st)
		if tc.want == "" {
			if got != "" {
				t.Errorf("%s: 不应报异常，got %q", tc.name, got)
			}
			continue
		}
		if got == "" || !strings.Contains(got, tc.want) {
			t.Errorf("%s: got %q, want 含 %q", tc.name, got, tc.want)
		}
	}
}
