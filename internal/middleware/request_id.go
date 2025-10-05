package middleware

import (
	"fmt"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"earthquake-visualization/internal/logger"
)

// 生成 Request ID
func generateRequestID() string {
	id := uuid.New()

	return fmt.Sprintf("%s%s%s", RequestIDPrefix, RequestIDSeparator, id.String())
}

// RequestID 返回一個 Request ID 中間件
// 這個中間件會：
// 1. 檢查請求中是否已有 Request ID
// 2. 如果沒有，生成一個新的 Request ID
// 3. 將 Request ID 存入 Context 供後續使用
// 4. 在回應 Header 中返回 Request ID
func RequestID() gin.HandlerFunc {
	return func(c *gin.Context) {
		requestID := c.GetHeader(RequestIDHeader)

		if requestID == "" {
			requestID = generateRequestID()
		}

		c.Set(string(RequestIDKey), requestID)
		c.Header(RequestIDHeader, requestID)

		c.Next()
	}
}

// GetRequestIDFromContext 從 Gin Context 中獲取 Request ID
// 如果沒有找到 Request ID，返回空字串
func GetRequestIDFromContext(c *gin.Context) string {
	if RequestID, exists := c.Get(string(RequestIDKey)); exists {
		if id, ok := RequestID.(string); ok {
			return id
		}
	}

	return ""
}

// NewLoggerWithRequestID 建立一個包含 Request ID 的 Logger
// 這是一個便利函數，自動從 Gin Context 中提取 Request ID
func NewLoggerWithRequestID(c *gin.Context, baseLogger logger.Logger) logger.Logger {
	requestID := GetRequestIDFromContext(c)
	if requestID != "" {
		return baseLogger.WithRequestID(requestID)
	}
	return baseLogger
}
