# Go Context 和 HTTP 學習筆記

## 📚 學習目標

- 理解 Go Context 的概念和用途
- 掌握 HTTP 中 Context 的位置和傳遞機制
- 了解超時控制的多層級架構
- 對比 JavaScript/Fastify 的類似機制

## 🎯 Context 核心概念

### Context 是什麼？

Context 是 Go 標準庫提供的一個強大工具，用於：

- **超時控制**：設定操作的最大執行時間
- **取消機制**：手動或自動取消正在執行的操作
- **值傳遞**：在調用鏈中傳遞請求相關的資料
- **併發控制**：協調多個 goroutine 的執行

### Context 的基本用法

```go
import "context"

// 1. 建立根 Context
ctx := context.Background()

// 2. 建立帶超時的 Context
ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
defer cancel()  // 確保資源釋放

// 3. 建立可取消的 Context
ctx, cancel := context.WithCancel(ctx)
defer cancel()

// 4. 傳遞值
ctx = context.WithValue(ctx, "requestID", "req-123")
```

## 🌐 HTTP 中的 Context

### Context 的位置

**重要：Context 不在 HTTP Header 中！**

Context 存在於 `http.Request` 結構體內部：

```go
func handler(w http.ResponseWriter, r *http.Request) {
    // Context 在 Request 物件中
    ctx := r.Context()  // ← 這裡取得 Context

    // 不是在 Header 中！
    // ctx := r.Header.Get("context")  // ❌ 錯誤！
}
```

### HTTP Context 的生命週期

```
客戶端發送請求
       ↓
HTTP Server 接收
       ↓
創建 http.Request 物件
       ↓
自動建立 Context ← 這裡建立！
       ↓
傳遞給 Handler 函數
       ↓
r.Context() 取得 Context
       ↓
傳遞給業務邏輯
       ↓
請求結束，Context 自動清理
```

## ⏰ 超時控制的多層級架構

### 超時層級圖解

```
HTTP Server WriteTimeout: 10秒    ← 最寬鬆
    ↓
API Handler Timeout: 5秒          ← 中等嚴格
    ↓
Database Query Timeout: 2秒       ← 最嚴格
    ↓
實際執行時間: ?秒                 ← 實際執行

規則：最嚴格的超時會先觸發！
```

### 實際程式碼示例

```go
// 第1層：HTTP Server 層級超時
server := &http.Server{
    Addr:         ":8080",
    ReadTimeout:  10 * time.Second,  // 讀取請求超時
    WriteTimeout: 10 * time.Second,  // 寫入回應超時（Context 主要來源）
    IdleTimeout:  120 * time.Second, // 連線閒置超時
}

// 第2層：Handler 層級超時
func earthquakeHandler(w http.ResponseWriter, r *http.Request) {
    ctx := r.Context()  // 取得 Server 層級的 Context

    // 第3層：業務邏輯層級超時（更嚴格）
    ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
    defer cancel()

    // 第4層：資料庫層級超時
    ctx, dbCancel := context.WithTimeout(ctx, 2*time.Second)
    defer dbCancel()

    // 使用最嚴格的超時設定
    result, err := db.QueryContext(ctx, "SELECT ...")
    if err != nil {
        if ctx.Err() == context.DeadlineExceeded {
            http.Error(w, "請求超時", http.StatusRequestTimeout)
            return
        }
    }
}
```

## 🔄 Context 的自動功能

### 客戶端斷線檢測

```go
func longProcessHandler(w http.ResponseWriter, r *http.Request) {
    ctx := r.Context()

    for i := 0; i < 10; i++ {
        select {
        case <-ctx.Done():
            // 客戶端斷線時會自動觸發
            fmt.Printf("客戶端在第 %d 步時斷線\n", i)
            return
        default:
            fmt.Printf("處理步驟 %d\n", i)
            time.Sleep(1 * time.Second)
        }
    }

    fmt.Fprintf(w, "處理完成")
}
```

## 🆚 與 JavaScript/Fastify 的對比

### Go Context vs JavaScript AbortController

| 功能         | Go Context              | JavaScript AbortController             |
| ------------ | ----------------------- | -------------------------------------- |
| **建立**     | `context.Background()`  | `new AbortController()`                |
| **取消**     | `cancel()`              | `controller.abort()`                   |
| **檢查狀態** | `ctx.Done()`            | `signal.aborted`                       |
| **超時**     | `context.WithTimeout()` | `setTimeout(() => controller.abort())` |
| **傳遞**     | 函數參數                | `{ signal }` 選項                      |
| **錯誤**     | `context.Canceled`      | `AbortError`                           |

