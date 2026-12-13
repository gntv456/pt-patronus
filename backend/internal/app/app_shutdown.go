// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

package app

import (
	"context"
	"log/slog"
	"time"
)

// Shutdown 依序停掉各后台循环再关 HTTP 服务。
// 拆出 app_runtime.go 是为守住单文件 400 行门禁（该文件已登记在 baseline 且无余量）。
//
// 顺序有讲究：
//  1. 先停各采集/循环 goroutine 与调度器——之后不再有新的通知入队；
//  2. 等通知外发收尾——「入队即投」的 goroutine 若还在跑，让它把这条告警发完；
//     否则进程一退它就被硬杀，掉线告警已落队列却要等下次启动的 cron 才补发；
//  3. 最后关 HTTP（排空在途请求）。
func (a *App) Shutdown(ctx context.Context) error {
	if a.monCancel != nil {
		a.monCancel()
	}
	if a.dirwatchCancel != nil {
		a.dirwatchCancel()
	}
	if a.tgbotCancel != nil {
		a.tgbotCancel()
	}
	if a.sched != nil {
		// 二轮 P2-4：等待在途 job 收尾（上限 10s）——此前直接丢弃 Stop() 返回的
		// ctx，滚动发布窗口内旧进程 job（如 brushflow 选种）与新进程并发写同一
		// 下载器，SkipIfStillRunning 管不到跨进程。
		select {
		case <-a.sched.Stop().Done():
		case <-time.After(10 * time.Second):
			slog.Warn("scheduler stop timeout, " +
				"in-flight jobs may overlap with next process")
		}
	}
	if a.pluginMgr != nil {
		a.pluginMgr.Stop()
	}
	// 云任务执行器停机（P2 修复：stop channel 此前永不关闭，执行器 goroutine 泄漏，
	// 且在途 upload 用 2h Background ctx 拖到 http.Shutdown 超时强杀、任务卡 running）。
	if a.cloudCh != nil {
		a.cloudCh.StopCloudTaskExecutor()
	}
	// WS 广播器停机（四轮 P1 修复）：Run 内 close(hookQ)+wg.Wait() 会等在途下载
	// 完成钩子（媒体整理硬链/NFO）收尾后再退，此前 ctx 永不取消导致进程退出时硬杀。
	if a.wsBCStop != nil {
		a.wsBCStop()
	}
	// 整理链直传云上传兜底路径等待（四轮 P2 修复：fire-and-forget 上传/删本地被硬杀）。
	if a.transferCh != nil {
		a.transferCh.WaitCloudUploads(ctx)
	}
	// 通知外发收尾：调度器已停，不会再有新的 Flush；这里只等「入队即投」的在途
	// goroutine 把手上的告警发完。
	if a.noticeStop != nil {
		a.noticeStop()
	}
	return a.http.Shutdown(ctx)
}
