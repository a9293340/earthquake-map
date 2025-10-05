# 🏗️ Task 2.3 模組化架構重構實作記錄

## 📋 任務概述

**Task 2.3：重構專案架構為模組化組織**

### 🎯 主要目標

1. 建立企業級模組化架構
2. 實現鬆耦合、高內聚的系統設計
3. 為後續依賴注入和 Wire 工具整合奠定基礎
4. 將硬編碼路由改為模組化路由管理

---

## 📚 理論學習階段

### 🎓 第一堂課：模組化架構理論基礎

#### 核心設計原則

- **高內聚 (High Cohesion)**：模組內部元素緊密相關，共同完成明確功能
- **低耦合 (Low Coupling)**：模組間依賴關係最小化，通過介面通信

#### Go vs TypeScript 模組化對比

| 特性           | Go                   | TypeScript                       |
| -------------- | -------------------- | -------------------------------- |
| **語法基礎**   | `struct` + `func`    | `class` + `method`               |
| **可見性控制** | 大寫=公開，小寫=私有 | `public`, `private`, `protected` |
| **依賴注入**   | 手動建構函數         | 自動 DI 容器                     |
| **模組定義**   | 結構體 + 介面        | Class + Decorator                |
| **學習曲線**   | 較平緩，更明確       | 較陡峭，更抽象                   |
| **效能**       | 更高                 | 稍低                             |

#### 架構模式對比：水平 vs 垂直

**Node.js 傳統架構（水平分層）**：

```
src/
├── routes/           # 路由定義層
├── handlers/         # 處理器層
├── services/         # 業務邏輯層
└── repositories/     # 資料存取層
```

**Go 模組化架構（垂直分割）**：

```
internal/modules/earthquake/
├── module.go     # 模組定義 + 建構函數
├── handler.go    # HTTP 處理器
├── routes.go     # 路由註冊
└── types.go      # 模組專用類型
```

#### 關鍵差異

- **Node.js**：按技術層分割，跨資料夾依賴
- **Go**：按業務領域分割，模組內自包含
- **認知負載**：Go 更低（單一模組內理解）

---

### 🎓 第二堂課：模組結構設計

#### 企業級目錄架構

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

#### HTTP 請求完整流程

```
Request → App Layer → Module Registry → 單一 Module → 多個 Service → Repository → DB/Redis
```

**核心理解**：

- **一個請求只對應一個模組**
- **一個模組可以使用多個 Service**
- **每個 Service 有自己的 Repository**
- **Repository 負責所有資料存取**

---

## 🛠️ 實作階段

### 📋 實作小節 2.3.1：建立模組化基礎架構

#### ✅ 已完成項目

##### 1. 建立共用模組介面

**檔案**：`internal/modules/common/module.go`

```go
// Module 定義所有業務模組必須實作的介面
type Module interface {
	// 模組識別 - 返回模組名稱
	Name() string

	// 路由註冊 - 每個模組負責註冊自己的路由
	RegisterRoutes(router *gin.Engine)

	// 生命週期管理
	Initialize() error // 模組初始化（連接檢查、預載入等）
	Shutdown() error   // 優雅關閉（清理資源、關閉連接等）

	// 健康檢查 - 用於監控和診斷
	HealthCheck() error
}
```

**重要學習點**：

- Go 使用 `interface` 而不是 `struct` 定義抽象行為
- 所有方法名稱都要大寫開頭（公開方法）
- 介面實作是隱式的，不需要明確聲明 `implements`

##### 2. 建立共用類型定義

**檔案**：`internal/modules/common/types.go`

**ModuleInfo 結構優化**：

