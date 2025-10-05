# Go 錯誤處理學習筆記

## 📚 學習目標

- 理解 Go 的錯誤處理哲學
- 掌握 `error` 介面的使用方式
- 學會錯誤包裝和傳播
- 了解自定義錯誤類型

## 🎯 Go 錯誤處理的核心概念

### Go 的錯誤處理哲學

Go 採用**顯式錯誤處理**，與其他語言的異常機制不同：

- **明確性**：錯誤必須被明確處理，不能被忽略
- **可預測性**：函數的錯誤行為是可預測的
- **簡潔性**：使用簡單的 `error` 介面

### error 介面

```go
// Go 內建的 error 介面
type error interface {
    Error() string
}
```

## 🔧 基本錯誤處理模式

### 1. 函數返回錯誤

```go
// 標準的錯誤返回模式
func divide(a, b float64) (float64, error) {
    if b == 0 {
        return 0, fmt.Errorf("除數不能為零")
    }
    return a / b, nil  // nil 表示沒有錯誤
}

// 使用方式
result, err := divide(10, 2)
if err != nil {
    // 處理錯誤
    fmt.Printf("錯誤: %v\n", err)
    return
}
// 使用結果
fmt.Printf("結果: %f\n", result)
```

### 2. 錯誤檢查的慣用法

```go
// ✅ 標準做法：立即檢查錯誤
file, err := os.Open("data.txt")
if err != nil {
    return fmt.Errorf("無法開啟檔案: %w", err)
}
defer file.Close()

// ❌ 不好的做法：忽略錯誤
file, _ := os.Open("data.txt")  // 忽略錯誤
```

## 📦 錯誤包裝和傳播

### 使用 fmt.Errorf 包裝錯誤

```go
func readUserData(filename string) (*User, error) {
    file, err := os.Open(filename)
    if err != nil {
        // 使用 %w 包裝原始錯誤
        return nil, fmt.Errorf("讀取用戶資料失敗: %w", err)
    }
    defer file.Close()

    var user User
    if err := json.NewDecoder(file).Decode(&user); err != nil {
        return nil, fmt.Errorf("解析用戶資料失敗: %w", err)
    }

    return &user, nil
}
```

### 錯誤鏈的檢查

```go
func handleUserData() {
    user, err := readUserData("user.json")
    if err != nil {
        // 檢查是否是特定類型的錯誤
        if errors.Is(err, os.ErrNotExist) {
            fmt.Println("檔案不存在")
            return
        }

        // 檢查錯誤鏈中是否包含特定錯誤
        var pathError *os.PathError
        if errors.As(err, &pathError) {
            fmt.Printf("路徑錯誤: %s\n", pathError.Path)
            return
        }

        fmt.Printf("未知錯誤: %v\n", err)
    }
}
```

## 🏗️ 自定義錯誤類型

### 簡單的自定義錯誤

```go
// 定義錯誤常量
var (
    ErrUserNotFound = errors.New("用戶不存在")
    ErrInvalidInput = errors.New("輸入資料無效")
)

// 使用
func findUser(id string) (*User, error) {
    if id == "" {
        return nil, ErrInvalidInput
    }

    // 查找邏輯...
    if userNotFound {
        return nil, ErrUserNotFound
    }

    return user, nil
}
```

### 結構化錯誤類型

```go
// 自定義錯誤結構
type ValidationError struct {
    Field   string
    Value   interface{}
    Message string
}

// 實作 error 介面
func (e *ValidationError) Error() string {
    return fmt.Sprintf("驗證錯誤 - 欄位: %s, 值: %v, 訊息: %s",
        e.Field, e.Value, e.Message)
}

// 使用
func validateUser(user *User) error {
    if user.Email == "" {
        return &ValidationError{
            Field:   "email",
            Value:   user.Email,
            Message: "電子郵件不能為空",
        }
    }

    if len(user.Password) < 8 {
        return &ValidationError{
            Field:   "password",
            Value:   "***",
            Message: "密碼長度至少8個字元",
        }
    }

    return nil
}
```

## 🎯 資料庫相關的錯誤處理

### 資料庫連線錯誤

```go
func Connect(cfg *config.DatabaseConfig) (*DB, error) {
    dsn := fmt.Sprintf(
        "host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
        cfg.Host, cfg.Port, cfg.User, cfg.Password, cfg.DBName, cfg.SSLMode,
    )

    sqlDB, err := sql.Open("postgres", dsn)
    if err != nil {
        // 包裝錯誤，提供更多上下文
        return nil, fmt.Errorf("failed to open database: %w", err)
    }

    // 測試連線
    if err := sqlDB.Ping(); err != nil {
        sqlDB.Close()  // 清理資源
        return nil, fmt.Errorf("failed to ping database: %w", err)
    }

    return &DB{DB: sqlDB, config: cfg}, nil
}
```

### 查詢錯誤處理

```go
func (db *DB) GetUser(ctx context.Context, id string) (*User, error) {
    query := "SELECT id, name, email FROM users WHERE id = $1"

    var user User
    err := db.QueryRowContext(ctx, query, id).Scan(
        &user.ID, &user.Name, &user.Email,
    )

    if err != nil {
        if err == sql.ErrNoRows {
            // 特殊處理：找不到資料
            return nil, fmt.Errorf("用戶不存在 (ID: %s): %w", id, ErrUserNotFound)
        }

        // 其他資料庫錯誤
        return nil, fmt.Errorf("查詢用戶失敗 (ID: %s): %w", id, err)
    }

    return &user, nil
}
```

