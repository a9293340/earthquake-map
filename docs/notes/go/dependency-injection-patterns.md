# 🔧 Go 依賴注入模式詳解

## 📚 核心概念

### 🎯 依賴注入生命週期

依賴注入（DI）是一種設計模式，用於管理物件之間的依賴關係。在 Go 中，我們需要手動實現 DI 容器來管理不同生命週期的物件。

#### 📊 生命週期對比表

| 生命週期      | Fastify Awilix          | Go 實現方式    | 使用場景                   |
| ------------- | ----------------------- | -------------- | -------------------------- |
| **Singleton** | `asClass().singleton()` | App 層統一管理 | 資料庫連接、配置、模組實例 |
| **Scoped**    | `asClass().scoped()`    | 請求級別建立   | 每個 HTTP 請求的 Context   |
| **Transient** | `asClass().transient()` | 每次都新建     | 純函數、無狀態服務         |

---

## 🔒 Go 併發安全基礎

### 為什麼需要 Lock？

Go 是併發語言，多個 Goroutine 可能同時存取同一個變數，會造成**競態條件（Race Condition）**。

#### ⚠️ 沒有 Lock 的問題

```go
// ❌ 危險！沒有 Lock 的情況
func (m *EarthquakeModule) handleRequest1(c *gin.Context) {
    m.health.CheckCount++  // Goroutine A 讀取：100
}

func (m *EarthquakeModule) handleRequest2(c *gin.Context) {
    m.health.CheckCount++  // Goroutine B 同時讀取：100
}

// 結果：兩個請求同時執行，CheckCount 可能只增加 1 而不是 2！
// 預期：100 → 102
// 實際：100 → 101 (資料遺失！)
```

#### ✅ 使用 Lock 解決

```go
import "sync"

type EarthquakeModule struct {
    mutex  sync.RWMutex  // 讀寫鎖
    health *ModuleHealth
}

// 🔒 寫入鎖（獨占）- 修改資料時使用
func (m *EarthquakeModule) incrementCounter() {
    m.mutex.Lock()         // 獨占鎖，其他人都不能讀寫
    m.health.CheckCount++  // 修改資料
    m.mutex.Unlock()       // 釋放鎖
}

// 📖 讀取鎖（共享）- 只讀取資料時使用
func (m *EarthquakeModule) getCounter() int64 {
    m.mutex.RLock()        // 共享鎖，多個人可以同時讀取
    defer m.mutex.RUnlock() // defer 確保函數結束時釋放鎖
    return m.health.CheckCount  // 只讀取，不修改
}
```

### Lock 類型說明

- **`Lock()`/`Unlock()`**：獨占鎖，用於寫入操作
- **`RLock()`/`RUnlock()`**：共享鎖，用於讀取操作
- **`defer Unlock()`**：確保函數結束時釋放鎖，防止死鎖

---

## 🏗️ Go Singleton 模式實現

Go 沒有類別實例概念，但可以用其他方式實現 Singleton。

### 方法一：包級別變數（最簡單）

```go
// internal/modules/earthquake/module.go
package earthquake

import "sync"

// 包級別的全域變數（相當於 Singleton）
var (
    moduleInstance *EarthquakeModule
    once          sync.Once  // 確保只初始化一次
)

type EarthquakeModule struct {
    service    service.EarthquakeService
    health     *ModuleHealth
    mutex      sync.RWMutex
    startTime  time.Time
}

// GetInstance 取得 Singleton 實例
func GetInstance(service service.EarthquakeService) *EarthquakeModule {
    once.Do(func() {  // 只會執行一次
        moduleInstance = &EarthquakeModule{
            service:   service,
            health:    &ModuleHealth{},
            startTime: time.Now(),
        }
    })
    return moduleInstance
}
```

### 方法二：建構函數返回同一個實例

```go
// internal/modules/earthquake/module.go
var globalModule *EarthquakeModule

func NewEarthquakeModule(service service.EarthquakeService) *EarthquakeModule {
    if globalModule == nil {
        globalModule = &EarthquakeModule{
            service:   service,
            health:    &ModuleHealth{CheckCount: 0, ErrorCount: 0},
            startTime: time.Now(),
        }
    }
    return globalModule  // 總是返回同一個實例
}
```

### 方法三：應用程式層管理（推薦）

