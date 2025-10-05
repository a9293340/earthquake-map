# 🏗️ Task 2.4 依賴注入容器實作記錄

## 📋 任務概述

**Task 2.4：實作依賴注入容器模式**

### 🎯 主要目標

1. 建立企業級 DI 容器管理所有服務依賴
2. 實作結構化 Logger 系統
3. 建立 Provider 模式和服務註冊機制
4. 實現容器生命週期管理和服務延遲載入
5. 整合 DI 容器與模組化架構

---

## 📚 第一階段：企業級 Logger 系統

### 🎓 Logger 系統設計理念

#### 為什麼需要結構化日誌？

**傳統日誌的問題：**
```go
// ❌ 無結構化、難以解析
log.Printf("Dangerous earthquake detected: ID=%s, Magnitude=%.1f", id, magnitude)
```

**結構化日誌的優勢：**
```json
{
  "timestamp": "2025-01-27T23:23:00Z",
  "level": "warn",
  "message": "Dangerous earthquake detected",
  "service": "earthquake-visualization",
  "earthquake_id": "EQ20250127001",
  "magnitude": 7.2,
  "danger_level": "high",
  "request_id": "req-123456"
}
```

#### Logger 架構設計

```
internal/logger/
├── logger.go          # Logger 介面定義
├── structured.go      # 結構化 Logger 實作
├── context.go         # 上下文支援 (包含在 structured.go)
└── config.go          # Logger 配置 (整合到 config 包)
```

### 🔧 Logger 介面設計重點

#### 核心設計原則

1. **結構化欄位支援** - `Field` 結構體封裝鍵值對
2. **日誌等級管理** - Debug, Info, Warn, Error 四個等級
3. **上下文追蹤** - 請求 ID、用戶 ID 的鏈路追蹤
4. **鏈式調用** - 流暢的 API 設計
5. **併發安全** - Mutex 保護的寫入操作

#### 關鍵介面方法

```go
type Logger interface {
    // 基本日誌方法
    Debug(msg string, fields ...Field)
    Info(msg string, fields ...Field)
    Warn(msg string, fields ...Field)
    Error(msg string, fields ...Field)
    
    // 上下文支援
    WithContext(ctx context.Context) Logger
    WithFields(fields ...Field) Logger
    WithRequestID(requestID string) Logger
    WithUserID(userID string) Logger
    WithService(serviceName string) Logger
}
```

#### 便利函數設計

```go
// 類型安全的欄位建立函數
func String(key, value string) Field
func Int(key string, value int) Field
func Float64(key string, value float64) Field
func Bool(key string, value bool) Field
func Error(err error) Field
func Duration(key string, value interface{}) Field
```

### 🎯 Logger 實作亮點

#### 1. 併發安全設計

```go
type StructuredLogger struct {
    writer    io.Writer
    minLevel  LogLevel
    service   string
    requestID string
    userID    string
    fields    map[string]interface{}
    mutex     sync.Mutex  // 🔒 併發安全保護
}

func (l *StructuredLogger) writeEntry(entry LogEntry) {
    l.mutex.Lock()         // 🔒 寫入前加鎖
    defer l.mutex.Unlock() // 🔓 自動釋放鎖
    
    data, err := json.Marshal(entry)
    if err != nil {
        // 降級處理：序列化失敗時使用簡單格式
        fmt.Fprintf(l.writer, "[%s] %s %s: %s\n", 
            entry.Timestamp, entry.Level, entry.Service, entry.Message)
        return
    }
    
    fmt.Fprintln(l.writer, string(data))
}
```

#### 2. 鏈式調用實作

```go
// clone 方法確保每次調用都返回新實例
func (l *StructuredLogger) WithRequestID(requestID string) Logger {
    newLogger := l.clone()  // 🔄 複製實例避免狀態污染
    newLogger.requestID = requestID
    return newLogger
}

// 使用範例
contextLogger := logger.WithRequestID("req-123").WithUserID("user-456")
contextLogger.Info("Processing earthquake data")
```

#### 3. 上下文整合