## 🌐 HTTP 錯誤處理

### API 錯誤回應

```go
// 定義 API 錯誤結構
type APIError struct {
    Code    string `json:"code"`
    Message string `json:"message"`
    Details string `json:"details,omitempty"`
}

func (e *APIError) Error() string {
    return fmt.Sprintf("API錯誤 [%s]: %s", e.Code, e.Message)
}

// HTTP 處理函數中的錯誤處理
func getUserHandler(w http.ResponseWriter, r *http.Request) {
    userID := r.URL.Query().Get("id")
    if userID == "" {
        writeErrorResponse(w, &APIError{
            Code:    "INVALID_INPUT",
            Message: "用戶ID不能為空",
        }, http.StatusBadRequest)
        return
    }

    user, err := userService.GetUser(r.Context(), userID)
    if err != nil {
        if errors.Is(err, ErrUserNotFound) {
            writeErrorResponse(w, &APIError{
                Code:    "USER_NOT_FOUND",
                Message: "找不到指定的用戶",
                Details: userID,
            }, http.StatusNotFound)
            return
        }

        // 記錄內部錯誤，但不暴露給客戶端
        log.Printf("獲取用戶失敗: %v", err)
        writeErrorResponse(w, &APIError{
            Code:    "INTERNAL_ERROR",
            Message: "內部伺服器錯誤",
        }, http.StatusInternalServerError)
        return
    }

    writeJSONResponse(w, user, http.StatusOK)
}

func writeErrorResponse(w http.ResponseWriter, apiErr *APIError, statusCode int) {
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(statusCode)
    json.NewEncoder(w).Encode(apiErr)
}
```

## 🔍 錯誤處理最佳實踐

### 1. 錯誤訊息要有意義

```go
// ✅ 好的錯誤訊息
return fmt.Errorf("無法連接到資料庫 %s:%d - %w", host, port, err)

// ❌ 不好的錯誤訊息
return fmt.Errorf("錯誤: %w", err)
```

### 2. 適當的錯誤層級

```go
// 低層級：提供技術細節
func connectDB() error {
    return fmt.Errorf("TCP連線失敗 - 主機: %s, 埠: %d, 錯誤: %w", host, port, err)
}

// 高層級：提供業務上下文
func initializeApp() error {
    if err := connectDB(); err != nil {
        return fmt.Errorf("應用程式初始化失敗 - 無法連接資料庫: %w", err)
    }
    return nil
}
```

### 3. 錯誤記錄

```go
func processRequest(ctx context.Context, req *Request) error {
    if err := validateRequest(req); err != nil {
        // 記錄驗證錯誤（通常是客戶端問題）
        log.Printf("請求驗證失敗: %v", err)
        return fmt.Errorf("請求格式錯誤: %w", err)
    }

    if err := saveToDatabase(ctx, req); err != nil {
        // 記錄系統錯誤（需要調查）
        log.Errorf("資料庫儲存失敗 - RequestID: %s, Error: %v",
            getRequestID(ctx), err)
        return fmt.Errorf("儲存資料失敗: %w", err)
    }

    return nil
}
```

## 🎯 常見錯誤模式

### 1. 資源清理

```go
func processFile(filename string) error {
    file, err := os.Open(filename)
    if err != nil {
        return fmt.Errorf("無法開啟檔案: %w", err)
    }
    defer file.Close()  // 確保檔案被關閉

    // 處理檔案...
    if err := processData(file); err != nil {
        return fmt.Errorf("處理檔案資料失敗: %w", err)
    }

    return nil
}
```

### 2. 多重錯誤

```go
func validateAndSave(users []User) error {
    var errors []error

    for i, user := range users {
        if err := validateUser(&user); err != nil {
            errors = append(errors, fmt.Errorf("用戶 %d: %w", i, err))
            continue
        }

        if err := saveUser(&user); err != nil {
            errors = append(errors, fmt.Errorf("儲存用戶 %d: %w", i, err))
        }
    }

    if len(errors) > 0 {
        return fmt.Errorf("處理用戶時發生 %d 個錯誤: %v", len(errors), errors)
    }

    return nil
}
```

## 💡 重要觀念

### nil 的意義

```go
// nil 表示沒有錯誤
func successfulOperation() error {
    // 一切正常
    return nil
}

// 檢查錯誤
if err != nil {
    // 有錯誤發生
    handleError(err)
}
```

### 錯誤 vs 異常

- **Go**: 錯誤是值，必須明確處理
- **其他語言**: 異常可能被忽略，導致程式崩潰

### 效能考量

- 錯誤處理是 Go 的常規操作，效能影響很小
- 避免在熱路徑中創建複雜的錯誤訊息

## 🎉 總結

Go 的錯誤處理特點：

1. **顯式處理**：所有錯誤都必須被明確處理
2. **簡單介面**：使用簡單的 `error` 介面
3. **錯誤包裝**：使用 `fmt.Errorf` 和 `%w` 包裝錯誤
4. **錯誤檢查**：使用 `errors.Is` 和 `errors.As` 檢查錯誤類型
5. **資源管理**：使用 `defer` 確保資源清理

**Go 的錯誤處理讓程式更加可靠和可預測！** 🚀

---

_學習日期：2025/01/27_  
_相關檔案：`internal/database/connection.go`, `internal/database/health.go`_
