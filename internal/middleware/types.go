package middleware

// contextKey 是用於 gin.Context 的自定義鍵類型
// 使用自定義類型而不是字串，可以避免鍵衝突並提供編譯時安全性
type contextKey string

// Context 鍵定義
const (
	// RequestIDKey 是在 gin.Context 中存儲 Request ID 的鍵
	RequestIDKey contextKey = "request_id"
)

// HTTP Header 定義
const (
	// RequestIDHeader 是 HTTP 請求和回應中使用的 Request ID Header 名稱
	// 使用專案特定的前綴來區分不同的服務
	RequestIDHeader = "X-Earthquake-Request-ID"
)

// Request ID 配置
const (
	// RequestIDPrefix 是 Request ID 的前綴，用於識別來自地震視覺化系統的請求
	RequestIDPrefix = "eq"

	// RequestIDSeparator 是前綴和 UUID 之間的分隔符
	RequestIDSeparator = "-"
)
