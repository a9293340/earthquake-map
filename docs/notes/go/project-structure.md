# Go 專案結構學習筆記

## 📚 學習目標

- 理解 Go 專案的標準結構
- 掌握 `internal` 資料夾的特殊含義
- 學會組織大型 Go 專案
- 了解 Go 的可見性和封裝機制

## 🎯 Go 專案結構核心概念

### Go 的特殊資料夾

Go 語言有幾個具有**特殊含義**的資料夾名稱：

```
project/
├── cmd/           # 應用程式入口點
├── internal/      # 私有程式碼（重要！）
├── pkg/           # 可被外部使用的程式庫
├── api/           # API 定義檔案
├── web/           # Web 資源
├── scripts/       # 腳本檔案
├── docs/          # 文件
├── test/          # 測試檔案
└── vendor/        # 依賴套件（由 go mod 管理）
```

## 🔒 `internal` 資料夾的特殊含義

### **Go 編譯器的強制規則**

`internal` 資料夾有 Go 編譯器**強制執行**的特殊規則：

```go
// ✅ 允許：同一個專案內部存取
// 在 earthquake-visualization 專案中
import "earthquake-visualization/internal/database"

// ❌ 禁止：外部專案存取
// 在其他專案中
import "earthquake-visualization/internal/database"  // 編譯錯誤！
```

### **規則詳解**

```
github.com/user/project/
├── internal/
│   ├── database/     # 只能被 project 內部使用
│   ├── handlers/     # 只能被 project 內部使用
│   └── config/       # 只能被 project 內部使用
├── pkg/
│   └── utils/        # 可以被外部專案使用
└── cmd/
    └── api/          # 應用程式入口
```

**存取規則**：

- ✅ `cmd/api/` 可以存取 `internal/database/`
- ✅ `internal/handlers/` 可以存取 `internal/database/`
- ❌ 外部專案**無法**存取任何 `internal/` 下的套件

## 🏗️ 我們專案的結構分析

### **實際專案結構**

```
earthquake-visualization/
├── cmd/
│   └── api/
│       └── main.go           # 應用程式入口點
├── internal/                 # 私有程式碼區域
│   ├── config/
│   │   └── config.go         # 配置管理
│   ├── database/
│   │   ├── connection.go     # 資料庫連線
│   │   └── health.go         # 健康檢查
│   ├── handlers/
│   │   └── health.go         # HTTP 處理器
│   ├── middleware/
│   │   └── ...               # 中介軟體
│   └── server/
│       └── server.go         # HTTP 伺服器
├── scripts/
│   └── migrations/           # 資料庫遷移
├── docs/
│   └── notes/                # 學習筆記
└── go.mod                    # 模組定義
```

### **為什麼這樣設計？**

#### **1. `cmd/api/main.go` - 應用程式入口**

```go
package main

import (
    "earthquake-visualization/internal/config"    // ✅ 內部存取
    "earthquake-visualization/internal/database"  // ✅ 內部存取
    "earthquake-visualization/internal/server"    // ✅ 內部存取
)

func main() {
    // 應用程式啟動邏輯
}
```

**特點**：

- `package main`：Go 的可執行程式入口
- 可以存取所有 `internal/` 套件
- 負責組裝和啟動整個應用程式

#### **2. `internal/` - 私有實作細節**

```go
// internal/database/connection.go
package database

// 這個結構體只能在專案內部使用
type DB struct {
    *sql.DB
    config *config.DatabaseConfig
}

// 這個函數只能在專案內部呼叫
func Connect(cfg *config.DatabaseConfig) (*DB, error) {
    // 實作細節...
}
```

**特點**：

- 包含所有業務邏輯和實作細節
- 外部專案無法直接使用
- 可以自由重構，不影響外部使用者

## 🔍 與其他語言的對比

### **Java 對比**

```java
// Java 的可見性修飾符
public class Database {        // 公開類別
    private Connection conn;   // 私有欄位

    public void connect() {    // 公開方法
        // ...
    }

    private void cleanup() {   // 私有方法
        // ...
    }
}
```

### **Go 的可見性規則**

```go
// Go 使用首字母大小寫控制可見性
package database

type DB struct {              // 公開結構體（首字母大寫）
    conn *sql.DB             // 私有欄位（首字母小寫）
}

func Connect() (*DB, error) { // 公開函數（首字母大寫）
    return &DB{}, nil
}

func cleanup() {             // 私有函數（首字母小寫）
    // ...
}
```

### **internal 提供額外的保護層**

