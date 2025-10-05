# Go 資料庫整合學習筆記

## 📚 學習目標

- 掌握 Go 的 `database/sql` 套件
- 理解資料庫連線管理和連線池
- 學會實作健康檢查機制
- 了解 PostgreSQL 驅動程式的使用

## 🎯 database/sql 核心概念

### sql.DB 結構

`sql.DB` 是 Go 標準庫提供的資料庫抽象層：

- **不是單一連線**：而是連線池的管理器
- **執行緒安全**：可以在多個 goroutine 中安全使用
- **自動管理**：自動處理連線的建立、重用和關閉

### 基本使用模式

```go
import (
    "database/sql"
    _ "github.com/lib/pq"  // PostgreSQL 驅動程式
)

// 開啟資料庫連線
db, err := sql.Open("postgres", dsn)
if err != nil {
    return fmt.Errorf("failed to open database: %w", err)
}
defer db.Close()

// 測試連線
if err := db.Ping(); err != nil {
    return fmt.Errorf("failed to ping database: %w", err)
}
```

## 🔧 連線管理和連線池

### 連線池配置

```go
func setupConnectionPool(db *sql.DB) {
    // 設定最大開啟連線數
    db.SetMaxOpenConns(25)
    // 理由：限制同時連線數，避免資料庫過載

    // 設定最大閒置連線數
    db.SetMaxIdleConns(5)
    // 理由：保持少量閒置連線，提高響應速度

    // 設定連線最大生命週期
    db.SetConnMaxLifetime(5 * time.Minute)
    // 理由：定期更新連線，避免長時間連線問題
}
```

### 連線池監控

```go
func monitorConnectionPool(db *sql.DB) {
    stats := db.Stats()

    fmt.Printf("開啟連線數: %d\n", stats.OpenConnections)
    fmt.Printf("使用中連線數: %d\n", stats.InUse)
    fmt.Printf("閒置連線數: %d\n", stats.Idle)
    fmt.Printf("等待連線數: %d\n", stats.WaitCount)
    fmt.Printf("等待時間: %v\n", stats.WaitDuration)
}
```

## 🏗️ 自定義資料庫包裝器

### DB 結構設計

```go
// 包裝 sql.DB 以添加自定義功能
type DB struct {
    *sql.DB                    // 嵌入 sql.DB
    config  *config.DatabaseConfig
    maxOpen int               // 儲存配置值
    maxIdle int               // 儲存配置值
}

// 建構函數
func Connect(cfg *config.DatabaseConfig) (*DB, error) {
    // 建構 DSN (Data Source Name)
    dsn := fmt.Sprintf(
        "host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
        cfg.Host, cfg.Port, cfg.User, cfg.Password, cfg.DBName, cfg.SSLMode,
    )

    // 開啟資料庫連線
    sqlDB, err := sql.Open("postgres", dsn)
    if err != nil {
        return nil, fmt.Errorf("failed to open database: %w", err)
    }

    // 配置連線池
    maxOpen := 25
    maxIdle := 5
    sqlDB.SetMaxOpenConns(maxOpen)
    sqlDB.SetMaxIdleConns(maxIdle)
    sqlDB.SetConnMaxLifetime(5 * time.Minute)

    // 測試連線
    if err := sqlDB.Ping(); err != nil {
        sqlDB.Close()
        return nil, fmt.Errorf("failed to ping database: %w", err)
    }

    // 回傳包裝的 DB
    return &DB{
        DB:      sqlDB,
        config:  cfg,
        maxOpen: maxOpen,
        maxIdle: maxIdle,
    }, nil
}
```

### 方法接收器 (Method Receiver)

```go
// (db *DB) 是方法接收器
func (db *DB) Close() error {
    if db.DB != nil {
        return db.DB.Close()
    }
    return nil
}

// 取得統計資訊
func (db *DB) GetStats() sql.DBStats {
    return db.DB.Stats()
}

// 取得配置
func (db *DB) Config() *config.DatabaseConfig {
    return db.config
}
```

**方法接收器說明**：

- `(db *DB)` 表示這個方法屬於 `DB` 類型
- `*DB` 是指標接收器，可以修改結構體
- `DB` 是值接收器，不能修改結構體（通常用於讀取）

## 🏥 健康檢查機制

### 健康狀態結構

