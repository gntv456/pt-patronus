// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

package chain

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"

	"github.com/hxpt/ptpatronus/internal/db/models"
	"github.com/hxpt/ptpatronus/internal/site"
)

// 刷流的 H&R 保护。
//
// 背景：刷流扫删只看下载器侧指标（分享率/做种时长/上传量…），不知道站点侧的
// H&R 考核。一颗种子在下载器里「分享率已达标」不等于在站点侧考核通过——
// 考核期没结束就删种，等于直接吃一次 H&R。
//
// 做不到的事先说清：站点 H&R 列表只有种子 ID 与标题，没有 infohash，而下载器
// 里的刷流种子只有 infohash 与名称，两边对不上。靠标题模糊匹配来决定「删不删」
// 会在同名多版本、改名的种子上误判——而这里误判的代价是封号。
//
// 所以采取保守做法：开关打开后，只要该站 H&R 列表里**还有考核未结束的种子**，
// 本任务本轮就一颗都不删（规则删种与体积淘汰都停，见 RunSweep 内注释）。
// 代价是同一站点上其它已达标种子也多留一轮（H&R 每小时刷新，最多多留几小时），
// 换来的是「绝不会删掉考核中的种子」这个硬保证。

// hrSettled 是「考核已结束」的状态关键词：达标、豁免、被忽略。
var hrSettled = []string{
	"达标", "reached", "完成", "豁免", "pardon", "ignored", "ignore",
}

// hrUnreached 是「未达标」的状态关键词。必须先于 hrSettled 判断：
// 「未达标」里含有「达标」二字，直接做子串匹配会把它当成考核结束——
// 而吃了 H&R 的种子恰恰最需要继续做种，删掉等于二次违规。
var hrUnreached = []string{"未达标", "unreached", "失败", "fail", "超时", "过期"}

// bfHRUnderReview 报告 H&R 列表里是否还有考核未结束的种子，并返回其条数。
// 状态文本认不出时按「未结束」算——宁可多留一轮，也不冒险。
func bfHRUnderReview(list []site.HRTorrent) (bool, int) {
	n := 0
	for _, t := range list {
		if hrSettledStatus(t.Status) {
			continue
		}
		n++
	}
	return n > 0, n
}

// hrSettledStatus 报告状态文本是否表示考核已结束。
//
// Status 是站点原始文本，语义靠关键词匹配。否定形式必须先于「已结束」判断：
// 「未豁免」「未完成」「not ignored」都含有「已结束」的关键词，直接做子串匹配
// 会把它们当成考核结束——而这个功能误判的方向恰好是删掉考核中的种子。
// 所以不靠往黑名单里补词（补不完），而是先看有没有否定前缀。
func hrSettledStatus(status string) bool {
	st := strings.ToLower(strings.TrimSpace(status))
	if st == "" {
		return false // 空状态：无从判断，按未结束处理
	}
	if hrNegated(st) {
		return false // 否定形式：说的是「还没结束」
	}
	for _, k := range hrUnreached {
		if strings.Contains(st, k) {
			return false // 未达标/失败：考核没有好结果，仍需做种
		}
	}
	for _, k := range hrSettled {
		if strings.Contains(st, k) {
			return true
		}
	}
	return false // 认不出的状态：按未结束处理
}

// hrNegated 报告状态文本是否为否定形式。
//
// 中文：否定字（未/不/没有/非）紧挨着「已结束」关键词，如「未豁免」「不达标」。
// 英文：否定词（not/never）加空格后紧跟「已结束」关键词，如「not ignored」。
// 英文构词否定（unreached）不在这里处理——它本身就是负面状态，在 hrUnreached 里。
// 两个都要求紧挨关键词，站点名之类带「未」「不」的无关文本不会误伤。
func hrNegated(st string) bool {
	for _, k := range hrSettled {
		for _, neg := range hrNegZh {
			if strings.Contains(st, neg+k) {
				return true
			}
		}
		for _, neg := range hrNegEn {
			if strings.Contains(st, neg+k) {
				return true
			}
		}
	}
	return false
}

