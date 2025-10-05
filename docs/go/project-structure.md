# Go 專案結構與配置指南

## 📁 標準 Go 專案結構

```
earthquake-visualization/
├── cmd/                    # 應用程式入口點
│   └── api/               # API 服務入口
│       └── main.go        # 主程式入口
├── internal/              # 內部套件（私有，不對外公開）
│   ├── config/           # 配置管理
│   ├── handlers/         # HTTP 處理器
│   ├── middleware/       # 中介軟體
│   ├── models/           # 資料模型
│   ├── services/         # 業務邏輯服務
│   ├── repository/       # 資料存取層
│   └── server/           # 伺服器設定
├── pkg/                  # 公開套件（可被其他專案使用）
├── api/                  # API 定義檔案（OpenAPI/Swagger）
├── web/                  # 前端靜態檔案
├── scripts/              # 腳本檔案
├── docs/                 # 文件
├── test/                 # 測試檔案
├── deployments/          # 部署相關檔案
├── configs/              # 配置檔案範例
├── go.mod               # Go 模組定義
├── go.sum               # 依賴校驗檔案
├── Makefile             # 自動化指令
├── Dockerfile           # Docker 映像定義
├── docker-compose.yml   # Docker 服務編排
├── .env.example         # 環境變數範例
└── README.md            # 專案說明
```

## 🎯 目錄用途詳解

### `/cmd` - 應用程式入口
- **用途**: 存放可執行程式的主入口
- **命名**: 通常以應用程式名稱命名
- **特點**: 每個子目錄代表一個可執行程式
- **範例**: 
  - `cmd/api/main.go` - API 服務
  - `cmd/worker/main.go` - 背景工作程式
  - `cmd/cli/main.go` - 命令列工具

### `/internal` - 內部套件
- **用途**: 存放應用程式的私有程式碼
- **特點**: 只能被本專案內的程式碼引用，外部無法 import
- **優點**: 確保 API 的封裝性和安全性

#### `/internal/config` - 配置管理
```go
// 配置結構定義
type Config struct {
    Database DatabaseConfig
    Redis    RedisConfig
    Server   ServerConfig
}

// 從環境變數載入配置
func Load() (*Config, error) {
    // 實作配置載入邏輯
}
```

#### `/internal/handlers` - HTTP 處理器
```go
// HTTP 請求處理函數
func GetEarthquakes(c *gin.Context) {
    // 處理 GET /api/v1/earthquakes 請求
}
```

#### `/internal/middleware` - 中介軟體
```go
// CORS 中介軟體
func CORS() gin.HandlerFunc {
    return func(c *gin.Context) {
        // 設定 CORS 標頭
        c.Next()
    }
}
```

#### `/internal/models` - 資料模型
```go
// 地震資料模型
type Earthquake struct {
    ID        int       `json:"id" db:"id"`
    DateTime  time.Time `json:"datetime" db:"datetime"`
    Latitude  float64   `json:"latitude" db:"latitude"`
    Longitude float64   `json:"longitude" db:"longitude"`
    Magnitude float64   `json:"magnitude" db:"magnitude"`
}
```

#### `/internal/services` - 業務邏輯
```go
// 地震資料服務
type EarthquakeService struct {
    repo EarthquakeRepository
}

func (s *EarthquakeService) GetEarthquakes() ([]Earthquake, error) {
    // 業務邏輯實作
}
```

#### `/internal/repository` - 資料存取層
```go
// 資料庫存取介面
type EarthquakeRepository interface {
    GetAll() ([]Earthquake, error)
    GetByID(id int) (*Earthquake, error)
    Create(eq *Earthquake) error
}
```

### `/pkg` - 公開套件
- **用途**: 存放可以被外部專案使用的程式碼
- **特點**: 其他專案可以 import 這些套件
- **範例**: 工具函數、共用的資料結構

### 其他重要目錄

#### `/api` - API 定義
- OpenAPI/Swagger 規格檔案
- API 文件

#### `/web` - 前端資源
- 靜態檔案 (CSS, JS, 圖片)
- HTML 模板

#### `/scripts` - 腳本檔案
- 資料庫遷移腳本
- 部署腳本
- 開發工具腳本

## 📋 重要配置檔案

### `go.mod` - 模組定義
```go
module earthquake-visualization

go 1.21

require (
    github.com/gin-gonic/gin v1.9.1
    github.com/lib/pq v1.10.9
)
```

### `go.sum` - 依賴校驗
- 自動生成的檔案
- 包含所有依賴的校驗和
- 確保依賴的完整性和一致性

### `.env` - 環境變數
```bash
# 資料庫配置
DB_HOST=localhost
DB_PORT=5433
DB_USER=postgres
DB_PASSWORD=postgres123

# 伺服器配置
PORT=8081
ENVIRONMENT=development
```

### `Makefile` - 自動化指令
```makefile
# 開發伺服器
dev:
	go run cmd/api/main.go

# 建構應用程式
build:
	go build -o bin/api cmd/api/main.go

# 執行測試
test:
	go test -v ./...
```

## 🔄 專案架構原則

### 1. 關注點分離 (Separation of Concerns)
- **Handlers**: 處理 HTTP 請求/回應
- **Services**: 實作業務邏輯
- **Repository**: 處理資料存取
- **Models**: 定義資料結構

### 2. 依賴注入 (Dependency Injection)
```go
// 服務依賴於介面，而非具體實作
type EarthquakeService struct {
    repo EarthquakeRepository  // 介面
}

// 在初始化時注入具體實作
service := &EarthquakeService{
    repo: &PostgreSQLEarthquakeRepository{db: db},
}
```

### 3. 介面導向設計
```go
// 定義介面
type EarthquakeRepository interface {
    GetAll() ([]Earthquake, error)
}

// 實作介面
type PostgreSQLEarthquakeRepository struct {
    db *sql.DB
}

func (r *PostgreSQLEarthquakeRepository) GetAll() ([]Earthquake, error) {
    // PostgreSQL 實作
}
```

## 🚀 開發流程

### 1. 新增功能的步驟
1. 在 `/internal/models` 定義資料模型
2. 在 `/internal/repository` 定義資料存取介面
3. 在 `/internal/services` 實作業務邏輯
4. 在 `/internal/handlers` 實作 HTTP 處理器
5. 在 `/internal/server` 註冊路由

### 2. 測試結構
```
test/
├── unit/           # 單元測試
├── integration/    # 整合測試
└── e2e/           # 端到端測試
```

## 💡 最佳實踐

### 1. 命名慣例
- **套件名稱**: 小寫，簡短，有意義
- **檔案名稱**: 小寫，用底線分隔
- **函數名稱**: 駝峰式命名
- **常數**: 全大寫，用底線分隔

### 2. 錯誤處理
```go
func GetEarthquake(id int) (*Earthquake, error) {
    eq, err := repo.GetByID(id)
    if err != nil {
        return nil, fmt.Errorf("failed to get earthquake: %w", err)
    }
    return eq, nil
}
```

### 3. 配置管理
- 使用環境變數
- 提供預設值
- 驗證必要配置

這個結構讓程式碼組織清晰、易於維護和測試！