```go
// 健康狀態回應結構
type HealthStatus struct {
    Status      string          `json:"status"`      // "healthy" 或 "unhealthy"
    Database    string          `json:"database"`    // 資料庫資訊
    Ping        time.Duration   `json:"ping_ms"`     // Ping 時間
    Connections ConnectionStats `json:"connections"` // 連線統計
    PostGIS     PostGISInfo     `json:"postgis"`     // PostGIS 資訊
    Error       string          `json:"error,omitempty"` // 錯誤訊息
}

// 連線統計
type ConnectionStats struct {
    OpenConnections int `json:"open"`     // 開啟連線數
    InUse          int `json:"in_use"`   // 使用中連線數
    Idle           int `json:"idle"`     // 閒置連線數
    MaxOpen        int `json:"max_open"` // 最大開啟連線數
    MaxIdle        int `json:"max_idle"` // 最大閒置連線數
}

// PostGIS 資訊
type PostGISInfo struct {
    Version   string `json:"version"`   // PostGIS 版本
    Available bool   `json:"available"` // 是否可用
}
```

### 健康檢查實作

```go
func (db *DB) HealthCheck(ctx context.Context) *HealthStatus {
    status := &HealthStatus{
        Status:   "healthy",
        Database: fmt.Sprintf("%s:%d/%s",
            db.config.Host, db.config.Port, db.config.DBName),
    }

    // 1. 測試資料庫連線
    start := time.Now()
    if err := db.PingContext(ctx); err != nil {
        status.Status = "unhealthy"
        status.Error = fmt.Sprintf("ping failed: %v", err)
        return status
    }
    status.Ping = time.Since(start)

    // 2. 取得連線統計
    stats := db.GetStats()
    status.Connections = ConnectionStats{
        OpenConnections: stats.OpenConnections,
        InUse:          stats.InUse,
        Idle:           stats.Idle,
        MaxOpen:        db.maxOpen,
        MaxIdle:        db.maxIdle,
    }

    // 3. 檢查 PostGIS
    status.PostGIS = db.checkPostGIS(ctx)

    return status
}
```

### PostGIS 檢查

```go
func (db *DB) checkPostGIS(ctx context.Context) PostGISInfo {
    info := PostGISInfo{Available: false}

    // 查詢 PostGIS 版本
    query := "SELECT PostGIS_Version()"
    var version string
    err := db.QueryRowContext(ctx, query).Scan(&version)
    if err != nil {
        // PostGIS 不可用
        return info
    }

    info.Version = version
    info.Available = true
    return info
}
```

## 🔍 Context 在資料庫操作中的應用

### 帶 Context 的查詢

```go
func (db *DB) GetEarthquake(ctx context.Context, id string) (*Earthquake, error) {
    query := `
        SELECT id, earthquake_id, datetime, latitude, longitude,
               depth, magnitude, location, intensity_max
        FROM earthquakes
        WHERE id = $1
    `

    var eq Earthquake
    err := db.QueryRowContext(ctx, query, id).Scan(
        &eq.ID, &eq.EarthquakeID, &eq.DateTime,
        &eq.Latitude, &eq.Longitude, &eq.Depth,
        &eq.Magnitude, &eq.Location, &eq.IntensityMax,
    )

    if err != nil {
        if err == sql.ErrNoRows {
            return nil, fmt.Errorf("地震資料不存在 (ID: %s)", id)
        }
        return nil, fmt.Errorf("查詢地震資料失敗: %w", err)
    }

    return &eq, nil
}
```

### 交易處理

```go
func (db *DB) CreateEarthquakeWithStations(ctx context.Context,
    eq *Earthquake, stations []*IntensityStation) error {

    // 開始交易
    tx, err := db.BeginTx(ctx, nil)
    if err != nil {
        return fmt.Errorf("開始交易失敗: %w", err)
    }
    defer tx.Rollback() // 確保交易會被回滾（如果沒有提交）

    // 1. 插入地震資料
    query1 := `
        INSERT INTO earthquakes (earthquake_id, datetime, latitude, longitude,
                               depth, magnitude, location, intensity_max, geom)
        VALUES ($1, $2, $3, $4, $5, $6, $7, $8, ST_SetSRID(ST_Point($4, $3), 4326))
        RETURNING id
    `

    var earthquakeID int
    err = tx.QueryRowContext(ctx, query1,
        eq.EarthquakeID, eq.DateTime, eq.Latitude, eq.Longitude,
        eq.Depth, eq.Magnitude, eq.Location, eq.IntensityMax,
    ).Scan(&earthquakeID)

    if err != nil {
        return fmt.Errorf("插入地震資料失敗: %w", err)
    }

    // 2. 插入觀測站資料
    query2 := `
        INSERT INTO intensity_stations (earthquake_id, station_name, station_code,
                                      intensity, latitude, longitude, geom)
        VALUES ($1, $2, $3, $4, $5, $6, ST_SetSRID(ST_Point($6, $5), 4326))
    `

    for _, station := range stations {
        _, err = tx.ExecContext(ctx, query2,
            earthquakeID, station.StationName, station.StationCode,
            station.Intensity, station.Latitude, station.Longitude,
        )
        if err != nil {
            return fmt.Errorf("插入觀測站資料失敗: %w", err)
        }
    }

    // 3. 提交交易
    if err = tx.Commit(); err != nil {
        return fmt.Errorf("提交交易失敗: %w", err)
    }

    return nil
}
```

