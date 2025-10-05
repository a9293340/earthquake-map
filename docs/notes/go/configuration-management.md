# ⚙️ Go 配置管理系統設計

## 📚 核心概念

### 🎯 配置管理的重要性

配置管理是現代應用程式的核心組件，負責管理不同環境下的應用程式設定。一個好的配置系統應該支援：

- **多環境部署**：開發、測試、生產環境的不同配置
- **安全性**：機密資訊的安全管理
- **靈活性**：支援動態配置覆蓋
- **容錯性**：配置錯誤時的優雅降級

---

## 🏗️ Go 配置系統架構

### 分層配置結構設計

#### 主配置結構

```go
// Config 應用程式總配置 - 採用分層設計
type Config struct {
    Server   ServerConfig   `json:"server"`    // HTTP 伺服器配置
    Database DatabaseConfig `json:"database"`  // 資料庫連接配置
    Modules  ModulesConfig  `json:"modules"`   // 模組化配置
    Logging  LoggingConfig  `json:"logging"`   // 日誌系統配置
}
```

#### 伺服器配置

```go
// ServerConfig HTTP 伺服器配置
type ServerConfig struct {
    Host         string        `json:"host"`          // 監聽地址
    Port         int           `json:"port"`          // 監聽埠號
    ReadTimeout  time.Duration `json:"read_timeout"`  // 讀取超時
    WriteTimeout time.Duration `json:"write_timeout"` // 寫入超時
}
```

#### 資料庫配置

```go
// DatabaseConfig 資料庫配置
type DatabaseConfig struct {
    Host         string `json:"host"`           // 資料庫主機
    Port         int    `json:"port"`           // 資料庫埠號
    Database     string `json:"database"`       // 資料庫名稱
    Username     string `json:"username"`       // 使用者名稱
    Password     string `json:"password"`       // 密碼（通常從環境變數載入）
    MaxOpenConns int    `json:"max_open_conns"` // 最大開啟連接數
    MaxIdleConns int    `json:"max_idle_conns"` // 最大閒置連接數
}
```

#### 模組化配置

```go
// ModulesConfig 支援各模組獨立配置
type ModulesConfig struct {
    Health     HealthModuleConfig     `json:"health"`
    Earthquake EarthquakeModuleConfig `json:"earthquake"`
}

// EarthquakeModuleConfig 地震模組配置
type EarthquakeModuleConfig struct {
    Enabled         bool          `json:"enabled"`           // 模組是否啟用
    MaxPageSize     int           `json:"max_page_size"`     // 最大分頁大小
    DefaultPageSize int           `json:"default_page_size"` // 預設分頁大小
    CacheEnabled    bool          `json:"cache_enabled"`     // 是否啟用快取
    CacheTTL        time.Duration `json:"cache_ttl"`         // 快取存活時間
}
```

---

## 🔄 三層配置載入系統

### 配置優先級

```
硬編碼預設值 < JSON 配置檔案 < 環境變數
```

### 配置載入流程

```go
func LoadConfig() (*Config, error) {
    // 1. 載入預設配置（最低優先級）
    config := getDefaultConfig()

    // 2. 嘗試從 JSON 檔案載入（中等優先級）
    if data, err := os.ReadFile("config.json"); err == nil {
        if err := json.Unmarshal(data, config); err != nil {
            return nil, err  // JSON 格式錯誤時返回錯誤
        }
    }
    // 注意：檔案不存在時不報錯，使用預設配置

    // 3. 環境變數覆蓋（最高優先級）
    overrideFromEnv(config)

    return config, nil
}
```

### 預設配置設計

