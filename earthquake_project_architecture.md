# 台灣地震歷史數據 3D 視覺化專案架構

## 資料庫設計 (PostgreSQL + PostGIS)

### earthquakes 資料表
```sql
CREATE TABLE earthquakes (
    id SERIAL PRIMARY KEY,
    earthquake_id VARCHAR(50) UNIQUE,
    datetime TIMESTAMP WITH TIME ZONE,
    latitude DECIMAL(10, 7),
    longitude DECIMAL(10, 7),
    depth DECIMAL(6, 2),
    magnitude DECIMAL(3, 1),
    location VARCHAR(200),
    intensity_max INTEGER,
    geom GEOMETRY(POINT, 4326),
    source VARCHAR(50),
    created_at TIMESTAMP DEFAULT NOW()
);

-- 地理索引
CREATE INDEX idx_earthquakes_geom ON earthquakes USING GIST (geom);
CREATE INDEX idx_earthquakes_datetime ON earthquakes (datetime);
CREATE INDEX idx_earthquakes_magnitude ON earthquakes (magnitude);
```

### intensity_stations 資料表 (震度觀測站)
```sql
CREATE TABLE intensity_stations (
    id SERIAL PRIMARY KEY,
    earthquake_id INTEGER REFERENCES earthquakes(id),
    station_name VARCHAR(100),
    intensity INTEGER,
    latitude DECIMAL(10, 7),
    longitude DECIMAL(10, 7),
    geom GEOMETRY(POINT, 4326)
);
```

## 後端 API 設計 (Golang)

### 主要 API 端點
- `GET /api/earthquakes` - 取得地震列表（支援時間、範圍、規模篩選）
- `GET /api/earthquakes/{id}` - 取得特定地震詳細資料
- `GET /api/earthquakes/stats` - 地震統計資料
- `GET /api/earthquakes/heatmap` - 地震熱力圖資料
- `WebSocket /ws/realtime` - 即時地震推送

### 資料處理流程
1. **資料爬取** - 定期從氣象署 API 拉取資料
2. **資料清理** - 去重、格式標準化
3. **地理計算** - 使用 PostGIS 計算震央距離、影響範圍
4. **快取策略** - Redis 快取熱門查詢結果

## 前端功能設計

### 主要功能模組
1. **3D 地球儀** (Three.js + Mapbox)
   - 台灣地形 3D 展示
   - 地震點位立體化顯示
   - 規模大小對應球體大小
   - 深度對應顏色漸層

2. **時間軸控制**
   - 拖拉時間軸看歷史地震
   - 動畫播放模式
   - 時間範圍篩選

3. **互動面板**
   - 地震詳細資訊顯示
   - 震度分佈圖
   - 統計圖表 (D3.js)

4. **篩選器**
   - 規模範圍
   - 震源深度
   - 地理區域
   - 時間範圍

### 3D 視覺化細節
```javascript
// 地震點的視覺化映射
const getEarthquakeVisualization = (earthquake) => ({
    position: [longitude, latitude, -depth * depthScale],
    size: Math.pow(magnitude, 1.5) * sizeScale,
    color: getDepthColor(depth),
    opacity: getAgeOpacity(datetime),
    animation: getMagnitudeAnimation(magnitude)
});

// 深度顏色映射
const getDepthColor = (depth) => {
    if (depth < 10) return '#ff4444'; // 淺層 - 紅色
    if (depth < 50) return '#ff8844'; // 中淺層 - 橘色
    if (depth < 100) return '#ffcc44'; // 中等 - 黃色
    return '#4488ff'; // 深層 - 藍色
};
```

## 部署架構

### 開發環境
- **前端**: Vite + React
- **後端**: Go + Air (熱重載)
- **資料庫**: PostgreSQL (Docker)
- **快取**: Redis (Docker)

### 生產環境
- **前端**: Vercel / Netlify
- **後端**: Railway / Render
- **資料庫**: Supabase PostgreSQL
- **CDN**: Cloudflare
- **監控**: 使用 Sentry

## 專案時程規劃

### Phase 1: 基礎功能 (2-3 週)
- 資料庫建立與資料導入
- 基礎 API 開發
- 2D 地圖展示
- 基本篩選功能

### Phase 2: 3D 視覺化 (2-3 週)
- Three.js 3D 地球儀
- 地震點 3D 渲染
- 時間軸動畫
- 互動控制

### Phase 3: 進階功能 (2-3 週)
- 即時資料更新
- 進階統計分析
- 效能優化
- 行動裝置適配

## 資料來源整合

### 中央氣象署 API 整合
```go
type EarthquakeAPI struct {
    BaseURL string
    ApiKey  string
}

func (api *EarthquakeAPI) FetchRecentEarthquakes() ([]Earthquake, error) {
    // 實作氣象署 API 呼叫
}
```

### 資料更新策略
- **歷史資料**: 一次性批量導入
- **近期資料**: 每小時更新
- **即時資料**: WebSocket 推送

這個架構可以做出一個非常專業且有趣的地震視覺化系統！