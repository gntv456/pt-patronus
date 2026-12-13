// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

package db

import (
	"strings"
	"testing"
	"time"

	"github.com/glebarez/sqlite"
	"github.com/hxpt/ptpatronus/internal/db/models"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// oldPluginInstance 是唯一索引落地之前的模型，与当时的 PluginInstance 逐字段一致。
//
// 旧库必须用「旧模型经 GORM 建」，不能手写 CREATE TABLE：手写的列类型/引号与
// GORM 生成的不同（TEXT NOT NULL vs `text` NOT NULL），GORM 会据此判定要重建表，
// 走 _temp 搬数据路径并报 NOT NULL——那是生产环境不会出现的行为，测它没有意义。
type oldPluginInstance struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	PluginID    string    `gorm:"size:96;index:idx_plugin_inst,priority:1;not null" json:"plugin_id"`
	InstanceKey string    `gorm:"size:96;index:idx_plugin_inst,priority:2;not null" json:"instance_key"`
	Enabled     bool      `gorm:"default:true" json:"enabled"`
	ConfigJSON  string    `gorm:"type:text;column:config_json" json:"-"`
	SortOrder   int       `gorm:"index" json:"sort_order"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (oldPluginInstance) TableName() string { return "plugin_instances" }

func openSilentDB(t *testing.T, file string) *gorm.DB {
	t.Helper()
	gdb, err := gorm.Open(sqlite.Open(t.TempDir()+"/"+file), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if sqlDB, e := gdb.DB(); e == nil {
			_ = sqlDB.Close()
		}
	})
	return gdb
}

// openOldPluginInstanceDB 造一个「升级前」的库：旧模型建表 + 版本化迁移所需的旁支表。
//
// 旁支表不可省：RunMigrations 会按序跑全部迁移，Version 1 要动 subscriptions 表。
func openOldPluginInstanceDB(t *testing.T) *gorm.DB {
	t.Helper()
	gdb := openSilentDB(t, "old.db")
	if err := gdb.AutoMigrate(&oldPluginInstance{}, &models.Subscription{},
		&models.SystemConfig{}, &models.Site{}); err != nil {
		t.Fatalf("造旧库: %v", err)
	}
	return gdb
}

// startupOrder 按生产顺序走一遍启动迁移：预修复 → AutoMigrate → RunMigrations。
func startupOrder(gdb *gorm.DB) error {
	dedupePluginInstances(gdb)
	if err := gdb.AutoMigrate(&models.PluginInstance{}); err != nil {
		return err
	}
	return RunMigrations(gdb)
}

func pluginInstanceIndexes(t *testing.T, gdb *gorm.DB) map[string]string {
	t.Helper()
	var rows []struct {
		Name string
		Sql  string
	}
	if err := gdb.Raw(`SELECT name, sql FROM sqlite_master
		WHERE type = 'index' AND tbl_name = 'plugin_instances' AND sql IS NOT NULL`).
		Scan(&rows).Error; err != nil {
		t.Fatal(err)
	}
	out := map[string]string{}
	for _, r := range rows {
		out[r.Name] = strings.ToUpper(r.Sql)
	}
	return out
}

// TestPluginInstanceUniqueUpgrade 老库带着同名分身升级：必须先去重再建唯一索引，
// 整个启动流程成功，且之后同名实例被库侧拒绝。
//
// 这是本次改动存在的理由。没有预修复时，AutoMigrate 会在重复行上建唯一索引失败
// ——它在 db.Open 里跑，等于升级后后端起不来。
func TestPluginInstanceUniqueUpgrade(t *testing.T) {
	gdb := openOldPluginInstanceDB(t)
	// 两条同名实例：先建的那条带着用户配好的内容，后建的是并发产物。
	// 再放一条别的插件的同名实例——去重不能误伤它。
	seed := []string{
		`INSERT INTO plugin_instances (plugin_id, instance_key, config_json, sort_order)
		 VALUES ('webhook', 'default', '{"url":"keep-me"}', 1)`,
		`INSERT INTO plugin_instances (plugin_id, instance_key, config_json, sort_order)
		 VALUES ('webhook', 'default', '{"url":"dup"}', 2)`,
		`INSERT INTO plugin_instances (plugin_id, instance_key, config_json, sort_order)
		 VALUES ('rss', 'default', '{"url":"other-plugin"}', 1)`,
	}
	for _, s := range seed {
		if err := gdb.Exec(s).Error; err != nil {
			t.Fatalf("造旧数据: %v", err)
		}
	}
	// 夹具正控：旧库上同名实例确实能并存——否则这条用例证明不了任何事。
	if e := gdb.Exec(`INSERT INTO plugin_instances (plugin_id, instance_key)
		VALUES ('webhook', 'default')`).Error; e != nil {
		t.Fatalf("旧库上同名实例竟然插不进——夹具没复现出缺陷: %v", e)
	}
	gdb.Exec(`DELETE FROM plugin_instances WHERE id > 3`)

	if err := startupOrder(gdb); err != nil {
		t.Fatalf("老库升级失败（现网 = 后端起不来）: %v", err)
	}

	// 去重：保留最先建的那条（id 最小），用户配置不许丢；别的插件不受影响。
	var rows []models.PluginInstance
	if err := gdb.Order("id").Find(&rows).Error; err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2 {
		t.Fatalf("去重后应剩 2 行，got %d: %+v", len(rows), rows)
	}
	if rows[0].PluginID != "webhook" || rows[0].ConfigJSON != `{"url":"keep-me"}` {
		t.Errorf("应保留最先建的实例及其配置，got %+v", rows[0])
	}
	if rows[1].PluginID != "rss" {
		t.Errorf("别的插件的同名实例不该被删，got %+v", rows[1])
	}

	// 唯一索引建成了，且是 UNIQUE。
	idx := pluginInstanceIndexes(t, gdb)
	if !strings.Contains(idx["uk_plugin_inst"], "CREATE UNIQUE INDEX") {
		t.Errorf("uk_plugin_inst 应为唯一索引，实际索引表: %v", idx)
	}

	// 用户可见的那条链路：同名实例被库侧拒绝——不再依赖应用层的先查后建。
	e := gdb.Exec(`INSERT INTO plugin_instances (plugin_id, instance_key)
		VALUES ('webhook', 'default')`).Error
	if e == nil || !strings.Contains(e.Error(), "UNIQUE constraint failed") {
		t.Errorf("迁移后同名实例应被唯一索引挡住，got %v", e)
	}
	// 不同插件的同名实例照常能建（唯一键含 plugin_id）。
	if e := gdb.Exec(`INSERT INTO plugin_instances (plugin_id, instance_key)
		VALUES ('other', 'default')`).Error; e != nil {
		t.Errorf("不同插件的同名实例不该被挡: %v", e)
	}
}

// TestPluginInstanceUpgradeNeedsDedupe 承重证明：跳过预修复直接 AutoMigrate 必须失败。
// 这条是给「把 dedupePluginInstances 调用删掉」准备的负控靶——没有它，
// 那个调用删掉后其余用例照样全绿，升级即启动失败的缺陷会无声回归。
func TestPluginInstanceUpgradeNeedsDedupe(t *testing.T) {
	gdb := openOldPluginInstanceDB(t)
	for _, s := range []string{
		`INSERT INTO plugin_instances (plugin_id, instance_key) VALUES ('p', 'k')`,
		`INSERT INTO plugin_instances (plugin_id, instance_key) VALUES ('p', 'k')`,
	} {
		if err := gdb.Exec(s).Error; err != nil {
			t.Fatal(err)
		}
	}
	err := gdb.AutoMigrate(&models.PluginInstance{})
	if err == nil {
		t.Fatal("有重复行时 AutoMigrate 竟然成功——预修复不再是承重的，请重新评估它是否必要")
	}
	if !strings.Contains(err.Error(), "UNIQUE constraint failed") {
		t.Fatalf("失败原因应为唯一约束，got %v", err)
	}
	// 去重后同一张表就能迁过去：证明失败的唯一原因就是重复行。
	dedupePluginInstances(gdb)
	if err := gdb.AutoMigrate(&models.PluginInstance{}); err != nil {
		t.Fatalf("去重后 AutoMigrate 仍失败: %v", err)
	}
}

// TestPluginInstanceOldIndexDropped 旧普通索引 idx_plugin_inst 必须被回收：
// 它是 uk_plugin_inst 的子集，留着只多一份写放大。
func TestPluginInstanceOldIndexDropped(t *testing.T) {
	gdb := openOldPluginInstanceDB(t)
	if err := startupOrder(gdb); err != nil {
		t.Fatal(err)
	}
	idx := pluginInstanceIndexes(t, gdb)
	if _, ok := idx["idx_plugin_inst"]; ok {
		t.Errorf("旧普通索引 idx_plugin_inst 仍在，应被 uk_plugin_inst 取代: %v", idx)
	}
	// sort_order 索引与本次无关，必须原样保留。
	if _, ok := idx["idx_plugin_instances_sort_order"]; !ok {
		t.Errorf("迁移误删了无关索引 idx_plugin_instances_sort_order: %v", idx)
	}
}

// TestPluginInstanceIndexNamesDiffer 承重证明：唯一索引名必须与旧普通索引名不同。
//
// 实测（SQLite）：对已存在的 idx_plugin_inst 执行
// CREATE UNIQUE INDEX IF NOT EXISTS idx_plugin_inst 不报错也不生效——IF NOT EXISTS
// 按名字判断「已存在」直接跳过，索引仍是普通索引。若模型标签沿用旧名，唯一约束
// 对升级用户等于没装，而且没有任何报错。
func TestPluginInstanceIndexNamesDiffer(t *testing.T) {
	gdb := openOldPluginInstanceDB(t)
	// 反例：同名建唯一索引 → 静默跳过，重复行照样能插。
	if err := gdb.Exec(`CREATE UNIQUE INDEX IF NOT EXISTS idx_plugin_inst
		ON plugin_instances(plugin_id, instance_key)`).Error; err != nil {
		t.Fatalf("同名建索引报错（与实测不符，本用例前提失效）: %v", err)
	}
	var still []string
	gdb.Raw(`SELECT sql FROM sqlite_master WHERE type='index'
		AND tbl_name='plugin_instances' AND name='idx_plugin_inst'`).Scan(&still)
	if len(still) != 1 || !strings.HasPrefix(strings.ToUpper(still[0]), "CREATE INDEX") {
		t.Fatalf("同名 IF NOT EXISTS 的行为变了（索引被替换成: %v），本用例前提失效", still)
	}
	if e := gdb.Exec(`INSERT INTO plugin_instances (plugin_id, instance_key)
		VALUES ('p', 'k')`).Error; e != nil {
		t.Fatal(e)
	}
	// 同名索引被跳过 ⇒ 库里没有任何唯一约束 ⇒ 第二条同名行照样落库。
	// 这正是「沿用旧名」的后果：没有报错，唯一性却没有。
	if e := gdb.Exec(`INSERT INTO plugin_instances (plugin_id, instance_key)
		VALUES ('p', 'k')`).Error; e != nil {
		t.Fatalf("反例失效：同名建索引竟然真的加上了唯一约束（%v），本用例前提不成立", e)
	}

	// 正例：走真实启动流程（模型标签用的是不同的名字）。
	// 上面反例留下的两条 ('p','k') 重复行此刻还在表里——正好验证启动流程
	// 自己会把它们清掉再去建唯一索引，不需要人工干预。
	if err := startupOrder(gdb); err != nil {
		t.Fatal(err)
	}
	var left int64
	if err := gdb.Raw(`SELECT COUNT(*) FROM plugin_instances
		WHERE plugin_id = 'p' AND instance_key = 'k'`).Scan(&left).Error; err != nil {
		t.Fatal(err)
	}
	if left != 1 {
		t.Errorf("反例留下的重复行应被启动流程去重到 1 条，剩 %d 条", left)
	}
	if e := gdb.Exec(`INSERT INTO plugin_instances (plugin_id, instance_key)
		VALUES ('p2', 'k')`).Error; e != nil {
		t.Fatal(e)
	}
	if e := gdb.Exec(`INSERT INTO plugin_instances (plugin_id, instance_key)
		VALUES ('p2', 'k')`).Error; e == nil {
		t.Error("启动流程后同名实例仍能插入：唯一索引没建或建错了名字")
	}
}

// TestPluginInstanceUniqueIdempotent 迁移可重复：第二次启动不报错、不重复登记。
func TestPluginInstanceUniqueIdempotent(t *testing.T) {
	gdb := openOldPluginInstanceDB(t)
	for i := 0; i < 2; i++ {
		if err := startupOrder(gdb); err != nil {
			t.Fatalf("第 %d 次启动: %v", i+1, err)
		}
	}
	var applied int64
	if err := gdb.Raw(`SELECT COUNT(*) FROM schema_migrations WHERE version = 7`).
		Scan(&applied).Error; err != nil {
		t.Fatal(err)
	}
	if applied != 1 {
		t.Errorf("version 7 应只记录一次，got %d", applied)
	}
}

// TestDedupePluginInstancesNoTable 全新库（表还不存在）必须静默跳过，
// 不能把「表不存在」升级成启动失败。
func TestDedupePluginInstancesNoTable(t *testing.T) {
	gdb := openSilentDB(t, "fresh.db")
	dedupePluginInstances(gdb) // 不 panic、不报错即是全部要求
	if err := gdb.AutoMigrate(&models.PluginInstance{}); err != nil {
		t.Fatalf("全新库 AutoMigrate: %v", err)
	}
	// 新库直接由模型标签建出唯一索引。
	idx := pluginInstanceIndexes(t, gdb)
	if !strings.Contains(idx["uk_plugin_inst"], "CREATE UNIQUE INDEX") {
		t.Errorf("全新库应带唯一索引 uk_plugin_inst，实际: %v", idx)
	}
	if e := gdb.Create(&models.PluginInstance{PluginID: "p", InstanceKey: "k"}).Error; e != nil {
		t.Fatal(e)
	}
	if e := gdb.Create(&models.PluginInstance{PluginID: "p", InstanceKey: "k"}).Error; e == nil {
		t.Error("全新库上同名实例应被挡住")
	}
}

// TestDedupePluginInstancesKeepsCleanDB 没有重复行时预修复不动任何数据。
func TestDedupePluginInstancesKeepsCleanDB(t *testing.T) {
	gdb := openOldPluginInstanceDB(t)
	for _, k := range []string{"default", "alt", "分身-3"} {
		if err := gdb.Exec(`INSERT INTO plugin_instances (plugin_id, instance_key)
			VALUES ('p', ?)`, k).Error; err != nil {
			t.Fatal(err)
		}
	}
	dedupePluginInstances(gdb)
	var n int64
	if err := gdb.Raw(`SELECT COUNT(*) FROM plugin_instances`).Scan(&n).Error; err != nil {
		t.Fatal(err)
	}
	if n != 3 {
		t.Errorf("无重复时不应删除任何行，剩 %d 行", n)
	}
}