```go
type ModuleInfo struct {
	// 必填欄位
	Name        string   `json:"name"`        // 模組名稱（必填）
	Version     string   `json:"version"`     // 模組版本（必填，如 "1.0.0"）
	Description string   `json:"description"` // 模組功能描述（必填）

	// 選填欄位 - 使用指標表示可選
	Author       *string           `json:"author,omitempty"`       // 模組作者或團隊
	License      *string           `json:"license,omitempty"`      // 授權協議（如 "MIT"）
	Tags         []string          `json:"tags,omitempty"`         // 模組標籤
	Dependencies []string          `json:"dependencies,omitempty"` // 依賴的其他模組名稱
	CreatedAt    *time.Time        `json:"created_at,omitempty"`   // 模組建立時間
	UpdatedAt    *time.Time        `json:"updated_at,omitempty"`   // 最後更新時間
	Metadata     map[string]string `json:"metadata,omitempty"`     // 自定義元數據
}
```

**設計決策**：

- **必填欄位**：Name, Version, Description（核心資訊）
- **選填欄位**：使用指標 `*string` 和 `omitempty` 標籤
- **避免過度設計**：保持簡單實用

**其他重要類型**：

- `ModuleStatus`：模組運行狀態枚舉
- `ModuleHealth`：詳細健康狀態資訊
- `AdvancedModule`：進階模組介面（可選實作）
- `ConfigurableModule`：支援動態配置的模組介面
- `ModuleRegistry`：模組註冊表標準介面

---

## 🔧 Go 語言深度學習

### 併發安全和鎖機制

#### 為什麼需要 Lock？

Go 是併發語言，多個 Goroutine 可能同時存取同一個變數，會造成**競態條件（Race Condition）**。

```go
// ❌ 危險！沒有 Lock 的情況
func (m *EarthquakeModule) handleRequest(c *gin.Context) {
    m.health.CheckCount++  // 可能導致資料遺失
}

// ✅ 安全！使用 Lock 保護
func (m *EarthquakeModule) handleRequest(c *gin.Context) {
    m.mutex.Lock()         // 🔒 獲得獨占鎖
    m.health.CheckCount++  // 安全地修改
    m.mutex.Unlock()       // 🔓 釋放鎖
}
```

#### Lock 類型差異

- **`Lock()`/`Unlock()`**：獨占鎖，用於寫入操作
- **`RLock()`/`RUnlock()`**：共享鎖，用於讀取操作
- **`defer Unlock()`**：確保函數結束時釋放鎖

### Go Singleton 模式實現

#### 方法三：應用程式層管理（推薦）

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

## 🔄 依賴注入模式學習

### 生命週期對比

| 生命週期      | Fastify Awilix          | Go 實現方式    | 使用場景                   |
| ------------- | ----------------------- | -------------- | -------------------------- |
| **Singleton** | `asClass().singleton()` | App 層統一管理 | 資料庫連接、配置、模組實例 |
| **Scoped**    | `asClass().scoped()`    | 請求級別建立   | 每個 HTTP 請求的 Context   |
| **Transient** | `asClass().transient()` | 每次都新建     | 純函數、無狀態服務         |

### Go DI 容器設計概念

```go
// Container DI 容器（相當於 Awilix Container）
type Container struct {
    registrations map[string]*Registration
    singletons    map[string]interface{}
    mutex         sync.RWMutex
}

// 註冊依賴
func (c *Container) Register(name string, factory func(c *Container) interface{}, lifecycle LifecycleType)

// 解析依賴
func (c *Container) Resolve(name string) (interface{}, error)
```

---

## 📊 進度總結

### ✅ 已完成

1. **📋 Module 公用設定**：

   - ✅ `internal/modules/common/module.go` - 統一 Module 介面
   - ✅ `internal/modules/common/types.go` - 豐富的共用類型定義

2. **📚 理論基礎**：
   - ✅ 模組化架構設計原則
   - ✅ Go vs TypeScript 模組化對比
   - ✅ HTTP 請求流程理解
   - ✅ 併發安全和 Singleton 模式
   - ✅ 依賴注入模式學習

### ⏳ 進行中

- **🚀 App Layer 應用程式管理層**：
  - ✅ `internal/app/config.go` - 配置管理系統
  - ⏳ `internal/app/container.go` - DI 容器實作
  - ⏳ `internal/app/registry.go` - 模組註冊器
  - ⏳ `internal/app/app.go` - 主應用程式結構

