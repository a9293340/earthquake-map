package health

import (
	"fmt"

	"github.com/gin-gonic/gin"

	"earthquake-visualization/internal/app"
	"earthquake-visualization/internal/config"
	"earthquake-visualization/internal/database"
	"earthquake-visualization/internal/logger"
)

type HealthModule struct {
	db     *database.DB
	logger logger.Logger
	cfg    *config.Config
}

func NewHealthModule(db *database.DB, logger logger.Logger, cfg *config.Config) *HealthModule {
	return &HealthModule{db: db, logger: logger, cfg: cfg}
}

// Name 返回模組名稱
func (m *HealthModule) Name() string {
	return "health"
}

// RegisterServices 註冊服務
func (m *HealthModule) RegisterServices(container *app.Container) error {

	container.Register("healthService", &app.ServiceFactory{
		Factory: func(c *app.Container) any {
			return NewHealthService(m.cfg, m.logger, m.db)
		},
		Lifecycle: app.Singleton,
	})

	healthService, err := app.ResolveAs[HealthService](container, "healthService")
	if err != nil {
		return fmt.Errorf("failed to resolve healthService: %w", err)
	}

	container.Register("healthHandler", &app.ServiceFactory{
		Factory: func(c *app.Container) any {
			return NewHealthHandler(healthService, m.cfg, m.logger)
		},
		Lifecycle: app.Singleton,
	})

	return nil
}

// RegisterRoutes 註冊路由
func (m *HealthModule) RegisterRoutes(router gin.IRouter, container *app.Container) error {
	healthHandler, err := app.ResolveAs[*HealthHandler](container, "healthHandler")
	if err != nil {
		return fmt.Errorf("failed to resolve healthHandler: %w", err)
	}

	RegisterRoutes(router, healthHandler)
	return nil
}

// Initialize 初始化模組
func (m *HealthModule) Initialize() error {

	// 檢查 logger
	if m.logger == nil {
		return fmt.Errorf("logger is nil")
	}

	m.logger.Info("Initializing health module")

	if m.cfg == nil {
		return fmt.Errorf("config is nil")
	}

	if err := m.db.Ping(); err != nil {
		return fmt.Errorf("failed to ping database: %w", err)
	}

	m.logger.Info("Health module initialized")
	return nil
}

// Shutdown 關閉模組
func (m *HealthModule) Shutdown() error {
	m.logger.Info("Shutting down health module")

	m.logger.Info("Health module shut down")
	return nil
}

// HealthCheck 健康檢查
func (m *HealthModule) HealthCheck() error {
	m.logger.Info("Checking health of health module")
	if err := m.db.Ping(); err != nil {
		return fmt.Errorf("failed to ping database: %w", err)
	}
	m.logger.Info("Health module is healthy")
	return nil
}
