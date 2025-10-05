# 🏗️ Go 模組結構設計

## 📚 核心概念

### 🎯 學習目標

- 設計清晰的 `internal/modules/` 目錄結構
- 定義統一的 `Module` 介面規範
- 規劃模組間的依賴關係和配置管理
- 理解 HTTP 請求在模組化架構中的完整流程

---

## 📁 企業級目錄架構設計

### 🏗️ 目標結構

```
internal/
├── modules/              # 🎯 業務模組層
│   ├── common/          # 📋 共用模組介面和工具
│   │   ├── module.go    # Module 介面定義
│   │   └── types.go     # 共用類型定義
│   ├── health/          # 🏥 健康檢查模組
│   │   ├── module.go    # 模組實作
│   │   ├── handler.go   # HTTP 處理器
│   │   └── types.go     # 模組專用類型
│   └── earthquake/      # 🌍 地震業務模組
│       ├── module.go    # 模組實作
│       ├── handler.go   # HTTP 處理器
│       ├── routes.go    # 路由註冊（複雜模組才需要）
│       └── types.go     # API 類型定義
├── app/                 # 🚀 應用程式管理層
│   ├── app.go          # App 主結構
│   ├── config.go       # 配置管理
│   └── registry.go     # 模組註冊器
├── service/             # 💼 業務邏輯層（已存在）
├── repository/          # 🗄️ 資料存取層（已存在）
└── database/            # 🔧 資料庫層（已存在）
```

### 🎨 設計原則

#### 1. 模組自包含原則

```go
// 每個模組都是一個完整的功能單元
internal/modules/earthquake/
├── module.go    # 模組定義 + 建構函數 + 介面實作
├── handler.go   # HTTP 處理器（相當於 Controller）
├── routes.go    # 路由註冊（複雜路由才需要獨立檔案）
└── types.go     # 模組專用的 Request/Response 類型
```

#### 2. 複雜度分級原則

- **簡單模組**（如 Health）：`module.go` + `handler.go`
- **複雜模組**（如 Earthquake）：額外增加 `routes.go` + `types.go`

#### 3. 依賴層次原則

```
App Layer (最高層)
    ↓ 依賴
Module Layer
    ↓ 依賴
Service Layer
    ↓ 依賴
Repository Layer
    ↓ 依賴
Database Layer (最底層)
```

---

## 📋 統一模組介面設計

### 🎯 核心 Module 介面

```go
// internal/modules/common/module.go
package common

import "github.com/gin-gonic/gin"

// Module 定義所有業務模組必須實作的介面
type Module interface {
    // 模組識別
    Name() string

    // 路由註冊 - 每個模組負責註冊自己的路由
    RegisterRoutes(router *gin.Engine)

    // 生命週期管理
    Initialize() error  // 模組初始化（連接檢查、預載入等）
    Shutdown() error    // 優雅關閉（清理資源、關閉連接等）

    // 健康檢查 - 用於監控和診斷
    HealthCheck() error
}
```

### 🔧 進階模組介面（可選）

```go
// internal/modules/common/types.go
package common

// ModuleInfo 提供模組的詳細資訊
type ModuleInfo struct {
    Name        string            `json:"name"`
    Version     string            `json:"version"`
    Description string            `json:"description"`
    Dependencies []string         `json:"dependencies"`
    Metadata    map[string]string `json:"metadata"`
}

// AdvancedModule 提供更豐富的模組功能（可選實作）
type AdvancedModule interface {
    Module  // 繼承基本 Module 介面

    // 模組資訊
    Info() ModuleInfo

    // 依賴檢查 - 確保所需依賴都已載入
    CheckDependencies(loadedModules []string) error

    // 配置驗證 - 驗證模組所需的配置是否正確
    ValidateConfig() error
}
```

---

## 🔄 Go vs TypeScript 模組系統對比

### TypeScript (NestJS) 模組系統

```typescript
// TypeScript - 使用 Decorator 和自動掃描
@Module({
  imports: [DatabaseModule], // 依賴的其他模組
  controllers: [EarthquakeController], // 自動註冊 Controller
  providers: [EarthquakeService], // 自動注入 Service
  exports: [EarthquakeService], // 匯出給其他模組使用
})
export class EarthquakeModule implements NestModule {
  configure(consumer: MiddlewareConsumer) {
    // 配置中間件
  }
}
```

