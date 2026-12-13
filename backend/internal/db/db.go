// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The PTPatronus Authors

// Package db initializes the GORM connection and runs auto-migration.
package db

import (
	"fmt"
	"log"
	"os"
	"time"

	"github.com/glebarez/sqlite"
	"github.com/hxpt/ptpatronus/internal/core/config"
	"github.com/hxpt/ptpatronus/internal/db/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// Open initializes the DB connection based on cfg.DBType and auto-migrates core models.
// SQLite uses the pure-Go glebarez driver (no CGO), keeping the build single-binary.
func Open(cfg *config.Config) (*gorm.DB, error) {
	gormCfg := &gorm.Config{
		// IgnoreRecordNotFoundError：本仓库大量使用「先 First 再判 ErrRecordNotFound 决定插/更」
		// （如 SystemConfig.Set 的 upsert、Get 的读默认空值）模式，这类 NotFound 都是良性的。
		// GORM 默认 logger 会把它当告警以红色打印（吓人噪音，如 systemconfig.go:37 record not found），
		// 全局静默；真实 DB 错误（连接/约束/语法）仍照常打印。
		Logger: logger.New(
			log.New(os.Stdout, "", log.LstdFlags),
			logger.Config{
				SlowThreshold:             200 * time.Millisecond,
				LogLevel:                  logger.Warn,
				IgnoreRecordNotFoundError: true,
				Colorful:                  true,
			},
		),
	}

	var (
		db  *gorm.DB
		err error
	)
	switch cfg.DBType {
	case "postgres", "postgresql":
		if cfg.DSN == "" {
			return nil, fmt.Errorf("DATABASE_URL is required when DB_TYPE=postgres")
		}
		db, err = gorm.Open(postgres.Open(cfg.DSN), gormCfg)
	default: // sqlite
		// WAL + busy_timeout + synchronous=NORMAL：并发写下避免 database is locked。
		// glebarez/sqlite 默认 rollback-journal + synchronous=FULL + busy_timeout=0，
		// 在 monitor(每10s写)/automation(cron写) 并发时会静默丢数据（service 层吞错）。
		dsn := cfg.SQLitePath() + "?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)&_pragma=synchronous(NORMAL)"
		db, err = gorm.Open(sqlite.Open(dsn), gormCfg)
	}
	if err != nil {
		return nil, fmt.Errorf("open db: %w", err)
	}

	// 连接池配置：database/sql 默认 MaxOpenConns=0（无限制），高并发采集（monitor 10s + automation cron）
	// 会瞬间打开上百连接打爆 PostgreSQL max_connections（默认 100）；SQLite 多写连接则增加锁争用。
	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("get underlying sql db: %w", err)
	}
	if cfg.DBType == "postgres" || cfg.DBType == "postgresql" {
		sqlDB.SetMaxOpenConns(25)
		sqlDB.SetMaxIdleConns(10)
		sqlDB.SetConnMaxLifetime(30 * time.Minute)
	} else {
		// SQLite + WAL：读写并发。WAL 模式下读不阻塞写、写不阻塞读，多连接并行
		// 提升并发吞吐（仪表盘读 + monitor 写 + cron 同时跑不再串行排队）。
		// busy_timeout=5000 兜底偶发写冲突（多连接同时写时等锁而非立即 locked）。
		sqlDB.SetMaxOpenConns(4)
		sqlDB.SetMaxIdleConns(2)
		sqlDB.SetConnMaxLifetime(30 * time.Minute)
	}

	// 迁移前为已有 SQLite 库做一致性快照（借鉴 MoviePilot V3「迁移前自动备份」）：
	// 升级失败或迁移回退时可回滚，避免 data 目录损坏导致站点凭据全部丢失。
	// 快照失败不阻断启动，仅告警——不让备份目录不可写把服务卡死。
	if cfg.DBType != "postgres" && cfg.DBType != "postgresql" {
		if err := snapshotBeforeMigration(db, cfg.DataDir, cfg.SQLitePath()); err != nil {
			log.Printf("[WARN] 迁移前数据库快照失败（不阻断启动）: %v", err)
		}
	}

	// 必须在 AutoMigrate 之前：老库里的同名分身会让唯一索引建不出来，
	// 而 AutoMigrate 失败等于后端起不来（详见 dedupePluginInstances）。
	dedupePluginInstances(db)

	if err := db.AutoMigrate(
		&models.User{}, &models.Site{}, &models.SiteStat{}, &models.SiteConnectivity{},
		&models.Downloader{}, &models.ActivationCode{}, &models.SystemConfig{},
		&models.PluginState{}, &models.PluginLog{}, &models.PluginKV{}, &models.PluginRelease{},
		&models.PluginInstall{}, &models.PluginFavorite{}, &models.PluginInstance{},
		&models.PosterCache{}, &models.CrossSeedSetting{}, &models.CrossSeedTask{},
		&models.FileStorage{}, &models.OpsCredential{}, &models.OpsConfig{}, &models.OpsConfigHistory{}, &models.RegistrationWatch{},
		&models.MonitorTarget{}, &models.MetricSnapshot{}, &models.MonitorAlert{},
		&models.OpsCommandRun{}, &models.OpsCommandRunTarget{},
		&models.SSHHostKey{}, &models.Agent{}, &models.AssessmentTask{}, &models.Medal{},
		&models.Notice{}, &models.Subscription{}, &models.SubscriptionHit{},
		&models.CheckinRecord{},
		&models.Workflow{}, &models.WorkflowRun{}, &models.RssSubscription{}, &models.RssItem{},
		&models.Webhook{},
		&models.BrushFlowTask{}, &models.BrushFlowSeed{},
		&models.ContractRule{},
		&models.MediaServer{},
		&models.CloudDrive{}, &models.StrmRule{}, &models.StrmRecord{}, &models.CloudTask{},
		&models.TransferHistory{}, &models.DownloadMediaLink{},
		&models.AgentConversation{}, &models.AgentMessage{},
		&models.UserPreference{},
		&models.HostThrottle{},
		&models.NoticeOutbox{}, &models.NoticeSilence{},
	); err != nil {
		return nil, fmt.Errorf("automigrate: %w", err)
	}

	if err := RunMigrations(db); err != nil {
		return nil, err
	}
	return db, nil
}
