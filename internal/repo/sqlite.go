// Package repo 提供数据访问层 / data access layer with SQLite initialization.
package repo

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/code-revolution-org/openleaf/migrations"

	_ "modernc.org/sqlite"
)

const (
	dataDir = "data"
	dbFile  = "openleaf.db"
)

// Open initializes the SQLite database.
// If data/openleaf.db does not exist, create the data dir and run schema.sql;
// otherwise open it directly.
// Open 初始化数据库：库不存在时创建目录并执行建表，已存在则直接打开。
func Open(ctx context.Context) (*sql.DB, error) {
	dbPath := filepath.Join(dataDir, dbFile)

	exists, err := fileExists(dbPath)
	if err != nil {
		// 检查数据库文件是否存在时失败
		return nil, fmt.Errorf("repo: check db file: %w", err)
	}

	// 新建库前先确保 data 目录存在 / ensure the data dir exists before creating a new db
	if !exists {
		log.Printf("repo: db not found, creating %s", dbPath)
		if err := os.MkdirAll(dataDir, 0o755); err != nil {
			// 无法创建 data 目录
			return nil, fmt.Errorf("repo: create data dir: %w", err)
		}
	}

	// WAL 提升并发写性能，foreign_keys 保证外键约束生效
	// WAL for better write concurrency; foreign_keys to enforce constraints
	dsn := dbPath + "?_pragma=journal_mode(WAL)&_pragma=foreign_keys(1)"
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		// 打开数据库失败（驱动注册、DSN 格式等问题）
		return nil, fmt.Errorf("repo: open db: %w", err)
	}

	// SQLite 不支持多连接并发写，限制为单连接 / single conn: SQLite allows one concurrent writer
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	db.SetConnMaxIdleTime(0)

	if err := db.PingContext(ctx); err != nil {
		// 连接数据库失败（文件损坏、权限不足等）
		_ = db.Close()
		return nil, fmt.Errorf("repo: ping db: %w", err)
	}

	if !exists {
		if err := migrate(ctx, db); err != nil {
			_ = db.Close()
			return nil, err
		}
		log.Printf("repo: db initialized")
	}

	return db, nil
}

// migrate runs the embedded schema.sql inside a transaction.
// SQLite DDL is transactional, so a failure rolls back everything.
// migrate 在事务中执行内嵌的 schema.sql，失败整体回滚。
func migrate(ctx context.Context, db *sql.DB) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		// 开启事务失败
		return fmt.Errorf("repo: begin migration tx: %w", err)
	}
	// 提交后 Rollback 返回 ErrTxDone，可安全忽略 / safe no-op after commit
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(ctx, migrations.Schema); err != nil {
		// 执行建表 SQL 失败
		return fmt.Errorf("repo: exec schema: %w", err)
	}

	if err := tx.Commit(); err != nil {
		// 提交事务失败
		return fmt.Errorf("repo: commit migration tx: %w", err)
	}
	return nil
}

// fileExists reports whether the file exists.
// fileExists 判断文件是否存在。
func fileExists(path string) (bool, error) {
	_, err := os.Stat(path)
	if err == nil {
		return true, nil
	}
	if os.IsNotExist(err) {
		return false, nil
	}
	return false, err
}
