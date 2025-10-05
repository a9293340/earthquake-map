# DI 容器循環依賴問題解決記錄

## 📋 問題概述

在實作 Health 模組和 DI 容器整合時，遇到了嚴重的循環依賴問題，導致應用程式在啟動時卡住無法正常運行。

## 🔍 問題症狀

### 卡住位置

1. **Logger 解析卡住** - 程式在解析 `logger` 服務時無限等待
2. **Database 解析卡住** - 程式在解析 `database` 服務時無限等待
3. **HealthHandler 解析卡住** - 程式在解析 `healthHandler` 服務時無限等待

### 日誌表現

```bash
# 程式卡在這些位置
{"message":"Resolving logger from DI container...","service":"earthquake-visualization"}
# 或
{"message":"Connecting to database...","service":"earthquake-visualization"}
# 或
{"message":"Resolving health handler from DI container...","service":"earthquake-visualization"}
```

## 🎯 根本原因分析

### 循環依賴鏈

```
Logger Factory → ResolveAs[*config.Config] → Config Factory → 可能觸發其他服務解析
Database Factory → ResolveAs[*config.Config] → Config Factory → 可能觸發其他服務解析
HealthHandler Factory → ResolveAs[HealthService] → HealthService Factory → ResolveAs[Logger/Database/Config]
```

### DI 容器雙重檢查鎖定問題

在 Singleton 模式的雙重檢查鎖定實作中：

1. **讀鎖階段**：多個 goroutine 同時檢查是否已有實例
2. **寫鎖階段**：第一個 goroutine 獲得寫鎖建立實例
3. **循環依賴**：如果 Factory 函數中又調用 `ResolveAs`，可能造成死鎖

### 具體問題代碼

```go
// ❌ 問題代碼：在 Factory 中使用 ResolveAs 造成循環依賴
container.Register("logger", &ServiceFactory{
    Factory: func(c *Container) any {
        // 這裡會觸發 Config 的解析，可能造成循環依賴
        cfg, err := ResolveAs[*config.Config](c, "config")
        if err != nil {
            panic("Failed to resolve config for logger: " + err.Error())
        }
        // ...
    },
    Lifecycle: Singleton,
})
```

## 🔧 解決方案

### 核心原則：避免 Factory 中的 DI 解析

**直接載入依賴，而不是通過 DI 容器解析**

### 修正後的代碼模式

```go
// ✅ 解決方案：直接載入配置，避免循環依賴
container.Register("logger", &ServiceFactory{
    Factory: func(c *Container) any {
        // 直接載入配置，不使用 DI 解析
        cfg, err := config.LoadConfig()
        if err != nil {
            panic("Failed to load config for logger: " + err.Error())
        }

        loggerConfig := logger.LoggerConfig{
            Level:   cfg.Logging.Level,
            Format:  cfg.Logging.Format,
            Output:  cfg.Logging.Output,
            Service: cfg.Logging.Service,
        }

        return logger.NewStructuredLogger(loggerConfig)
    },
    Lifecycle: Singleton,
})
```

### 具體修正的服務

#### 1. Logger 服務

- **問題**：`ResolveAs[*config.Config](c, "config")`
- **解決**：`config.LoadConfig()` 直接載入

#### 2. Database 服務

- **問題**：`ResolveAs[*config.Config](c, "config")`
- **解決**：`config.LoadConfig()` 直接載入

#### 3. HealthService 服務

- **問題**：`ResolveAs[*config.Config]`, `ResolveAs[logger.Logger]`, `ResolveAs[*database.DB]`
- **解決**：直接建立所有依賴，避免 DI 解析

#### 4. HealthHandler 服務

- **問題**：`ResolveAs[health.HealthService]`, `ResolveAs[*config.Config]`, `ResolveAs[logger.Logger]`
- **解決**：直接建立所有依賴，包括 HealthService

## 📊 修正前後對比

### 修正前的依賴鏈

```
healthHandler → (DI) healthService → (DI) config/logger/database
database → (DI) config
logger → (DI) config
config → 直接載入
```

### 修正後的依賴鏈

```
healthHandler → 直接建立 healthService/config/logger/database
database → 直接載入 config
logger → 直接載入 config
config → 直接載入
```

