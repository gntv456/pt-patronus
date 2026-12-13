// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

package chain

import (
	"sort"

	"github.com/hxpt/ptpatronus/internal/db/models"
	"github.com/hxpt/ptpatronus/internal/site"
)

// 刷流选种的促销优先（任务级开关，默认关）。
//
// 默认排序只看做种人数升序——做种人越少，每个做种者分到的上传越多。这对刷流是对的，
// 但忽略了刷流的另一半：促销。免费种不消耗下载量，2X 种上传翻倍；一颗做种人数相同
// 的免费种和原价种，刷流价值可以差出一个数量级。
//
// 开关打开后按两级排序：先比促销档位，同档位内仍按做种人数升序。
//
//	档位（从优到劣）：2X免费 > 免费 > 2X折扣 > 2X > 折扣 > 无促销
//
// 用离散档位而不是「上传因子 ÷ 下载因子」这种连续比值：免费种会让比值发散，
// 而且用户在界面上能直接看懂「为什么这颗排在前面」。

// promoRank 促销档位，数值越小越优先。
var promoRank = map[site.PromoType]int{
	site.Promo2xFree:     0,
	site.PromoFree:       1,
	site.Promo2xDiscount: 2,
	site.Promo2x:         3,
	site.PromoDiscount:   4,
	site.PromoNone:       5,
}

// bfPromoRank 返回种子的促销档位（认不出的类型按「无促销」处理）。
func bfPromoRank(t site.Torrent) int {
	if r, ok := promoRank[site.PromoTypeOf(t)]; ok {
		return r
	}
	return promoRank[site.PromoNone]
}

// bfSortByPromoThenSeeders 按促销档位升序、同档位内做种人数升序排序（稳定）。
// 返回新切片，不改入参顺序。
func bfSortByPromoThenSeeders(in []site.Torrent) []site.Torrent {
	out := make([]site.Torrent, len(in))
	copy(out, in)
	sort.SliceStable(out, func(i, j int) bool {
		ri, rj := bfPromoRank(out[i]), bfPromoRank(out[j])
		if ri != rj {
			return ri < rj
		}
		return out[i].Seeders < out[j].Seeders
	})
	return out
}

// bfSeedersAsc 按做种人数升序排序（稳定）。返回新切片，不改入参顺序。
// 与既有的 filterAndSort 内联排序同一规则，抽出来只为两条路径共用一个实现。
func bfSeedersAsc(in []site.Torrent) []site.Torrent {
	out := make([]site.Torrent, len(in))
	copy(out, in)
	bySeeders := func(i, j int) bool { return out[i].Seeders < out[j].Seeders }
	sort.SliceStable(out, bySeeders)
	return out
}

// bfSortForTask 按任务配置选择排序：开了促销优先就两级排序，否则沿用做种人数升序。
func bfSortForTask(
	in []site.Torrent, task *models.BrushFlowTask,
) []site.Torrent {
	if task.PreferPromo {
		return bfSortByPromoThenSeeders(in)
	}
	return bfSeedersAsc(in)
}
