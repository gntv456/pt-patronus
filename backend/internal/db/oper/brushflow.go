// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

package oper

import (
	"reflect"
	"strings"
	"sync"
	"time"

	"github.com/hxpt/ptpatronus/internal/db/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"gorm.io/gorm/schema"
)

// BrushFlowOper 持久化刷流任务与种子加入历史。
type BrushFlowOper struct{ db *gorm.DB }

func NewBrushFlowOper(db *gorm.DB) *BrushFlowOper { return &BrushFlowOper{db: db} }

func (o *BrushFlowOper) ListTasks() ([]models.BrushFlowTask, error) {
	var ts []models.BrushFlowTask
	err := o.db.Order("id DESC").Find(&ts).Error
	return ts, err
}

func (o *BrushFlowOper) ListEnabledTasks() ([]models.BrushFlowTask, error) {
	var ts []models.BrushFlowTask
	err := o.db.Where("enabled = ?", true).Find(&ts).Error
	return ts, err
}

func (o *BrushFlowOper) GetTask(id uint) (*models.BrushFlowTask, error) {
	var t models.BrushFlowTask
	if err := o.db.First(&t, id).Error; err != nil {
		return nil, err
	}
	return &t, nil
}

func (o *BrushFlowOper) CreateTask(t *models.BrushFlowTask) error { return o.db.Create(t).Error }

// UpdateTask 保存任务编辑。统计/时间戳/错误为服务端管控字段（cron 与 Select/Sweep 累加），
// 不随编辑覆盖：用 Omit 排除，避免客户端伪造或字段缺失把统计清零。
// 先验存在性：GORM 的 Save 在「主键非零但库里没这条」时会 INSERT——
// PUT 一个不存在的任务号会凭空造出一条任务（实测 id=999999 落库后 GET 返回全零记录）。
func (o *BrushFlowOper) UpdateTask(t *models.BrushFlowTask) error {
	var n int64
	if err := o.db.Model(&models.BrushFlowTask{}).Where("id = ?", t.ID).Count(&n).Error; err != nil {
		return err
	}
	if n == 0 {
		return gorm.ErrRecordNotFound
	}
	return o.db.Omit(
		"TotalAdded", "TotalDeleted", "TotalUpload",
		"CreatedAt", "LastSelectAt", "LastSweepAt", "LastError", "LastErrorFrom",
	).Save(t).Error
}

// bfServerOwned 不随编辑写入的列：主键、统计、时间戳、错误信息。
// 这些由 cron 与 Select/Sweep 维护，客户端不可改。
var bfServerOwned = map[string]bool{
	"id": true, "total_added": true, "total_deleted": true, "total_upload": true,
	"last_select_at": true, "last_sweep_at": true, "last_error": true,
	"last_error_from": true, "created_at": true, "updated_at": true,
}

// bfJSONCols 任务上「json tag → GORM 列」的对应，只含用户可编辑的列。
//
// 从 model 的 tag 推导而不是手抄一份：给任务加字段时它自动可编辑，
// 不必记得来这里补；手抄的那份漏一个或抄错一个，那个字段就永远保存不上。
//
// 解析成功后缓存；失败不缓存——缓存一个空表的话，此后每次编辑都会变成
// 「没有可编辑字段 → 不动库」，却照样返回成功，且进程内永不恢复。
// 失败会让本次编辑报错（可观测），下一次调用重试。
var bfJSONCols struct {
	once sync.Once
	cols map[string]bfCol
	err  error
}

func loadBFJSONCols() (map[string]bfCol, error) {
	bfJSONCols.once.Do(func() {
		sch, err := schema.Parse(
			new(models.BrushFlowTask), &sync.Map{}, schema.NamingStrategy{})
		if err != nil {
			bfJSONCols.err = err
			return
		}
		cols := map[string]bfCol{}
		for _, f := range sch.Fields {
			json := strings.Split(f.StructField.Tag.Get("json"), ",")[0]
			if json == "" || json == "-" || bfServerOwned[json] || f.DBName == "" {
				continue
			}
			cols[json] = bfCol{db: f.DBName, goName: f.Name}
		}
		bfJSONCols.cols = cols
	})
	return bfJSONCols.cols, bfJSONCols.err
}

// bfCol 一个可编辑列：库里的列名与对应的 Go 字段名。
type bfCol struct {
	db     string
	goName string
}

// UpdateTaskCols 按列更新任务：只写 present 里列出的字段（json tag），
// 其余保持库里的值。
//
// 给 HTTP 面的编辑用。全量 Save 是「替换」语义——请求里没带的字段会被写回零值：
// 手机端的启用开关只发 {enabled}，一次就把任务的名字/站点/下载器/全部阈值清空；
// 不认识新字段的旧客户端保存一次，用户打开的 H&R 保护就被静默关掉。
// 按请求里实际出现的字段写，客户端发什么就改什么。
//
// present 中不在可编辑名单里的键（统计、时间戳、id）一律忽略。
func (o *BrushFlowOper) UpdateTaskCols(
	id uint, t *models.BrushFlowTask, present []string,
) error {
	// 先验存在性（理由同 UpdateTask）。不靠 Updates 的 RowsAffected 判断：
	// 新值与库里的值完全相同时它也是 0，那是一次合法的「改回原值」，不是任务不存在。
	var n int64
	// 每次都从 o.db 起一条新链（bfTaskRow）：*gorm.DB 是可变的链式构建器，
	// 执行过 Count 的那条再拿去 Updates 会带着被改写的状态执行，直接报内部错误。
	if err := o.bfTaskRow(id).Count(&n).Error; err != nil {
		return err
	}
	if n == 0 {
		return gorm.ErrRecordNotFound
	}
	cols, err := bfColsOf(t, present)
	if err != nil {
		return err
	}
	if len(cols) == 0 {
		return nil // 没有任何可编辑字段：不动库
	}
	// 用 map 而不是 struct：map 形式的 Updates 会写零值（enabled=false、阈值改回 0），
	// struct 形式会跳过它们——那就关不掉开关、也清不掉阈值。
	return o.bfTaskRow(id).Updates(cols).Error
}

