# Go 語言網路爬蟲基礎課程

**課程名稱**: Go 語言網路爬蟲基礎與實戰  
**課程代碼**: GWS-2024-001  
**總時長**: 約 4-5 小時  
**課程性質**: 基礎教學 + 實戰演練  
**目標**: 為地震資料爬蟲服務做準備

---

## 🎯 **課程目標**

### **主要目標**

- 掌握 Go 語言 HTTP 客戶端的使用
- 學會 JSON 資料解析和結構體映射
- 理解錯誤處理和重試機制
- 掌握並發爬蟲的設計模式
- 學會資料驗證和清理技巧

### **次要目標**

- 了解常用的爬蟲相關套件
- 學習 API 限流和禮貌爬蟲原則
- 掌握資料持久化和批次處理
- 理解爬蟲監控和日誌記錄

---

## 📚 **課程大綱**

### **📖 階段 1：Go HTTP 客戶端基礎 (60 分鐘)**

#### **1.1 HTTP 客戶端入門 (20 分鐘)**

**學習目標**: 理解 Go 標準庫的 HTTP 客戶端

**核心概念**:

- `net/http` 套件基礎
- `http.Client` 和 `http.DefaultClient`
- HTTP 方法 (GET, POST, PUT, DELETE)
- 請求和回應的生命週期

**實作練習**:

```go
// 基本 HTTP GET 請求
client := &http.Client{Timeout: 10 * time.Second}
resp, err := client.Get("https://api.example.com/data")
```

**教學重點**:

- 為什麼要自定義 Client 而不用 DefaultClient？
- Timeout 設定的重要性
- 資源管理：何時關閉 Response Body

#### **1.2 請求配置和 Headers (20 分鐘)**

**學習目標**: 學會配置 HTTP 請求

**核心概念**:

- 自定義 Headers (User-Agent, Authorization, Content-Type)
- Query Parameters 的處理
- Request Body 的設定
- Cookie 管理

**實作練習**:

```go
// 配置完整的 HTTP 請求
req, err := http.NewRequest("GET", url, nil)
req.Header.Set("User-Agent", "EarthquakeBot/1.0")
req.Header.Set("Accept", "application/json")
```

**教學重點**:

- 為什麼需要設定 User-Agent？
- API Key 的安全處理方式
- 如何模擬瀏覽器請求

#### **1.3 錯誤處理和狀態碼 (20 分鐘)**

**學習目標**: 掌握 HTTP 錯誤處理

**核心概念**:

- HTTP 狀態碼的含義 (2xx, 4xx, 5xx)
- 網路錯誤 vs HTTP 錯誤
- 超時錯誤的處理
- 重試策略設計

**實作練習**:

```go
// 完整的錯誤處理
if err != nil {
    if netErr, ok := err.(net.Error); ok && netErr.Timeout() {
        // 處理超時錯誤
    }
    return err
}

if resp.StatusCode >= 400 {
    // 處理 HTTP 錯誤狀態碼
}
```

**教學重點**:

- 如何區分不同類型的錯誤？
- 哪些錯誤應該重試，哪些不應該？
- 指數退避 (Exponential Backoff) 的概念

---

### **📖 階段 2：JSON 資料解析與結構體設計 (60 分鐘)**

#### **2.1 JSON 基礎操作 (20 分鐘)**

**學習目標**: 掌握 Go 的 JSON 處理

**核心概念**:

- `encoding/json` 套件
- `json.Unmarshal` 和 `json.Marshal`
- JSON 標籤 (json tags)
- 處理嵌套 JSON 結構

**實作練習**:

```go
type EarthquakeData struct {
    ID        string    `json:"id"`
    Magnitude float64   `json:"magnitude"`
    Location  string    `json:"location"`
    Time      time.Time `json:"time"`
}

var data EarthquakeData
err := json.Unmarshal(body, &data)
```

**教學重點**:

- JSON 標籤的不同選項 (`omitempty`, `-`)
- 如何處理 JSON 中的時間格式？
- 大小寫敏感性的問題

#### **2.2 複雜 JSON 結構處理 (20 分鐘)**

**學習目標**: 處理真實世界的複雜 JSON

**核心概念**:

- 嵌套結構體設計
- 陣列和切片的處理
- 可選欄位的處理
- 動態 JSON 解析

**實作練習**:

```go
type APIResponse struct {
    Success bool              `json:"success"`
    Data    []EarthquakeData  `json:"data"`
    Meta    struct {
        Total int `json:"total"`
        Page  int `json:"page"`
    } `json:"meta"`
}
```

**教學重點**:

- 如何設計靈活的結構體？
- 處理 API 回應的通用模式
- 驗證 JSON 資料的完整性

#### **2.3 資料驗證和轉換 (20 分鐘)**

**學習目標**: 確保資料品質

**核心概念**:

- 資料驗證規則
- 類型轉換和格式化
- 預設值處理
- 資料清理技巧

**實作練習**:

