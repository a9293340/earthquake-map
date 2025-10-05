package health

import (
	"context"
	"fmt"
	"time"

	"github.com/shirou/gopsutil/v3/cpu"
	"github.com/shirou/gopsutil/v3/disk"
	"github.com/shirou/gopsutil/v3/mem"

	"earthquake-visualization/internal/config"
	"earthquake-visualization/internal/database"
	"earthquake-visualization/internal/logger"
)

type HealthService interface {
	BasicHealthCheck(ctx context.Context) (*HealthResponse, error)
	DetailedHealthCheck(ctx context.Context) (*HealthResponse, error)
	DebugHealthCheck(ctx context.Context) (*HealthResponse, error)
}

type HealthServiceImpl struct {
	config *config.Config
	logger logger.Logger
	db     *database.DB
}

var startTime = time.Now()

func NewHealthService(config *config.Config, logger logger.Logger, db *database.DB) HealthService {
	return &HealthServiceImpl{config: config, logger: logger, db: db}
}

func (s *HealthServiceImpl) BasicHealthCheck(ctx context.Context) (*HealthResponse, error) {
	start := time.Now()

	checkList := make(map[string]HealthCheck)

	checkList["app"] = HealthCheck{
		Name:      "application",
		Status:    StatusHealthy,
		Message:   "Application is running",
		Duration:  time.Since(start),
		CheckedAt: time.Now(),
	}

	return &HealthResponse{
		Status:      StatusHealthy,
		Timestamp:   time.Now(),
		Duration:    time.Since(start),
		Version:     "1.0.0-dev",
		Environment: s.config.Server.Environment,
		Checks:      checkList,
	}, nil
}

func (s *HealthServiceImpl) DetailedHealthCheck(ctx context.Context) (*HealthResponse, error) {
	start := time.Now()

	// 1. 複用基本檢查
	basicResponse, err := s.BasicHealthCheck(ctx)
	if err != nil {
		return nil, err
	}

	// 2. 添加資料庫檢查
	dbCheck := s.checkDatabase(ctx)
	basicResponse.Checks["database"] = dbCheck

	// 3. 添加系統資源資訊
	systemInfo := s.collectSystemInfo()
	basicResponse.System = systemInfo

	// 4. 添加配置資訊
	configInfo := &ConfigInfo{
		Environment: s.config.Server.Environment,
		LogLevel:    s.config.Logging.Level,
		// DbInfo 和 ServerInfo 保持 nil（不在 detailed 中顯示）
	}
	basicResponse.Config = configInfo

	// 5. 更新整體狀態和時間
	basicResponse.Duration = time.Since(start)

	// 6. 根據各項檢查結果決定整體狀態
	basicResponse.Status = s.calculateOverallStatus(basicResponse.Checks)

	return basicResponse, nil
}

func (s *HealthServiceImpl) DebugHealthCheck(ctx context.Context) (*HealthResponse, error) {
	start := time.Now()

	detailedResponse, err := s.DetailedHealthCheck(ctx)
	if err != nil {
		return nil, err
	}

	if detailedResponse.Config != nil {
		detailedResponse.Config.DbInfo = &s.config.Database
		detailedResponse.Config.ServerInfo = &s.config.Server
	}

	detailedResponse.Duration = time.Since(start)
	return detailedResponse, nil
}

func (s *HealthServiceImpl) checkDatabase(ctx context.Context) HealthCheck {
	start := time.Now()

	err := s.db.QuickHealthCheck(ctx)

	if err != nil {
		return HealthCheck{
			Name:      "database",
			Status:    StatusUnhealthy,
			Message:   fmt.Sprintf("Database connection failed: %v", err),
			Duration:  time.Since(start),
			CheckedAt: time.Now(),
		}
	}

	return HealthCheck{
		Name:      "database",
		Status:    StatusHealthy,
		Message:   "Database connection is healthy",
		Duration:  time.Since(start),
		CheckedAt: time.Now(),
	}
}

func (s *HealthServiceImpl) collectSystemInfo() *SystemInfo {

	cpuPercent, err := cpu.Percent(time.Second, false)
	cpuUsage := 0.0
	if err == nil && len(cpuPercent) > 0 {
		cpuUsage = cpuPercent[0]
	}

	memInfo, err := mem.VirtualMemory()
	memUsage := 0.0
	if err == nil {
		memUsage = memInfo.UsedPercent
	}

	diskInfo, err := disk.Usage("/")
	diskUsage := 0.0
	if err == nil {
		diskUsage = diskInfo.UsedPercent
	}

	return &SystemInfo{
		CPUUsage:     cpuUsage,
		MemoryUsage:  memUsage,
		DiskUsage:    diskUsage,
		NetworkUsage: 0.0,                   // 暫時設為 0，網路使用率需要複雜計算
		Uptime:       time.Since(startTime), // 需要定義 startTime 全域變數
	}
}

func (s *HealthServiceImpl) calculateOverallStatus(checks map[string]HealthCheck) HealthStatus {
	for _, check := range checks {
		if check.Status == StatusUnhealthy {
			return StatusUnhealthy
		}
		if check.Status == StatusDegraded {
			return StatusDegraded
		}
	}
	return StatusHealthy
}
