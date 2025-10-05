package database

import (
	"context"
	"fmt"
	"time"
)

// HealthStatus 健康檢查狀態
type HealthStatus struct {
	Status      string          `json:"status"`
	Database    string          `json:"database"`
	Ping        time.Duration   `json:"ping_ms"`
	Connections ConnectionStats `json:"connections"`
	PostGIS     PostGISInfo     `json:"postgis"`
	Error       string          `json:"error,omitempty"`
}

// ConnectionStats 連線統計
type ConnectionStats struct {
	OpenConnections int `json:"open"`
	InUse           int `json:"in_use"`
	Idle            int `json:"idle"`
	MaxOpen         int `json:"max_open"`
	MaxIdle         int `json:"max_idle"`
}

// PostGISInfo PostGIS 資訊
type PostGISInfo struct {
	Version   string `json:"version"`
	Available bool   `json:"available"`
}

// HealthCheck 執行完整的健康檢查
func (db *DB) HealthCheck(ctx context.Context) *HealthStatus {
	status := &HealthStatus{
		Status:   "healthy",
		Database: fmt.Sprintf("%s:%d/%s", db.config.Host, db.config.Port, db.config.DBName),
	}

	// 1. 測試基本連線
	start := time.Now()
	if err := db.PingContext(ctx); err != nil {
		status.Status = "unhealthy"
		status.Error = fmt.Sprintf("ping failed: %v", err)
		return status
	}
	status.Ping = time.Since(start)

	// 2. 取得連線統計
	stats := db.GetStats()
	status.Connections = ConnectionStats{
		OpenConnections: stats.OpenConnections,
		InUse:           stats.InUse,
		Idle:            stats.Idle,
		MaxOpen:         25,
		MaxIdle:         5,
	}

	// 3. 檢查 PostGIS
	status.PostGIS = db.checkPostGIS(ctx)

	return status
}

// checkPostGIS 檢查 PostGIS 擴充
func (db *DB) checkPostGIS(ctx context.Context) PostGISInfo {
	info := PostGISInfo{Available: false}

	query := "SELECT PostGIS_Version()"
	var version string

	err := db.QueryRowContext(ctx, query).Scan(&version)
	if err != nil {
		return info
	}

	info.Version = version
	info.Available = true
	return info
}

// QuickHealthCheck 快速健康檢查（只測試連線）
func (db *DB) QuickHealthCheck(ctx context.Context) error {
	return db.PingContext(ctx)
}

// IsHealthy 簡單的健康狀態檢查
func (db *DB) IsHealthy(ctx context.Context) bool {
	return db.QuickHealthCheck(ctx) == nil
}
