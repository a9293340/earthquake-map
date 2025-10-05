package app

import (
	"fmt"
	"sync"
)

type LifecycleType int

const (
	Singleton LifecycleType = iota // 單例：整個應用程式共享
	Scoped                         // 範圍：每個請求一個實例
	Transient                      // 暫時：每次都建立新實例
)

// Container DI 容器，提供依賴注入和生命週期管理
// 支援三種生命週期：Singleton (單例)、Scoped (範圍)、Transient (暫時)
// 使用 RWMutex 確保併發安全，讀多寫少的場景下效能最佳
type Container struct {
	// singletons 存儲 Singleton 生命週期的實例
	// key: 服務名稱, value: 服務實例
	singletons map[string]any

	// factories 存儲所有服務的工廠函數和生命週期資訊
	// key: 服務名稱, value: ServiceFactory (包含建立函數和生命週期)
	factories map[string]*ServiceFactory

	// mutex 併發保護鎖
	// 使用 RWMutex 支援多讀者單寫者，提升併發效能
	mutex sync.RWMutex
}

// ServiceFactory 服務工廠，定義如何建立服務實例
type ServiceFactory struct {
	// Factory 工廠函數，接收容器實例，返回服務實例
	// 支援依賴注入：可以在工廠函數中呼叫 container.Resolve() 取得其他依賴
	Factory func(*Container) any

	// Lifecycle 生命週期類型，決定實例的建立和管理策略
	Lifecycle LifecycleType
}

func NewContainer() *Container {
	return &Container{
		singletons: make(map[string]any),
		factories:  make(map[string]*ServiceFactory),
		mutex:      sync.RWMutex{},
	}
}

// ===== 通用雙重檢查鎖定實現 =====

// resolveWithDoubleCheck 通用的雙重檢查鎖定實現
// 適用於任何需要確保實例唯一性的場景 (Singleton, Scoped)
//
// 參數說明:
//   - name: 服務名稱
//   - factory: 服務工廠
//   - instanceMap: 實例存儲 map (可能是 Container.singletons 或 ScopedContainer.scoped)
//   - mutex: 保護 instanceMap 的鎖
//   - container: 傳給工廠函數的容器參數
func resolveWithDoubleCheck(
	name string,
	factory *ServiceFactory,
	instanceMap map[string]any,
	mutex *sync.RWMutex,
	container *Container,
) (any, error) {
	// === 雙重檢查鎖定模式 ===

	// 第一次檢查 (讀鎖 - 快速路徑)
	// 目的: 大部分情況下實例已存在，直接返回，避免寫鎖開銷
	mutex.RLock()
	if instance, ok := instanceMap[name]; ok {
		mutex.RUnlock()
		return instance, nil // 🚀 高併發時的快速路徑
	}
	mutex.RUnlock()

	// 第二次檢查 (寫鎖 - 安全建立)
	// 目的: 確保只有一個 goroutine 建立實例，防止重複建立
	mutex.Lock()
	defer mutex.Unlock()

	// 雙重檢查: 其他 goroutine 可能已經建立了實例
	// 原因: 在取得寫鎖的過程中，其他 goroutine 可能已經完成建立
	if instance, ok := instanceMap[name]; ok {
		return instance, nil // 🔒 併發安全的檢查
	}

	// 真正建立實例 (只有一個 goroutine 會執行到這裡)
	instance := factory.Factory(container)
	instanceMap[name] = instance
	return instance, nil
}

// Register 註冊服務到容器
// 將服務工廠函數註冊到容器中，支援後續的依賴解析
func (c *Container) Register(name string, factory *ServiceFactory) {
	c.mutex.Lock() // 寫入鎖保護，確保註冊過程的併發安全
	c.factories[name] = factory
	c.mutex.Unlock()
}

// Resolve 解析依賴
// 使用雙重檢查鎖定模式 (Double-Checked Locking) 確保 Singleton 的併發安全和高效能
func (c *Container) Resolve(name string) (any, error) {
	// 步驟 1: 取得工廠函數 (使用讀鎖，允許多個 goroutine 同時讀取)
	c.mutex.RLock()
	factory := c.factories[name]
	c.mutex.RUnlock()

	if factory == nil {
		return nil, fmt.Errorf("service not found: %s", name)
	}

	// 步驟 2: 根據生命週期處理依賴
	switch factory.Lifecycle {
	case Singleton:
		instance, err := c.resolveSingleton(name, factory)
		if err != nil {
			return nil, err
		}
		return instance, nil

	case Transient:
		// 每次都建立新實例，不需要鎖保護
		return factory.Factory(c), nil

	case Scoped:
		// Scoped 生命週期需要 ScopedContainer 處理
		// Container 不應該直接處理 Scoped，因為它不知道請求範圍
		return nil, fmt.Errorf("scoped services need ScopedContainer")
	}
	return nil, fmt.Errorf("invalid lifecycle type")
}

// ResolveAs 類型安全的依賴解析函數 (泛型版本)
// 由於 Go 的限制，方法不能有類型參數，所以改為包級別函數
func ResolveAs[T any](container *Container, name string) (T, error) {
	result, err := container.Resolve(name)
	if err != nil {
		var zero T
		return zero, err
	}
	return result.(T), nil
}

// resolveSingleton 解析 Singleton 生命週期的實例
func (c *Container) resolveSingleton(name string, factory *ServiceFactory) (any, error) {
	return resolveWithDoubleCheck(
		name,
		factory,
		c.singletons,
		&c.mutex,
		c, // 傳入容器作為工廠函數的參數
	)
}

// ===== ScopedContainer 請求範圍容器 =====
// 繼承父容器的工廠函數，但有自己的實例存儲
type ScopedContainer struct {
	parent *Container     // 父容器參考
	scoped map[string]any // 請求範圍內的實例存儲
	mutex  sync.RWMutex   // 併發保護
}

// CreateScoped 建立請求範圍容器
func (c *Container) CreateScoped() *ScopedContainer {
	return &ScopedContainer{
		parent: c,
		scoped: make(map[string]any),
		mutex:  sync.RWMutex{},
	}
}

// Resolve 解析依賴 (支援所有生命週期)
// ScopedContainer 的核心方法，處理請求範圍內的依賴注入
func (sc *ScopedContainer) Resolve(name string) (any, error) {
	// 步驟 1: 從父容器取得工廠函數 (使用父容器的鎖)
	sc.parent.mutex.RLock()
	factory := sc.parent.factories[name]
	sc.parent.mutex.RUnlock()

	if factory == nil {
		return nil, fmt.Errorf("service not found: %s", name)
	}

	// 步驟 2: 根據生命週期處理依賴
	switch factory.Lifecycle {
	case Singleton:
		// Singleton: 委託給父容器處理，全應用程式共享
		return sc.parent.resolveSingleton(name, factory)

	case Transient:
		// Transient: 每次都建立新實例，不存儲
		return factory.Factory(sc.parent), nil

	case Scoped:
		// Scoped: 請求範圍內共享，使用雙重檢查鎖定
		return sc.resolveScoped(name, factory)
	}
	return nil, fmt.Errorf("invalid lifecycle type")
}

// resolveScoped 解析 Scoped 生命週期的實例
// 在請求範圍內使用雙重檢查鎖定確保實例唯一性
func (sc *ScopedContainer) resolveScoped(name string, factory *ServiceFactory) (any, error) {
	return resolveWithDoubleCheck(
		name,
		factory,
		sc.scoped,
		&sc.mutex,
		sc.parent, // 傳入父容器作為工廠函數的參數
	)
}
