// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

// Package notice 实现全局通知中心：聚合 13 类业务事件为站内通知。
// NoticeService 统一入口：去重 → 持久化 → WS 实时推送 → 外发渠道（bark/tg/webhook）。
package notice

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/hxpt/ptpatronus/internal/db/models"
	"github.com/hxpt/ptpatronus/internal/notification"
)

// Store 抽象 oper.NoticeOper 的方法（避免 notice→oper 循环：oper→monitor→notice）。
// oper.NoticeOper 隐式实现本接口。
type Store interface {
	Create(n *models.Notice) error
	List(unread bool, limit int) ([]models.Notice, error)
	Count(unread bool) (int64, error)
	MarkRead(id uint) error
	MarkAllRead() error
	Delete(id uint) error
	ClearAll() (int64, error)
	ExistsSince(source, key string, since time.Time) (bool, error)
	LastSince(source, key string, since time.Time) (*models.Notice, error)
	CountUnread() (int64, error)
	Cleanup(before time.Time) (int64, error)
}

// Broadcaster 把消息字节广播给所有在线 WS 客户（app.go 适配 ws.Hub.Broadcast）。nil 跳过。
// 用回调而非直接依赖 ws 包，避免 notice→ws→oper→monitor→notice 循环。
type Broadcaster func(payload []byte)

// noticeMsg 是推送给前端通知中心的 WS 消息体（type:"notice"，对齐前端 useWs 解析）。
type noticeMsg struct {
	Type string     `json:"type"`
	Data noticeData `json:"data"`
}

type noticeData struct {
	ID        uint      `json:"id"`
	Source    string    `json:"source"`
	Title     string    `json:"title"`
	Body      string    `json:"body,omitempty"`
	Level     string    `json:"level"`
	CreatedAt time.Time `json:"created_at"`
}

// 13 类通知 Source 枚举（事件 tag）。
const (
	SourceSiteAnniv     = "site_anniv"     // 今日站庆
	SourceNewMail       = "new_mail"       // 新邮件
	SourceAssessPass    = "assess_pass"    // 考核完成
	SourceAssessFail    = "assess_fail"    // 考核失败
	SourceAnnounce      = "announce"       // 新公告
	SourceHostOffline   = "host_offline"   // 服务器掉线
	SourceNASOffline    = "nas_offline"    // NAS 掉线
	SourceCameraOffline = "camera_offline" // 摄像头掉线（小米等 P2P 设备经 RTSP 探活失败）
	SourceReseedDone    = "reseed_done"    // 辅种完成
	SourceReseedFail    = "reseed_fail"    // 辅种 Torznab 搜索失败（端点配置坏但搜索静默返回空）
	SourceDLDone        = "dl_done"        // 下载完成
	SourceSiteOffline   = "site_offline"   // 站点掉线（cookie 失效）
	SourceBackupDone    = "backup_done"    // 备份完成
	SourceBackupImport  = "backup_import"  // 备份导入成功
	SourceFreeleech     = "freeleech"      // 今日站免
	SourceSubscribeHit  = "subscribe_hit"  // 订阅命中（自动下载）
	// 订阅本轮被拦下/跳过（未配置下载器/评分闸门/站点不可用）
	SourceSubscribeCheckFail = "subscribe_check_fail"
	SourceSubscribeListFail  = "subscribe_list_fail" // 订阅整轮检查未开始（订阅列表读失败）
	SourceRssListFail        = "rss_list_fail"       // RSS 整轮扫描未开始（启用订阅读失败）
	SourceRssCheckFail       = "rss_check_fail"      // RSS 单个订阅本轮抓取/解析失败（cron 只留日志＝界面上永远"健康"）
	SourceRssDownloadFail    = "rss_download_fail"   // RSS 自动下载推种失败
	// 条目已回滚、下轮重试；cron 只留日志时条目列表永远为空（静默）。
	SourceStrmListFail      = "strm_list_fail"      // STRM 后台维护未开始（续签/追更读库失败）
	SourceBrushflowListFail = "brushflow_list_fail" // 刷流整轮未开始（任务清单读失败）
	SourceContractListFail  = "contract_list_fail"  // 保种契约整轮未检查（规则清单读失败）
	SourceDirSyncListFail   = "dirsync_list_fail"   // 目录同步整轮未开始（任务清单读失败/配置损坏）
	SourceBrushflow         = "brushflow"           // 刷流删种等运行事件
	SourceCloud             = "cloud"               // 网盘任务 / 订阅追更事件
	SourceContract          = "contract"            // 保种契约违约告警
	SourceMediaServer       = "mediaserver"         // 媒体库事件（刷新/扫描）
	SourceWorkflow          = "workflow"            // 工作流执行（手动/定时/事件）
	SourceRssHit            = "rss_hit"             // RSS 订阅命中（自动下载）
	SourceWebhook           = "webhook"             // 进站 Webhook 触发
	SourceTransferDone      = "transfer_done"       // 媒体整理完成
	SourceTransferFail      = "transfer_fail"       // 媒体整理失败
	SourceSubtitleFix       = "subtitle_fix"        // 字幕补齐完成（健康中心一键补齐）
	// 勋章墙价格/状态变动（定时刷新 diff 触发）
	SourceMedalNew        = "medal_new"          // 新勋章可购买
	SourceMedalAvailable  = "medal_available"    // 上架可购买
	SourceMedalPriceDrop  = "medal_price_drop"   // 降价
	SourceMedalPriceRise  = "medal_price_rise"   // 涨价
	SourceMedalOutOfStock = "medal_out_of_stock" // 售罄
)