```go
func (e *EarthquakeData) Validate() error {
    if e.Magnitude < 0 || e.Magnitude > 10 {
        return errors.New("invalid magnitude")
    }
    if e.Location == "" {
        return errors.New("location is required")
    }
    return nil
}
```

**教學重點**:

- 在哪個階段進行資料驗證？
- 如何處理不完整的資料？
- 資料清理 vs 資料拒絕的策略

---

### **📖 階段 3：重試機制與錯誤處理 (60 分鐘)**

#### **3.1 基本重試機制 (20 分鐘)**

**學習目標**: 實作可靠的重試邏輯

**核心概念**:

- 重試條件判斷
- 重試次數限制
- 簡單的固定間隔重試
- 重試狀態記錄

**實作練習**:

```go
func fetchWithRetry(url string, maxRetries int) (*http.Response, error) {
    for i := 0; i < maxRetries; i++ {
        resp, err := http.Get(url)
        if err == nil && resp.StatusCode == 200 {
            return resp, nil
        }

        if i < maxRetries-1 {
            time.Sleep(time.Second * time.Duration(i+1))
        }
    }
    return nil, errors.New("max retries exceeded")
}
```

**教學重點**:

- 哪些情況應該重試？
- 如何避免無限重試？
- 重試間隔的設計考量

#### **3.2 指數退避策略 (20 分鐘)**

**學習目標**: 實作智能重試策略

**核心概念**:

- 指數退避算法
- Jitter (隨機化) 的重要性
- 最大重試間隔限制
- 重試預算管理

**實作練習**:

```go
func exponentialBackoff(attempt int) time.Duration {
    base := time.Second
    max := 30 * time.Second

    backoff := base * time.Duration(math.Pow(2, float64(attempt)))
    if backoff > max {
        backoff = max
    }

    // 加入 jitter
    jitter := time.Duration(rand.Intn(1000)) * time.Millisecond
    return backoff + jitter
}
```

**教學重點**:

- 為什麼需要指數退避？
- Jitter 如何避免雷群效應？
- 如何平衡重試頻率和系統負載？

#### **3.3 Context 和取消機制 (20 分鐘)**

**學習目標**: 掌握 Go 的 Context 模式

**核心概念**:

- `context.Context` 的用途
- 超時控制 (`context.WithTimeout`)
- 取消操作 (`context.WithCancel`)
- Context 在 HTTP 請求中的應用

**實作練習**:

```go
func fetchWithContext(ctx context.Context, url string) (*http.Response, error) {
    req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
    if err != nil {
        return nil, err
    }

    client := &http.Client{}
    return client.Do(req)
}
```

**教學重點**:

- Context 如何實現優雅的取消？
- 超時 vs 取消的區別
- Context 的傳遞最佳實踐

---

### **📖 階段 4：並發爬蟲設計 (90 分鐘)**

#### **4.1 Goroutine 基礎 (30 分鐘)**

**學習目標**: 理解 Go 的並發模型

**核心概念**:

- Goroutine 的創建和管理
- Channel 的基本使用
- WaitGroup 同步機制
- 並發安全的考量

**實作練習**:

```go
func concurrentFetch(urls []string) []Result {
    var wg sync.WaitGroup
    results := make([]Result, len(urls))

    for i, url := range urls {
        wg.Add(1)
        go func(index int, u string) {
            defer wg.Done()
            results[index] = fetchData(u)
        }(i, url)
    }

    wg.Wait()
    return results
}
```

**教學重點**:

- 為什麼需要並發爬蟲？
- Goroutine 的記憶體開銷
- 如何避免 Goroutine 洩漏？

#### **4.2 工作池模式 (30 分鐘)**

**學習目標**: 實作可控的並發爬蟲

**核心概念**:

- Worker Pool 設計模式
- Channel 作為任務佇列
- 並發數量控制
- 優雅的關閉機制

**實作練習**:

```go
type WorkerPool struct {
    workerCount int
    taskQueue   chan Task
    resultQueue chan Result
    wg          sync.WaitGroup
}

func (wp *WorkerPool) Start() {
    for i := 0; i < wp.workerCount; i++ {
        wp.wg.Add(1)
        go wp.worker()
    }
}
```

**教學重點**:

- 如何決定 Worker 數量？
- Channel 緩衝區大小的考量
- 如何處理 Worker 中的錯誤？

#### **4.3 限流和禮貌爬蟲 (30 分鐘)**

**學習目標**: 實作負責任的爬蟲

**核心概念**:

- Rate Limiting 在爬蟲中的應用
- `golang.org/x/time/rate` 套件
- 禮貌爬蟲的原則
- robots.txt 的尊重

**實作練習**:

```go
import "golang.org/x/time/rate"

type RateLimitedClient struct {
    client  *http.Client
    limiter *rate.Limiter
}

func (rlc *RateLimitedClient) Get(url string) (*http.Response, error) {
    err := rlc.limiter.Wait(context.Background())
    if err != nil {
        return nil, err
    }
    return rlc.client.Get(url)
}
```

