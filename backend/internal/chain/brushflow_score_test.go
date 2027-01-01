// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

package chain

import (
	"context"
	"testing"

	"github.com/hxpt/ptpatronus/internal/db/models"
	"github.com/hxpt/ptpatronus/internal/site"
)

// promo 造一颗带促销因子的种子。dvf=下载因子（0=免费）、uvf=上传因子（2=双倍）。
//
// 免费必须同时带 Free=true：因子 0 无法区分「免费」与「没填」，所以站点适配器
// 识别到免费时两者都设（见 site.PromoTypeOf 的归一约定与各 schema 的填法）。
func promo(name string, seeders int, dvf, uvf float64) site.Torrent {
	return site.Torrent{Title: name, Seeders: seeders, Free: dvf == 0,
		DownloadVolumeFactor: dvf, UploadVolumeFactor: uvf}
}

func names(ts []site.Torrent) []string {
	out := make([]string, len(ts))
	for i, t := range ts {
		out[i] = t.Title
	}
	return out
}

func join(ss []string) string {
	s := ""
	for i, x := range ss {
		if i > 0 {
			s += ","
		}
		s += x
	}
	return s
}

// 开关关闭（默认）：只按做种人数升序，促销完全不参与——与既有行为一致。
func TestBFSortForTask_DefaultIgnoresPromo(t *testing.T) {
	in := []site.Torrent{
		promo("free-many", 50, 0, 1),
		promo("normal-few", 2, 1, 1),
	}
	got := names(bfSortForTask(in, &models.BrushFlowTask{}))
	if join(got) != "normal-few,free-many" {
		t.Errorf("默认应只按做种人数升序, got %v", got)
	}
}

// 开关打开：促销档位优先，做种人数更多但免费的排在前。
func TestBFSortForTask_PreferPromoPutsFreeFirst(t *testing.T) {
	in := []site.Torrent{
		promo("normal-few", 2, 1, 1),
		promo("free-many", 50, 0, 1),
	}
	task := &models.BrushFlowTask{PreferPromo: true}
	got := names(bfSortForTask(in, task))
	if join(got) != "free-many,normal-few" {
		t.Errorf("促销优先时免费应排前, got %v", got)
	}
}

// 档位顺序：2X免费 > 免费 > 2X折扣 > 2X > 折扣 > 无。同做种人数下按档位排。
func TestBFSortForTask_PromoRankOrder(t *testing.T) {
	in := []site.Torrent{
		promo("none", 5, 1, 1),
		promo("discount", 5, 0.5, 1),
		promo("2x", 5, 1, 2),
		promo("2xdiscount", 5, 0.5, 2),
		promo("free", 5, 0, 1),
		promo("2xfree", 5, 0, 2),
	}
	task := &models.BrushFlowTask{PreferPromo: true}
	want := "2xfree,free,2xdiscount,2x,discount,none"
	if got := join(names(bfSortForTask(in, task))); got != want {
		t.Errorf("档位顺序:\n got %v\nwant %s", names(bfSortForTask(in, task)), want)
	}
}

// 同档位内仍按做种人数升序（促销优先没有取代做种人数，只是排在它前面）。
func TestBFSortForTask_SamePromoKeepsSeedersOrder(t *testing.T) {
	in := []site.Torrent{
		promo("free-30", 30, 0, 1),
		promo("free-10", 10, 0, 1),
		promo("free-20", 20, 0, 1),
	}
	task := &models.BrushFlowTask{PreferPromo: true}
	want := "free-10,free-20,free-30"
	if got := join(names(bfSortForTask(in, task))); got != want {
		t.Errorf("同档位应按做种人数升序, got %v want %s", got, want)
	}
}

// Free=true 但因子为 0 的旧数据：按免费处理（与 site.PromoTypeOf 的归一口径一致）。
func TestBFSortForTask_FreeFlagWithoutFactor(t *testing.T) {
	in := []site.Torrent{
		{Title: "legacy-free", Seeders: 99, Free: true},
		promo("normal", 1, 1, 1),
	}
	task := &models.BrushFlowTask{PreferPromo: true}
	got := names(bfSortForTask(in, task))
	if got[0] != "legacy-free" {
		t.Errorf("Free 标记应按免费处理, got %v", got)
	}
}

// 不改入参顺序（调用方可能还持有原切片）。
func TestBFSortForTask_DoesNotMutateInput(t *testing.T) {
	in := []site.Torrent{promo("b", 2, 1, 1), promo("a", 1, 0, 1)}
	_ = bfSortForTask(in, &models.BrushFlowTask{PreferPromo: true})
	if in[0].Title != "b" || in[1].Title != "a" {
		t.Errorf("不应改入参顺序, got %v", names(in))
	}
}

// 走真实的 filterAndSort（选种实际调用的函数）：开关经任务配置生效，而不是只有纯函数生效。
// 两条路径（硬过滤 / 规则引擎）都走一遍；未装配规则引擎时走硬过滤。
func TestFilterAndSort_RespectPreferPromo(t *testing.T) {
	c := &BrushFlowChain{}
	in := []site.Torrent{
		promo("normal-few", 2, 1, 1),
		promo("free-many", 50, 0, 1),
	}
	in[0].DownloadURL, in[1].DownloadURL = "u1", "u2"

	ctx := context.Background()
	unranked, err := c.filterAndSort(ctx, in, &models.BrushFlowTask{})
	if err != nil {
		t.Fatal(err)
	}
	off := names(unranked)
	if join(off) != "normal-few,free-many" {
		t.Errorf("开关关闭: got %v", off)
	}
	on := &models.BrushFlowTask{PreferPromo: true}
	ranked, err := c.filterAndSort(ctx, in, on)
	if err != nil {
		t.Fatal(err)
	}
	got := names(ranked)
	if join(got) != "free-many,normal-few" {
		t.Errorf("开关打开: got %v", got)
	}
}