// Input 是发通知的入参。
type Input struct {
	Source string
	Key    string // 去重键（周期事件填，如 "anniv:站名:2026-06-28"；一次性事件留空）
	Title  string
	Body   string
	Level  string // info | success | warning | danger
}

// Service 站内通知服务：去重 → 写库 → WS 广播 → 外发渠道。
type Service struct {
	store  Store
	bcast  Broadcaster           // WS 实时广播（app.go 适配 ws.Hub.Broadcast）；nil 跳过
	outbox *notification.Manager // 外发渠道（bark/tg/webhook）；nil 跳过外发
	// queue 持久化外发队列（见 outbox.go）。非 nil 时外发改为入队 + Flush 定时投递；
	// nil 时沿用旧路径：进程内直接外发、失败退避重试一次。
	queue     QueueStore
	immediate bool           // 入队后立即异步投递（生产开；单测关）
	flushMu   sync.Mutex     // 串行化 Flush（入队后立即投递与 cron 投递并发）
	flushWG   sync.WaitGroup // 在途立即投递 goroutine（Close 等待）
}

// NewService 构造。store 由 oper.NoticeOper 实现；bcast/outbox 可为 nil。
func NewService(store Store, bcast Broadcaster, outbox *notification.Manager) *Service {
	return &Service{store: store, bcast: bcast, outbox: outbox}
}

// noticeSeq 为空 Key 合成唯一键的进程内序号（UnixNano 在 Windows 分辨率粗，单靠它可能撞）。
var noticeSeq atomic.Uint64

// 持续告警状态机：掉线类事件按天去重会吞掉「一直没恢复」的恶化信号。
// 超过 2 小时仍未恢复时，按小时步进补发「持续」通知；恢复时由 Recover 发成功通知。
const (
	alertEscalateAfter  = 2 * time.Hour
	alertEscalateWindow = 7 * 24 * time.Hour
)

var persistentAlertSources = map[string]bool{
	SourceHostOffline:   true,
	SourceNASOffline:    true,
	SourceCameraOffline: true,
	SourceSiteOffline:   true,
}

// Recover 发一条「已恢复」通知（与触发 Key 配对，按天去重）。
// 调用方应在告警状态机确认恢复时调用，让收件箱形成「触发→持续→恢复」闭环。
func (s *Service) Recover(ctx context.Context, in Input) error {
	if in.Source == "" || in.Title == "" {
		return nil
	}
	return s.Notice(ctx, Input{
		Source: in.Source,
		Key:    "recover:" + in.Key,
		Title:  in.Title + " 已恢复",
		Body:   "设备/站点已恢复，告警解除。",
		Level:  "success",
	}, true)
}