## 🎓 學習重點

### DI 容器設計原則

1. **基礎設施服務**應該直接載入依賴，避免 DI 解析
2. **業務服務**可以使用 DI 解析，但要小心循環依賴
3. **Factory 函數**中的依賴解析要謹慎，優先考慮直接建立

### 🔑 關鍵發現：ResolveAs 必須在 Factory 外部

**最重要的發現：在同一個函數中多次 ResolveAs 相同服務會產生衝突**

```go
// ❌ 錯誤模式：在 Factory 內部 ResolveAs
func registerServices(container *Container) {
    container.Register("service1", func(c *Container) any {
        cfg := ResolveAs[Config](c, "config")  // 可能衝突
        return NewService1(cfg)
    })

    container.Register("service2", func(c *Container) any {
        cfg := ResolveAs[Config](c, "config")  // 重複解析衝突
        return NewService2(cfg)
    })
}

// ✅ 正確模式：在 Factory 外部統一 ResolveAs
func registerServices(container *Container) {
    // 1. 先註冊基礎服務
    container.Register("config", ...)

    // 2. 統一解析基礎設施
    cfg := ResolveAs[Config](container, "config")
    logger := ResolveAs[Logger](container, "logger")

    // 3. 在 Factory 中直接使用已解析的實例
    container.Register("service1", func(c *Container) any {
        return NewService1(cfg)  // 直接使用，無衝突
    })

    container.Register("service2", func(c *Container) any {
        return NewService2(cfg, logger)  // 直接使用，無衝突
    })
}
```

**為什麼會衝突：**

- Singleton 雙重檢查鎖定的競爭條件
- 多個 Factory 同時請求相同服務時的死鎖風險
- DI 容器內部狀態管理的複雜性

### Singleton 雙重檢查鎖定的限制

1. **並發安全**：雙重檢查鎖定確保 Singleton 的線程安全
2. **死鎖風險**：如果 Factory 中有複雜的依賴解析，可能造成死鎖
3. **解決策略**：簡化 Factory 邏輯，避免在 Factory 中進行 DI 解析

### 架構設計考量

1. **依賴層次**：基礎設施 → 業務邏輯 → 表現層
2. **循環檢測**：設計時要考慮依賴圖的循環檢測
3. **漸進重構**：從簡單的直接依賴開始，逐步引入 DI

## 🔄 未來改進方向

### 1. 依賴圖可視化

建立工具來可視化服務依賴關係，提早發現循環依賴

### 2. 循環依賴檢測

在 DI 容器中加入循環依賴檢測機制

### 3. 模組自註冊模式

```go
// 未來的改進方向：模組自註冊
func (m *HealthModule) RegisterServices(container *Container) {
    // 每個模組管理自己的服務註冊，避免中央化的複雜依賴
}
```

### 4. Wire 工具整合

考慮使用 Google Wire 工具自動生成依賴注入代碼，避免手動管理複雜依賴

## 📝 總結

這次循環依賴問題的解決過程展示了：

1. **問題診斷**的重要性：通過詳細日誌定位卡住位置
2. **架構理解**的必要性：理解 DI 容器的工作原理
3. **漸進解決**的策略：從簡單的直接依賴開始
4. **設計原則**的價值：基礎設施服務應該保持簡單

**這個問題的解決為後續的模組化架構奠定了堅實的基礎。**

## 🛡️ 安全改進記錄

### Health Debug 密鑰安全化

**改進前：**

```go
// 硬編碼密鑰，不安全
func validateDebugAccess(debugKey string) bool {
    return debugKey == "admin123"
}
```

**改進後：**

```go
// 環境變數優先，預設值後備
func validateDebugAccess(debugKey string) bool {
    key := os.Getenv("HEALTH_CHECK_KEY")
    if key == "" {
        key = "admin123"  // 開發環境後備
        logger.Warn("Using default debug key")
    }

    // 防止空密鑰攻擊
    if debugKey == "" || key == "" {
        return false
    }

    return debugKey == key
}
```

**安全優勢：**

- 生產環境可設定自定義密鑰
- 開發環境仍可正常工作
- 防止空密鑰攻擊
- 符合 12-Factor App 配置原則
