# 設計文件

## 概覽

加州地震歷史數據 3D 視覺化系統採用現代化的微服務架構，結合地理空間資料庫、RESTful API、即時通訊和 3D 視覺化技術，為使用者提供直觀且互動的地震資料展示體驗。

## 系統架構

### 整體架構圖

```mermaid
graph TB
    subgraph "資料來源"
        USGS[USGS 地震 API]
    end

    subgraph "後端服務"
        Crawler[資料爬蟲服務]
        API[Go API 服務]
        WS[WebSocket 服務]
    end

    subgraph "資料層"
        PG[(PostgreSQL + PostGIS)]
        Redis[(Redis 快取)]
    end

    subgraph "前端應用"
        React[React 應用]
        ThreeJS[Three.js 3D 引擎]
        UI[互動介面]
    end

    USGS --> Crawler
    Crawler --> PG
    PG --> API
    PG --> Redis
    Redis --> API
    API --> React
    WS --> React
    React --> ThreeJS
    React --> UI
```

### 技術棧選擇

**後端技術棧：**

- **語言**: Go 1.21+ (高效能、併發處理)
- **框架**: Gin (輕量級 HTTP 框架)
- **資料庫**: PostgreSQL 15+ with PostGIS 3.3+ (地理空間資料支援)
- **快取**: Redis Cloud (託管 Redis 服務)
- **即時通訊**: Gorilla WebSocket (即時資料推送)
- **部署平台**: Google Cloud Platform (Cloud Run)

**前端技術棧：**

- **框架**: React 18+ with TypeScript (型別安全)
- **3D 引擎**: Three.js r150+ (3D 視覺化)
- **地圖**: Mapbox GL JS (地形資料)
- **圖表**: D3.js v7 (統計圖表)
- **狀態管理**: Zustand (輕量級狀態管理)
- **建構工具**: Vite (快速開發建構)
- **部署**: Vercel 或 Netlify (靜態網站託管)

## 元件設計和介面

### 1. 資料爬蟲模組

```go
// 爬蟲服務介面設計
type EarthquakeDataCrawler interface {
    FetchRecentEarthquakes(since time.Time) ([]EarthquakeData, error)
    FetchHistoricalData(startDate, endDate time.Time) ([]EarthquakeData, error)
    ProcessAndStore(data []EarthquakeData) error
}

type USGSCrawler struct {
    client     *http.Client
    baseURL    string
    repository EarthquakeRepository
}
```

**核心功能：**

- 定期排程任務 (使用 cron)
- 資料去重和驗證
- 錯誤處理和重試機制
- 資料標準化處理

### 2. 資料庫設計

**主要資料表結構：**

```sql
-- 地震主表
CREATE TABLE earthquakes (
    id SERIAL PRIMARY KEY,
    earthquake_id VARCHAR(50) UNIQUE NOT NULL,
    datetime TIMESTAMP WITH TIME ZONE NOT NULL,
    latitude DECIMAL(10, 7) NOT NULL,
    longitude DECIMAL(10, 7) NOT NULL,
    depth DECIMAL(6, 2) NOT NULL,
    magnitude DECIMAL(3, 1) NOT NULL,
    location VARCHAR(200),
    intensity_max INTEGER,
    geom GEOMETRY(POINT, 4326) NOT NULL,
    source VARCHAR(50) DEFAULT 'USGS',
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- 震度觀測站資料表
CREATE TABLE intensity_stations (
    id SERIAL PRIMARY KEY,
    earthquake_id INTEGER REFERENCES earthquakes(id) ON DELETE CASCADE,
    station_name VARCHAR(100) NOT NULL,
    station_code VARCHAR(20),
    intensity INTEGER NOT NULL,
    latitude DECIMAL(10, 7) NOT NULL,
    longitude DECIMAL(10, 7) NOT NULL,
    geom GEOMETRY(POINT, 4326) NOT NULL,
    created_at TIMESTAMP DEFAULT NOW()
);

-- 效能索引
CREATE INDEX idx_earthquakes_geom ON earthquakes USING GIST (geom);
CREATE INDEX idx_earthquakes_datetime ON earthquakes (datetime DESC);
CREATE INDEX idx_earthquakes_magnitude ON earthquakes (magnitude DESC);
CREATE INDEX idx_earthquakes_depth ON earthquakes (depth);
CREATE INDEX idx_intensity_stations_geom ON intensity_stations USING GIST (geom);
```

### 3. API 服務設計

**RESTful API 端點：**

