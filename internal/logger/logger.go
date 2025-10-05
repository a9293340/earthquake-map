package logger

import "context"

// LogLevel 日誌等級枚舉
type LogLevel int

const (
	// DebugLevel 除錯等級 - 詳細的除錯資訊
	DebugLevel LogLevel = iota
	// InfoLevel 資訊等級 - 一般資訊訊息
	InfoLevel
	// WarnLevel 警告等級 - 警告但不影響運行
	WarnLevel
	// ErrorLevel 錯誤等級 - 錯誤訊息，可能影響功能
	ErrorLevel
)

// String 實作 Stringer 介面，用於日誌等級的字串表示
func (l LogLevel) String() string {
	switch l {
	case DebugLevel:
		return "debug"
	case InfoLevel:
		return "info"
	case WarnLevel:
		return "warn"
	case ErrorLevel:
		return "error"
	default:
		return "unknown"
	}
}

// Field 結構化日誌欄位
// 用於在日誌中添加鍵值對資訊，便於後續搜索和分析
type Field struct {
	Key   string      `json:"key"`   // 欄位名稱
	Value interface{} `json:"value"` // 欄位值，支援任意類型
}

// Logger 結構化日誌介面
// 定義了企業級日誌系統的核心功能，支援結構化輸出、上下文追蹤等
type Logger interface {
	// === 基本日誌方法 ===

	// Debug 記錄除錯等級日誌
	// 用於詳細的除錯資訊，通常只在開發環境啟用
	Debug(msg string, fields ...Field)

	// Info 記錄資訊等級日誌
	// 用於一般的資訊訊息，如操作成功、狀態變更等
	Info(msg string, fields ...Field)

	// Warn 記錄警告等級日誌
	// 用於警告訊息，表示潛在問題但不影響正常運行
	Warn(msg string, fields ...Field)

	// Error 記錄錯誤等級日誌
	// 用於錯誤訊息，表示發生了影響功能的問題
	Error(msg string, fields ...Field)

	// === 上下文支援 ===

	// WithContext 建立帶有上下文的 Logger
	// 可以從 context 中提取請求 ID、用戶 ID 等資訊
	WithContext(ctx context.Context) Logger

	// WithFields 建立帶有預設欄位的 Logger
	// 用於在一系列相關操作中添加共同的上下文資訊
	WithFields(fields ...Field) Logger

	// === 請求追蹤支援 ===

	// WithRequestID 建立帶有請求 ID 的 Logger
	// 用於追蹤整個 HTTP 請求的處理過程
	WithRequestID(requestID string) Logger

	// WithUserID 建立帶有用戶 ID 的 Logger
	// 用於追蹤特定用戶的操作行為
	WithUserID(userID string) Logger

	// WithService 建立帶有服務名稱的 Logger
	// 用於標識日誌來源的服務或模組
	WithService(serviceName string) Logger
}

// === 便利函數 ===

// String 建立字串類型的 Field
func String(key, value string) Field {
	return Field{Key: key, Value: value}
}

// Int 建立整數類型的 Field
func Int(key string, value int) Field {
	return Field{Key: key, Value: value}
}

// Int64 建立 64 位整數類型的 Field
func Int64(key string, value int64) Field {
	return Field{Key: key, Value: value}
}

// Float64 建立浮點數類型的 Field
func Float64(key string, value float64) Field {
	return Field{Key: key, Value: value}
}

// Bool 建立布林類型的 Field
func Bool(key string, value bool) Field {
	return Field{Key: key, Value: value}
}

// Error 建立錯誤類型的 Field
func Error(err error) Field {
	return Field{Key: "error", Value: err.Error()}
}

// Duration 建立時間間隔類型的 Field
func Duration(key string, value interface{}) Field {
	return Field{Key: key, Value: value}
}

// Any 建立任意類型的 Field
func Any(key string, value interface{}) Field {
	return Field{Key: key, Value: value}
}