// 否定前缀：中文否定字、英文否定词（带尾随空格，保证是独立的词）。
var (
	hrNegZh = []string{"未", "不", "没有", "非"}
	hrNegEn = []string{"not ", "never "}
)

// hrFetchFunc 取某站点当前的 H&R 列表。抽成函数是为了可注入（测试不依赖真实站点）。
type hrFetchFunc func(
	ctx context.Context, siteID uint,
) ([]site.HRTorrent, error)

// bfHRHold 决定本轮扫删是否因 H&R 而暂停删种（规则删种与体积淘汰）。
//
// 返回 hold=true 表示本轮不按规则删。三种情况会 hold：
//   - 列表里有考核未结束的种子；
//   - 抓取失败（含未登录、站点未接线 H&R 之外的错误）——拿不到数据时按最坏情况处理；
//   - 站点定义没开 H&R：开关要求保护但这个站根本取不到 H&R，必须让用户知道，
//     而不是静默地当作「没有考核中的种子」继续删。
func (c *BrushFlowChain) bfHRHold(
	ctx context.Context, task *models.BrushFlowTask,
) (bool, string) {
	if !task.ProtectHR {
		return false, ""
	}
	if c.hrList == nil {
		return true, "H&R 保护已开启，但站点能力未装配，本轮不删种"
	}
	list, err := c.hrList(ctx, task.SiteID)
	if err != nil {
		return true, fmt.Sprintf("H&R 保护：读取考核列表失败（%v），本轮不删种", err)
	}
	under, n := bfHRUnderReview(list)
	if under {
		return true, fmt.Sprintf("H&R 保护：站点还有 %d 颗种子在考核中，本轮不删种", n)
	}
	return false, ""
}

// noteHRHold 把「本轮因 H&R 没删」写进日志（不写任务错误字段：这是保护生效，
// 不是故障；但每轮都记 info 会刷屏，所以用 debug）。
func noteHRHold(taskID uint, reason string) {
	slog.Debug("brushflow sweep held by HR protection",
		"task", taskID, "reason", reason)
}

// bfStripDeleteRules 把任务的删除阈值清零：之后规则判删与体积淘汰都不会命中。
// 只改内存里的副本，不落库——任务配置原样保留，下一轮重新判断。
func bfStripDeleteRules(task *models.BrushFlowTask) {
	task.DeleteRatio = 0
	task.DeleteSeedHours = 0
	task.DeleteUploadMB = 0
	task.DeleteMinUPRateKB = 0
	task.DeleteInactiveHours = 0
	task.DeleteRuleExpr = ""
	task.MaxTotalSizeGB = 0
	task.DeleteMaxSwarmSeeders = 0
	task.DeleteMinSwarmLeechers = 0
}

// SetHRFetcher 注入 H&R 列表取数函数（刷流 H&R 保护用）。传 nil 关闭取数。
func (c *BrushFlowChain) SetHRFetcher(f hrFetchFunc) { c.hrList = f }

// hrFromSiteChain 生产装配的默认取数：走站点链抓 H&R 列表。
//
// 站点定义没开 hr 时，SiteChain.HR 会静默返回空列表——那会被上层当成「没有考核中
// 的种子」而继续删。所以这里先查 HRWired，没接线就报错，让上层按最坏情况处理。
func (c *BrushFlowChain) hrFromSiteChain(
	ctx context.Context, siteID uint,
) ([]site.HRTorrent, error) {
	st, err := c.siteOp.Get(siteID)
	if err != nil {
		return nil, err
	}
	if !c.siteCh.HRWired(st) {
		return nil, errHRNotWired
	}
	return c.siteCh.HR(ctx, st)
}

// errHRNotWired 站点定义未启用 hr，取不到考核列表。
var errHRNotWired = errors.New("该站点定义未启用 hr")

// UseSiteChainHR 让 H&R 保护走站点链取数（生产装配时调用）。
func (c *BrushFlowChain) UseSiteChainHR() { c.hrList = c.hrFromSiteChain }