```go
// getDefaultConfig 返回預設配置（私有函數）
func getDefaultConfig() *Config {
    return &Config{
        Server: ServerConfig{
            Host:         "localhost",        // 本地開發預設
            Port:         8080,              // 常用開發埠
            ReadTimeout:  30 * time.Second,  // 30秒讀取超時
            WriteTimeout: 30 * time.Second,  // 30秒寫入超時
        },
        Database: DatabaseConfig{
            Host:         "localhost",
            Port:         5432,              // PostgreSQL 預設埠
            Database:     "earthquake_db",
            Username:     "postgres",
            Password:     "",                // 預設為空，通過環境變數設定
            MaxOpenConns: 25,
            MaxIdleConns: 5,
        },
        Modules: ModulesConfig{
            Health: HealthModuleConfig{
                Enabled:         true,
                CheckInterval:   30 * time.Second,
                DatabaseTimeout: 5 * time.Second,
            },
            Earthquake: EarthquakeModuleConfig{
                Enabled:         true,
                MaxPageSize:     100,
                DefaultPageSize: 20,
                CacheEnabled:    false,         // 預設關閉快取
                CacheTTL:        5 * time.Minute,
            },
        },
        Logging: LoggingConfig{
            Level:  "info",                  // 預設日誌等級
            Format: "json",                  // 預設 JSON 格式
        },
    }
}
```

### 環境變數覆蓋系統

```go
// overrideFromEnv 使用環境變數覆蓋配置
func overrideFromEnv(config *Config) {
    // Server 配置覆蓋
    if host := os.Getenv("SERVER_HOST"); host != "" {
        config.Server.Host = host
    }

    // 類型安全的數值轉換
    if port := os.Getenv("SERVER_PORT"); port != "" {
        if p, err := strconv.Atoi(port); err == nil {
            config.Server.Port = p
        }
        // 轉換失敗時保持原值，不報錯
    }

    // Database 配置覆蓋
    if dbHost := os.Getenv("DATABASE_HOST"); dbHost != "" {
        config.Database.Host = dbHost
    }
    if dbPassword := os.Getenv("DATABASE_PASSWORD"); dbPassword != "" {
        config.Database.Password = dbPassword  // 機密資訊通常從這裡載入
    }

    // Logging 配置覆蓋
    if logLevel := os.Getenv("LOG_LEVEL"); logLevel != "" {
        config.Logging.Level = logLevel
    }
}
```

---

## 🌍 多環境部署策略

### 環境配置架構

#### 本地開發環境

```go
// 使用預設配置 + 可選的 config.json
config := LoadConfig()  // 自動載入預設值

// 或透過環境變數覆蓋特定設定
// SERVER_PORT=3000 go run ./cmd/api
```

#### QA/Staging 環境

```json
// qa-config.json (存放在 Cloud Storage)
{
  "server": {
    "host": "0.0.0.0",
    "read_timeout": "60s"
  },
  "modules": {
    "earthquake": {
      "max_page_size": 50,
      "cache_enabled": true,
      "cache_ttl": "10m"
    }
  },
  "logging": {
    "level": "debug"
  }
}
```

#### Production 環境

```yaml
# Cloud Run 部署配置
apiVersion: serving.knative.dev/v1
kind: Service
spec:
  template:
    spec:
      containers:
        - image: gcr.io/project/earthquake-app
          env:
            # 非機密配置
            - name: SERVER_HOST
              value: '0.0.0.0'
            - name: SERVER_PORT
              value: '8080'
            - name: LOG_LEVEL
              value: 'info'

            # 機密配置從 Secret Manager
            - name: DATABASE_HOST
              valueFrom:
                secretKeyRef:
                  name: prod-database
                  key: host
            - name: DATABASE_PASSWORD
              valueFrom:
                secretKeyRef:
                  name: prod-database
                  key: password
```

---

## 🔒 安全最佳實踐

### 機密資訊管理

#### 配置分類

| 配置類型       | 存儲位置       | 管理方式     | 範例                |
| -------------- | -------------- | ------------ | ------------------- |
| **預設值**     | 程式碼中       | 硬編碼       | 開發環境預設埠號    |
| **非機密配置** | Cloud Storage  | JSON 檔案    | 快取設定、分頁大小  |
| **機密資訊**   | Secret Manager | 環境變數注入 | 資料庫密碼、API Key |
| **環境特定**   | Cloud Run YAML | 環境變數     | 主機地址、日誌等級  |

