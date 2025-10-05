# Task 2.5 Health 模組實作與 DI 整合

## 📋 概述

本階段完成了完整的 Health 模組設計與實作，包含業務邏輯、HTTP 處理、Swagger 文件整合，以及依賴注入容器的整合。這是第一個完整的模組化實作範例。

## 🏗️ Health 模組架構

### 模組結構

```
internal/modules/health/
├── type.go      # 類型定義和資料結構
├── service.go   # 業務邏輯實作
├── handler.go   # HTTP 請求處理
└── route.go     # 路由註冊
```

### 核心組件

#### 1. 類型定義 (type.go)

- **HealthStatus**: 健康狀態枚舉 (`healthy`, `unhealthy`, `degraded`, `unknown`)
- **HealthCheck**: 單個檢查項目結構
- **SystemInfo**: 系統資源資訊 (CPU, Memory, Disk, Uptime)
- **ConfigInfo**: 配置資訊 (環境、日誌級別、可選的敏感配置)
- **HealthResponse**: 完整的健康檢查回應
- **ErrorResponse**: 統一的錯誤回應格式

#### 2. 業務邏輯 (service.go)

- **HealthService 介面**: 定義三種健康檢查模式
  - `BasicHealthCheck`: 基本應用程式狀態
  - `DetailedHealthCheck`: 包含系統資源和配置資訊
  - `DebugHealthCheck`: 包含敏感配置資訊
- **HealthServiceImpl**: 具體實作
  - 系統資源監控 (使用 `gopsutil`)
  - 資料庫健康檢查
  - 應用程式運行時間追蹤

#### 3. HTTP 處理 (handler.go)

- **查詢參數解析**: `mode` 參數決定檢查級別
- **安全驗證**: Debug 模式需要 `debugKey` 驗證
- **錯誤處理**: 完整的錯誤日誌和 HTTP 狀態碼映射
- **超時控制**: 5 秒請求超時

#### 4. 路由註冊 (route.go)

- 簡潔的路由註冊函數
- 支援路由群組和中間件擴展

## 🔗 依賴注入整合

### DI 註冊模式

```go
// 服務註冊模式
container.Register("healthService", &ServiceFactory{
    Factory: func(c *Container) any {
        // 1. 解析依賴
        cfg, err := ResolveAs[*config.Config](c, "config")
        logger, err := ResolveAs[logger.Logger](c, "logger")
        db, err := ResolveAs[*database.DB](c, "database")

        // 2. 建立服務實例
        return health.NewHealthService(cfg, logger, db)
    },
    Lifecycle: Singleton,
})
```

### 依賴關係圖

```
HealthHandler
    ├── HealthService (interface)
    ├── *config.Config
    └── logger.Logger

HealthService
    ├── *config.Config
    ├── logger.Logger
    └── *database.DB
```

### 生命週期管理

- **Singleton**: Health Service 和 Handler 都使用 Singleton
- **原因**: 無狀態服務，共享實例提高效能
- **錯誤處理**: 依賴解析失敗時 panic 並記錄日誌

## 📚 Swagger API 文件整合

### 文件註解

```go
// @Summary 應用程式健康檢查
// @Description 執行應用程式健康檢查，支援三種模式
// @Tags Health
// @Param mode query string false "檢查模式" Enums(basic, detailed, debug)
// @Param debugKey query string false "Debug 存取密鑰"
// @Success 200 {object} HealthResponse
// @Failure 403 {object} map[string]interface{}
// @Router /health [get]
```

### 類型註解

- **Swagger 類型映射**: `time.Duration` → `swaggertype:"integer"`
- **範例值**: 所有欄位都有 `example` 標籤
- **枚舉定義**: `HealthStatus` 的所有可能值

### 文件生成

```bash
swag init -g cmd/api/main.go -o docs
```

## 🔧 Server 整合

### 架構更新

```go
// 舊架構
func New(cfg *config.Config, db *database.DB) *Server

// 新架構
func New(cfg *config.Config, db *database.DB, container *app.Container, logger logger.Logger) *Server
```

### Handler 解析

```go
// 從 DI 容器取得 Handler
healthHandler, err := app.ResolveAs[*health.HealthHandler](s.container, "healthHandler")
if err != nil {
    s.logger.Error("Failed to resolve healthHandler", logger.Error(err))
    panic("Failed to resolve healthHandler")
}
```