```go
// API 路由設計
func SetupRoutes(r *gin.Engine) {
    api := r.Group("/api/v1")
    {
        // 地震資料查詢
        api.GET("/earthquakes", handlers.GetEarthquakes)
        api.GET("/earthquakes/:id", handlers.GetEarthquakeDetail)

        // 統計和分析
        api.GET("/earthquakes/stats", handlers.GetEarthquakeStats)
        api.GET("/earthquakes/heatmap", handlers.GetHeatmapData)
        api.GET("/earthquakes/timeline", handlers.GetTimelineData)

        // 地理查詢
        api.POST("/earthquakes/search", handlers.SearchEarthquakes)
        api.GET("/earthquakes/nearby", handlers.GetNearbyEarthquakes)
    }

    // WebSocket 端點
    r.GET("/ws/realtime", handlers.HandleWebSocket)
}

// 查詢參數結構
type EarthquakeQuery struct {
    StartDate    *time.Time `form:"start_date"`
    EndDate      *time.Time `form:"end_date"`
    MinMagnitude *float64   `form:"min_magnitude"`
    MaxMagnitude *float64   `form:"max_magnitude"`
    MinDepth     *float64   `form:"min_depth"`
    MaxDepth     *float64   `form:"max_depth"`
    Bounds       *Bounds    `form:"bounds"`
    Limit        int        `form:"limit" binding:"max=1000"`
    Offset       int        `form:"offset"`
}
```

### 4. 前端 3D 視覺化設計

**Three.js 場景架構：**

```typescript
// 3D 場景管理器
class EarthquakeVisualization {
  private scene: THREE.Scene;
  private camera: THREE.PerspectiveCamera;
  private renderer: THREE.WebGLRenderer;
  private earth: THREE.Mesh;
  private earthquakePoints: THREE.Group;

  constructor(container: HTMLElement) {
    this.initScene();
    this.initEarth();
    this.initControls();
    this.initLighting();
  }

  // 地震點視覺化
  addEarthquakePoint(earthquake: EarthquakeData): void {
    const position = this.latLonToVector3(
      earthquake.latitude,
      earthquake.longitude,
      earthquake.depth,
    );

    const geometry = new THREE.SphereGeometry(this.getMagnitudeSize(earthquake.magnitude), 16, 16);

    const material = new THREE.MeshLambertMaterial({
      color: this.getDepthColor(earthquake.depth),
      opacity: this.getAgeOpacity(earthquake.datetime),
      transparent: true,
    });

    const sphere = new THREE.Mesh(geometry, material);
    sphere.position.copy(position);
    sphere.userData = earthquake;

    this.earthquakePoints.add(sphere);
  }
}

// 視覺化映射函數
const visualizationConfig = {
  // 規模對應大小 (對數縮放)
  getMagnitudeSize: (magnitude: number) => Math.pow(magnitude, 1.5) * 0.02,

  // 深度對應顏色
  getDepthColor: (depth: number) => {
    if (depth < 10) return 0xff4444; // 淺層 - 紅色
    if (depth < 50) return 0xff8844; // 中淺層 - 橘色
    if (depth < 100) return 0xffcc44; // 中等 - 黃色
    return 0x4488ff; // 深層 - 藍色
  },

  // 時間對應透明度
  getAgeOpacity: (datetime: Date) => {
    const daysSince = (Date.now() - datetime.getTime()) / (1000 * 60 * 60 * 24);
    return Math.max(0.3, 1 - daysSince / 365);
  },
};
```

### 5. 即時資料推送設計

**WebSocket 服務架構：**

```go
// WebSocket 連線管理
type Hub struct {
    clients    map[*Client]bool
    broadcast  chan []byte
    register   chan *Client
    unregister chan *Client
}

type Client struct {
    hub  *Hub
    conn *websocket.Conn
    send chan []byte
    filters EarthquakeFilters
}

// 即時資料推送
func (h *Hub) broadcastEarthquake(earthquake *Earthquake) {
    message := WebSocketMessage{
        Type: "new_earthquake",
        Data: earthquake,
        Timestamp: time.Now(),
    }

    data, _ := json.Marshal(message)
    h.broadcast <- data
}
```

## 資料模型

### 核心資料結構

```go
// 地震資料模型
type Earthquake struct {
    ID           int       `json:"id" db:"id"`
    EarthquakeID string    `json:"earthquake_id" db:"earthquake_id"`
    DateTime     time.Time `json:"datetime" db:"datetime"`
    Latitude     float64   `json:"latitude" db:"latitude"`
    Longitude    float64   `json:"longitude" db:"longitude"`
    Depth        float64   `json:"depth" db:"depth"`
    Magnitude    float64   `json:"magnitude" db:"magnitude"`
    Location     string    `json:"location" db:"location"`
    IntensityMax int       `json:"intensity_max" db:"intensity_max"`
    Source       string    `json:"source" db:"source"`
    CreatedAt    time.Time `json:"created_at" db:"created_at"`

    // 關聯資料
    IntensityStations []IntensityStation `json:"intensity_stations,omitempty"`
}

// 震度觀測站資料
type IntensityStation struct {
    ID           int     `json:"id" db:"id"`
    EarthquakeID int     `json:"earthquake_id" db:"earthquake_id"`
    StationName  string  `json:"station_name" db:"station_name"`
    StationCode  string  `json:"station_code" db:"station_code"`
    Intensity    int     `json:"intensity" db:"intensity"`
    Latitude     float64 `json:"latitude" db:"latitude"`
    Longitude    float64 `json:"longitude" db:"longitude"`
}
```