```go
// internal/app/app.go - 在 App 層管理模組實例
type App struct {
    modules map[string]common.Module  // 存儲所有模組實例
}

func (app *App) RegisterModule(module common.Module) {
    app.modules[module.Name()] = module  // 每個模組只有一個實例
}

func (app *App) GetModule(name string) common.Module {
    return app.modules[name]  // 總是返回同一個實例
}
```

---

## 🔄 Fastify Awilix vs Go 實現對比

### Singleton 模式對比

#### Fastify Awilix (TypeScript)

```typescript
// container.ts - 容器配置
import { createContainer, asClass, asValue } from 'awilix';

const container = createContainer();

// Singleton 註冊
container.register({
  // 資料庫連接 - Singleton（整個應用程式共享）
  database: asValue(new Database()).singleton(),

  // 配置 - Singleton
  config: asValue(loadConfig()).singleton(),

  // 模組 - Singleton
  earthquakeService: asClass(EarthquakeService).singleton(),
  earthquakeRepository: asClass(EarthquakeRepository).singleton(),
});

// 使用
const earthquakeService1 = container.resolve('earthquakeService');
const earthquakeService2 = container.resolve('earthquakeService');
console.log(earthquakeService1 === earthquakeService2); // true - 同一個實例
```

#### Go 方法三實現

```go
// internal/app/registry.go - 容器實現
package app

import (
    "sync"
    "earthquake-visualization/internal/modules/common"
)

// Container 依賴注入容器（相當於 Awilix Container）
type Container struct {
    // Singleton 實例存儲
    singletons map[string]interface{}

    // 工廠函數存儲
    factories  map[string]func() interface{}

    // 併發保護
    mutex      sync.RWMutex
}

func NewContainer() *Container {
    return &Container{
        singletons: make(map[string]interface{}),
        factories:  make(map[string]func() interface{}),
    }
}

// RegisterSingleton 註冊 Singleton（相當於 asClass().singleton()）
func (c *Container) RegisterSingleton(name string, factory func() interface{}) {
    c.mutex.Lock()
    defer c.mutex.Unlock()

    c.factories[name] = factory
}

// Resolve 解析依賴（相當於 container.resolve()）
func (c *Container) Resolve(name string) interface{} {
    c.mutex.RLock()

    // 檢查是否已有 Singleton 實例
    if instance, exists := c.singletons[name]; exists {
        c.mutex.RUnlock()
        return instance
    }
    c.mutex.RUnlock()

    // 建立新的 Singleton 實例
    c.mutex.Lock()
    defer c.mutex.Unlock()

    // 雙重檢查（防止併發時重複建立）
    if instance, exists := c.singletons[name]; exists {
        return instance
    }

    // 使用工廠函數建立實例
    if factory, exists := c.factories[name]; exists {
        instance := factory()
        c.singletons[name] = instance  // 存儲為 Singleton
        return instance
    }

    return nil
}
```

---

## 🎯 Scoped 模式實現

### Fastify Awilix (TypeScript)

```typescript
// Scoped - 每個請求一個實例
container.register({
  requestContext: asClass(RequestContext).scoped(),
  userSession: asClass(UserSession).scoped(),
});

// 在路由中使用
app.get('/api/earthquakes', async (request, reply) => {
  // 每個請求都會建立新的 RequestContext
  const context = request.diContainer.resolve('requestContext');
  const session = request.diContainer.resolve('userSession');

  // 在同一個請求中，多次 resolve 會得到同一個實例
  const context2 = request.diContainer.resolve('requestContext');
  console.log(context === context2); // true - 同一個請求中是同一個實例
});
```

### Go 實現

```go
// internal/app/scoped_container.go
type ScopedContainer struct {
    parent   *Container        // 父容器（Singleton）
    scoped   map[string]interface{}  // 請求級別實例
    mutex    sync.RWMutex
}

func (c *Container) CreateScope() *ScopedContainer {
    return &ScopedContainer{
        parent: c,
        scoped: make(map[string]interface{}),
    }
}

func (sc *ScopedContainer) ResolveScoped(name string) interface{} {
    sc.mutex.RLock()
    if instance, exists := sc.scoped[name]; exists {
        sc.mutex.RUnlock()
        return instance
    }
    sc.mutex.RUnlock()

    // 建立請求級別實例
    sc.mutex.Lock()
    defer sc.mutex.Unlock()

    if factory, exists := sc.parent.factories[name]; exists {
        instance := factory()
        sc.scoped[name] = instance  // 存儲在請求範圍內
        return instance
    }

    // 如果不是 Scoped，則從父容器取得 Singleton
    return sc.parent.Resolve(name)
}

// 在 Gin 中間件中使用
func DIMiddleware(container *Container) gin.HandlerFunc {
    return func(c *gin.Context) {
        // 為每個請求建立 Scoped 容器
        scopedContainer := container.CreateScope()
        c.Set("container", scopedContainer)
        c.Next()
    }
}

// 在 Handler 中使用
func (m *EarthquakeModule) getEarthquakes(c *gin.Context) {
    container := c.MustGet("container").(*ScopedContainer)

    // 每個請求都會建立新的 RequestContext
    requestCtx := container.ResolveScoped("requestContext").(*RequestContext)

    // 但 EarthquakeService 仍然是 Singleton
    service := container.ResolveScoped("earthquakeService").(service.EarthquakeService)
}
```

