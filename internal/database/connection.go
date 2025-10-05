package database

import (
	"database/sql"
	"fmt"
	"time"

	"earthquake-visualization/internal/config"

	_ "github.com/lib/pq" // PostgreSQL driver
)

type DB struct {
	*sql.DB
	config *config.DatabaseConfig
}

// Connect 建立資料庫連線
func Connect(cfg *config.DatabaseConfig) (*DB, error) {
	// 建構連線字串
	dsn := fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		cfg.Host, cfg.Port, cfg.User, cfg.Password, cfg.DBName, cfg.SSLMode,
	)

	// 開啟資料庫連線
	sqlDB, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	// 設定連線池參數
	sqlDB.SetMaxOpenConns(25)                 // 最大開啟連線數
	sqlDB.SetMaxIdleConns(5)                  // 最大閒置連線數
	sqlDB.SetConnMaxLifetime(5 * time.Minute) // 連線最大生命週期

	// 測試連線
	if err := sqlDB.Ping(); err != nil {
		sqlDB.Close()
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	db := &DB{
		DB:     sqlDB,
		config: cfg,
	}

	return db, nil
}

// Close 關閉資料庫連線
func (db *DB) Close() error {
	if db.DB != nil {
		return db.DB.Close()
	}
	return nil
}

// GetStats 取得連線池統計資訊
func (db *DB) GetStats() sql.DBStats {
	return db.DB.Stats()
}

// Config 取得資料庫配置
func (db *DB) Config() *config.DatabaseConfig {
	return db.config
}