### Go 手動模組系統

```go
// Go - 手動實作，更明確的控制
type EarthquakeModule struct {
    service service.EarthquakeService  // 手動注入依賴
    logger  *log.Logger
}

func NewEarthquakeModule(
    service service.EarthquakeService,  // 明確聲明依賴
    logger *log.Logger,
) *EarthquakeModule {
    return &EarthquakeModule{
        service: service,
        logger:  logger,
    }
}

func (m *EarthquakeModule) RegisterRoutes(router *gin.Engine) {
    // 手動註冊路由，完全控制
}
```

### 關鍵差異對比

| 特性         | TypeScript (NestJS) | Go 模組系統                  |
| ------------ | ------------------- | ---------------------------- |
| **依賴聲明** | Decorator 自動掃描  | 建構函數明確聲明             |
| **路由註冊** | 自動掃描 Controller | 手動註冊路由                 |
| **生命週期** | 框架自動管理        | 手動實作 Initialize/Shutdown |
| **類型安全** | 編譯時 + 執行時     | 編譯時檢查                   |
| **學習曲線** | 需要學習 Decorator  | 直觀的函數調用               |
| **靈活性**   | 框架約束較多        | 完全自由控制                 |

---

## ⚙️ 配置管理系統設計

### 🎯 模組化配置結構

```go
// internal/app/config.go
package app

import "time"

// Config 應用程式總配置
type Config struct {
    Server   ServerConfig   `json:"server"`
    Database DatabaseConfig `json:"database"`
    Modules  ModulesConfig  `json:"modules"`
    Logging  LoggingConfig  `json:"logging"`
}

// ServerConfig HTTP 伺服器配置
type ServerConfig struct {
    Host         string        `json:"host" default:"localhost"`
    Port         int           `json:"port" default:"8080"`
    ReadTimeout  time.Duration `json:"read_timeout" default:"30s"`
    WriteTimeout time.Duration `json:"write_timeout" default:"30s"`
}

// ModulesConfig 模組配置
type ModulesConfig struct {
    Health     HealthModuleConfig     `json:"health"`
    Earthquake EarthquakeModuleConfig `json:"earthquake"`
}

// HealthModuleConfig 健康檢查模組配置
type HealthModuleConfig struct {
    Enabled          bool          `json:"enabled" default:"true"`
    CheckInterval    time.Duration `json:"check_interval" default:"30s"`
    DatabaseTimeout  time.Duration `json:"database_timeout" default:"5s"`
}

// EarthquakeModuleConfig 地震模組配置
type EarthquakeModuleConfig struct {
    Enabled         bool    `json:"enabled" default:"true"`
    MaxPageSize     int     `json:"max_page_size" default:"100"`
    DefaultPageSize int     `json:"default_page_size" default:"20"`
    CacheEnabled    bool    `json:"cache_enabled" default:"false"`
    CacheTTL        time.Duration `json:"cache_ttl" default:"5m"`
}
```

### 📄 配置檔案範例

```json
// config/config.json
{
  "server": {
    "host": "0.0.0.0",
    "port": 8080,
    "read_timeout": "30s",
    "write_timeout": "30s"
  },
  "database": {
    "host": "localhost",
    "port": 5432,
    "database": "earthquake_db",
    "max_open_conns": 25,
    "max_idle_conns": 5
  },
  "modules": {
    "health": {
      "enabled": true,
      "check_interval": "30s",
      "database_timeout": "5s"
    },
    "earthquake": {
      "enabled": true,
      "max_page_size": 100,
      "default_page_size": 20,
      "cache_enabled": false,
      "cache_ttl": "5m"
    }
  },
  "logging": {
    "level": "info",
    "format": "json"
  }
}
```

---

## 🔗 依賴關係管理設計

### 🎯 依賴注入模式

