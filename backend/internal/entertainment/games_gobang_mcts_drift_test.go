// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

package entertainment

import (
	"os"
	"testing"
	"time"
)

// 漂移复现：同一局面多预算/多种子读数（手动 -run ProbeDrift）。
//
// 探针（probe），非断言测试：只打印读数不判定，且 2+4+6+8s×3 轮全跑 60s+——
// 以 Test 开头会被 go test ./... 自动执行，拖慢全量到 10 分钟级。改为环境变量
// 门控（PTPATRONUS_PROBE=1 才运行），平时 go test ./... / -short 直接跳过。
func TestProbeMCTSDrift(t *testing.T) {
	if os.Getenv("PTPATRONUS_PROBE") == "" {
		t.Skip("探针测试（无断言、60s+）：设 PTPATRONUS_PROBE=1 手动运行")
	}
	board := board505ePly26()
	for _, budget := range []time.Duration{2 * time.Second, 4 * time.Second, 6 * time.Second, 8 * time.Second} {
		for rep := 0; rep < 3; rep++ {
			res := gobangMCTS(board, 2, 1, budget, nil)
			t.Logf("budget=%v rep=%d → (%d,%d) wr=%.3f sims=%d",
				budget, rep, res.X, res.Y, res.WinRate, res.Simulations)
		}
	}
}

// 漂移定位：dump 根子 top6 的访问数/胜率/RAVE（6s 预算，一次）。探针，同上门控。
func TestProbeMCTSRootStats(t *testing.T) {
	if os.Getenv("PTPATRONUS_PROBE") == "" {
		t.Skip("探针测试（无断言、6s+）：设 PTPATRONUS_PROBE=1 手动运行")
	}
	board := board505ePly26()
	res := mctsRootStats(board, 2, 1, 6*time.Second)
	for _, s := range res {
		t.Logf("(%2d,%2d) visits=%6d q=%.3f rave=%d/%.3f avgLen=%.1f",
			s.move[0], s.move[1], s.visits, s.q, s.raveN, s.raveQ, s.avgLen)
	}
}