### 📋 待完成

1. **🏥 Health 模組實作**
2. **🌍 Earthquake 模組實作**
3. **🔧 Server 重構與整合**

---

## 🎯 關鍵學習成果

### 架構設計理解

- **垂直模組化**：按業務領域組織，而非技術分層
- **模組自包含**：每個模組管理自己的路由、處理器、類型
- **統一介面**：所有模組遵循相同的 `Module` 介面規範

### Go 語言進階概念

- **介面 vs 結構體**：`interface` 定義行為，`struct` 定義資料
- **併發安全**：使用 `sync.RWMutex` 保護共享資源
- **Singleton 模式**：App 層統一管理實例生命週期
- **依賴注入**：手動 DI 容器，明確控制依賴關係

### 與 TypeScript 對比洞察

- **Go**：手動、明確、完全控制，更好的效能
- **TypeScript**：自動、抽象、框架約束，更高的開發效率
- **設計哲學**：Go 強調簡潔和明確，TypeScript 強調靈活和抽象

---

## 🚀 下一步計劃

### 即將實作

1. **⚙️ config.go**：模組化配置系統
2. **🔧 container.go**：完整 DI 容器實作（重點課程）
3. **📋 registry.go**：模組註冊和依賴管理
4. **🚀 app.go**：應用程式生命週期管理

### 學習重點

- **Go 依賴注入理論**：DI 概念、實踐方式、與 TypeScript 對比
- **Wire 工具深入理解**：Google 官方編譯時 DI 解決方案
- **DI 容器詳細實作**：生命週期管理、併發安全、工廠模式
- **配置系統設計**：模組化配置、環境變數、驗證機制
- **應用程式架構**：啟動流程、優雅關閉、錯誤處理

---

## 🛠️ 實作階段：App Layer 配置系統

### ⚙️ 實作小節 2.3.2：建立配置管理系統

#### ✅ 已完成項目

##### 1. 建立配置結構體系統

**檔案**：`internal/app/config.go`

**核心配置架構**：

```go
// Config 應用程式總配置 - 分層設計
type Config struct {
    Server   ServerConfig   `json:"server"`    // HTTP 伺服器配置
    Database DatabaseConfig `json:"database"`  // 資料庫連接配置
    Modules  ModulesConfig  `json:"modules"`   // 模組化配置
    Logging  LoggingConfig  `json:"logging"`   // 日誌系統配置
}
```

**模組化配置設計**：

```go
// ModulesConfig 支援各模組獨立配置
type ModulesConfig struct {
    Health     HealthModuleConfig     `json:"health"`
    Earthquake EarthquakeModuleConfig `json:"earthquake"`
}

// 每個模組有自己的配置區塊
type EarthquakeModuleConfig struct {
    Enabled         bool          `json:"enabled"`
    MaxPageSize     int           `json:"max_page_size"`
    DefaultPageSize int           `json:"default_page_size"`
    CacheEnabled    bool          `json:"cache_enabled"`
    CacheTTL        time.Duration `json:"cache_ttl"`
}
```

##### 2. 三層配置載入系統

**配置優先級**：預設值 < JSON 檔案 < 環境變數

```go
func LoadConfig() (*Config, error) {
    // 1. 載入預設配置（最低優先級）
    config := getDefaultConfig()

    // 2. 嘗試從 JSON 檔案載入（中等優先級）
    if data, err := os.ReadFile("config.json"); err == nil {
        json.Unmarshal(data, config)  // 合併配置，保留未覆蓋的預設值
    }

    // 3. 環境變數覆蓋（最高優先級）
    overrideFromEnv(config)

    return config, nil
}
```

##### 3. 環境變數支援系統

**雲端部署友好**：

