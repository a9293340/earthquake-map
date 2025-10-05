package health

import (
	"time"

	"earthquake-visualization/internal/config"
)

type HealthStatus string

const (
	StatusHealthy   HealthStatus = "healthy"
	StatusUnhealthy HealthStatus = "unhealthy"
	StatusDegraded  HealthStatus = "degraded"
	StatusUnknown   HealthStatus = "unknown"
)

type SystemInfo struct {
	CPUUsage     float64       `json:"cpu_usage"`
	MemoryUsage  float64       `json:"memory_usage"`
	DiskUsage    float64       `json:"disk_usage"`
	NetworkUsage float64       `json:"network_usage"`
	Uptime       time.Duration `json:"uptime" swaggertype:"integer"`
}

type ConfigInfo struct {
	Environment string                 `json:"environment"`
	LogLevel    string                 `json:"log_level"`
	DbInfo      *config.DatabaseConfig `json:"db_info,omitempty"`     // 使用指標，可選顯示
	ServerInfo  *config.ServerConfig   `json:"server_info,omitempty"` // 使用指標，可選顯示
}

type HealthCheck struct {
	Name      string                 `json:"name"`
	Status    HealthStatus           `json:"status"`
	Message   string                 `json:"message"`
	Duration  time.Duration          `json:"duration" swaggertype:"integer"`
	CheckedAt time.Time              `json:"checked_at"`
	Details   map[string]interface{} `json:"details,omitempty"`
}

// HealthResponse 健康檢查回應
// @Description 健康檢查的完整回應資料
type HealthResponse struct {
	Status      HealthStatus           `json:"status" example:"healthy" enums:"healthy,unhealthy,degraded,unknown"`
	Timestamp   time.Time              `json:"timestamp" example:"2025-01-28T00:28:00Z"`
	Duration    time.Duration          `json:"duration" swaggertype:"integer" example:"1200000000"`
	Version     string                 `json:"version,omitempty" example:"1.0.0-dev"`
	Environment string                 `json:"environment" example:"development"`
	Checks      map[string]HealthCheck `json:"checks"`
	System      *SystemInfo            `json:"system,omitempty"` // 可選顯示
	Config      *ConfigInfo            `json:"config,omitempty"` // 可選顯示
}

// ErrorResponse 錯誤回應格式
// @Description API 錯誤回應的標準格式
type ErrorResponse struct {
	Success   bool   `json:"success" example:"false"`
	Error     string `json:"error" example:"Unauthorized debug access"`
	Details   string `json:"details,omitempty" example:"Invalid debug key provided"`
	Timestamp string `json:"timestamp" example:"2025-01-28T00:27:00Z"`
}
