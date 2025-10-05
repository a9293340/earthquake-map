package logger

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"sync"
	"time"
)

// LogEntry 日誌條目結構
// 定義了結構化日誌的標準格式，便於解析和搜索
type LogEntry struct {
	Timestamp string                 `json:"timestamp"`            // ISO 8601 格式時間戳
	Level     string                 `json:"level"`                // 日誌等級
	Message   string                 `json:"message"`              // 日誌訊息
	Service   string                 `json:"service,omitempty"`    // 服務名稱
	RequestID string                 `json:"request_id,omitempty"` // 請求 ID
	UserID    string                 `json:"user_id,omitempty"`    // 用戶 ID
	Fields    map[string]interface{} `json:"fields,omitempty"`     // 額外欄位
}

// StructuredLogger 結構化日誌實作
// 實作 Logger 介面，提供 JSON 格式的結構化日誌輸出
type StructuredLogger struct {
	writer    io.Writer              // 輸出目標（控制台、檔案等）
	minLevel  LogLevel               // 最低日誌等級
	service   string                 // 服務名稱
	requestID string                 // 請求 ID
	userID    string                 // 用戶 ID
	fields    map[string]interface{} // 預設欄位
	mutex     sync.Mutex             // 併發安全保護
}

// LoggerConfig 日誌配置
type LoggerConfig struct {
	Level   string `json:"level"`   // 日誌等級：debug, info, warn, error
	Format  string `json:"format"`  // 輸出格式：json, text
	Output  string `json:"output"`  // 輸出目標：stdout, stderr, file
	Service string `json:"service"` // 服務名稱
}

// NewStructuredLogger 建立新的結構化日誌實例
// 根據配置建立 Logger，支援不同的輸出目標和等級
func NewStructuredLogger(config LoggerConfig) Logger {
	logger := &StructuredLogger{
		writer:   getWriter(config.Output),
		minLevel: parseLogLevel(config.Level),
		service:  config.Service,
		fields:   make(map[string]interface{}),
	}

	return logger
}

// === Logger 介面實作 ===

// Debug 記錄除錯等級日誌
func (l *StructuredLogger) Debug(msg string, fields ...Field) {
	l.log(DebugLevel, msg, fields...)
}

// Info 記錄資訊等級日誌
func (l *StructuredLogger) Info(msg string, fields ...Field) {
	l.log(InfoLevel, msg, fields...)
}

// Warn 記錄警告等級日誌
func (l *StructuredLogger) Warn(msg string, fields ...Field) {
	l.log(WarnLevel, msg, fields...)
}

// Error 記錄錯誤等級日誌
func (l *StructuredLogger) Error(msg string, fields ...Field) {
	l.log(ErrorLevel, msg, fields...)
}

// WithContext 建立帶有上下文的 Logger
// 從 context 中提取請求相關資訊
func (l *StructuredLogger) WithContext(ctx context.Context) Logger {
	newLogger := l.clone()

	// 嘗試從 context 中提取請求 ID
	if requestID := getRequestIDFromContext(ctx); requestID != "" {
		newLogger.requestID = requestID
	}

	// 嘗試從 context 中提取用戶 ID
	if userID := getUserIDFromContext(ctx); userID != "" {
		newLogger.userID = userID
	}

	return newLogger
}

// WithFields 建立帶有預設欄位的 Logger
func (l *StructuredLogger) WithFields(fields ...Field) Logger {
	newLogger := l.clone()

	// 合併欄位
	for _, field := range fields {
		newLogger.fields[field.Key] = field.Value
	}

	return newLogger
}

// WithRequestID 建立帶有請求 ID 的 Logger
func (l *StructuredLogger) WithRequestID(requestID string) Logger {
	newLogger := l.clone()
	newLogger.requestID = requestID
	return newLogger
}

// WithUserID 建立帶有用戶 ID 的 Logger
func (l *StructuredLogger) WithUserID(userID string) Logger {
	newLogger := l.clone()
	newLogger.userID = userID
	return newLogger
}