#### 安全原則

1. **永不提交機密資訊到版本控制**
2. **使用 Secret Manager 管理敏感資料**
3. **環境變數具有最高優先級**（方便緊急覆蓋）
4. **類型安全轉換**（防止配置錯誤導致崩潰）

### 容錯設計

#### 配置載入容錯

```go
// JSON 檔案不存在時不報錯
if data, err := os.ReadFile("config.json"); err == nil {
    json.Unmarshal(data, config)
}
// 檔案不存在時繼續使用預設配置

// 環境變數格式錯誤時保持原值
if port := os.Getenv("SERVER_PORT"); port != "" {
    if p, err := strconv.Atoi(port); err == nil {
        config.Server.Port = p
    }
    // 轉換失敗時不修改配置，應用程式仍能正常啟動
}
```

---

## 🔄 與其他語言對比

### TypeScript 配置管理

```typescript
// TypeScript 版本
interface Config {
  server: {
    host: string;
    port: number;
    readTimeout: number;
    writeTimeout: number;
  };
  database: {
    host: string;
    port: number;
    database: string;
    username: string;
    password: string;
  };
}

function loadConfig(): Config {
  let config = { ...defaultConfig }; // 1. 預設配置

  try {
    const fileConfig = JSON.parse(fs.readFileSync('config.json', 'utf8'));
    config = { ...config, ...fileConfig }; // 2. 檔案覆蓋
  } catch (err) {
    // 忽略檔案不存在的錯誤
  }

  // 3. 環境變數覆蓋
  if (process.env.SERVER_PORT) {
    config.server.port = parseInt(process.env.SERVER_PORT);
  }
  if (process.env.DATABASE_PASSWORD) {
    config.database.password = process.env.DATABASE_PASSWORD;
  }

  return config;
}
```

### Python 配置管理

```python
# Python 版本
import os
import json
from dataclasses import dataclass
from typing import Optional

@dataclass
class ServerConfig:
    host: str = "localhost"
    port: int = 8080
    read_timeout: int = 30
    write_timeout: int = 30

@dataclass
class Config:
    server: ServerConfig = ServerConfig()

def load_config() -> Config:
    config = Config()  # 1. 預設配置

    # 2. JSON 檔案覆蓋
    try:
        with open('config.json', 'r') as f:
            file_config = json.load(f)
            # 合併配置邏輯...
    except FileNotFoundError:
        pass

    # 3. 環境變數覆蓋
    if os.getenv('SERVER_PORT'):
        config.server.port = int(os.getenv('SERVER_PORT'))
    if os.getenv('DATABASE_PASSWORD'):
        config.database.password = os.getenv('DATABASE_PASSWORD')

    return config
```

### 語言特性對比

| 特性          | Go                  | TypeScript        | Python             |
| ------------- | ------------------- | ----------------- | ------------------ |
| **環境變數**  | `os.Getenv()`       | `process.env.VAR` | `os.environ.get()` |
| **JSON 解析** | `json.Unmarshal()`  | `JSON.parse()`    | `json.load()`      |
| **類型安全**  | 編譯時 + 運行時檢查 | 編譯時檢查        | 運行時檢查         |
| **錯誤處理**  | 明確的 `error` 返回 | try/catch         | try/except         |
| **預設值**    | 結構體初始化        | 物件展開          | dataclass 預設值   |
| **配置合併**  | 指標修改            | 物件展開合併      | 字典更新           |

---

## 🎯 設計模式和最佳實踐

### 配置載入模式

#### 1. 單例模式（可選）

```go
var (
    globalConfig *Config
    configOnce   sync.Once
)

func GetGlobalConfig() *Config {
    configOnce.Do(func() {
        config, err := LoadConfig()
        if err != nil {
            log.Fatal("Failed to load config:", err)
        }
        globalConfig = config
    })
    return globalConfig
}
```

#### 2. 依賴注入模式（推薦）

