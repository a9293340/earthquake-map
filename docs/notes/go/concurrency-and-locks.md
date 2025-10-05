# Go 併發安全與鎖機制深度解析

## 📋 目錄

1. [Go 併發基礎](#go-併發基礎)
2. [Mutex vs RWMutex](#mutex-vs-rwmutex)
3. [雙重檢查鎖定模式](#雙重檢查鎖定模式)
4. [鎖的最佳實踐](#鎖的最佳實踐)
5. [常見併發問題](#常見併發問題)
6. [效能分析與對比](#效能分析與對比)

---

## 🚀 Go 併發基礎

### Goroutine 和共享記憶體

```go
// 問題：多個 goroutine 同時修改共享變數
var counter int

func increment() {
    for i := 0; i < 1000; i++ {
        counter++  // ❌ 競爭條件！不是原子操作
    }
}

func main() {
    go increment()  // Goroutine 1
    go increment()  // Goroutine 2
    go increment()  // Goroutine 3

    time.Sleep(time.Second)
    fmt.Println(counter)  // 結果不確定！可能 < 3000
}
```

### Go 的記憶體模型

**Go 記憶體模型保證**：

- 在單一 goroutine 內，讀寫操作按程式順序執行
- 不同 goroutine 之間，沒有同步機制時，讀寫順序不確定

**解決方案**：

1. **Channel** - Go 推薦的併發通訊方式
2. **Mutex** - 互斥鎖，保護共享資源
3. **Atomic** - 原子操作，適用於簡單數值

---

## 🔒 Mutex vs RWMutex

### Mutex (互斥鎖)

```go
import "sync"

type Counter struct {
    mu    sync.Mutex
    value int
}

func (c *Counter) Increment() {
    c.mu.Lock()         // 獨占鎖
    defer c.mu.Unlock()
    c.value++
}

func (c *Counter) Value() int {
    c.mu.Lock()         // 讀取也需要鎖
    defer c.mu.Unlock()
    return c.value
}
```

#### Mutex 特性

- **互斥性**：同時只能有一個 goroutine 持有鎖
- **適用場景**：讀寫操作頻率相近
- **效能**：簡單，開銷較小

### RWMutex (讀寫鎖)

```go
import "sync"

type SafeMap struct {
    mu   sync.RWMutex
    data map[string]int
}

func (sm *SafeMap) Get(key string) (int, bool) {
    sm.mu.RLock()         // 讀鎖，允許多個 goroutine 同時讀取
    defer sm.mu.RUnlock()
    value, ok := sm.data[key]
    return value, ok
}

func (sm *SafeMap) Set(key string, value int) {
    sm.mu.Lock()          // 寫鎖，獨占存取
    defer sm.mu.Unlock()
    sm.data[key] = value
}
```

#### RWMutex 特性

- **讀者優先**：多個讀者可以同時持有讀鎖
- **寫者獨占**：寫者需要獨占鎖，與所有讀者和寫者互斥
- **適用場景**：讀多寫少的情況

### 鎖的互斥關係

| 當前狀態          | RLock() | Lock()  |
| ----------------- | ------- | ------- |
| **無鎖**          | ✅ 成功 | ✅ 成功 |
| **有讀鎖 (1 個)** | ✅ 成功 | ❌ 阻塞 |
| **有讀鎖 (多個)** | ✅ 成功 | ❌ 阻塞 |
| **有寫鎖**        | ❌ 阻塞 | ❌ 阻塞 |

---

## 🔄 雙重檢查鎖定模式

### 問題背景

在 Singleton 模式中，我們需要：

1. **延遲初始化**：只在需要時建立實例
2. **執行緒安全**：多個 goroutine 同時存取時保證只建立一個實例
3. **高效能**：實例建立後，後續存取應該很快

### 錯誤的實現方式

#### 方式 1：無鎖 (不安全)

```go
var instance *Singleton

func GetInstance() *Singleton {
    if instance == nil {        // ❌ 競爭條件
        instance = &Singleton{} // 可能建立多個實例
    }
    return instance
}
```

#### 方式 2：簡單加鎖 (安全但效能差)

```go
var (
    instance *Singleton
    mu       sync.Mutex
)

func GetInstance() *Singleton {
    mu.Lock()                   // ❌ 每次都要等待鎖
    defer mu.Unlock()

    if instance == nil {
        instance = &Singleton{}
    }
    return instance
}
```

#### 方式 3：sync.Once (Go 推薦)

```go
var (
    instance *Singleton
    once     sync.Once
)

func GetInstance() *Singleton {
    once.Do(func() {            // ✅ Go 標準庫實現
        instance = &Singleton{}
    })
    return instance
}
```

### 雙重檢查鎖定實現

```go
var (
    instance *Singleton
    mu       sync.RWMutex
)

func GetInstance() *Singleton {
    // 第一次檢查 (讀鎖 - 快速路徑)
    mu.RLock()
    if instance != nil {
        mu.RUnlock()
        return instance         // 🚀 大部分情況直接返回
    }
    mu.RUnlock()

    // 第二次檢查 (寫鎖 - 安全建立)
    mu.Lock()
    defer mu.Unlock()

    if instance != nil {        // 雙重檢查
        return instance         // 其他 goroutine 已經建立
    }

    instance = &Singleton{}     // 真正建立實例
    return instance
}
```

### 為什麼需要兩次檢查？

#### 時序分析

```
時間軸：  Goroutine A    Goroutine B    Goroutine C    實例狀態
T1:      RLock()       RLock()       RLock()       nil
T2:      檢查(nil)      檢查(nil)      檢查(nil)      nil
T3:      RUnlock()     RUnlock()     RUnlock()     nil
T4:      Lock()        等待          等待          nil
T5:      檢查(nil)      等待          等待          nil
T6:      建立實例       等待          等待          creating
T7:      Unlock()      Lock()        等待          created
T8:      完成          檢查(存在)     等待          created
T9:      完成          Unlock()      Lock()        created
T10:     完成          完成          檢查(存在)     created
T11:     完成          完成          Unlock()      created
```

**關鍵點**：

- **第一次檢查**：避免不必要的寫鎖等待
- **第二次檢查**：防止重複建立實例

---

## 🎯 鎖的最佳實踐

### 1. 最小化鎖的範圍

```go
// ❌ 鎖範圍太大
func (c *Counter) BadIncrement() {
    c.mu.Lock()
    defer c.mu.Unlock()

    // 大量計算...
    result := heavyComputation()
    c.value += result
}

// ✅ 最小化鎖範圍
func (c *Counter) GoodIncrement() {
    // 先計算，再加鎖
    result := heavyComputation()

    c.mu.Lock()
    c.value += result
    c.mu.Unlock()
}
```

### 2. 避免鎖升級

```go
// ❌ 鎖升級會導致死鎖
func (sm *SafeMap) BadUpdate(key string) {
    sm.mu.RLock()           // 讀鎖
    if _, exists := sm.data[key]; exists {
        sm.mu.Lock()        // ❌ 嘗試升級到寫鎖 - 死鎖！
        sm.data[key] = newValue
        sm.mu.Unlock()
    }
    sm.mu.RUnlock()
}

// ✅ 正確的做法
func (sm *SafeMap) GoodUpdate(key string) {
    sm.mu.RLock()
    exists := sm.data[key]
    sm.mu.RUnlock()         // 先釋放讀鎖

    if exists {
        sm.mu.Lock()        // 再取得寫鎖
        sm.data[key] = newValue
        sm.mu.Unlock()
    }
}
```

### 3. 使用 defer 確保解鎖

```go
// ✅ 使用 defer 確保解鎖
func (c *Counter) SafeIncrement() {
    c.mu.Lock()
    defer c.mu.Unlock()     // 即使 panic 也會解鎖

    if c.value < 0 {
        panic("negative value")
    }
    c.value++
}
```

### 4. 避免在持有鎖時呼叫外部函數

```go
// ❌ 持有鎖時呼叫外部函數
func (c *Counter) BadNotify() {
    c.mu.Lock()
    defer c.mu.Unlock()

    notifyExternal(c.value)  // ❌ 可能導致死鎖或效能問題
}

// ✅ 先複製資料，再呼叫外部函數
func (c *Counter) GoodNotify() {
    c.mu.Lock()
    value := c.value
    c.mu.Unlock()

    notifyExternal(value)    // ✅ 不持有鎖
}
```

---

## ⚠️ 常見併發問題

### 1. 競爭條件 (Race Condition)

```go
// ❌ 競爭條件
var balance int

func deposit(amount int) {
    balance = balance + amount  // 不是原子操作
}

func withdraw(amount int) {
    if balance >= amount {      // 檢查和修改之間可能被中斷
        balance = balance - amount
    }
}
```

**檢測工具**：

```bash
go run -race main.go  # Go 內建的競爭檢測器
```

### 2. 死鎖 (Deadlock)

```go
// ❌ 死鎖範例
var (
    mu1 sync.Mutex
    mu2 sync.Mutex
)

func goroutine1() {
    mu1.Lock()
    mu2.Lock()  // 等待 mu2
    // ...
    mu2.Unlock()
    mu1.Unlock()
}

func goroutine2() {
    mu2.Lock()
    mu1.Lock()  // 等待 mu1 - 死鎖！
    // ...
    mu1.Unlock()
    mu2.Unlock()
}
```

**解決方案**：

1. **固定順序**：總是按相同順序取得鎖
2. **超時機制**：使用 `context.WithTimeout`
3. **避免巢狀鎖**：重新設計資料結構

### 3. 活鎖 (Livelock)

```go
// ❌ 活鎖：兩個 goroutine 不斷讓步
func politeGoroutine1() {
    for {
        if tryLock(resource1) {
            if tryLock(resource2) {
                // 工作...
                break
            } else {
                unlock(resource1)  // 讓步
                time.Sleep(time.Millisecond)
            }
        }
    }
}
```

---

## 📊 效能分析與對比

### 鎖的效能開銷

| 操作類型     | 無鎖 | Mutex    | RWMutex (讀) | RWMutex (寫) |
| ------------ | ---- | -------- | ------------ | ------------ |
| **讀取**     | 1ns  | 20ns     | 15ns         | 20ns         |
| **寫入**     | 1ns  | 20ns     | 25ns         | 25ns         |
| **併發讀取** | 1ns  | 20ns × N | 15ns         | 20ns × N     |

### 併發場景效能測試

```go
// 效能測試範例
func BenchmarkMutex(b *testing.B) {
    var mu sync.Mutex
    var counter int

    b.RunParallel(func(pb *testing.PB) {
        for pb.Next() {
            mu.Lock()
            counter++
            mu.Unlock()
        }
    })
}

func BenchmarkRWMutexRead(b *testing.B) {
    var mu sync.RWMutex
    var counter int

    b.RunParallel(func(pb *testing.PB) {
        for pb.Next() {
            mu.RLock()
            _ = counter
            mu.RUnlock()
        }
    })
}
```

### 選擇指南

| 場景                | 推薦方案  | 原因                    |
| ------------------- | --------- | ----------------------- |
| **讀寫比例 1:1**    | Mutex     | 簡單，開銷小            |
| **讀多寫少 (10:1)** | RWMutex   | 讀取併發度高            |
| **簡單數值操作**    | atomic    | 無鎖，效能最佳          |
| **複雜狀態管理**    | Channel   | Go 風格，避免共享記憶體 |
| **一次性初始化**    | sync.Once | 專門設計，效能最佳      |

---

## 🎓 總結

### 核心原則

1. **優先使用 Channel**：遵循 "Don't communicate by sharing memory; share memory by communicating"
2. **最小化鎖範圍**：只保護必要的臨界區
3. **選擇合適的鎖**：根據讀寫比例選擇 Mutex 或 RWMutex
4. **避免鎖升級**：讀鎖不能直接升級為寫鎖
5. **使用工具檢測**：`go run -race` 檢測競爭條件

### 最佳實踐

- **設計階段**：優先考慮無鎖設計
- **實現階段**：選擇合適的同步原語
- **測試階段**：使用競爭檢測器
- **效能階段**：基準測試和分析

### Go 併發哲學

**"Concurrency is not parallelism"** - Rob Pike

- **併發 (Concurrency)**：程式結構，處理多個任務的能力
- **並行 (Parallelism)**：執行方式，同時執行多個任務

Go 的併發模型讓我們能夠寫出既安全又高效的併發程式！

---

**掌握這些併發概念，你就能寫出高品質的 Go 併發程式！** 🚀