// WithService 建立帶有服務名稱的 Logger
func (l *StructuredLogger) WithService(serviceName string) Logger {
	newLogger := l.clone()
	newLogger.service = serviceName
	return newLogger
}

// === 內部實作方法 ===

// log 核心日誌記錄方法
// 處理日誌等級過濾、格式化和輸出
func (l *StructuredLogger) log(level LogLevel, msg string, fields ...Field) {
	// 檢查日誌等級
	if level < l.minLevel {
		return
	}

	// 建立日誌條目
	entry := LogEntry{
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		Level:     level.String(),
		Message:   msg,
		Service:   l.service,
		RequestID: l.requestID,
		UserID:    l.userID,
		Fields:    make(map[string]interface{}),
	}

	// 合併預設欄位
	for key, value := range l.fields {
		entry.Fields[key] = value
	}

	// 合併當前欄位
	for _, field := range fields {
		entry.Fields[field.Key] = field.Value
	}

	// 如果沒有額外欄位，移除空的 Fields
	if len(entry.Fields) == 0 {
		entry.Fields = nil
	}

	// 序列化並輸出
	l.writeEntry(entry)
}

// writeEntry 寫入日誌條目
// 處理 JSON 序列化和併發安全寫入
func (l *StructuredLogger) writeEntry(entry LogEntry) {
	l.mutex.Lock()
	defer l.mutex.Unlock()

	// JSON 序列化
	data, err := json.Marshal(entry)
	if err != nil {
		// 如果序列化失敗，輸出簡單格式
		fmt.Fprintf(l.writer, "[%s] %s %s: %s\n",
			entry.Timestamp, entry.Level, entry.Service, entry.Message)
		return
	}

	// 寫入 JSON 格式日誌
	fmt.Fprintln(l.writer, string(data))
}

// clone 複製 Logger 實例
// 用於建立帶有不同上下文的 Logger
func (l *StructuredLogger) clone() *StructuredLogger {
	newFields := make(map[string]interface{})
	for key, value := range l.fields {
		newFields[key] = value
	}

	return &StructuredLogger{
		writer:    l.writer,
		minLevel:  l.minLevel,
		service:   l.service,
		requestID: l.requestID,
		userID:    l.userID,
		fields:    newFields,
	}
}

// === 輔助函數 ===

// parseLogLevel 解析日誌等級字串
func parseLogLevel(level string) LogLevel {
	switch level {
	case "debug":
		return DebugLevel
	case "info":
		return InfoLevel
	case "warn":
		return WarnLevel
	case "error":
		return ErrorLevel
	default:
		return InfoLevel // 預設為 Info 等級
	}
}

// getWriter 根據配置獲取輸出目標
func getWriter(output string) io.Writer {
	switch output {
	case "stdout":
		return os.Stdout
	case "stderr":
		return os.Stderr
	case "file":
		// TODO: 實作檔案輸出，目前先使用 stdout
		return os.Stdout
	default:
		return os.Stdout
	}
}

// === Context 輔助函數 ===

// Context 鍵定義
type contextKey string

const (
	requestIDKey contextKey = "request_id"
	userIDKey    contextKey = "user_id"
)

// getRequestIDFromContext 從 context 中提取請求 ID
func getRequestIDFromContext(ctx context.Context) string {
	if ctx == nil {
		return ""
	}

	if requestID, ok := ctx.Value(requestIDKey).(string); ok {
		return requestID
	}

	return ""
}

// getUserIDFromContext 從 context 中提取用戶 ID
func getUserIDFromContext(ctx context.Context) string {
	if ctx == nil {
		return ""
	}

	if userID, ok := ctx.Value(userIDKey).(string); ok {
		return userID
	}

	return ""
}

// WithRequestIDContext 將請求 ID 添加到 context
func WithRequestIDContext(ctx context.Context, requestID string) context.Context {
	return context.WithValue(ctx, requestIDKey, requestID)
}

// WithUserIDContext 將用戶 ID 添加到 context
func WithUserIDContext(ctx context.Context, userID string) context.Context {
	return context.WithValue(ctx, userIDKey, userID)
}
