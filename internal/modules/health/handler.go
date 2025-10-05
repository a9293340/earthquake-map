package health

import (
	"context"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"

	"earthquake-visualization/internal/config"
	"earthquake-visualization/internal/logger"
)

type HealthHandler struct {
	service HealthService
	config  *config.Config
	logger  logger.Logger
}

// NewHealthHandler 建立新的健康檢查處理器
func NewHealthHandler(service HealthService, config *config.Config, logger logger.Logger) *HealthHandler {
	return &HealthHandler{service: service, config: config, logger: logger}
}

// HealthCheck 健康檢查端點
// @Summary 應用程式健康檢查
// @Description 執行應用程式健康檢查，支援三種模式：basic（基本）、detailed（詳細）、debug（除錯）
// @Tags Health
// @Accept json
// @Produce json
// @Param mode query string false "檢查模式" Enums(basic, detailed, debug) default(basic) example(basic)
// @Param debugKey query string false "Debug 存取密鑰（mode=debug 時必填）" example(admin123)
// @Success 200 {object} HealthResponse "健康檢查成功"
// @Success 503 {object} HealthResponse "服務不健康"
// @Failure 403 {object} map[string]interface{} "Debug 權限不足"
// @Failure 500 {object} map[string]interface{} "內部伺服器錯誤"
// @Router /api/v1/health [get]
func (h *HealthHandler) HealthCheck(c *gin.Context) {

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	mode := c.Query("mode")

	var response *HealthResponse
	var err error

	switch mode {
	case "detailed":
		response, err = h.service.DetailedHealthCheck(ctx)
	case "debug":
		key := c.Query("debugKey")
		if !h.validateDebugAccess(key) {
			h.logger.Warn("Unauthorized debug access", logger.String("debugKey", key))
			c.JSON(http.StatusForbidden, gin.H{"error": "Access denied"})
			return

		} else {
			response, err = h.service.DebugHealthCheck(ctx)
		}
	default:
		response, err = h.service.BasicHealthCheck(ctx)
	}

	if err != nil {
		h.logger.Error("Health check failed", logger.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Health check failed"})
		return
	}

	c.JSON(h.getHTTPStatus(response.Status), response)
}

// validateDebugAccess 驗證 Debug 存取權限
func (h *HealthHandler) validateDebugAccess(debugKey string) bool {
	// 從環境變數讀取 Debug 密鑰，提供預設值作為開發環境後備
	key := os.Getenv("HEALTH_CHECK_KEY")
	if key == "" {
		// 開發環境預設值，生產環境應該設定環境變數
		key = "admin123"
		h.logger.Warn("Using default debug key, set HEALTH_CHECK_KEY environment variable for production")
	}

	// 防止空密鑰攻擊
	if debugKey == "" || key == "" {
		return false
	}

	return debugKey == key
}

// getHTTPStatus 根據健康狀態回傳 HTTP 狀態碼
func (h *HealthHandler) getHTTPStatus(healthStatus HealthStatus) int {
	switch healthStatus {
	case StatusHealthy, StatusDegraded:
		return http.StatusOK
	case StatusUnhealthy:
		return http.StatusServiceUnavailable
	default:
		return http.StatusInternalServerError
	}
}
