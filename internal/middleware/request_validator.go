package middleware

import (
	"bytes"
	"io"
	"net/http"
	"slices"
	"strings"

	"github.com/gin-gonic/gin"

	"earthquake-visualization/internal/logger"
)

// ValidationConfig 驗證配置
type ValidationConfig struct {
	// RequireJSON 是否要求 JSON 格式
	RequireJSON bool
	// MaxBodySize 最大請求體大小 (bytes)
	MaxBodySize int64
	// SanitizeHTML 是否清理 HTML 標籤
	SanitizeHTML bool
	// CheckSQL 是否檢查 SQL 注入
	CheckSQL bool
	// AllowedMethods 允許的 HTTP 方法
	AllowedMethods []string
}

// DefaultValidationConfig 預設驗證配置
func DefaultValidationConfig() ValidationConfig {
	return ValidationConfig{
		RequireJSON:    true,
		MaxBodySize:    1024 * 1024, // 1MB
		SanitizeHTML:   true,
		CheckSQL:       true,
		AllowedMethods: []string{"GET", "POST", "PUT", "DELETE"},
	}
}

// RequestValidator 創建請求驗證中間件
func RequestValidator(appLogger logger.Logger, config ValidationConfig) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctxLogger := appLogger.WithContext(c.Request.Context())
		requestID := GetRequestIDFromContext(c)

		// TODO: 實作驗證邏輯
		// 1.HTTP 方法檢查
		if len(config.AllowedMethods) > 0 {
			allowed := slices.Contains(config.AllowedMethods, c.Request.Method)

			if !allowed {
				ctxLogger.Warn("Method not allowed", logger.String("method", c.Request.Method), logger.String("request_id", requestID))
				c.JSON(http.StatusMethodNotAllowed, gin.H{"error": "Method not allowed"})
				c.Abort()
				return
			}
		}

		// 2.請求體大小檢查
		if config.MaxBodySize > 0 && c.Request.ContentLength > config.MaxBodySize {
			ctxLogger.Warn("Request body size exceeds the limit", logger.String("request_id", requestID), logger.Int64("max_body_size", config.MaxBodySize), logger.Int64("content_length", c.Request.ContentLength))
			c.JSON(http.StatusRequestEntityTooLarge, gin.H{"error": "Request body size exceeds the limit"})
			c.Abort()
			return
		}

		// 3.JSON 格式驗證
		if config.RequireJSON && c.Request.Header.Get("Content-Type") != "application/json" {
			ctxLogger.Warn("Request content type is not JSON", logger.String("request_id", requestID), logger.String("content_type", c.Request.Header.Get("Content-Type")))
			c.JSON(http.StatusUnsupportedMediaType, gin.H{"error": "Request content type is not JSON"})
			c.Abort()
			return
		}

		// 4.安全性檢查 (XSS, SQL 注入)
		if config.CheckSQL || config.SanitizeHTML {
			body, err := io.ReadAll(c.Request.Body)
			if err != nil {
				ctxLogger.Error("Failed to read request body", logger.String("request_id", requestID), logger.Error(err))
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to read request body"})
				c.Abort()
				return
			}
			c.Request.Body = io.NopCloser(bytes.NewBuffer(body))

			bodyString := string(body)

			if containsDangerousPatterns(bodyString, config) {
				ctxLogger.Warn("Dangerous patterns found in request body", logger.String("request_id", requestID), logger.String("body", bodyString))
				c.JSON(http.StatusBadRequest, gin.H{"error": "Dangerous patterns found in request body"})
				c.Abort()
				return
			}

		}

		c.Next()
	}
}

func containsDangerousPatterns(content string, config ValidationConfig) bool {
	content = strings.ToLower(content)

	// XSS 檢查
	if config.SanitizeHTML {
		xssPatterns := []string{"<script", "javascript:", "onerror=", "onload="}
		for _, pattern := range xssPatterns {
			if strings.Contains(content, pattern) {
				return true
			}
		}
	}

	// SQL 注入檢查
	if config.CheckSQL {
		sqlPatterns := []string{"union select", "drop table", "delete from", "insert into"}
		for _, pattern := range sqlPatterns {
			if strings.Contains(content, pattern) {
				return true
			}
		}
	}

	return false
}