```go
// Context 鍵定義
type contextKey string
const (
    requestIDKey contextKey = "request_id"
    userIDKey    contextKey = "user_id"
)

// 從 Context 自動提取資訊
func (l *StructuredLogger) WithContext(ctx context.Context) Logger {
    newLogger := l.clone()
    
    if requestID := getRequestIDFromContext(ctx); requestID != "" {
        newLogger.requestID = requestID
    }
    
    if userID := getUserIDFromContext(ctx); userID != "" {
        newLogger.userID = userID
    }
    
    return newLogger
}
```

### 📊 配置系統整合

#### 統一配置結構

```go
// LoggingConfig 日誌配置
type LoggingConfig struct {
    Level   string `json:"level"`   // "debug", "info", "warn", "error"
    Format  string `json:"format"`  // "json", "text"
    Output  string `json:"output"`  // "stdout", "stderr", "file"
    Service string `json:"service"` // 服務名稱
}
```

#### 環境變數支援

```bash
# 日誌配置環境變數
LOG_LEVEL=info          # 日誌等級
LOG_FORMAT=json         # 輸出格式
LOG_OUTPUT=stdout       # 輸出目標
SERVICE_NAME=earthquake-api  # 服務名稱
```

---

## 🏗️ 第二階段：DI 容器系統實作

### 🎓 DI 容器設計理念

#### 核心概念

1. **依賴倒置原則** - 高層模組不依賴低層模組，都依賴抽象
2. **控制反轉** - 物件的建立和管理交給容器
3. **生命週期管理** - Singleton, Scoped, Transient 三種模式
4. **類型安全** - 泛型函數確保編譯時類型檢查

#### 生命週期對比

| 生命週期 | 特性 | 使用場景 | 範例 |
|----------|------|----------|------|
| **Singleton** | 全應用程式共用一個實例 | 無狀態服務、昂貴初始化 | Config, Logger, Database |
| **Scoped** | 每個請求範圍一個實例 | 有請求上下文的服務 | 用戶會話、請求追蹤 |
| **Transient** | 每次解析都建立新實例 | 輕量級、有狀態的服務 | 臨時計算物件 |

### 🔧 DI 容器核心實作

#### 1. 容器結構設計

```go
// LifecycleType 服務生命週期枚舉
type LifecycleType int
const (
    Singleton LifecycleType = iota  // 單例模式
    Scoped                          // 範圍模式
    Transient                       // 暫態模式
)

// ServiceFactory 服務工廠
type ServiceFactory struct {
    Factory   func(*Container) any  // 工廠函數
    Lifecycle LifecycleType         // 生命週期類型
}

// Container DI 容器
type Container struct {
    factories  map[string]*ServiceFactory  // 服務工廠註冊表
    singletons map[string]any             // 單例實例快取
    mutex      sync.RWMutex               // 讀寫鎖保護
}
```

#### 2. 雙重檢查鎖定模式

**問題：** 在高併發環境下，如何確保 Singleton 只建立一次？

**解決方案：** 雙重檢查鎖定 (Double-Checked Locking)

```go
func (c *Container) resolveSingleton(name string, factory *ServiceFactory) (any, error) {
    // 🔍 第一次檢查：使用讀鎖，高效能路徑
    c.mutex.RLock()
    if instance, ok := c.singletons[name]; ok {
        c.mutex.RUnlock()
        return instance, nil  // 🚀 已存在實例，快速返回
    }
    c.mutex.RUnlock()

    // 🔒 獲取寫鎖，準備建立實例
    c.mutex.Lock()
    defer c.mutex.Unlock()

    // 🔍 第二次檢查：防止其他 goroutine 已建立實例
    if instance, ok := c.singletons[name]; ok {
        return instance, nil  // 🛡️ 併發安全檢查
    }

    // 🏭 建立新實例
    instance := factory.Factory(c)
    c.singletons[name] = instance
    return instance, nil
}
```

**為什麼需要雙重檢查？**

1. **效能優化** - 已存在實例時，只需讀鎖，支援高併發讀取
2. **併發安全** - 防止多個 goroutine 同時建立實例
3. **避免死鎖** - 先釋放讀鎖，再獲取寫鎖

#### 3. ScopedContainer 設計