```go
// 在 main 函數中載入配置，然後注入到需要的組件
func main() {
    config, err := app.LoadConfig()
    if err != nil {
        log.Fatal("Failed to load config:", err)
    }

    // 注入到各個組件
    db := database.NewConnection(config.Database)
    server := server.NewServer(config.Server, db)

    server.Start()
}
```

### 配置驗證

#### 配置有效性檢查

```go
// ValidateConfig 驗證配置的有效性
func (c *Config) Validate() error {
    if c.Server.Port <= 0 || c.Server.Port > 65535 {
        return fmt.Errorf("invalid server port: %d", c.Server.Port)
    }

    if c.Database.MaxOpenConns <= 0 {
        return fmt.Errorf("max_open_conns must be positive")
    }

    if c.Modules.Earthquake.DefaultPageSize > c.Modules.Earthquake.MaxPageSize {
        return fmt.Errorf("default_page_size cannot exceed max_page_size")
    }

    return nil
}

// 在 LoadConfig 中使用
func LoadConfig() (*Config, error) {
    config := getDefaultConfig()

    // 載入配置...

    // 驗證配置
    if err := config.Validate(); err != nil {
        return nil, fmt.Errorf("config validation failed: %w", err)
    }

    return config, nil
}
```

---

## 📊 效能考量

### 記憶體使用優化

#### 使用指標避免複製

```go
// ✅ 好的做法 - 返回指標
func getDefaultConfig() *Config {
    return &Config{...}  // 只複製指標
}

// ❌ 避免的做法 - 返回值
func getDefaultConfig() Config {
    return Config{...}  // 複製整個結構體
}
```

#### 配置快取

```go
// 如果配置載入開銷大，可以考慮快取
type ConfigManager struct {
    config *Config
    mutex  sync.RWMutex
}

func (cm *ConfigManager) GetConfig() *Config {
    cm.mutex.RLock()
    defer cm.mutex.RUnlock()
    return cm.config
}

func (cm *ConfigManager) ReloadConfig() error {
    newConfig, err := LoadConfig()
    if err != nil {
        return err
    }

    cm.mutex.Lock()
    cm.config = newConfig
    cm.mutex.Unlock()

    return nil
}
```

---

## 🚀 進階功能

### 熱重載配置

```go
// 支援配置熱重載（生產環境需謹慎使用）
func (cm *ConfigManager) WatchConfig() {
    watcher, err := fsnotify.NewWatcher()
    if err != nil {
        log.Fatal(err)
    }
    defer watcher.Close()

    go func() {
        for {
            select {
            case event := <-watcher.Events:
                if event.Op&fsnotify.Write == fsnotify.Write {
                    log.Println("Config file modified, reloading...")
                    if err := cm.ReloadConfig(); err != nil {
                        log.Printf("Failed to reload config: %v", err)
                    }
                }
            case err := <-watcher.Errors:
                log.Printf("Config watcher error: %v", err)
            }
        }
    }()

    watcher.Add("config.json")
}
```

### 配置加密

```go
// 敏感配置加密存儲
func loadEncryptedConfig(key []byte) (*Config, error) {
    encryptedData, err := os.ReadFile("config.encrypted")
    if err != nil {
        return nil, err
    }

    decryptedData, err := decrypt(encryptedData, key)
    if err != nil {
        return nil, err
    }

    var config Config
    return &config, json.Unmarshal(decryptedData, &config)
}
```

---

## 📝 總結

### Go 配置管理的核心優勢

1. **類型安全**：編譯時檢查配置結構
2. **效能優秀**：最小的運行時開銷
3. **明確的錯誤處理**：每個步驟的錯誤都可控
4. **併發安全**：天然支援多 Goroutine 存取
5. **雲端友好**：完美支援容器化部署

### 設計原則總結

- **分層覆蓋**：預設值 → 檔案 → 環境變數
- **容錯設計**：每層都是可選的，確保系統穩定
- **安全實踐**：機密與非機密配置分離
- **可見性控制**：只暴露必要的公開 API
- **類型安全**：環境變數安全轉換為對應類型

**Go 的配置管理系統提供了企業級的靈活性、安全性和效能！** ⚙️