```go
func overrideFromEnv(config *Config) {
    // 支援 Cloud Run、Kubernetes 環境變數注入
    if host := os.Getenv("SERVER_HOST"); host != "" {
        config.Server.Host = host
    }
    if dbPassword := os.Getenv("DATABASE_PASSWORD"); dbPassword != "" {
        config.Database.Password = dbPassword  // 機密資訊從 Secret Manager
    }
    // 類型安全的轉換，失敗時保持原值
    if port := os.Getenv("SERVER_PORT"); port != "" {
        if p, err := strconv.Atoi(port); err == nil {
            config.Server.Port = p
        }
    }
}
```

#### 🎯 重要設計決策

##### 1. 可見性控制優化

- **`getDefaultConfig()`**：私有函數（小寫），僅內部使用
- **`LoadConfig()`**：公開函數（大寫），外部統一入口
- **避免不必要的 API 暴露**

##### 2. 容錯設計原則

- **JSON 檔案可選**：不存在時使用預設配置，不報錯
- **環境變數容錯**：格式錯誤時保持原配置，不崩潰
- **分層覆蓋**：每層都是可選的，確保系統穩定性

##### 3. 雲端部署支援

**多環境配置策略**：

| 環境           | 配置來源                                   | 管理方式           |
| -------------- | ------------------------------------------ | ------------------ |
| **Local**      | 硬編碼預設值 + 本地 config.json            | 開發便利性         |
| **QA/Staging** | Cloud Storage config.json + Secret Manager | 非機密 vs 機密分離 |
| **Production** | Cloud Storage config.json + Secret Manager | 安全性最高         |

**Cloud Run 整合範例**：

```yaml
# cloud-run.yml
env:
  - name: SERVER_HOST
    value: '0.0.0.0' # 允許外部存取
  - name: DATABASE_PASSWORD
    valueFrom:
      secretKeyRef:
        name: db-secret # Secret Manager 管理
        key: password
```

#### 🔄 與 TypeScript 對比學習

| 特性          | Go 實作                         | TypeScript 實作                |
| ------------- | ------------------------------- | ------------------------------ |
| **環境變數**  | `os.Getenv("VAR")`              | `process.env.VAR`              |
| **JSON 解析** | `json.Unmarshal(data, &config)` | `JSON.parse(data)`             |
| **類型轉換**  | `strconv.Atoi()` + 錯誤檢查     | `parseInt()`                   |
| **配置合併**  | 指標修改原結構體                | `{ ...config, ...newConfig }`  |
| **錯誤處理**  | 明確的 `error` 返回             | try/catch 或 Promise rejection |

#### 📊 配置系統架構圖

```
🏠 Local Development
├── getDefaultConfig() (硬編碼預設)
├── config.json (可選檔案)
└── 環境變數 (開發覆蓋)

☁️ Cloud Deployment
├── getDefaultConfig() (基礎預設)
├── Cloud Storage: config.json (非機密配置)
├── Secret Manager (機密資訊)
└── Cloud Run 環境變數 (最終覆蓋)
```

#### 🔒 安全最佳實踐

1. **機密資訊分離**：密碼、API Key 使用 Secret Manager
2. **環境變數優先**：允許緊急情況下快速覆蓋配置
3. **版本控制安全**：機密資訊永不進入 Git
4. **類型安全**：環境變數字串安全轉換為對應類型

#### 💡 學習重點總結

- **分層配置設計**：預設值 → 檔案 → 環境變數的優先級系統
- **容錯機制**：每個配置層都是可選的，確保系統穩定性
- **雲端整合**：天然支援 Cloud Run、Kubernetes 等容器化部署
- **安全實踐**：機密與非機密配置分離管理
- **Go 語言特性**：指標修改、錯誤處理、可見性控制

**配置系統為整個模組化架構提供了靈活、安全、雲端友好的基礎！** ⚙️

---

## 📚 理論學習階段：Go 依賴注入深度解析

### 🎓 專門課程：Go DI 理論與實踐

#### ✅ 已完成學習

##### 1. 依賴注入核心概念

**什麼是依賴注入**：