```go
// ScopedContainer 範圍容器
type ScopedContainer struct {
    parent *Container              // 父容器引用
    scoped map[string]any         // 範圍實例快取
    mutex  sync.RWMutex           // 讀寫鎖保護
}

func (sc *ScopedContainer) Resolve(name string) (any, error) {
    // 從父容器獲取工廠定義
    sc.parent.mutex.RLock()
    factory := sc.parent.factories[name]
    sc.parent.mutex.RUnlock()

    if factory == nil {
        return nil, fmt.Errorf("service not found: %s", name)
    }

    switch factory.Lifecycle {
    case Singleton:
        // 委託給父容器處理 Singleton
        return sc.parent.resolveSingleton(name, factory)
    
    case Transient:
        // 每次都建立新實例
        return factory.Factory(sc.parent), nil
    
    case Scoped:
        // 在當前範圍內使用相同實例
        return sc.resolveScoped(name, factory)
    }
}
```

#### 4. 代碼重用：提取共同邏輯

**問題：** `Container.resolveSingleton` 和 `ScopedContainer.resolveScoped` 有相同的雙重檢查邏輯

**解決方案：** 提取共同函數 `resolveWithDoubleCheck`

```go
// 🔄 DRY 原則：提取共同的雙重檢查邏輯
func resolveWithDoubleCheck(
    name string,
    factory *ServiceFactory,
    instanceMap map[string]any,
    mutex *sync.RWMutex,
    container *Container,
) (any, error) {
    // 雙重檢查鎖定邏輯
    mutex.RLock()
    if instance, ok := instanceMap[name]; ok {
        mutex.RUnlock()
        return instance, nil
    }
    mutex.RUnlock()

    mutex.Lock()
    defer mutex.Unlock()

    if instance, ok := instanceMap[name]; ok {
        return instance, nil
    }

    instance := factory.Factory(container)
    instanceMap[name] = instance
    return instance, nil
}
```

#### 5. 泛型類型安全解析

**問題：** `Resolve` 返回 `any` 類型，需要手動類型斷言

**解決方案：** 泛型函數提供編譯時類型安全

```go
// 🎯 泛型函數：編譯時類型安全
func ResolveAs[T any](container *Container, name string) (T, error) {
    var zero T
    
    instance, err := container.Resolve(name)
    if err != nil {
        return zero, err
    }
    
    // 類型斷言
    if typed, ok := instance.(T); ok {
        return typed, nil
    }
    
    return zero, fmt.Errorf("service %s cannot be cast to requested type", name)
}

// 使用範例
logger, err := ResolveAs[logger.Logger](container, "logger")
config, err := ResolveAs[*config.Config](container, "config")
```

**為什麼不能用方法？**

```go
// ❌ Go 限制：方法不能有類型參數
func (c *Container) ResolveAs[T any](name string) (T, error) {
    // 編譯錯誤：method must have no type parameters
}

// ✅ 解決方案：使用包級別函數
func ResolveAs[T any](container *Container, name string) (T, error) {
    // 編譯成功
}
```

---

## 🔗 第三階段：服務註冊系統

### 🎓 服務註冊架構設計

#### 分層註冊策略

```go
func RegisterServices(container *Container) {
    // 🏗️ 按依賴順序註冊服務
    registerInfrastructure(container)  // 基礎設施服務
    registerBusinessServices(container) // 業務邏輯服務
    // registerScopedServices(container)   // 範圍服務 (未來擴展)
}
```

#### 依賴鏈設計

```
Infrastructure Layer (基礎設施層):
├── config (最基礎，無依賴)
├── logger (依賴 config)
└── database (依賴 config)

Business Layer (業務邏輯層):
├── postgresRepository (依賴 database)
└── earthquakeService (依賴 postgresRepository)
```

### 🔧 Infrastructure Services 註冊

#### 1. Config 服務註冊

```go
container.Register("config", &ServiceFactory{
    Factory: func(c *Container) any {
        // 使用統一的 config 包 LoadConfig 函數
        cfg, err := config.LoadConfig()
        if err != nil {
            panic("Failed to load config: " + err.Error())
        }
        return cfg
    },
    Lifecycle: Singleton,  // 🎯 全應用程式共用配置
})
```

