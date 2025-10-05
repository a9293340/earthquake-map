# 🏗️ Go 模組化架構理論基礎

## 📚 核心概念

### 🎯 模組化設計原則

#### 高內聚 (High Cohesion)

- **定義**：模組內部的元素緊密相關，共同完成一個明確的功能
- **實例**：`earthquake` 模組只處理地震相關的所有邏輯
- **好處**：功能集中，易於理解和維護

#### 低耦合 (Low Coupling)

- **定義**：模組之間的依賴關係最小化
- **實現**：通過介面進行通信，而不是直接依賴具體實作
- **好處**：模組可以獨立開發、測試、部署

---

## 🔄 Go vs TypeScript 模組化對比

### Go 模組化實作

```go
// Go - 基於 Package + Struct 的模組系統
package earthquake

type EarthquakeModule struct {
    service    EarthquakeService  // 私有屬性（小寫）
    repository EarthquakeRepository
}

// 建構函數模式 (相當於 constructor)
func NewEarthquakeModule(repo EarthquakeRepository) *EarthquakeModule {
    return &EarthquakeModule{
        service:    NewEarthquakeService(repo),
        repository: repo,
    }
}

// 方法 (相當於 class method)
func (m *EarthquakeModule) RegisterRoutes(router *gin.Engine) {
    // 實作邏輯
}
```

### TypeScript 模組化實作

```typescript
// TypeScript - 有專門的 class 語法
class EarthquakeModule {
  private service: EarthquakeService; // private 屬性

  constructor(service: EarthquakeService) {
    // 建構函數
    this.service = service;
  }

  registerRoutes(router: Router): void {
    // 方法
    // 實作邏輯
  }
}

// 或使用 NestJS Decorator
@Module({
  providers: [EarthquakeService, EarthquakeRepository],
  controllers: [EarthquakeController],
})
export class EarthquakeModule {}
```

### 關鍵差異對比

| 特性           | Go                   | TypeScript                       |
| -------------- | -------------------- | -------------------------------- |
| **語法基礎**   | `struct` + `func`    | `class` + `method`               |
| **可見性控制** | 大寫=公開，小寫=私有 | `public`, `private`, `protected` |
| **依賴注入**   | 手動建構函數         | 自動 DI 容器                     |
| **模組定義**   | 結構體 + 介面        | Class + Decorator                |
| **學習曲線**   | 較平緩，更明確       | 較陡峭，更抽象                   |
| **效能**       | 更高                 | 稍低                             |

---

## 🏗️ Go 模組化架構模式

### 目錄結構設計

```
internal/modules/
├── health/          # Health 檢查模組
│   ├── module.go    # 模組定義和建構函數
│   ├── handler.go   # HTTP Handler
│   └── types.go     # 模組專用類型
├── earthquake/      # 地震業務模組
│   ├── module.go    # 模組定義
│   ├── handler.go   # HTTP Handler
│   ├── routes.go    # 路由定義
│   └── types.go     # API 類型定義
└── common/          # 共用模組介面
    └── module.go    # 統一的 Module 介面
```

### 統一模組介面設計

```go
// 所有模組都必須實作這個介面
type Module interface {
    // 模組名稱 - 用於識別、日誌、管理
    Name() string

    // 註冊路由到 Gin 引擎
    RegisterRoutes(router *gin.Engine)

    // 模組初始化
    Initialize() error

    // 模組關閉清理
    Shutdown() error
}
```

### 依賴注入原則

- **模組不直接建立依賴**：而是接收依賴
- **使用介面而不是具體類型**：提高可測試性
- **建構函數明確聲明所需依賴**：依賴關係一目了然

---

## 🏢 企業級分層架構

### 架構層次圖

```
┌─────────────────────────────────────┐
│           HTTP Layer                │  ← Gin Router + Middleware
├─────────────────────────────────────┤
│          Module Layer               │  ← Business Modules
│  ┌─────────────┐ ┌─────────────┐   │
│  │   Health    │ │ Earthquake  │   │
│  │   Module    │ │   Module    │   │
│  └─────────────┘ └─────────────┘   │
├─────────────────────────────────────┤
│         Service Layer               │  ← Business Logic
├─────────────────────────────────────┤
│        Repository Layer             │  ← Data Access
├─────────────────────────────────────┤
│         Database Layer              │  ← PostgreSQL + PostGIS
└─────────────────────────────────────┘
```

### 模組邊界設計原則

- **清晰的職責範圍**：每個模組有明確的業務邊界
- **定義良好的介面**：模組間通過介面通信
- **避免循環依賴**：保持單向依賴關係

---

## 🔄 架構模式對比：水平 vs 垂直

