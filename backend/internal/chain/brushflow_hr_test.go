// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

package chain

// 刷流 H&R 保护：站点还有考核未结束的种子时，本轮一颗都不删。
// 误删考核中的种子 = 吃 H&R = 封号风险，所以这里所有不确定的情况都按「不删」处理。

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/hxpt/ptpatronus/internal/db/models"
	"github.com/hxpt/ptpatronus/internal/db/oper"
	"github.com/hxpt/ptpatronus/internal/site"
)

// TestBFHRUnderReview 状态判定：只有明确「达标/豁免」才算考核结束。
func TestBFHRUnderReview(t *testing.T) {
	cases := []struct {
		name   string
		list   []site.HRTorrent
		hold   bool
		review int
	}{
		{"空列表=没有考核中的种子", nil, false, 0},
		{"监控中=考核未结束", []site.HRTorrent{{Status: "监控中"}}, true, 1},
		// 回归：「未达标」含「达标」二字，曾被误判为考核结束（会删掉最该保的种子）。
		{"未达标=仍需做种", []site.HRTorrent{{Status: "未达标"}}, true, 1},
		// 回归：否定形式含「已结束」关键词，子串匹配会当成考核结束。误判方向是
		// 删掉考核中的种子，所以「未豁免」「未完成」「not ignored」都必须算未结束。
		{"未豁免=仍需做种", []site.HRTorrent{{Status: "未豁免"}}, true, 1},
		{"未完成=仍需做种", []site.HRTorrent{{Status: "未完成"}}, true, 1},
		{"不达标=仍需做种", []site.HRTorrent{{Status: "不达标"}}, true, 1},
		{"没有豁免=仍需做种", []site.HRTorrent{{Status: "没有豁免"}}, true, 1},
		{"not ignored=仍需做种", []site.HRTorrent{{Status: "not ignored"}}, true, 1},
		{"never reached=仍需做种", []site.HRTorrent{{Status: "never reached"}}, true, 1},
		// 否定字不紧挨关键词时不误伤（「未」是无关字符）。
		{"未来版 已达标=可以删", []site.HRTorrent{{Status: "未来版 已达标"}}, false, 0},
		{"Unreached=仍需做种", []site.HRTorrent{{Status: "Unreached"}}, true, 1},
		{"失败=仍需做种", []site.HRTorrent{{Status: "失败"}}, true, 1},
		{"认不出的状态=按未结束算", []site.HRTorrent{{Status: "1"}}, true, 1},
		{"达标=可以删", []site.HRTorrent{{Status: "已达标"}}, false, 0},
		{"豁免=可以删", []site.HRTorrent{{Status: "豁免"}}, false, 0},
		{"英文状态", []site.HRTorrent{{Status: "Reached"}}, false, 0},
		{"空状态=认不出，按未结束算", []site.HRTorrent{{Status: ""}}, true, 1},
		{"混合：只数未结束的", []site.HRTorrent{
			{Status: "已达标"}, {Status: "监控中"}, {Status: "豁免"},
		}, true, 1},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			hold, n := bfHRUnderReview(c.list)
			if hold != c.hold || n != c.review {
				t.Errorf("got hold=%v n=%d, want hold=%v n=%d", hold, n, c.hold, c.review)
			}
		})
	}
}

// hrDoomedList 一颗必被「做种 1 小时即删」规则命中的刷流种子。
func hrDoomedList() map[string]map[string]any {
	return map[string]map[string]any{
		"bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb": {
			"name": "old", "size": 1e6, "state": "stalledUP", "ratio": 5,
			"tags": "brushflow:1", "added_on": time.Now().Add(-100 * time.Hour).Unix(),
			// 完成时间设到 100 小时前 → 命中 DeleteSeedHours=1
			"completion_on": float64(time.Now().Add(-100 * time.Hour).Unix()),
		},
	}
}

// deletedCount 读取假 qB 收到的删种条数（加锁拷贝）。
func deletedCount(rec *sweepRecorder) int {
	rec.mu.Lock()
	defer rec.mu.Unlock()
	return len(rec.deleted)
}

// TestRunSweepHRProtectHolds 开关开启且有考核中的种子：本轮不删。
func TestRunSweepHRProtectHolds(t *testing.T) {
	svc, id, rec := newBrushSweepHarness(t, hrDoomedList(), 0)
	setTaskForHR(t, svc, id, true)
	svc.SetHRFetcher(func(context.Context, uint) ([]site.HRTorrent, error) {
		return []site.HRTorrent{{Status: "监控中"}}, nil
	})
	if err := svc.RunSweep(context.Background(), id); err != nil {
		t.Fatal(err)
	}
	if n := deletedCount(rec); n != 0 {
		t.Errorf("有考核中的种子时不应删种，删了 %d 颗", n)
	}
}

// TestRunSweepHRProtectOffByDefault 开关关闭（默认）：行为与之前完全一致。
func TestRunSweepHRProtectOffByDefault(t *testing.T) {
	svc, id, rec := newBrushSweepHarness(t, hrDoomedList(), 0)
	setTaskForHR(t, svc, id, false)
	svc.SetHRFetcher(func(context.Context, uint) ([]site.HRTorrent, error) {
		return []site.HRTorrent{{Status: "监控中"}}, nil
	})
	if err := svc.RunSweep(context.Background(), id); err != nil {
		t.Fatal(err)
	}
	if n := deletedCount(rec); n != 1 {
		t.Errorf("开关关闭时照常删种，应删 1 颗，got %d", n)
	}
}

