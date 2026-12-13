// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

package chain

import (
	"context"
)

// 刷流的磁盘保护。
//
// 此前加种只有「种子数上限」一道闸：任务配 200 个种子、站点上全是免费大包、盘只剩 10G
// 时会一路加到写满。downloader.GlobalStats.FreeSpace 一直存在却无人使用。
//
// qB（free_space_on_disk）与 TR（download-dir-free-space）的协议报剩余空间；
// Aria2 等报 0。所以 0 的含义是「未知」而不是「满了」——必须当未知放行，否则这些
// 下载器的刷流会被整个拦死。

const (
	// bfDiskReserveBytes 余量：加完这个种子后至少还剩这么多，给下载中的其它任务、
	// 日志、数据库留地方。2GiB 是经验值，对家用 NAS 的盘而言足够吸收并发写入。
	bfDiskReserveBytes = int64(2) << 30
	// bfDiskReserveRatio 种子体积超过余量时按比例留：大包（几十 GB 的原盘）
	// 落地过程中会有临时文件与校验开销，固定 2GiB 不够。
	bfDiskReserveRatio = 0.1
)

// bfDiskAdmit 报告剩余 free 字节时，还能否再放一个 size 字节的种子。
// free <= 0 视为未知，一律放行。
func bfDiskAdmit(free, size int64) bool {
	if free <= 0 {
		return true
	}
	return free-size >= bfDiskReserve(size)
}

// bfDiskReserve 加完一个 size 的种子后应保留的字节数。
func bfDiskReserve(size int64) int64 {
	r := int64(float64(size) * bfDiskReserveRatio)
	if r < bfDiskReserveBytes {
		return bfDiskReserveBytes
	}
	return r
}

// bfFreeSpace 取下载器默认保存路径的剩余空间。
// 读不到（下载器连不上、协议不支持）返回 0 = 未知；调用方按未知放行。
// 这里不把读取失败升级成拒绝加种：刚才能 List 成功说明下载器在线，
// 单纯拿不到容量不该让刷流停摆。
func (c *BrushFlowChain) bfFreeSpace(ctx context.Context, dlID uint) int64 {
	st, err := c.dlCh.Stats(ctx, dlID)
	if err != nil || st == nil || st.FreeSpace <= 0 {
		return 0
	}
	return st.FreeSpace
}