### Node.js 傳統架構（水平分層）

```
src/
├── routes/           # 路由定義層
│   ├── earthquake.js # 只定義路由和中間件
│   └── health.js
├── handlers/         # 處理器層
│   ├── earthquake.js # 只處理 HTTP 請求/回應
│   └── health.js
├── services/         # 業務邏輯層
│   └── earthquake.js # 純業務邏輯
└── repositories/     # 資料存取層
    └── earthquake.js
```

**特點**：按**技術層**分割，跨資料夾依賴

### Go 模組化架構（垂直分割）

```
internal/modules/earthquake/
├── module.go     # 模組定義 + 建構函數
├── handler.go    # HTTP 處理器
├── routes.go     # 路由註冊
└── types.go      # 模組專用類型
```

**特點**：按**業務領域**分割，模組內自包含

### 兩種模式對比

| 特性         | Node.js (水平分層)          | Go (垂直模組)                     |
| ------------ | --------------------------- | --------------------------------- |
| **組織方式** | 按技術層分割                | 按業務領域分割                    |
| **檔案結構** | routes/ handlers/ services/ | modules/earthquake/ modules/user/ |
| **職責範圍** | 單一技術職責                | 完整業務職責                      |
| **依賴關係** | 跨資料夾依賴                | 模組內自包含                      |
| **新增功能** | 修改多個資料夾              | 只修改一個模組                    |
| **團隊協作** | 按技能分工                  | 按業務分工                        |
| **認知負載** | 較高（需要跨檔案理解）      | 較低（單一模組內理解）            |

---

## 💡 實際設計範例

### Health 模組範例

```go
// internal/modules/health/module.go
type HealthModule struct {
    db     *database.DB
    logger *log.Logger
}

func NewHealthModule(db *database.DB, logger *log.Logger) *HealthModule {
    return &HealthModule{
        db:     db,
        logger: logger,
    }
}

func (m *HealthModule) Name() string {
    return "health"
}

func (m *HealthModule) RegisterRoutes(router *gin.Engine) {
    router.GET("/health", m.healthCheck)
}

func (m *HealthModule) healthCheck(c *gin.Context) {
    // 健康檢查邏輯
}
```

### Earthquake 模組範例

```go
// internal/modules/earthquake/module.go
type EarthquakeModule struct {
    service service.EarthquakeService
    logger  *log.Logger
}

func NewEarthquakeModule(
    service service.EarthquakeService,
    logger *log.Logger,
) *EarthquakeModule {
    return &EarthquakeModule{
        service: service,
        logger:  logger,
    }
}

func (m *EarthquakeModule) RegisterRoutes(router *gin.Engine) {
    earthquakes := router.Group("/api/earthquakes")
    {
        earthquakes.GET("", m.getEarthquakes)
        earthquakes.GET("/:id", m.getEarthquakeDetail)
        earthquakes.POST("/search", m.searchEarthquakes)
    }
}
```

---

## 🎯 Go 垂直模組化的優勢

### 1. 🧠 認知負載更低

```javascript
// Node.js - 新增一個 API 需要修改 4 個檔案
routes/earthquake.js     ← 新增路由
handlers/earthquake.js   ← 新增處理器
services/earthquake.js   ← 新增業務邏輯
validators/earthquake.js ← 新增驗證邏輯
```

```go
// Go - 新增一個 API 只需要修改 1 個模組
internal/modules/earthquake/
├── handler.go    ← 在這裡新增方法
└── routes.go     ← 在這裡註冊路由
```

### 2. 🔒 更強的封裝性

```go
// Go - 模組內部方法可以是私有的
func (m *EarthquakeModule) GetEarthquakes(c *gin.Context) {  // 公開（大寫）
    data := m.processData()  // 私有方法，外部無法存取
}

func (m *EarthquakeModule) processData() []Data {  // 私有（小寫）
    // 模組內部邏輯
}
```

### 3. 🚀 更容易重構和測試

```go
// 可以獨立測試整個模組
func TestEarthquakeModule(t *testing.T) {
    module := NewEarthquakeModule(mockService)

    // 測試路由註冊
    router := gin.New()
    module.RegisterRoutes(router)

    // 測試 HTTP 處理
    req := httptest.NewRequest("GET", "/api/earthquakes", nil)
    // ...
}
```

---

## 🔧 Name() 方法的實際用途

### 模組識別和管理

```go
// internal/app/app.go - 應用程式管理層
type App struct {
    modules []Module
    logger  *log.Logger
}

func (app *App) RegisterModule(module Module) {
    app.logger.Printf("註冊模組: %s", module.Name())  // ← 用於日誌記錄
    app.modules = append(app.modules, module)
}

func (app *App) GetModule(name string) Module {
    for _, module := range app.modules {
        if module.Name() == name {  // ← 用於模組查找
            return module
        }
    }
    return nil
}
```