- **控制反轉 (IoC)**：不要自己建立依賴，而是接收依賴
- **依賴介面**：高層模組不依賴低層模組，都依賴抽象介面
- **外部注入**：依賴關係在運行時注入，而不是編譯時硬編碼

**傳統方式 vs DI 方式**：

```go
// ❌ 傳統方式 - 硬依賴
func NewUserService() *UserService {
    return &UserService{
        db: postgres.NewConnection(),  // ← 硬編碼依賴
        logger: log.New(),            // ← 硬編碼依賴
    }
}

// ✅ DI 方式 - 依賴注入
func NewUserService(db Database, logger Logger) *UserService {
    return &UserService{
        db:     db,      // ← 外部注入
        logger: logger,  // ← 外部注入
    }
}
```

##### 2. Go DI 實踐方法對比

| 方法             | 複雜度 | 靈活性 | 效能 | 適用場景   |
| ---------------- | ------ | ------ | ---- | ---------- |
| **手動建構函數** | 低     | 中     | 高   | 小型專案   |
| **工廠函數**     | 中     | 高     | 高   | 中型專案   |
| **DI 容器**      | 高     | 很高   | 中   | 大型專案   |
| **Wire 工具**    | 中     | 高     | 很高 | 企業級專案 |

##### 3. Go vs TypeScript DI 深度對比

| 特性         | Go           | TypeScript (NestJS) |
| ------------ | ------------ | ------------------- |
| **DI 方式**  | 手動建構函數 | 自動 Decorator      |
| **類型安全** | 編譯時檢查   | 編譯時 + 運行時     |
| **效能**     | 零運行時開銷 | 反射開銷            |
| **學習曲線** | 平緩         | 陡峭                |
| **靈活性**   | 完全控制     | 框架約束            |
| **除錯難度** | 容易         | 較困難              |
| **測試友好** | 非常友好     | 友好                |

##### 4. Wire 工具深入理解

**Wire 核心特性**：

- **編譯時 DI 工具**：不是運行時框架
- **零運行時開銷**：編譯時生成高效代碼
- **類型安全**：編譯時檢查所有依賴
- **Google 官方**：有保障的維護和支援

**Wire 工作流程**：

```
定義 Provider 函數 → 寫 Wire 配置 → 運行 wire 命令 → 生成建構代碼 → 編譯高效二進制
```

**Wire vs 其他方案對比**：

| 特性         | 手動 DI | Wire   | 運行時 DI 框架   |
| ------------ | ------- | ------ | ---------------- |
| **效能**     | 最高    | 最高   | 中等（反射開銷） |
| **類型安全** | 編譯時  | 編譯時 | 運行時           |
| **代碼量**   | 多      | 少     | 最少             |
| **學習曲線** | 平緩    | 中等   | 陡峭             |
| **除錯難度** | 容易    | 容易   | 困難             |
| **靈活性**   | 高      | 中     | 最高             |

##### 5. DI 設計模式和最佳實踐

- **SOLID 原則應用**：依賴倒置原則、介面隔離原則
- **測試友好性**：Mock 依賴注入，提高可測試性
- **循環依賴處理**：介面分離、事件驅動解決方案
- **裝飾器模式**：通過 DI 實現功能增強

#### 🎯 重要學習成果

- **理解 DI 本質**：控制反轉和依賴倒置的深層含義
- **掌握 Go DI 特色**：明確性、效能、簡潔性、可控性
- **了解 Wire 優勢**：編譯時 DI 的獨特價值
- **建立設計思維**：如何設計可測試、可維護的依賴關係

**理論基礎已經紮實建立，為後續 container.go 實作奠定了堅實基礎！** 📚

---

---

## 🔧 實作階段：DI 容器系統完成

### ✅ 已完成實作

#### **1. 🏗️ Container (父容器) 完整實現**

**核心功能**：

- **Register()**: 註冊服務工廠函數到容器
- **Resolve()**: 解析 Singleton 和 Transient 生命週期
- **CreateScoped()**: 建立請求範圍容器
- **resolveSingleton()**: 雙重檢查鎖定實現