---

## 🎯 Transient 模式實現

### Fastify Awilix (TypeScript)

```typescript
// Transient - 每次都建立新實例
container.register({
  logger: asClass(Logger).transient(),
  validator: asClass(Validator).transient(),
});

// 每次 resolve 都是新實例
const logger1 = container.resolve('logger');
const logger2 = container.resolve('logger');
console.log(logger1 === logger2); // false - 不同實例
```

### Go 實現

```go
// RegisterTransient 註冊 Transient（每次都新建）
func (c *Container) RegisterTransient(name string, factory func() interface{}) {
    c.mutex.Lock()
    defer c.mutex.Unlock()

    // 包裝工廠函數，每次都建立新實例
    c.factories[name] = func() interface{} {
        return factory()  // 每次調用都建立新實例
    }
}

// ResolveTransient 每次都建立新實例
func (c *Container) ResolveTransient(name string) interface{} {
    c.mutex.RLock()
    factory, exists := c.factories[name]
    c.mutex.RUnlock()

    if exists {
        return factory()  // 每次都建立新實例，不存儲
    }

    return nil
}
```

---

## 🏗️ 完整 DI 容器設計

### 核心組件

```go
// LifecycleType 生命週期類型
type LifecycleType int

const (
    Singleton LifecycleType = iota  // 單例模式
    Scoped                          // 請求範圍
    Transient                       // 每次新建
)

// Registration 註冊資訊
type Registration struct {
    Name      string
    Factory   func(c *Container) interface{}
    Lifecycle LifecycleType
}

// Container DI 容器（相當於 Awilix Container）
type Container struct {
    registrations map[string]*Registration
    singletons    map[string]interface{}
    mutex         sync.RWMutex
}
```

### 操作對比表

| 操作               | Fastify Awilix              | Go Container                         |
| ------------------ | --------------------------- | ------------------------------------ |
| **建立容器**       | `createContainer()`         | `NewContainer()`                     |
| **註冊 Singleton** | `asClass().singleton()`     | `Register(name, factory, Singleton)` |
| **註冊 Scoped**    | `asClass().scoped()`        | `Register(name, factory, Scoped)`    |
| **註冊 Transient** | `asClass().transient()`     | `Register(name, factory, Transient)` |
| **解析依賴**       | `container.resolve('name')` | `container.Resolve('name')`          |
| **請求範圍**       | 自動處理                    | 手動建立 `ScopedContainer`           |

---

## 🚀 實際使用範例

### Fastify Awilix 完整範例

```typescript
// container.ts
const container = createContainer();

container.register({
  // Singleton - 整個應用程式共享
  database: asValue(new Database()).singleton(),
  config: asValue(loadConfig()).singleton(),

  // Scoped - 每個請求一個實例
  requestContext: asClass(RequestContext).scoped(),

  // Transient - 每次都新建
  logger: asClass(Logger).transient(),

  // 服務註冊
  earthquakeService: asClass(EarthquakeService).singleton(),
});

// 路由使用
app.get('/earthquakes', async request => {
  const service = request.diContainer.resolve('earthquakeService');
  return service.getAll();
});
```

### Go Container 完整範例