**設計考量：**
- **Singleton** - 配置在應用程式生命週期內不變
- **Panic 策略** - 配置載入失敗應該快速失敗
- **統一來源** - 使用 `config.LoadConfig()` 確保一致性

#### 2. Logger 服務註冊

```go
container.Register("logger", &ServiceFactory{
    Factory: func(c *Container) any {
        // 解析配置依賴
        cfg, err := ResolveAs[*config.Config](c, "config")
        if err != nil {
            panic("Failed to resolve config for logger: " + err.Error())
        }

        // 建立 Logger 配置
        loggerConfig := logger.LoggerConfig{
            Level:   cfg.Logging.Level,
            Format:  cfg.Logging.Format,
            Output:  cfg.Logging.Output,
            Service: cfg.Logging.Service,
        }

        // 建立結構化 Logger
        return logger.NewStructuredLogger(loggerConfig)
    },
    Lifecycle: Singleton,  // 🎯 全應用程式共用日誌器
})
```

**設計考量：**
- **依賴解析** - 使用 `ResolveAs` 獲取配置
- **配置轉換** - 將通用配置轉換為 Logger 專用配置
- **工廠模式** - 使用 `NewStructuredLogger` 建立實例

#### 3. Database 服務註冊

```go
container.Register("database", &ServiceFactory{
    Factory: func(c *Container) any {
        // 解析配置依賴
        cfg, err := ResolveAs[*config.Config](c, "config")
        if err != nil {
            panic("Failed to resolve config: " + err.Error())
        }

        // 連接資料庫
        db, err := database.Connect(&cfg.Database)
        if err != nil {
            panic("Failed to connect to database: " + err.Error())
        }
        return db
    },
    Lifecycle: Singleton,  // 🎯 全應用程式共用資料庫連線池
})
```

### 🔧 Business Services 註冊

#### 1. Repository 服務註冊

```go
container.Register("postgresRepository", &ServiceFactory{
    Factory: func(c *Container) any {
        // 解析資料庫依賴
        db, err := ResolveAs[*database.DB](c, "database")
        if err != nil {
            panic("Failed to resolve database: " + err.Error())
        }
        return postgres.NewPostgreSQLEarthquakeRepository(db)
    },
    Lifecycle: Singleton,  // 🎯 無狀態資料存取層
})
```

**命名策略：**
- `postgresRepository` - 明確指出實作類型
- 未來可擴展：`redisRepository`, `mongoRepository`
- 便於測試：`mockRepository`

#### 2. Service 服務註冊

```go
container.Register("earthquakeService", &ServiceFactory{
    Factory: func(c *Container) any {
        // 解析 Repository 依賴 (使用介面類型)
        repo, err := ResolveAs[repository.EarthquakeRepository](c, "postgresRepository")
        if err != nil {
            panic("Failed to resolve repository: " + err.Error())
        }
        return earthquake.NewEarthquakeService(repo)
    },
    Lifecycle: Singleton,  // 🎯 無狀態業務邏輯層
})
```

**介面導向設計：**
- Service 依賴 `repository.EarthquakeRepository` 介面
- 不依賴具體的 `PostgreSQLEarthquakeRepository` 實作
- 支援依賴倒置原則和可測試性

---

## 🔄 第四階段：主程式整合

### 🎓 main.go 重構設計

#### 重構前後對比

**重構前：手動依賴管理**
```go
func main() {
    // 手動載入配置
    cfg, err := config.LoadConfig()
    if err != nil {
        log.Fatal("Failed to load configuration:", err)
    }

    // 手動連接資料庫
    db, err := database.Connect(&cfg.Database)
    if err != nil {
        log.Fatal("Failed to connect to database:", err)
    }

    // 手動建立服務器
    srv := server.New(cfg, db)
}
```

**重構後：DI 容器管理**
```go
func main() {
    // 初始化 DI 容器
    container := app.NewContainer()
    app.RegisterServices(container)

    // 從容器解析服務
    appLogger, err := app.ResolveAs[logger.Logger](container, "logger")
    cfg, err := app.ResolveAs[*config.Config](container, "config")
    db, err := app.ResolveAs[*database.DB](container, "database")

    // 使用結構化日誌
    appLogger.Info("Application starting up")
    appLogger.Info("Database connection successful!")
}
```