```go
// internal/app/registry.go - 模組註冊器
package app

import (
    "earthquake-visualization/internal/database"
    "earthquake-visualization/internal/modules/common"
    "earthquake-visualization/internal/modules/health"
    "earthquake-visualization/internal/modules/earthquake"
    "earthquake-visualization/internal/service"
    "earthquake-visualization/internal/repository/postgres"
)

// ModuleRegistry 模組註冊器
type ModuleRegistry struct {
    config   *Config
    db       *database.DB
    modules  []common.Module
}

func NewModuleRegistry(config *Config, db *database.DB) *ModuleRegistry {
    return &ModuleRegistry{
        config:  config,
        db:      db,
        modules: make([]common.Module, 0),
    }
}

// RegisterModules 註冊所有模組
func (r *ModuleRegistry) RegisterModules() error {
    // 1. 註冊 Health 模組（無外部依賴）
    if r.config.Modules.Health.Enabled {
        healthModule := health.NewHealthModule(r.db, r.config.Modules.Health)
        r.modules = append(r.modules, healthModule)
    }

    // 2. 註冊 Earthquake 模組（依賴 Service 層）
    if r.config.Modules.Earthquake.Enabled {
        // 建立依賴鏈：Repository -> Service -> Module
        earthquakeRepo := postgres.NewEarthquakeRepository(r.db)
        earthquakeService := service.NewEarthquakeService(earthquakeRepo)
        earthquakeModule := earthquake.NewEarthquakeModule(
            earthquakeService,
            r.config.Modules.Earthquake,
        )
        r.modules = append(r.modules, earthquakeModule)
    }

    return nil
}

// GetModules 取得所有註冊的模組
func (r *ModuleRegistry) GetModules() []common.Module {
    return r.modules
}
```

### 🔄 依賴關係圖

```
┌─────────────────────────────────────────┐
│              App Layer                  │
│  ┌─────────────────────────────────┐   │
│  │        ModuleRegistry           │   │
│  └─────────────────────────────────┘   │
└─────────────────┬───────────────────────┘
                  │ 建立和管理
                  ▼
┌─────────────────────────────────────────┐
│             Module Layer                │
│  ┌─────────────┐ ┌─────────────────┐   │
│  │   Health    │ │   Earthquake    │   │
│  │   Module    │ │     Module      │   │
│  └─────────────┘ └─────────┬───────┘   │
└─────────────────────────────┼───────────┘
                              │ 依賴
                              ▼
┌─────────────────────────────────────────┐
│            Service Layer                │
│         EarthquakeService               │
└─────────────────┬───────────────────────┘
                  │ 依賴
                  ▼
┌─────────────────────────────────────────┐
│           Repository Layer              │
│       EarthquakeRepository              │
└─────────────────┬───────────────────────┘
                  │ 依賴
                  ▼
┌─────────────────────────────────────────┐
│            Database Layer               │
│              *database.DB               │
└─────────────────────────────────────────┘
```

---

## 🌐 HTTP 請求完整流程解析

### 📊 請求流程圖

```
HTTP Request → App Layer → Module Registry → 單一 Module → 多個 Service → Repository → DB/Redis
     ↓              ↓              ↓              ↓              ↓              ↓
🌐 客戶端請求  🚀 Gin Router  📋 路由分發    🌍 業務模組    💼 業務邏輯    🗄️ 資料存取  🔧 資料儲存
```

### 🔍 詳細流程步驟

#### 1. 🌐 HTTP Request 進入

```http
GET /api/earthquakes/123
Host: localhost:8080
Accept: application/json
```

#### 2. 🚀 App Layer (Gin Router)

```go
// internal/server/server.go
func setupRoutes(router *gin.Engine, modules []common.Module) {
    // App Layer 不處理具體業務，只負責分發
    for _, module := range modules {
        module.RegisterRoutes(router)  // ← 每個模組註冊自己的路由
    }
}
```

#### 3. 📋 Module Registry (路由分發)

```go
// Gin 根據 URL 路徑自動分發到對應模組
// /api/earthquakes/* → EarthquakeModule
// /health           → HealthModule
```

#### 4. 🌍 單一 Module 處理