## 🎯 PostgreSQL 特定功能

### DSN (Data Source Name) 格式

```go
// PostgreSQL DSN 格式
dsn := fmt.Sprintf(
    "host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
    cfg.Host,     // 主機名稱
    cfg.Port,     // 埠號（通常是 5432）
    cfg.User,     // 使用者名稱
    cfg.Password, // 密碼
    cfg.DBName,   // 資料庫名稱
    cfg.SSLMode,  // SSL 模式（disable, require, verify-full）
)
```

### 參數化查詢

```go
// PostgreSQL 使用 $1, $2, $3... 作為參數佔位符
query := "SELECT * FROM earthquakes WHERE magnitude >= $1 AND depth <= $2"
rows, err := db.QueryContext(ctx, query, minMagnitude, maxDepth)
```

### PostGIS 空間查詢

```go
func (db *DB) GetNearbyEarthquakes(ctx context.Context,
    lat, lng float64, radiusKm float64) ([]*Earthquake, error) {

    query := `
        SELECT id, earthquake_id, datetime, latitude, longitude,
               depth, magnitude, location, intensity_max,
               ST_Distance(geom, ST_SetSRID(ST_Point($2, $1), 4326)) as distance_m
        FROM earthquakes
        WHERE ST_DWithin(geom, ST_SetSRID(ST_Point($2, $1), 4326), $3)
        ORDER BY distance_m
    `

    rows, err := db.QueryContext(ctx, query, lat, lng, radiusKm*1000) // 轉換為公尺
    if err != nil {
        return nil, fmt.Errorf("查詢附近地震失敗: %w", err)
    }
    defer rows.Close()

    var earthquakes []*Earthquake
    for rows.Next() {
        var eq Earthquake
        var distance float64

        err := rows.Scan(
            &eq.ID, &eq.EarthquakeID, &eq.DateTime,
            &eq.Latitude, &eq.Longitude, &eq.Depth,
            &eq.Magnitude, &eq.Location, &eq.IntensityMax,
            &distance,
        )
        if err != nil {
            return nil, fmt.Errorf("掃描地震資料失敗: %w", err)
        }

        earthquakes = append(earthquakes, &eq)
    }

    if err = rows.Err(); err != nil {
        return nil, fmt.Errorf("遍歷查詢結果失敗: %w", err)
    }

    return earthquakes, nil
}
```

## 💡 最佳實踐

### 1. 資源管理

```go
// ✅ 正確的資源管理
func queryData(db *sql.DB) error {
    rows, err := db.Query("SELECT * FROM table")
    if err != nil {
        return err
    }
    defer rows.Close() // 確保 rows 被關閉

    for rows.Next() {
        // 處理每一行...
    }

    return rows.Err() // 檢查遍歷過程中的錯誤
}
```

### 2. 錯誤處理

```go
// ✅ 適當的錯誤處理
func getUser(db *sql.DB, id int) (*User, error) {
    var user User
    err := db.QueryRow("SELECT name, email FROM users WHERE id = $1", id).
        Scan(&user.Name, &user.Email)

    if err != nil {
        if err == sql.ErrNoRows {
            return nil, fmt.Errorf("用戶不存在 (ID: %d)", id)
        }
        return nil, fmt.Errorf("查詢用戶失敗: %w", err)
    }

    return &user, nil
}
```

### 3. 連線池監控

```go
// 定期監控連線池狀態
func monitorDatabase(db *sql.DB) {
    ticker := time.NewTicker(30 * time.Second)
    defer ticker.Stop()

    for range ticker.C {
        stats := db.Stats()

        // 記錄統計資訊
        log.Printf("DB Stats - Open: %d, InUse: %d, Idle: %d, Wait: %d",
            stats.OpenConnections, stats.InUse, stats.Idle, stats.WaitCount)

        // 檢查是否有異常
        if stats.WaitCount > 100 {
            log.Printf("警告：資料庫連線等待數過高: %d", stats.WaitCount)
        }
    }
}
```

## 🎉 總結

Go 資料庫整合的關鍵概念：

1. **sql.DB 是連線池管理器**，不是單一連線
2. **連線池配置**很重要，影響效能和資源使用
3. **Context 支援**提供超時和取消控制
4. **方法接收器**讓我們可以擴展 sql.DB 的功能
5. **健康檢查**確保資料庫服務的可用性
6. **適當的錯誤處理**和資源管理是必須的

**Go 的資料庫整合簡潔而強大，適合建構可靠的後端服務！** 🚀

---

_學習日期：2025/01/27_  
_相關檔案：`internal/database/connection.go`, `internal/database/health.go`_