```go
// main.go
func main() {
    container := app.NewContainer()

    // Singleton 註冊
    container.Register("database", func(c *app.Container) interface{} {
        return database.NewConnection()
    }, app.Singleton)

    container.Register("config", func(c *app.Container) interface{} {
        return config.Load()
    }, app.Singleton)

    container.Register("earthquakeService", func(c *app.Container) interface{} {
        db := c.Resolve("database").(*database.DB)
        repo := postgres.NewEarthquakeRepository(db)
        return service.NewEarthquakeService(repo)
    }, app.Singleton)

    // Transient 註冊
    container.Register("logger", func(c *app.Container) interface{} {
        return log.New(os.Stdout, "", log.LstdFlags)
    }, app.Transient)

    // 啟動應用程式
    app := app.NewApp(container)
    app.Start()
}

// 在模組中使用
func (m *EarthquakeModule) getEarthquakes(c *gin.Context) {
    container := c.MustGet("container").(*app.Container)

    service, _ := container.Resolve("earthquakeService")
    earthquakeService := service.(service.EarthquakeService)

    result := earthquakeService.GetAll()
    c.JSON(200, result)
}
```

---

## 📝 核心概念總結

### 🔒 併發安全

- **Lock/Unlock**：獨占鎖，用於寫入操作
- **RLock/RUnlock**：共享鎖，用於讀取操作
- **sync.Once**：確保只執行一次，用於 Singleton 初始化
- **defer**：確保函數結束時釋放資源

### 🏗️ Singleton 實現

- **包級別變數**：使用 `sync.Once` 確保只初始化一次
- **App 層管理**：統一在應用程式層管理所有實例
- **建構函數控制**：在建構函數中控制實例建立

### 🔄 與 TypeScript 差異

- **TypeScript**：自動化程度高，使用 Decorator 和反射
- **Go**：手動管理，更明確的控制和更好的效能
- **TypeScript**：單執行緒，不需要考慮併發安全
- **Go**：多執行緒，需要使用 Mutex 保護併發存取

### 🎯 Go DI 容器優勢

1. **統一管理**：所有依賴在 App 層統一註冊和管理
2. **生命週期控制**：支援 Singleton、Scoped、Transient
3. **類型安全**：編譯時檢查依賴關係
4. **併發安全**：使用 Mutex 保護併發存取
5. **靈活性**：可以根據需要擴展更多功能

---

## 🔧 Wire 工具：Google 官方編譯時 DI 解決方案

### Wire 是什麼？

**Wire** 是 Google 開發的**編譯時依賴注入工具**，不是運行時 DI 框架。

#### 與傳統 DI 框架的差異

| 特性         | 傳統 DI 框架 | Wire         |
| ------------ | ------------ | ------------ |
| **工作時機** | 運行時       | 編譯時       |
| **效能影響** | 有反射開銷   | 零運行時開銷 |
| **代碼生成** | 否           | 是           |
| **類型安全** | 運行時檢查   | 編譯時檢查   |
| **除錯難度** | 較困難       | 容易         |

### Wire 工作原理

#### 工作流程

```
1. 你定義 Provider 函數
     ↓
2. 你寫 Wire 配置檔案 (wire.go)
     ↓
3. 運行 wire 命令
     ↓
4. Wire 生成實際的建構代碼 (wire_gen.go)
     ↓
5. Go 編譯器編譯生成的代碼
     ↓
6. 得到高效能的二進制檔案
```

#### 實際範例

##### 1. 定義 Provider 函數

```go
// providers.go
package main

import "database/sql"

// Provider 函數：告訴 Wire 如何建立依賴
func NewDatabase() *sql.DB {
    db, _ := sql.Open("postgres", "...")
    return db
}

func NewLogger() *Logger {
    return &Logger{}
}

func NewEarthquakeRepository(db *sql.DB) *EarthquakeRepository {
    return &EarthquakeRepository{db: db}
}

func NewEarthquakeService(repo *EarthquakeRepository, logger *Logger) *EarthquakeService {
    return &EarthquakeService{
        repository: repo,
        logger:     logger,
    }
}
```

##### 2. 寫 Wire 配置

```go
// wire.go
//go:build wireinject
// +build wireinject

package main

import "github.com/google/wire"

// Wire 會分析這個函數，生成實際的建構代碼
func InitializeEarthquakeService() *EarthquakeService {
    wire.Build(
        NewDatabase,              // 提供 *sql.DB
        NewLogger,               // 提供 *Logger
        NewEarthquakeRepository, // 需要 *sql.DB，提供 *EarthquakeRepository
        NewEarthquakeService,    // 需要 *EarthquakeRepository 和 *Logger
    )
    return nil  // Wire 會替換這個實作
}
```

##### 3. Wire 生成的代碼

