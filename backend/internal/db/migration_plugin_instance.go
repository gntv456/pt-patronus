// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

package db

import (
	"log"

	"github.com/hxpt/ptpatronus/internal/db/models"
	"gorm.io/gorm"
)

// migratePluginInstanceUniqueV1 回收被唯一索引取代的旧普通索引 idx_plugin_inst。
//
// 它与 uk_plugin_inst 覆盖同一组列 (plugin_id, instance_key)，功能是后者的子集，
// 留着只多一份写放大。迁移放在 RunMigrations 而不是上面的预修复里：预修复跑在
// AutoMigrate 之前，那时 uk_plugin_inst 还没建，先删旧索引会留一段两者皆无的窗口。
//
// 幂等：索引已不在就返回。没有表（全新库未启用插件实例）按 v2/v3 的宽容语义跳过。
func migratePluginInstanceUniqueV1(tx *gorm.DB) error {
	if !tx.Migrator().HasTable(&models.PluginInstance{}) {
		return nil
	}
	const old = "idx_plugin_inst"
	if !tx.Migrator().HasIndex(&models.PluginInstance{}, old) {
		return nil
	}
	if err := tx.Migrator().DropIndex(&models.PluginInstance{}, old); err != nil {
		// 删不掉不影响正确性（唯一索引已在），只告警。
		log.Printf("[WARN] 插件分身旧索引 idx_plugin_inst 回收失败: %v", err)
	}
	return nil
}

// dedupePluginInstances 在 AutoMigrate 之前清掉 plugin_instances 里的同名实例。
//
// 为什么必须在 AutoMigrate 之前：PluginInstance 的 (plugin_id, instance_key)
// 现在带 uniqueIndex 标签，AutoMigrate 会据此建唯一索引。老库若已有重复行，
// 建索引直接失败——而 AutoMigrate 是在 db.Open 里跑的，后果是后端起不来，
// 用户被锁在门外，连后面那条「去重」迁移都执行不到。
// 实测（SQLite + 本仓 GORM）：有重复行时 AutoMigrate 报
// "UNIQUE constraint failed"，去重后重跑即恢复。
//
// 重复行怎么来的：这个唯一性此前只有应用层「先查后建」把守，两个并发请求
// 都能通过查重。保留 id 最小的一条（最先建的），口径同 site / brush_flow_seeds 去重。
//
// 没有表（全新库）时跳过；去重失败只告警不阻断——此时若真有重复行，
// AutoMigrate 会带着明确的约束错误失败，比在这里吞掉更好定位。
func dedupePluginInstances(db *gorm.DB) {
	if !db.Migrator().HasTable("plugin_instances") {
		return
	}
	res := db.Exec(`DELETE FROM plugin_instances WHERE id NOT IN (
		SELECT MIN(id) FROM plugin_instances GROUP BY plugin_id, instance_key
	)`)
	if res.Error != nil {
		log.Printf("[WARN] 插件分身去重跳过（不阻断启动）: %v", res.Error)
		return
	}
	if res.RowsAffected > 0 {
		log.Printf("[INFO] 插件分身去重：移除 %d 条同名实例（保留最先创建的）",
			res.RowsAffected)
	}
}