**設計特色**：

- **職責明確**：只處理應用程式級別的服務
- **拒絕 Scoped**：不處理請求範圍概念，保持職責分離
- **併發安全**：使用 RWMutex 保護共享狀態

#### **2. 🔄 ScopedContainer (子容器) 完整實現**

**核心功能**：

- **Resolve()**: 解析所有生命週期的依賴
- **resolveScoped()**: 請求範圍內的雙重檢查鎖定
- **生命週期委託**: Singleton 委託父容器，Scoped 本地處理

**設計特色**：

- **繼承設計**：繼承父容器的工廠函數
- **範圍隔離**：每個請求有獨立的實例存儲
- **自動回收**：請求結束後自動被 GC 回收

#### **3. 🎯 通用雙重檢查鎖定實現**

**重構成果**：

- **DRY 原則**：消除重複的雙重檢查鎖定代碼
- **參數化設計**：支援不同的存儲 map 和鎖
- **類型安全**：編譯時檢查參數類型

```go
func resolveWithDoubleCheck(
    name string,
    factory *ServiceFactory,
    instanceMap map[string]any,  // 可變：singletons 或 scoped
    mutex *sync.RWMutex,        // 可變：不同容器的鎖
    container *Container,        // 可變：父容器或當前容器
) (any, error)
```

#### **4. 📊 三種生命週期完整支援**

| 生命週期      | Container 處理  | ScopedContainer 處理 | 存儲位置                 |
| ------------- | --------------- | -------------------- | ------------------------ |
| **Singleton** | ✅ 雙重檢查鎖定 | ✅ 委託父容器        | `Container.singletons`   |
| **Scoped**    | ❌ 拒絕處理     | ✅ 雙重檢查鎖定      | `ScopedContainer.scoped` |
| **Transient** | ✅ 每次新建     | ✅ 每次新建          | 不存儲                   |

### 🎓 重要學習成果

#### **1. 分層設計哲學**

**Go 分層設計 vs Awilix 統一設計**：

- **App 層 (Container)**：只處理應用程式級別概念
- **Middleware 層 (ScopedContainer)**：處理請求範圍概念
- **職責分離**：每層只處理自己理解的概念

#### **2. 相對 Singleton 概念**

**深刻洞察**：

- **Container.Singleton**: 應用程式級別的單例
- **ScopedContainer.Scoped**: 請求級別的單例
- **實現方式相同**：都使用雙重檢查鎖定模式

#### **3. 併發安全精通**

**雙重檢查鎖定模式**：

- **第一次檢查 (讀鎖)**：快速路徑，大部分情況直接返回
- **第二次檢查 (寫鎖)**：防止競爭條件，確保只建立一個實例
- **鎖升級避免**：讀鎖不能直接升級為寫鎖

#### **4. 代碼重構能力**

**重構思維**：

- **識別重複**：發現兩種實現本質相同
- **抽取通用**：建立可重複使用的函數
- **參數化設計**：支援不同使用場景

### 🏗️ 架構設計完成度

#### **已完成的核心組件**

```
internal/app/
├── config.go      ✅ 配置管理系統
├── container.go   ✅ DI 容器系統 (完整)
├── registry.go    ⏳ 服務註冊邏輯 (下一步)
└── app.go         ⏳ 應用程式生命週期管理 (最後整合)
```

#### **DI 容器功能完整性**

- ✅ **三種生命週期**：Singleton, Scoped, Transient
- ✅ **併發安全**：RWMutex + 雙重檢查鎖定
- ✅ **依賴注入**：工廠函數支援依賴解析
- ✅ **請求範圍**：ScopedContainer 完整實現
- ✅ **錯誤處理**：完善的錯誤訊息和類型檢查
- ✅ **代碼品質**：DRY 原則，清晰註釋

**DI 容器系統已達到企業級品質標準！** 🚀

---

**Task 2.3 DI 容器核心已完成，準備進入服務註冊階段！** 🎉