// TestRunSweepHRProtectAllSettled 考核全部结束：照常删。
func TestRunSweepHRProtectAllSettled(t *testing.T) {
	svc, id, rec := newBrushSweepHarness(t, hrDoomedList(), 0)
	setTaskForHR(t, svc, id, true)
	svc.SetHRFetcher(func(context.Context, uint) ([]site.HRTorrent, error) {
		return []site.HRTorrent{{Status: "已达标"}, {Status: "豁免"}}, nil
	})
	if err := svc.RunSweep(context.Background(), id); err != nil {
		t.Fatal(err)
	}
	if n := deletedCount(rec); n != 1 {
		t.Errorf("考核已结束应照常删 1 颗，got %d", n)
	}
}

// TestRunSweepHRProtectFetchFails 抓取失败：拿不到数据时不删（fail-safe）。
func TestRunSweepHRProtectFetchFails(t *testing.T) {
	svc, id, rec := newBrushSweepHarness(t, hrDoomedList(), 0)
	setTaskForHR(t, svc, id, true)
	svc.SetHRFetcher(func(context.Context, uint) ([]site.HRTorrent, error) {
		return nil, errors.New("site down")
	})
	if err := svc.RunSweep(context.Background(), id); err != nil {
		t.Fatal(err)
	}
	if n := deletedCount(rec); n != 0 {
		t.Errorf("抓取失败时不应删种，删了 %d 颗", n)
	}
}

// TestRunSweepHRProtectNoFetcher 开关开启但没装配取数：不删（不能静默当作没有 H&R）。
func TestRunSweepHRProtectNoFetcher(t *testing.T) {
	svc, id, rec := newBrushSweepHarness(t, hrDoomedList(), 0)
	setTaskForHR(t, svc, id, true)
	if err := svc.RunSweep(context.Background(), id); err != nil {
		t.Fatal(err)
	}
	if n := deletedCount(rec); n != 0 {
		t.Errorf("未装配取数时不应删种，删了 %d 颗", n)
	}
}

// TestRunSweepHRProtectBlocksSizeEvict 保护生效时体积淘汰也停（它同样会删种）。
func TestRunSweepHRProtectBlocksSizeEvict(t *testing.T) {
	svc, id, rec := newBrushSweepHarness(t, hrDoomedList(), 1) // 上限 1GB
	setTaskForHR(t, svc, id, true)
	svc.SetHRFetcher(func(context.Context, uint) ([]site.HRTorrent, error) {
		return []site.HRTorrent{{Status: "监控中"}}, nil
	})
	if err := svc.RunSweep(context.Background(), id); err != nil {
		t.Fatal(err)
	}
	if n := deletedCount(rec); n != 0 {
		t.Errorf("保护生效时体积淘汰也应暂停，删了 %d 颗", n)
	}
}

// setTaskForHR 设置任务的 H&R 保护开关与「做种 1 小时即删」规则。
func setTaskForHR(t *testing.T, svc *BrushFlowChain, id uint, protect bool) {
	t.Helper()
	task, err := svc.GetTask(id)
	if err != nil {
		t.Fatal(err)
	}
	task.ProtectHR = protect
	task.DeleteSeedHours = 1
	if err := svc.UpdateTask(task); err != nil {
		t.Fatal(err)
	}
}

// TestRunSweepHRProtectDefaultPathNotWired 默认取数路径（站点链）：站点定义没启用 hr
// 时必须 hold。SiteChain.HR 对没接线的站点会静默返回空列表，若不挡住就会被当成
// 「没有考核中的种子」而照常删——这是生产上最容易踩到的分支。
func TestRunSweepHRProtectDefaultPathNotWired(t *testing.T) {
	svc, id, rec := newBrushSweepHarness(t, hrDoomedList(), 0)
	attachHRSite(t, svc, id)
	svc.UseSiteChainHR()
	if err := svc.RunSweep(context.Background(), id); err != nil {
		t.Fatal(err)
	}
	if n := deletedCount(rec); n != 0 {
		t.Errorf("站点未启用 hr 时不应删种，删了 %d 颗", n)
	}
	task, _ := svc.GetTask(id)
	if !task.ProtectHR {
		t.Fatal("前提：保护开关应已打开")
	}
}

// TestBFHRHoldDisabledSwitch 开关关闭时直接放行，不触碰任何取数（即便取数会 panic）。
func TestBFHRHoldDisabledSwitch(t *testing.T) {
	svc, id, _ := newBrushSweepHarness(t, hrDoomedList(), 0)
	setTaskForHR(t, svc, id, false)
	svc.SetHRFetcher(func(context.Context, uint) ([]site.HRTorrent, error) {
		panic("开关关闭时不应调用取数")
	})
	hold, _ := svc.bfHRHold(context.Background(), &models.BrushFlowTask{})
	if hold {
		t.Error("开关关闭时不应 hold")
	}
}

// attachHRSite 给任务挂一个站点并打开 H&R 保护。站点不带定义（等价于
// 站点定义里没写 hr.enabled），站点规则仍是「做种 1 小时即删」。
func attachHRSite(t *testing.T, svc *BrushFlowChain, id uint) {
	t.Helper()
	st, err := svc.siteOp.Create(oper.SiteInput{Name: "hr-site", BaseURL: "https://hr.example"})
	if err != nil {
		t.Fatal(err)
	}
	task, err := svc.GetTask(id)
	if err != nil {
		t.Fatal(err)
	}
	task.SiteID, task.ProtectHR, task.DeleteSeedHours = st.ID, true, 1
	if err := svc.UpdateTask(task); err != nil {
		t.Fatal(err)
	}
}