// Notice 发一条通知。dedup=true 时按 Source+Key 当天去重（周期事件，避免 cron 刷屏）；
// false 时一次性（备份完成/辅种完成等）。始终写库 + WS 广播 + 外发。
func (s *Service) Notice(ctx context.Context, in Input, dedup bool) error {
	if in.Source == "" || in.Title == "" {
		return nil
	}
	if dedup {
		// 持续告警独立于「当天去重」处理：唯一索引 (source,key) 会让稳定 Key 永远只能写一次，
		// 跨天再触发也会被 Create 的 DoNothing 吞掉。因此按 7 天窗口找上一条同键通知，
		// 超过升级间隔就用带步进后缀的新 Key 发「持续」通知。
		if persistentAlertSources[in.Source] && in.Key != "" {
			last, err := s.store.LastSince(in.Source, in.Key, time.Now().Add(-alertEscalateWindow))
			if err != nil {
				slog.Warn("持续告警查询失败，本轮跳过升级", "source", in.Source, "key", in.Key, "err", err)
				return err
			}
			if last != nil {
				elapsed := time.Since(last.CreatedAt)
				if elapsed >= alertEscalateAfter {
					step := int(elapsed / alertEscalateAfter)
					in.Key = fmt.Sprintf("%s:persist:%d", in.Key, step)
					in.Title = fmt.Sprintf("%s（持续 %s）", in.Title, elapsed.Round(time.Minute).String())
					in.Body = strings.TrimSpace(in.Body + "；告警仍在持续，请及时处理。")
				} else {
					return nil
				}
			}
		} else {
			ok, err := s.store.ExistsSince(in.Source, in.Key, startOfToday())
			if err != nil {
				slog.Warn("通知去重查询失败，这条提醒没有发出",
					"source", in.Source, "key", in.Key, "title", in.Title, "err", err)
				return err
			}
			if ok {
				return nil
			}
		}
	}
	// 空 Key 是「无去重键」语义（ExistsSince 同样按空 Key 跳过 key 过滤），但唯一索引
	// uk_notice_src_key(source,key) 把 (source,"") 当同一键：NoticeOper.Create 的
	// OnConflict{DoNothing} 从第二条起静默吞掉且不报错——用户永远只见第一条「辅种完成/
	// 备份完成」等一次性通知。入库前补合成唯一键；带 Key 通知仍受唯一索引并发去重保护。
	key := in.Key
	if key == "" {
		key = fmt.Sprintf("oneoff:%d:%d", time.Now().UnixNano(), noticeSeq.Add(1))
	}
	n := &models.Notice{
		Source:    in.Source,
		Key:       key,
		Title:     in.Title,
		Body:      in.Body,
		Level:     orDefault(in.Level, "info"),
		CreatedAt: time.Now(),
	}
	if err := s.store.Create(n); err != nil {
		slog.Error("通知落库失败：收件箱里看不到这条提醒",
			"source", n.Source, "key", n.Key, "title", n.Title, "level", n.Level, "err", err)
		return err
	}
	// WS 实时推送给在线前端（无连接时为空操作）
	if s.bcast != nil {
		if payload, err := json.Marshal(noticeMsg{Type: "notice", Data: noticeData{
			ID: n.ID, Source: n.Source, Title: n.Title, Body: n.Body, Level: n.Level, CreatedAt: n.CreatedAt,
		}}); err == nil {
			s.bcast(payload)
		}
	}
	// 外发渠道（bark/telegram/webhook）。
	// info 级不外发（站内+WS 已可见；跨站批量 info 曾造成 50 条 TG 风暴——
	// 汇总条走 notif.Notify 直发不受此限）。
	if !shouldSendExternal(n.Level) || (s.queue == nil && s.outbox == nil) {
		return nil
	}
	if s.queue != nil {
		// 持久化队列：入队后由 Flush 投递，重启/渠道临时不可用都不丢。
		s.Enqueue(n)
		return nil
	}
	// 未接队列（单测/旧装配）：进程内直接外发，失败退避重试一次。
	// 一次性事件（备份结果）丢失不可恢复，这里兜底重试一次并留终局日志。
	msg := notification.Message{Title: in.Title, Body: in.Body, Level: mapLevel(in.Level)}
	go func() {
		results := s.outbox.Notify(context.WithoutCancel(ctx), msg)
		failed := failedChannels(results)
		if len(failed) == 0 {
			return
		}
		// 渠道级失败本身在 notification/manager.go 已有一条 Warn("notify failed")，
		// 第一次与重试各打一条——但那两行同形，只说「某渠道发不出去」，既没有这条通知是谁
		// （notice_id/source/title），也没有说出终局：重试也没救回来。
		time.Sleep(noticeRetryDelay)
		// 仅重发失败渠道：整体重发会让已成功渠道（如 TG 成功、Bark 失败）重复收到推送。
		if retried := s.outbox.NotifyChannels(context.Background(), failed, msg); hasSendFailure(retried) {
			slog.Error("通知外发重试仍失败：这条告警没有送达任何外部渠道（渠道级明细见前一条 notify failed）",
				"notice_id", n.ID, "source", n.Source, "title", n.Title, "level", n.Level,
				"channels", strings.Join(failedChannels(retried), ","), "err", firstSendError(retried))
		}
	}()
	return nil
}