#### 重構優勢

1. **統一管理** - 所有服務都在 DI 容器中註冊和管理
2. **依賴自動解析** - 不需要手動管理依賴順序
3. **結構化日誌** - 統一的日誌格式和上下文追蹤
4. **可測試性** - 可以輕鬆替換服務為 Mock 實作
5. **配置統一** - 所有服務使用相同的配置來源

---

## 🧪 第五階段：測試和驗證

### 🎓 測試策略

#### 1. 編譯測試
```bash
# 測試 DI 容器編譯
go build ./internal/app

# 測試整體應用程式編譯
go build ./cmd/api
```

#### 2. 依賴解析測試
```go
// 臨時測試代碼
earthquakeService, err := app.ResolveAs[service.EarthquakeService](container, "earthquakeService")
if err != nil {
    appLogger.Error("Failed to resolve earthquake service", logger.Error(err))
} else {
    appLogger.Info("EarthquakeService resolved successfully")
}
```

#### 3. 日誌輸出驗證

**結構化日誌範例：**
```json
{
  "timestamp": "2025-01-27T23:23:00Z",
  "level": "info",
  "message": "Application starting up",
  "service": "earthquake-visualization"
}
{
  "timestamp": "2025-01-27T23:23:01Z",
  "level": "info",
  "message": "Starting server",
  "service": "earthquake-visualization",
  "fields": {"port": "8080"}
}
```

---

## 🎯 關鍵學習成果

### 1. 企業級架構設計
- **分層依賴管理** - Infrastructure → Business → Presentation
- **配置統一** - 單一配置來源，環境變數覆蓋
- **日誌標準化** - 結構化 JSON 輸出，便於監控和分析

### 2. 併發程式設計
- **雙重檢查鎖定** - 高效能的 Singleton 實作
- **讀寫鎖應用** - 區分讀取和寫入操作的鎖策略
- **併發安全** - Mutex 保護共享資源

### 3. Go 語言特性應用
- **泛型函數** - 類型安全的依賴解析
- **介面導向** - 依賴倒置和可測試性
- **錯誤處理** - Panic vs Error 的使用時機

### 4. 設計模式實踐
- **依賴注入** - 控制反轉和鬆耦合
- **工廠模式** - 服務實例的統一建立
- **單例模式** - 資源共享和效能優化
- **策略模式** - 不同生命週期的處理策略

### 5. 代碼品質提升
- **DRY 原則** - 提取共同邏輯避免重複
- **SOLID 原則** - 單一職責、依賴倒置
- **可測試性** - 介面導向設計支援 Mock 測試

---

## 📊 Task 2.4 完成總結

### ✅ 已完成項目

| 項目 | 狀態 | 關鍵成就 |
|------|------|----------|
| **DI 容器系統** | ✅ 完成 | Singleton/Scoped/Transient 支援 |
| **Logger 系統** | ✅ 完成 | 結構化日誌、上下文追蹤 |
| **服務註冊** | ✅ 完成 | Infrastructure + Business Services |
| **配置統一** | ✅ 完成 | 統一配置系統、環境變數支援 |
| **主程式整合** | ✅ 完成 | DI 容器驅動的應用程式啟動 |
| **測試驗證** | ✅ 完成 | 編譯測試、依賴解析測試 |

### 🎯 技術債務和改進空間

1. **單元測試** - 需要為 DI 容器建立專門的單元測試
2. **Scoped Services** - 目前支援但未實際使用
3. **錯誤處理** - 可以改進 Panic 策略，提供更優雅的錯誤處理
4. **效能監控** - 可以添加服務解析的效能指標

### 🚀 為後續任務奠定的基礎

1. **模組化架構** - DI 容器為模組系統提供服務管理
2. **API 開發** - Handler 層可以輕鬆注入所需服務
3. **測試框架** - 支援 Mock 服務的測試架構
4. **監控系統** - 結構化日誌為監控提供數據基礎

**Task 2.4 成功建立了企業級的依賴注入和日誌系統，為整個應用程式的後續開發奠定了堅實的架構基礎！** 🎯