```go
// internal/modules/earthquake/handler.go
func (m *EarthquakeModule) getEarthquakeById(c *gin.Context) {
    id := c.Param("id")

    // ← 一個請求只會到一個模組！
    earthquake, err := m.service.GetEarthquakeById(c.Request.Context(), id)

    if err != nil {
        c.JSON(500, gin.H{"error": err.Error()})
        return
    }

    c.JSON(200, earthquake)
}
```

#### 5. 💼 Service Layer (可能使用多個 Service)

```go
// internal/service/earthquake/crud.go
func (s *earthquakeServiceImpl) GetEarthquakeById(ctx context.Context, id string) (*models.EarthquakeDetail, error) {
    // 可能會調用多個 Service！

    // 1. 主要地震資料
    earthquake, err := s.repository.FindByID(ctx, id)
    if err != nil {
        return nil, err
    }

    // 2. 可能調用其他 Service
    // nearbyStations := s.stationService.FindNearbyStations(earthquake.Latitude, earthquake.Longitude)
    // weatherData := s.weatherService.GetWeatherAtTime(earthquake.Datetime, earthquake.Location)

    return s.transformToDetail(earthquake), nil
}
```

#### 6. 🗄️ Repository Layer (資料存取)

```go
// internal/repository/postgres/earthquake.go
func (r *PostgreSQLEarthquakeRepository) FindByID(ctx context.Context, id string) (*models.Earthquake, error) {
    // 可能存取多個資料源！

    // 1. PostgreSQL 主資料
    earthquake := &models.Earthquake{}
    err := r.db.QueryRowContext(ctx, "SELECT * FROM earthquakes WHERE id = $1", id).Scan(...)

    // 2. Redis 快取 (如果需要)
    // cachedData := r.redis.Get(ctx, "earthquake:"+id)

    // 3. 其他資料源 (如果需要)
    // externalData := r.externalAPI.GetEarthquakeDetails(id)

    return earthquake, err
}
```

---

## 🎯 關鍵理解點

### ✅ 核心流程確認

#### 1. 一個 Request → 一個 Module

```go
// ✅ 正確！每個 HTTP 請求只會路由到一個模組
GET /api/earthquakes/123    → EarthquakeModule
GET /health                 → HealthModule
POST /api/earthquakes       → EarthquakeModule
GET /api/users/456          → UserModule (未來新增)
```

#### 2. Module 可以使用多個 Service

```go
// ✅ 正確！一個模組可能需要多個業務邏輯
type EarthquakeModule struct {
    earthquakeService service.EarthquakeService  // 主要業務
    stationService    service.StationService     // 觀測站業務
    weatherService    service.WeatherService     // 天氣業務 (如果需要)
    notifyService     service.NotificationService // 通知業務
}
```

#### 3. Service 有自己的 Repository

```go
// ✅ 正確！每個 Service 通常對應一個 Repository
type EarthquakeService struct {
    earthquakeRepo repository.EarthquakeRepository  // 地震資料
}

type StationService struct {
    stationRepo repository.StationRepository        // 觀測站資料
}
```

#### 4. Repository 存取 DB/Redis

```go
// ✅ 正確！Repository 負責所有資料存取
type EarthquakeRepository struct {
    db    *sql.DB      // PostgreSQL
    redis *redis.Client // Redis 快取
    s3    *s3.Client   // 檔案儲存 (如果需要)
}
```

---

## 🔄 與 TypeScript 架構對比

### TypeScript (Express/NestJS)

```typescript
// 類似的流程
HTTP Request
  → Express Router
  → Controller (相當於 Go Module)
  → Service
  → Repository
  → Database
```

### Go 模組化架構

```go
// 更清晰的分層
HTTP Request
  → Gin Router
  → Module (包含 Handler + 路由邏輯)
  → Service
  → Repository
  → Database
```

**差異**：

- **Go Module** = **TypeScript Controller + Router** 的組合
- Go 的模組更自包含，包含路由邏輯

---

## 🚀 實際範例：完整請求流程

### 請求: `GET /api/earthquakes/nearby?lat=25.0&lng=121.5&radius=50`