## 錯誤處理

### API 錯誤處理策略

```go
// 統一錯誤回應格式
type ErrorResponse struct {
    Error   string `json:"error"`
    Code    string `json:"code"`
    Message string `json:"message"`
    Details any    `json:"details,omitempty"`
}

// 錯誤處理中介軟體
func ErrorHandler() gin.HandlerFunc {
    return func(c *gin.Context) {
        c.Next()

        if len(c.Errors) > 0 {
            err := c.Errors.Last()

            switch e := err.Err.(type) {
            case *ValidationError:
                c.JSON(400, ErrorResponse{
                    Error: "validation_error",
                    Code: "INVALID_INPUT",
                    Message: e.Message,
                    Details: e.Fields,
                })
            case *DatabaseError:
                c.JSON(500, ErrorResponse{
                    Error: "database_error",
                    Code: "DB_ERROR",
                    Message: "資料庫操作失敗",
                })
            default:
                c.JSON(500, ErrorResponse{
                    Error: "internal_error",
                    Code: "INTERNAL_ERROR",
                    Message: "系統內部錯誤",
                })
            }
        }
    }
}
```

### 前端錯誤處理

```typescript
// 錯誤邊界元件
class EarthquakeErrorBoundary extends React.Component {
  state = { hasError: false, error: null };

  static getDerivedStateFromError(error: Error) {
    return { hasError: true, error };
  }

  componentDidCatch(error: Error, errorInfo: React.ErrorInfo) {
    console.error('3D 視覺化錯誤:', error, errorInfo);
    // 發送錯誤報告到監控系統
  }

  render() {
    if (this.state.hasError) {
      return <FallbackUI error={this.state.error} />;
    }
    return this.props.children;
  }
}

// API 錯誤處理
const apiClient = {
  async get<T>(url: string): Promise<T> {
    try {
      const response = await fetch(url);
      if (!response.ok) {
        throw new APIError(response.status, await response.json());
      }
      return response.json();
    } catch (error) {
      if (error instanceof APIError) throw error;
      throw new NetworkError('網路連線失敗');
    }
  },
};
```

## 測試策略

### 後端測試

```go
// 單元測試範例
func TestEarthquakeRepository_GetByDateRange(t *testing.T) {
    db := setupTestDB(t)
    repo := NewEarthquakeRepository(db)

    // 準備測試資料
    testEarthquakes := []Earthquake{
        {DateTime: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC), Magnitude: 5.0},
        {DateTime: time.Date(2024, 1, 2, 0, 0, 0, 0, time.UTC), Magnitude: 4.5},
    }

    for _, eq := range testEarthquakes {
        err := repo.Create(&eq)
        require.NoError(t, err)
    }

    // 測試查詢
    start := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
    end := time.Date(2024, 1, 1, 23, 59, 59, 0, time.UTC)

    results, err := repo.GetByDateRange(start, end)
    require.NoError(t, err)
    assert.Len(t, results, 1)
    assert.Equal(t, 5.0, results[0].Magnitude)
}

// 整合測試
func TestEarthquakeAPI_Integration(t *testing.T) {
    server := setupTestServer(t)
    defer server.Close()

    // 測試 API 端點
    resp, err := http.Get(server.URL + "/api/v1/earthquakes")
    require.NoError(t, err)
    assert.Equal(t, 200, resp.StatusCode)
}
```

### 前端測試

```typescript
// 元件測試
describe('EarthquakeVisualization', () => {
  test('should render 3D scene correctly', () => {
    const container = document.createElement('div');
    const viz = new EarthquakeVisualization(container);

    expect(viz.scene).toBeDefined();
    expect(viz.camera).toBeDefined();
    expect(viz.renderer).toBeDefined();
  });

  test('should add earthquake points with correct properties', () => {
    const viz = new EarthquakeVisualization(document.createElement('div'));
    const earthquake = {
      id: 1,
      latitude: 23.8,
      longitude: 121.0,
      depth: 10,
      magnitude: 5.0,
      datetime: new Date(),
    };

    viz.addEarthquakePoint(earthquake);

    expect(viz.earthquakePoints.children).toHaveLength(1);
    const point = viz.earthquakePoints.children[0];
    expect(point.userData).toEqual(earthquake);
  });
});

// E2E 測試
describe('地震視覺化系統', () => {
  test('使用者可以查看 3D 地震資料', async () => {
    await page.goto('/');
    await page.waitForSelector('[data-testid="3d-canvas"]');

    // 驗證 3D 場景載入
    const canvas = await page.$('[data-testid="3d-canvas"]');
    expect(canvas).toBeTruthy();

    // 測試時間軸控制
    await page.click('[data-testid="play-button"]');
    await page.waitForTimeout(1000);

    // 驗證動畫播放
    const isPlaying = await page.$eval('[data-testid="play-button"]', el =>
      el.classList.contains('playing'),
    );
    expect(isPlaying).toBe(true);
  });
});
```