**教學重點**:

- 為什麼需要限流？
- 如何設定合理的請求頻率？
- 如何處理 API 的限流回應？

---

### **📖 階段 5：實戰演練 - 氣象署 API (90 分鐘)**

#### **5.1 API 分析和設計 (30 分鐘)**

**學習目標**: 分析真實 API 結構

**核心概念**:

- 中央氣象署 API 文檔解讀
- API 端點和參數分析
- 回應格式和資料結構
- API Key 和認證機制

**實作練習**:

```go
type CWBClient struct {
    baseURL string
    apiKey  string
    client  *http.Client
}

func NewCWBClient(apiKey string) *CWBClient {
    return &CWBClient{
        baseURL: "https://opendata.cwb.gov.tw/api",
        apiKey:  apiKey,
        client:  &http.Client{Timeout: 30 * time.Second},
    }
}
```

**教學重點**:

- 如何閱讀 API 文檔？
- API 版本管理的考量
- 測試 API 的工具和方法

#### **5.2 地震資料結構設計 (30 分鐘)**

**學習目標**: 設計符合需求的資料結構

**核心概念**:

- 氣象署地震資料格式
- 地理座標的處理
- 時間格式的標準化
- 資料完整性驗證

**實作練習**:

```go
type EarthquakeReport struct {
    ReportID    string    `json:"reportId"`
    ReportTime  time.Time `json:"reportTime"`
    Magnitude   float64   `json:"magnitude"`
    Depth       float64   `json:"depth"`
    Epicenter   struct {
        Latitude  float64 `json:"latitude"`
        Longitude float64 `json:"longitude"`
        Location  string  `json:"location"`
    } `json:"epicenter"`
    IntensityStations []IntensityStation `json:"intensityStations"`
}
```

**教學重點**:

- 如何處理嵌套的地理資料？
- 時間格式的統一處理
- 資料驗證規則的設計

#### **5.3 完整爬蟲實作 (30 分鐘)**

**學習目標**: 整合所有學習內容

**核心概念**:

- 完整的爬蟲流程
- 錯誤處理和日誌記錄
- 資料持久化準備
- 監控和指標收集

**實作練習**:

```go
type EarthquakeScraper struct {
    client   *CWBClient
    logger   logger.Logger
    limiter  *rate.Limiter
}

func (es *EarthquakeScraper) FetchLatestEarthquakes() ([]EarthquakeReport, error) {
    // 完整的爬蟲邏輯實作
}
```

**教學重點**:

- 如何組織爬蟲代碼？
- 錯誤處理的最佳實踐
- 如何測試爬蟲功能？

---

## 🛠️ **使用的 Go 套件**

### **標準庫**

- `net/http` - HTTP 客戶端
- `encoding/json` - JSON 處理
- `time` - 時間處理
- `context` - Context 管理
- `sync` - 同步原語
- `errors` - 錯誤處理

### **第三方套件**

- `golang.org/x/time/rate` - 限流控制
- `github.com/google/uuid` - UUID 生成 (已安裝)

### **專案內部套件**

- `internal/logger` - 結構化日誌 (已實作)
- `internal/config` - 配置管理 (已實作)

---

## 📋 **課程安排建議**

### **第 1 天**: 階段 1 + 階段 2 (HTTP 基礎 + JSON 處理)

- 建立基礎概念
- 大量實作練習
- 理解常見錯誤

### **第 2 天**: 階段 3 + 階段 4 (重試機制 + 並發設計)

- 進階概念學習
- 並發模式實作
- 效能優化考量

### **第 3 天**: 階段 5 (實戰演練)

- 整合所有概念
- 真實 API 操作
- 完整爬蟲實作

---

## 🎯 **學習成果驗證**

### **階段性測試**

- 每個階段結束後的小測驗
- 實作練習的代碼審查
- 常見問題的解決方案

### **最終專案**

- 完整的氣象署地震資料爬蟲
- 包含錯誤處理和重試機制
- 支援並發和限流控制
- 整合到現有專案架構

---

## 📚 **延伸學習資源**

### **官方文檔**

- [Go HTTP 套件文檔](https://pkg.go.dev/net/http)
- [JSON 套件文檔](https://pkg.go.dev/encoding/json)
- [Context 套件文檔](https://pkg.go.dev/context)

### **最佳實踐**

- Go 爬蟲設計模式
- API 客戶端設計原則
- 並發安全的考量

### **進階主題**

- 分散式爬蟲架構
- 爬蟲監控和告警
- 反爬蟲對策和應對

---

這個課綱涵蓋了你需要的所有基礎知識，從基本的 HTTP 請求到完整的並發爬蟲實作。每個階段都有明確的學習目標和實作練習，確保你能夠循序漸進地掌握 Go 語言爬蟲開發的核心技能。

**你覺得這個課綱安排如何？需要調整哪些部分嗎？** 🚀