```go
// 1. 🌐 HTTP 請求進入
// GET /api/earthquakes/nearby?lat=25.0&lng=121.5&radius=50

// 2. 🚀 App Layer - Gin Router 分發
router.GET("/api/earthquakes/nearby", earthquakeModule.getNearbyEarthquakes)

// 3. 🌍 Earthquake Module 處理
func (m *EarthquakeModule) getNearbyEarthquakes(c *gin.Context) {
    // 解析參數
    lat := c.Query("lat")
    lng := c.Query("lng")
    radius := c.Query("radius")

    // 4. 💼 調用 Service (可能調用多個)
    earthquakes, err := m.earthquakeService.GetNearbyEarthquakes(ctx, options)
    stations, _ := m.stationService.GetNearbyStations(ctx, lat, lng, radius)

    // 組合回應
    response := buildNearbyResponse(earthquakes, stations)
    c.JSON(200, response)
}

// 5. 🗄️ Service 調用 Repository
func (s *earthquakeService) GetNearbyEarthquakes(ctx context.Context, options NearbyOptions) {
    // Repository 存取資料庫
    return s.repository.FindNearby(ctx, options.Latitude, options.Longitude, options.RadiusKM)
}

// 6. 🔧 Repository 存取 DB
func (r *repository) FindNearby(ctx context.Context, lat, lng, radius float64) {
    // PostgreSQL + PostGIS 空間查詢
    query := `SELECT * FROM earthquakes WHERE ST_DWithin(geom, ST_Point($1, $2), $3)`
    // Redis 快取檢查
    // 其他資料源...
}
```

---

## 🎯 模組設計最佳實踐

### 1. 🎨 介面隔離原則

```go
// 不要讓簡單模組實作複雜介面
type BasicModule interface {
    Name() string
    RegisterRoutes(router *gin.Engine)
}

type AdvancedModule interface {
    BasicModule
    Initialize() error
    Shutdown() error
    HealthCheck() error
}

// Health 模組只需要實作 BasicModule
// Earthquake 模組實作 AdvancedModule
```

### 2. 🔧 配置驗證模式

```go
// 每個模組負責驗證自己的配置
func (m *EarthquakeModule) ValidateConfig() error {
    if m.config.MaxPageSize <= 0 {
        return fmt.Errorf("max_page_size must be positive")
    }
    if m.config.DefaultPageSize > m.config.MaxPageSize {
        return fmt.Errorf("default_page_size cannot exceed max_page_size")
    }
    return nil
}
```

### 3. 🚀 優雅啟動和關閉

```go
// 模組支援優雅的生命週期管理
func (m *EarthquakeModule) Initialize() error {
    // 預載入快取、建立連接池等
    m.logger.Printf("Initializing %s module", m.Name())
    return nil
}

func (m *EarthquakeModule) Shutdown() error {
    // 清理資源、關閉連接等
    m.logger.Printf("Shutting down %s module", m.Name())
    return nil
}
```

---

## 📝 設計總結

### 🎯 關鍵設計決策

1. **📁 目錄結構**：按業務領域垂直分割，每個模組自包含
2. **📋 統一介面**：所有模組實作 `Module` 介面，確保一致性
3. **⚙️ 配置管理**：模組化配置，支援動態啟用/停用
4. **🔗 依賴注入**：手動 DI，依賴關係明確且可測試
5. **🚀 生命週期**：支援優雅啟動和關閉

### 🔄 與 TypeScript 的差異

- **Go**：手動、明確、完全控制
- **TypeScript**：自動、抽象、框架約束

### 🎨 設計優勢

- **可維護性**：模組邊界清晰，職責分明
- **可測試性**：每個模組可以獨立測試
- **可擴展性**：新增模組不影響現有代碼
- **可配置性**：支援動態配置和功能開關

### 🌟 核心理解

**HTTP 請求流程**：

```
Request → App Layer → Module Registry → 單一 Module → 多個 Service → Repository → DB/Redis
```

**關鍵原則**：

- **一個請求只對應一個模組**
- **一個模組可以使用多個 Service**
- **每個 Service 有自己的 Repository**
- **Repository 負責所有資料存取**

**這就是現代分層架構的核心：職責清晰、依賴單向、可測試、可擴展！** 🚀
