package common

import (
	"github.com/gin-gonic/gin"

	"earthquake-visualization/internal/app"
)

// Module 定義所有業務模組必須實作的介面
type Module interface {
	// 模組識別 - 返回模組名稱
	Name() string
	// 註冊服務 - 每個模組負責註冊自己的服務
	RegisterServices(container *app.Container) error
	// 路由註冊 - 每個模組負責註冊自己的路由
	// 使用 gin.IRouter 介面支援 Engine 和 RouterGroup
	RegisterRoutes(router gin.IRouter, container *app.Container) error

	// 生命週期管理
	Initialize() error // 模組初始化（連接檢查、預載入等）
	Shutdown() error   // 優雅關閉（清理資源、關閉連接等）

	// 健康檢查 - 用於監控和診斷
	HealthCheck() error
}