### 健康檢查和監控

```go
func (app *App) HealthCheck() map[string]string {
    status := make(map[string]string)

    for _, module := range app.modules {
        moduleName := module.Name()  // ← 用於健康檢查報告
        if err := module.Initialize(); err != nil {
            status[moduleName] = "unhealthy"
        } else {
            status[moduleName] = "healthy"
        }
    }

    return status
}
```

### 動態模組管理

```go
// 未來可以用於動態啟用/停用模組
func (app *App) DisableModule(name string) {
    for i, module := range app.modules {
        if module.Name() == name {
            app.modules = append(app.modules[:i], app.modules[i+1:]...)
            break
        }
    }
}
```

---

## 🚀 RegisterRoutes 重構目標

### 🔴 目前的問題（硬編碼路由）

```go
// internal/server/server.go - 硬編碼路由
func setupRoutes(router *gin.Engine, db *database.DB) {
    // 硬編碼！每次新增功能都要修改這個檔案
    earthquakes := router.Group("/api/earthquakes")
    {
        earthquakes.GET("", handlers.GetEarthquakes)           // ← 硬編碼
        earthquakes.GET("/:id", handlers.GetEarthquakeDetail)  // ← 硬編碼
        earthquakes.GET("/stats", handlers.GetEarthquakeStats) // ← 硬編碼
    }
}
```

### 🟢 重構後的目標（模組化路由）

```go
// internal/modules/earthquake/module.go - 模組自己管理路由
func (m *EarthquakeModule) RegisterRoutes(router *gin.Engine) {
    earthquakes := router.Group("/api/earthquakes")
    {
        earthquakes.GET("", m.getEarthquakes)        // ← 模組內部方法
        earthquakes.GET("/:id", m.getEarthquakeDetail)
        earthquakes.GET("/stats", m.getEarthquakeStats)
    }
}

// internal/server/server.go - 動態註冊
func setupRoutes(router *gin.Engine, modules []Module) {
    for _, module := range modules {
        module.RegisterRoutes(router)  // ← 動態註冊！
    }
}
```

### 重構優勢

1. **職責分離**：模組負責自己的路由，Server 只負責啟動
2. **易於維護**：新增功能只修改對應模組，Server 層不變
3. **可測試性**：可以獨立測試模組的路由註冊

---

## 🌟 現代架構趨勢

### 現代 Node.js 也在學習垂直模組化

#### NestJS 垂直模組

```typescript
// NestJS - 也是垂直模組化！
src/modules/earthquake/
├── earthquake.module.ts     # 模組定義
├── earthquake.controller.ts # 相當於 Go 的 handler.go
├── earthquake.service.ts    # 業務邏輯
└── dto/                     # 資料傳輸物件
```

#### FastAPI 路由器模式

```python
# FastAPI - 路由器模式
from fastapi import APIRouter

earthquake_router = APIRouter(prefix="/earthquakes")

@earthquake_router.get("/")
async def get_earthquakes():
    pass

# 在主應用程式中註冊
app.include_router(earthquake_router)
```

---

## 📝 設計原則總結

### 核心概念

1. **模組化 = 高內聚 + 低耦合**
2. **Go 使用 Package + 介面實現模組化**
3. **手動依賴注入比自動 DI 更明確**
4. **清晰的模組邊界是關鍵**

### 設計原則

1. **單一職責原則**：一個模組一個職責
2. **依賴倒置原則**：依賴介面而非實作
3. **開放封閉原則**：對擴展開放，對修改封閉

### 架構選擇指南

#### Go 垂直模組適合：

- **中小型團隊**：全端工程師或小團隊
- **微服務架構**：每個模組未來可能獨立部署
- **領域驅動設計**：按業務領域組織代碼
- **快速迭代**：減少跨檔案修改

#### Node.js 水平分層適合：

- **大型團隊**：前端、後端、資料庫工程師分工明確
- **複雜業務邏輯**：需要在多個 API 間共享複雜規則
- **快速原型開發**：可以快速搭建基礎架構

---

## 🎯 下一步學習重點

1. **模組結構設計**：實際設計 `internal/modules/` 目錄結構
2. **統一介面實作**：建立 `Module` 介面和實作
3. **依賴注入模式**：學習 Go 的手動 DI 模式
4. **路由重構實戰**：將硬編碼路由改為模組化路由

**Go 的模組化架構代表了現代軟體架構的發展趨勢：業務內聚性 > 技術分層！** 🚀