## 🎯 API 端點設計

### 健康檢查模式

| 請求                                       | 模式     | 回應內容              |
| ------------------------------------------ | -------- | --------------------- |
| `GET /health`                              | Basic    | 基本應用程式狀態      |
| `GET /health?mode=detailed`                | Detailed | + 系統資源 + 基本配置 |
| `GET /health?mode=debug&debugKey=admin123` | Debug    | + 敏感配置資訊        |

### 安全控制

- **Debug 模式**: 需要正確的 `debugKey`
- **權限驗證**: 失敗時回傳 `403 Forbidden`
- **日誌記錄**: 記錄未授權存取嘗試

### HTTP 狀態碼映射

| Health Status         | HTTP Status               | 說明       |
| --------------------- | ------------------------- | ---------- |
| `healthy`, `degraded` | 200 OK                    | 服務可用   |
| `unhealthy`           | 503 Service Unavailable   | 服務不可用 |
| `unknown`             | 500 Internal Server Error | 檢查失敗   |

## 📊 系統監控功能

### 資源監控

- **CPU 使用率**: 1 秒採樣平均值
- **記憶體使用率**: 虛擬記憶體使用百分比
- **磁碟使用率**: 根目錄使用百分比
- **應用程式運行時間**: 從啟動到現在的時間

### 資料庫健康檢查

```go
func (s *HealthServiceImpl) checkDatabase(ctx context.Context) HealthCheck {
    start := time.Now()
    err := s.db.QuickHealthCheck(ctx)

    if err != nil {
        return HealthCheck{
            Status:  StatusUnhealthy,
            Message: fmt.Sprintf("Database connection failed: %v", err),
            // ...
        }
    }

    return HealthCheck{
        Status:  StatusHealthy,
        Message: "Database connection is healthy",
        // ...
    }
}
```

## 🎓 學習重點

### DI 模式掌握

1. **服務註冊**: Factory 函數模式
2. **依賴解析**: 類型安全的解析
3. **生命週期管理**: Singleton vs Scoped vs Transient
4. **錯誤處理**: 解析失敗的處理策略

### 模組化設計

1. **職責分離**: Types, Service, Handler, Routes
2. **介面設計**: 清晰的服務介面定義
3. **依賴管理**: 明確的依賴關係
4. **可測試性**: 介面導向的設計

### HTTP API 設計

1. **查詢參數**: 模式選擇和參數驗證
2. **安全控制**: 分級存取和權限驗證
3. **錯誤處理**: 統一的錯誤回應格式
4. **文件化**: 完整的 Swagger 註解

### Go 語言特性

1. **介面實作**: 隱式介面實作
2. **錯誤處理**: 明確的錯誤返回和處理
3. **並發安全**: 無狀態服務的設計
4. **包管理**: 模組化的包結構

## 🔄 架構演進思考

### 當前架構問題

1. **手動註冊**: 每個模組需要手動在 `registry.go` 註冊
2. **中央化管理**: 所有服務註冊集中在一個檔案
3. **擴展性**: 新增模組需要修改核心檔案

### 下一階段改進

1. **模組自註冊**: 每個模組提供自己的註冊函數
2. **介面統一**: 定義統一的模組介面
3. **自動發現**: 反射或約定式的自動註冊

### 重構時機

- Health 模組完成並驗證功能正常
- 開始 Earthquake Handler 實作之前
- 統一所有模組的架構模式

## 🚀 下一步計劃

1. **解決執行時問題**: 確保 Health API 正常運行
2. **驗證 Swagger UI**: 測試互動式 API 文件
3. **模組化重構**: 統一架構模式
4. **Earthquake Handler**: 應用學到的模組化模式

## 📚 相關文件

- [Go DI 容器實作](./go/dependency-injection.md)
- [Go 並發和鎖機制](./go/concurrency-locks.md)
- [Task 2.3 模組化架構](./task2-3-modular-architecture.md)
- [Task 2.4 DI 容器實作](./task2-4-di-container-implementation.md)

---

**這個 Health 模組實作展示了完整的企業級模組設計模式，為後續模組提供了標準範本。**