### Fastify 的類似機制

```javascript
// Fastify 超時設定
const fastify = require('fastify')({
  connectionTimeout: 10000, // 類似 Go 的 ReadTimeout
  keepAliveTimeout: 5000, // 類似 Go 的 IdleTimeout
  requestTimeout: 8000, // 類似 Go 的 WriteTimeout
});

// 路由層級超時
fastify.get(
  '/earthquakes',
  {
    config: {
      timeout: 5000, // 這個路由的專屬超時
    },
  },
  async (request, reply) => {
    // 手動超時控制
    const controller = new AbortController();
    const timeoutId = setTimeout(() => {
      controller.abort();
    }, 3000);

    try {
      const earthquakes = await getEarthquakes({
        signal: controller.signal,
      });
      clearTimeout(timeoutId);
      return earthquakes;
    } catch (error) {
      clearTimeout(timeoutId);
      if (error.name === 'AbortError') {
        reply.code(408).send({ error: '請求超時' });
        return;
      }
      throw error;
    }
  },
);
```

## 🎯 Context 最佳實踐

### 1. 總是傳遞 Context

```go
// ✅ 好的做法
func processEarthquakes(ctx context.Context, data []byte) error {
    // 檢查是否被取消
    select {
    case <-ctx.Done():
        return ctx.Err()
    default:
    }

    // 繼續處理...
    return nil
}

// ❌ 不好的做法
func processEarthquakes(data []byte) error {
    // 無法控制超時和取消
    return nil
}
```

### 2. 適當設定超時

```go
// ✅ 根據業務需求設定合理超時
ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
defer cancel()

// ❌ 超時設定過長或過短
ctx, cancel := context.WithTimeout(ctx, 1*time.Hour)  // 太長
ctx, cancel := context.WithTimeout(ctx, 1*time.Millisecond)  // 太短
```

### 3. 正確處理錯誤

```go
err := someOperation(ctx)
if err != nil {
    switch ctx.Err() {
    case context.Canceled:
        // 操作被取消
        return fmt.Errorf("操作被取消: %w", err)
    case context.DeadlineExceeded:
        // 操作超時
        return fmt.Errorf("操作超時: %w", err)
    default:
        // 其他錯誤
        return fmt.Errorf("操作失敗: %w", err)
    }
}
```

## 🔍 實際應用場景

### Web API 完整流程

```go
func earthquakeAPI(w http.ResponseWriter, r *http.Request) {
    // 1. 取得 HTTP Context
    ctx := r.Context()

    // 2. 加入 API 層級超時
    ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
    defer cancel()

    // 3. 加入請求追蹤
    requestID := r.Header.Get("X-Request-ID")
    if requestID == "" {
        requestID = generateID()
    }
    ctx = context.WithValue(ctx, "requestID", requestID)

    // 4. 呼叫業務邏輯
    earthquakes, err := service.GetEarthquakes(ctx, r.URL.Query())
    if err != nil {
        switch ctx.Err() {
        case context.Canceled:
            // 客戶端取消請求
            return
        case context.DeadlineExceeded:
            http.Error(w, "請求超時", http.StatusRequestTimeout)
            return
        default:
            http.Error(w, "內部錯誤", http.StatusInternalServerError)
            return
        }
    }

    // 5. 回傳結果
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(earthquakes)
}
```

## 💡 重要觀念

### Context 的傳播

- Context 在程式內部傳遞，不會透過網路傳輸
- 每個函數都應該接受 Context 作為第一個參數
- Context 是不可變的，WithTimeout/WithValue 會建立新的 Context

### 跨服務追蹤

- Context 本身不跨網路傳輸
- 追蹤資訊（如 Request ID）透過 HTTP Header 傳遞
- 內部服務間直接傳遞 Context
- 外部服務間透過 Header 傳遞追蹤資訊

## 🎉 總結

Context 是 Go 併發程式設計的核心工具：

1. **超時控制**：多層級的超時設定，最嚴格的會先觸發
2. **取消機制**：自動檢測客戶端斷線，手動取消長時間操作
3. **值傳遞**：在調用鏈中安全傳遞請求相關資料
4. **資源管理**：確保所有資源都會被正確釋放

**Context 讓 Go 的併發控制變得優雅而強大！** 🚀

---

_學習日期：2025/01/27_  
_相關檔案：`internal/database/connection.go`, `internal/database/health.go`_
