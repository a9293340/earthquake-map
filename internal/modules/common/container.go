package common

// Container 定義 DI 容器的介面
// 這樣模組就不需要依賴具體的 app.Container 實作
type Container interface {
	// Register 註冊服務到容器
	Register(name string, factory ServiceFactory) error

	// Resolve 從容器解析服務
	Resolve(name string) (interface{}, error)
}

// ServiceFactory 定義服務工廠的介面
type ServiceFactory interface {
	// Create 建立服務實例
	Create(container Container) interface{}

	// GetLifecycle 取得服務生命週期
	GetLifecycle() Lifecycle
}

// Lifecycle 定義服務生命週期
type Lifecycle int

const (
	Singleton Lifecycle = iota
	Transient
	Scoped
)