// bfTaskRow 返回指向单个任务的新查询链。
func (o *BrushFlowOper) bfTaskRow(id uint) *gorm.DB {
	return o.db.Model(&models.BrushFlowTask{}).Where("id = ?", id)
}

// bfColsOf 从已绑定好的任务上取出 present 列出的可编辑列及其值。
func bfColsOf(
	t *models.BrushFlowTask, present []string,
) (map[string]any, error) {
	editable, err := loadBFJSONCols()
	if err != nil {
		return nil, err
	}
	cols := map[string]any{}
	v := reflect.ValueOf(t).Elem()
	for _, key := range present {
		c, ok := editable[key]
		if !ok {
			continue
		}
		fv := v.FieldByName(c.goName)
		if fv.IsValid() {
			cols[c.db] = fv.Interface()
		}
	}
	return cols, nil
}

// DeleteTask 删任务并联删种子历史。
func (o *BrushFlowOper) DeleteTask(id uint) error {
	return o.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("task_id = ?", id).Delete(&models.BrushFlowSeed{}).Error; err != nil {
			return err
		}
		return tx.Delete(&models.BrushFlowTask{}, id).Error
	})
}

// SeedListLimit 种子历史单页上限：长期任务种得多了，老记录会被这道窗口挤出去。
const SeedListLimit = 500

func (o *BrushFlowOper) ListSeeds(taskID uint) ([]models.BrushFlowSeed, error) {
	var ss []models.BrushFlowSeed
	err := o.db.Where("task_id = ?", taskID).Order("id DESC").Limit(SeedListLimit).Find(&ss).Error
	return ss, err
}

// CountSeeds 该任务的种子历史总数（筛选与 ListSeeds 一致）。
// 只回被截断的一页时，界面就把 500 条画成「这个任务就加过这些种」，
// 更早加入、可能仍在做种或删除中的那些在界面上凭空消失。
func (o *BrushFlowOper) CountSeeds(taskID uint) (int64, error) {
	var n int64
	err := o.db.Model(&models.BrushFlowSeed{}).Where("task_id = ?", taskID).Count(&n).Error
	return n, err
}

func (o *BrushFlowOper) SeedExistsBySourceKey(taskID uint, key string) (bool, error) {
	var n int64
	err := o.db.Model(&models.BrushFlowSeed{}).Where("task_id = ? AND source_key = ?", taskID, key).Count(&n).Error
	return n > 0, err
}

// AddSeed 写入种子历史（幂等：task_id+source_key 唯一索引，冲突静默跳过——
// 并发/重试窗口内同一种子只落一条记录，配合 chain 层 SeedExists 去重双保险）。
func (o *BrushFlowOper) AddSeed(s *models.BrushFlowSeed) error {
	return o.db.Clauses(clause.OnConflict{DoNothing: true}).Create(s).Error
}

// IncrTaskStats 原子累加任务统计（added/deleted/upload 传 0 跳过该项）。
func (o *BrushFlowOper) IncrTaskStats(id uint, added, deleted, upload int64) error {
	updates := map[string]any{}
	if added != 0 {
		updates["total_added"] = gorm.Expr("total_added + ?", added)
	}
	if deleted != 0 {
		updates["total_deleted"] = gorm.Expr("total_deleted + ?", deleted)
	}
	if upload != 0 {
		updates["total_upload"] = gorm.Expr("total_upload + ?", upload)
	}
	if len(updates) == 0 {
		return nil
	}
	return o.db.Model(&models.BrushFlowTask{}).Where("id = ?", id).Updates(updates).Error
}

func (o *BrushFlowOper) TouchTask(id uint, field string) error {
	return o.db.Model(&models.BrushFlowTask{}).Where("id = ?", id).Update(field, time.Now()).Error
}

// SetTaskError 记录任务运行失败。op（"select"/"sweep"）标记写入方：成功后各自只清同源错误
// （见 ClearTaskError），防止对方的成功运行擦掉本侧诊断。
func (o *BrushFlowOper) SetTaskError(id uint, op, msg string) error {
	return o.db.Model(&models.BrushFlowTask{}).Where("id = ?", id).
		Updates(map[string]any{"last_error": msg, "last_error_from": op}).Error
}

// ClearTaskError 运行成功时清除诊断：仅当错误来源为 op 或空（升级前遗留无来源标记）才清。
// 选种每 10 分钟、扫删每 5 分钟交错运行，无条件清空会让诊断在几分钟内被另一方擦掉。
func (o *BrushFlowOper) ClearTaskError(id uint, op string) error {
	return o.db.Model(&models.BrushFlowTask{}).
		Where("id = ? AND (last_error_from = ? OR last_error_from = '')", id, op).
		Updates(map[string]any{"last_error": "", "last_error_from": ""}).Error
}