```go
// wire_gen.go (自動生成，不要手動編輯)
//go:build !wireinject
// +build !wireinject

package main

func InitializeEarthquakeService() *EarthquakeService {
    // Wire 自動生成的高效建構代碼
    sqlDB := NewDatabase()
    logger := NewLogger()
    earthquakeRepository := NewEarthquakeRepository(sqlDB)
    earthquakeService := NewEarthquakeService(earthquakeRepository, logger)
    return earthquakeService
}
```

##### 4. 在 main 中使用

```go
// main.go
func main() {
    // 直接調用 Wire 生成的函數
    service := InitializeEarthquakeService()

    // 使用 service...
}
```

### Wire vs 手動 DI vs 運行時 DI 對比

| 特性           | 手動 DI | Wire   | 運行時 DI 框架   |
| -------------- | ------- | ------ | ---------------- |
| **效能**       | 最高    | 最高   | 中等（反射開銷） |
| **類型安全**   | 編譯時  | 編譯時 | 運行時           |
| **代碼量**     | 多      | 少     | 最少             |
| **學習曲線**   | 平緩    | 中等   | 陡峭             |
| **除錯難度**   | 容易    | 容易   | 困難             |
| **靈活性**     | 高      | 中     | 最高             |
| **編譯時檢查** | 是      | 是     | 否               |

### Wire 進階功能

#### Provider Sets（提供者集合）

```go
// providers.go
var DatabaseSet = wire.NewSet(
    NewDatabase,
    NewEarthquakeRepository,
    NewUserRepository,
)

var ServiceSet = wire.NewSet(
    NewLogger,
    NewEarthquakeService,
    NewUserService,
)

var AllProviders = wire.NewSet(
    DatabaseSet,
    ServiceSet,
)

// wire.go
func InitializeApp() *App {
    wire.Build(
        AllProviders,  // 使用 Provider Set
        NewApp,
    )
    return nil
}
```

#### 介面綁定

```go
// 介面定義
type Logger interface {
    Info(msg string)
}

type ConsoleLogger struct{}
func (c *ConsoleLogger) Info(msg string) { fmt.Println(msg) }

// Provider 函數
func NewConsoleLogger() *ConsoleLogger {
    return &ConsoleLogger{}
}

// Wire 配置 - 介面綁定
func InitializeService() *EarthquakeService {
    wire.Build(
        NewDatabase,
        NewConsoleLogger,
        wire.Bind(new(Logger), new(*ConsoleLogger)),  // 綁定介面到實作
        NewEarthquakeRepository,
        NewEarthquakeService,
    )
    return nil
}
```

### Wire 優缺點分析

#### ✅ Wire 優點

1. **零運行時開銷**：編譯時生成代碼，沒有反射
2. **類型安全**：編譯時檢查所有依賴
3. **易於除錯**：生成的代碼可讀性高
4. **Google 官方**：有官方支援和維護
5. **漸進式採用**：可以與手動 DI 混用

#### ❌ Wire 缺點

1. **學習曲線**：需要理解 Wire 的概念和語法
2. **編譯時依賴**：需要額外的編譯步驟
3. **靈活性限制**：不如運行時 DI 靈活
4. **代碼生成**：需要管理生成的檔案
5. **複雜場景限制**：某些動態場景難以處理

### Wire 使用建議

#### 適用場景決策樹

```
專案規模和複雜度？
├── 小型簡單 → 手動 DI ✅
├── 中型複雜 → 考慮 Wire
└── 大型企業級 → Wire + 手動 DI 混合 ✅

效能要求？
├── 極高 → Wire ✅
└── 一般 → 手動 DI 或簡單容器

團隊經驗？
├── Go 新手 → 手動 DI
└── Go 專家 → Wire ✅
```

#### 最佳實踐

1. **從簡單開始**：先用手動 DI，複雜時再引入 Wire
2. **漸進式採用**：不需要一次性重寫所有代碼
3. **Provider 設計**：保持 Provider 函數簡單
4. **測試友好**：為測試提供專門的 Wire 配置
5. **文檔完善**：Wire 配置需要良好的文檔

### Wire 總結

**Wire 是編譯時依賴注入工具，不是傳統的運行時 DI 框架**

- **編譯時生成代碼** → 零運行時開銷
- **類型安全** → 編譯時檢查依賴
- **Google 官方** → 有保障的維護和支援
- **漸進式採用** → 可以與手動 DI 混用

**Wire 是 Go 生態系統中獨特的編譯時 DI 解決方案，代表了 Go 語言"明確勝過隱式"的設計哲學！**

---

**Go 的 DI 模式雖然需要手動管理，但提供了更明確的控制和更好的效能！** 🚀