## 部署架構 (GCP)

### 生產環境部署

```mermaid
graph TB
    subgraph "GCP 雲端服務"
        subgraph "Cloud Run"
            API[Go API 服務]
            Crawler[爬蟲服務]
        end

        subgraph "資料庫選項"
            CloudSQL[Cloud SQL PostgreSQL]
            Supabase[Supabase PostgreSQL]
            Neon[Neon PostgreSQL]
        end

        subgraph "外部服務"
            RedisCloud[Redis Cloud]
            Vercel[Vercel 前端]
        end

        Scheduler[Cloud Scheduler] --> Crawler
        API --> CloudSQL
        API --> RedisCloud
        Vercel --> API
    end
```

### 免費資源配置建議

**資料庫選項 (免費額度)：**

1. **Supabase (推薦)**

   - 免費額度：500MB 儲存空間，無限 API 請求
   - 內建 PostGIS 支援
   - 即時訂閱功能
   - 自動備份

2. **Neon PostgreSQL**

   - 免費額度：3GB 儲存空間
   - 支援 PostGIS 擴充
   - 自動暫停閒置資料庫

3. **GCP Cloud SQL (付費但有免費試用)**
   - $300 免費試用額度
   - 完整的 PostgreSQL + PostGIS 支援

**部署配置：**

```yaml
# Cloud Run 服務配置
apiVersion: serving.knative.dev/v1
kind: Service
metadata:
  name: earthquake-api
  annotations:
    run.googleapis.com/ingress: all
spec:
  template:
    metadata:
      annotations:
        run.googleapis.com/memory: '512Mi'
        run.googleapis.com/cpu: '1000m'
        run.googleapis.com/execution-environment: gen2
    spec:
      containers:
        - image: gcr.io/PROJECT_ID/earthquake-api
          ports:
            - containerPort: 8080
          env:
            - name: DATABASE_URL
              valueFrom:
                secretKeyRef:
                  name: db-credentials
                  key: url
            - name: REDIS_URL
              valueFrom:
                secretKeyRef:
                  name: redis-credentials
                  key: url
          resources:
            limits:
              memory: '512Mi'
              cpu: '1000m'
```

**成本估算 (月費用)：**

- Cloud Run API 服務: ~$0-10 (免費額度內)
- Cloud Run 爬蟲服務: ~$0-5 (定期執行)
- Supabase PostgreSQL: $0 (免費方案)
- Redis Cloud: $0 (免費 30MB)
- Vercel 前端: $0 (免費方案)
- **總計: ~$0-15/月**

### 環境變數配置

```bash
# 開發環境 (.env.local)
DATABASE_URL=postgresql://user:pass@localhost:5432/earthquake_db
REDIS_URL=redis://localhost:6379
USGS_API_URL=https://earthquake.usgs.gov/fdsnws/event/1/query
PORT=8080

# 生產環境 (Cloud Run)
DATABASE_URL=postgresql://user:pass@db.supabase.co:5432/postgres
REDIS_URL=redis://user:pass@redis-cloud-endpoint:port
USGS_API_URL=https://earthquake.usgs.gov/fdsnws/event/1/query
PORT=8080
GCP_PROJECT_ID=your-project-id
```

### CI/CD 流程

```yaml
# .github/workflows/deploy.yml
name: Deploy to Cloud Run
on:
  push:
    branches: [main]

jobs:
  deploy:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v3

      - name: Setup Go
        uses: actions/setup-go@v3
        with:
          go-version: 1.21

      - name: Build and Test
        run: |
          go mod download
          go test ./...
          go build -o app ./cmd/api

      - name: Deploy to Cloud Run
        uses: google-github-actions/deploy-cloudrun@v1
        with:
          service: earthquake-api
          image: gcr.io/${{ secrets.GCP_PROJECT_ID }}/earthquake-api
          region: asia-east1
```

這個設計文件涵蓋了系統的核心架構、技術選型、元件設計、GCP 部署策略和測試策略，為後續的實作提供了詳細的技術指導。
