// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

package chain

import "testing"

const (
	gib = int64(1) << 30
	mib = int64(1) << 20
)

// TestBfDiskAdmit 加种的磁盘闸门。
//
// 回归：此前加种只受「种子数上限」约束，任务配 200 个、站点全是免费大包、盘只剩
// 10G 时会一路加到写满。
func TestBfDiskAdmit(t *testing.T) {
	cases := []struct {
		name       string
		free, size int64
		want       bool
	}{
		{"未知余量（协议不报）一律放行", 0, 500 * gib, true},
		{"读失败（负值）同样放行", -1, 500 * gib, true},
		{"盘还很大", 500 * gib, 4 * gib, true},
		{"加完刚好剩 2GiB 余量", 6 * gib, 4 * gib, true},
		{"加完不足 2GiB 余量：拒", 6*gib - 1, 4 * gib, false},
		{"种子比剩余空间还大：拒", 3 * gib, 20 * gib, false},
		{"体积未知（0）：只要还有余量就放行", 3 * gib, 0, true},
		{"体积未知且余量已见底：拒", 1 * gib, 0, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := bfDiskAdmit(tc.free, tc.size); got != tc.want {
				t.Errorf("bfDiskAdmit(free=%d, size=%d) = %v, want %v",
					tc.free, tc.size, got, tc.want)
			}
		})
	}
}

// TestBfDiskReserve 大包按比例留余量，小包至少留 2GiB。
func TestBfDiskReserve(t *testing.T) {
	if got := bfDiskReserve(4 * gib); got != bfDiskReserveBytes {
		t.Errorf("小包应留固定余量 %d, got %d", int64(bfDiskReserveBytes), got)
	}
	// 100GiB 的原盘：10% = 10GiB > 2GiB。
	if got := bfDiskReserve(100 * gib); got != 10*gib {
		t.Errorf("100GiB 大包应留 10GiB, got %d", got)
	}
	// 余量随体积单调不减。
	if bfDiskReserve(30*gib) > bfDiskReserve(31*gib) {
		t.Error("余量不应随体积增大而变小")
	}
}

// TestBfDiskAdmitMonotonic 余量越多越不会拒绝：闸门不能出现「盘更满反而放行」。
// 序列从 1 字节起——0 是「未知 → 放行」的特殊值，不在单调区间内。
func TestBfDiskAdmitMonotonic(t *testing.T) {
	const size = 5 * gib
	admitted := false
	prev := int64(1)
	for free := int64(1); free <= 20*gib; free += 100 * mib {
		ok := bfDiskAdmit(free, size)
		if admitted && !ok {
			t.Fatalf("free=%d 放行了，但 free=%d 更宽裕却拒绝", prev, free)
		}
		admitted = admitted || ok
		prev = free
	}
}