// firstSendError 取第一条失败渠道的原因（渠道侧已脱敏，见 notification.sanitizeNotifyErr）。
func firstSendError(results []notification.SendResult) string {
	for _, r := range results {
		if !r.Ok {
			return r.Channel + ": " + r.Error
		}
	}
	return ""
}

// noticeRetryDelay 外发失败重试等待（包级变量便于测试注入小值）。
var noticeRetryDelay = 30 * time.Second

// shouldSendExternal 外发级别门槛：danger/warning 外发；info 仅站内+WS（防风暴）。
func shouldSendExternal(level string) bool {
	return level == "danger" || level == "warning" || level == "success"
}

// hasSendFailure 任一渠道失败即 true（触发重试）。
func hasSendFailure(results []notification.SendResult) bool {
	return len(failedChannels(results)) > 0
}

// failedChannels 提取发送失败的渠道名（重试只打这些渠道）。
func failedChannels(results []notification.SendResult) []string {
	var out []string
	for _, r := range results {
		if !r.Ok {
			out = append(out, r.Channel)
		}
	}
	return out
}

// List 列通知（按创建时间倒序）。unread=true 仅未读。
func (s *Service) List(unread bool, limit int) ([]models.Notice, error) {
	return s.store.List(unread, limit)
}

// Count 与 List 同一套筛选的条数：列表有单页上限，账面不同行给出就把一页读成全部。
func (s *Service) Count(unread bool) (int64, error) { return s.store.Count(unread) }

// MarkRead 标单条已读。
func (s *Service) MarkRead(id uint) error { return s.store.MarkRead(id) }

// MarkAllRead 全部已读。
func (s *Service) MarkAllRead() error { return s.store.MarkAllRead() }

// Delete 删单条。
func (s *Service) Delete(id uint) error { return s.store.Delete(id) }

// ClearAll 一键清空全部通知。返回删除条数。
func (s *Service) ClearAll() (int64, error) { return s.store.ClearAll() }

// CountUnread 未读数（铃铛角标）。
func (s *Service) CountUnread() (int64, error) { return s.store.CountUnread() }

// startOfToday 本地时区今日 0 点（去重「当天」基准）。
func startOfToday() time.Time {
	now := time.Now()
	return time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
}

func orDefault(v, def string) string {
	if v == "" {
		return def
	}
	return v
}

// mapLevel 站内 level → 外发 Message.Level。
func mapLevel(level string) string {
	switch level {
	case "danger", "warning", "info", "success":
		return level
	default:
		return "info"
	}
}