```go
// 即使是公開的（首字母大寫），在 internal 中也不能被外部存取
package database

type DB struct {        // 公開結構體，但在 internal 中
    // ...
}

func Connect() *DB {    // 公開函數，但在 internal 中
    // ...
}
```

## 🎯 實際應用場景

### **1. 微服務架構**

```
user-service/
├── cmd/
│   └── user-api/
├── internal/           # 用戶服務的私有邏輯
│   ├── user/          # 用戶業務邏輯
│   ├── auth/          # 認證邏輯
│   └── database/      # 資料庫存取
└── pkg/
    └── userapi/       # 對外提供的 API 客戶端
```

**其他服務可以**：

```go
import "github.com/company/user-service/pkg/userapi"  // ✅ 允許

// 但不能：
import "github.com/company/user-service/internal/user"  // ❌ 編譯錯誤
```

### **2. 程式庫開發**

```
awesome-lib/
├── pkg/
│   └── awesomelib/    # 公開 API
├── internal/
│   ├── parser/        # 內部解析器
│   ├── cache/         # 內部快取
│   └── utils/         # 內部工具
└── cmd/
    └── cli/           # 命令列工具
```

**使用者只能**：

```go
import "github.com/company/awesome-lib/pkg/awesomelib"  // ✅ 公開 API
```

## 🏆 最佳實踐

### **1. 什麼放在 `internal/`？**

✅ **應該放在 internal/**：

- 業務邏輯實作
- 資料庫存取層
- HTTP 處理器
- 中介軟體
- 配置管理
- 內部工具函數

❌ **不應該放在 internal/**：

- 對外提供的 API 客戶端
- 可重用的工具程式庫
- 公開的資料結構定義

### **2. 套件組織原則**

```go
// ✅ 好的組織方式
internal/
├── user/           # 按功能領域組織
│   ├── service.go  # 業務邏輯
│   ├── model.go    # 資料模型
│   └── repo.go     # 資料存取
├── auth/
│   ├── jwt.go
│   └── middleware.go
└── database/
    ├── connection.go
    └── migration.go

// ❌ 不好的組織方式
internal/
├── services/       # 按技術層級組織（不推薦）
├── models/
├── repositories/
└── controllers/
```

### **3. 依賴方向**

```
cmd/api/main.go
    ↓
internal/server/
    ↓
internal/handlers/
    ↓
internal/database/
```

**規則**：

- 高層模組依賴低層模組
- 避免循環依賴
- 依賴應該指向穩定的方向

## 🔧 實際範例：重構建議

### **目前結構**

```go
// internal/handlers/health.go
func (h *HealthHandler) HealthCheck(c *gin.Context) {
    // 直接呼叫資料庫
    dbHealth := h.db.HealthCheck(ctx)
    // ...
}
```

### **更好的結構**

```go
// internal/health/service.go
package health

type Service struct {
    db *database.DB
}

func (s *Service) CheckHealth(ctx context.Context) *HealthStatus {
    // 業務邏輯
}

// internal/handlers/health.go
func (h *HealthHandler) HealthCheck(c *gin.Context) {
    // 呼叫服務層
    status := h.healthService.CheckHealth(ctx)
    c.JSON(http.StatusOK, status)
}
```

## 💡 重要觀念

### **1. internal 是編譯器強制的**

```bash
# 這會產生編譯錯誤
go get github.com/other-project/earthquake-visualization/internal/database
# Error: use of internal package not allowed
```

### **2. internal 可以有多層**

```go
internal/
├── user/
│   ├── internal/      # user 套件的私有部分
│   │   └── crypto/    # 只能被 user 套件使用
│   └── service.go
└── auth/
    └── service.go
```

### **3. 測試檔案的特殊性**

```go
// internal/database/connection_test.go
package database

// 測試檔案可以存取同套件的私有成員
func TestConnect(t *testing.T) {
    // 可以測試私有函數和結構體
}
```

## 🎉 總結

Go 的 `internal` 資料夾是一個**編譯器層級的封裝機制**：

1. **強制私有性**：外部專案無法存取 internal 套件
2. **清晰的邊界**：明確區分公開 API 和私有實作
3. **重構友善**：可以自由修改 internal 程式碼而不影響外部
4. **團隊協作**：防止意外依賴內部實作細節

**這是 Go 語言獨有的特性，讓大型專案的架構更加清晰和可維護！** 🚀

---

_學習日期：2025/01/27_  
_相關檔案：整個專案結構_  
_重要程度：⭐⭐⭐⭐⭐_
