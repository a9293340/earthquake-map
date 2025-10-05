# Task 2.1 學習筆記：PostgreSQL 資料庫結構設計

## 📅 學習日期

2025/01/27

## 🎯 學習目標

- 理解地震資料的結構設計
- 學會建立 PostgreSQL 資料表
- 理解 PostGIS 地理空間資料庫概念
- 掌握 PostgreSQL 系統資料表的使用

## 📚 核心概念

### 1. 地震資料結構設計

**為什麼需要兩個資料表？**

- `earthquakes` - 地震主資料（一個地震一筆記錄）
- `intensity_stations` - 各觀測站震度（一個地震可能有很多觀測站）

### 2. PostgreSQL 資料型別選擇

```sql
-- 自動遞增主鍵
id SERIAL PRIMARY KEY

-- 高精度經緯度（小數點後7位）
latitude DECIMAL(10, 7) NOT NULL
longitude DECIMAL(10, 7) NOT NULL

-- 時間戳記含時區
datetime TIMESTAMP WITH TIME ZONE NOT NULL
```

### 3. PostGIS 地理空間概念 ⭐ 重點

**Q: 為什麼需要 geom 欄位？不是已經有經緯度了嗎？**

**A: PostGIS geom 欄位的超能力：**

1. **空間查詢功能**

   ```sql
   -- 找出距離台北 50 公里內的地震
   SELECT * FROM earthquakes
   WHERE ST_DWithin(geom, ST_Point(121.5654, 25.0330), 50000);
   ```

2. **空間索引加速**

   ```sql
   CREATE INDEX idx_earthquakes_geom ON earthquakes USING GIST (geom);
   -- 地理查詢速度提升 100-1000 倍！
   ```

3. **複雜地理運算**
   ```sql
   -- 計算兩地震間距離
   SELECT ST_Distance(geom1, geom2) / 1000 AS distance_km;
   ```

**類比理解：**

- 經緯度欄位 = "台北市信義區市府路 1 號"（人類易懂）
- geom 欄位 = GPS 座標點（機器高效處理）

### 4. 座標系統 SRID 4326

- **4326** = WGS84 座標系統（GPS 使用的標準）
- **POINT** = 點型幾何（經緯度座標）

### 5. 外鍵約束 (Foreign Key Constraint) ⭐ 重點

**Q: `fk_intensity_stations_earthquake` 是什麼？可以任意命名嗎？**

**A: Foreign Key Constraint 命名解析：**

```sql
CONSTRAINT fk_intensity_stations_earthquake
    FOREIGN KEY (earthquake_id)
    REFERENCES earthquakes(id)
    ON DELETE CASCADE
```

**命名解釋**：

- `fk` = Foreign Key（外鍵）
- `intensity_stations` = 當前資料表名稱
- `earthquake` = 關聯到的目標資料表

**重要概念**：

1. **可以任意命名** - 只是一個識別標籤
2. **主要用於資料庫管理** - 錯誤訊息、約束管理
3. **不影響約束功能** - 無論怎麼命名都會確保資料完整性
4. **遵循命名慣例** - 讓團隊協作更順暢

### 6. 一對多關係設計

**資料表關係**：

```
earthquakes (1) ←→ (N) intensity_stations
一個地震 → 多個觀測站記錄
```

**為什麼不需要獨立的觀測站主檔？**

- ✅ 符合業務需求：專注地震視覺化，非觀測站管理
- ✅ 符合資料來源：直接對應氣象署 API 格式
- ✅ 簡化架構：避免不必要的複雜度
- ✅ 效能優化：減少 JOIN 查詢

### 7. 外鍵設計：代理鍵 vs 自然鍵 ⭐ 重點

**Q: 為什麼關聯 `earthquakes.id` 而不是 `earthquakes.earthquake_id`？**

**A: 代理鍵 vs 自然鍵的效能差異：**

```sql
-- 方案 A：關聯代理鍵（推薦）
intensity_stations.earthquake_id → earthquakes.id (INTEGER)

-- 方案 B：關聯自然鍵
intensity_stations.earthquake_id → earthquakes.earthquake_id (VARCHAR)
```

**效能優勢**：

1. **查詢速度**：整數比較比字串快 3-5 倍
2. **儲存空間**：INTEGER (4 bytes) vs VARCHAR(50) (平均 10 bytes)
3. **索引效率**：整數 B-tree 索引效率更高
4. **JOIN 效能**：整數 JOIN 比字串 JOIN 快

**設計原則**：

- ✅ **外鍵關聯代理鍵**：穩定、高效、不受業務變更影響
- ❌ **外鍵關聯自然鍵**：可能變更、效能較差、維護複雜

### 8. 檢查約束 (Check Constraint) 防呆機制 ⭐ 重點

**Q: 為什麼需要統一震度約束？**

**A: 資料完整性問題：**

```sql
-- 問題：約束不一致
earthquakes.intensity_max INTEGER,  -- 沒有限制，可以 8, 9, 10
intensity_stations.intensity CHECK (intensity >= 0 AND intensity <= 7),  -- 有限制

-- 解決：統一約束
ALTER TABLE earthquakes
ADD CONSTRAINT chk_earthquakes_intensity_max
CHECK (intensity_max IS NULL OR (intensity_max >= 0 AND intensity_max <= 7));
```

**防呆機制作用**：

1. **前端資料驗證**：防止前端傳入無效震度（如 8, 9, 10）
2. **爬蟲錯誤處理**：防止資料解析錯誤導致無效值
3. **資料完整性**：確保所有震度都符合台灣分級制度
4. **業務邏輯一致**：避免資料不一致導致的邏輯錯誤

### 9. 效能索引設計 ⭐ 重點

**Q: 為什麼需要建立索引？索引如何提升效能？**

**A: 索引效能對比：**

```sql
-- 沒有索引：全表掃描（慢）
SELECT * FROM earthquakes WHERE magnitude >= 5.0;
-- 可能需要掃描所有記錄

-- 有索引：索引查找（快）
CREATE INDEX idx_earthquakes_magnitude ON earthquakes(magnitude DESC);
-- 只需要查找索引樹，速度提升 100-1000 倍
```

**索引類型和用途**：

1. **單欄索引**：`CREATE INDEX idx_earthquakes_magnitude ON earthquakes(magnitude DESC)`
2. **複合索引**：`CREATE INDEX idx_earthquakes_datetime_magnitude ON earthquakes(datetime DESC, magnitude DESC)`
3. **部分索引**：`CREATE INDEX idx_earthquakes_intensity_max ON earthquakes(intensity_max) WHERE intensity_max IS NOT NULL`
4. **空間索引**：`CREATE INDEX idx_earthquakes_geom ON earthquakes USING GIST (geom)`

**索引設計原則**：

- ✅ **常用查詢條件**：為 WHERE 子句中的欄位建立索引
- ✅ **排序優化**：使用 DESC 索引優化 ORDER BY DESC 查詢
- ✅ **複合查詢**：為常見的多欄位組合建立複合索引
- ✅ **空間查詢**：使用 GIST 索引優化 PostGIS 空間查詢

### 10. PostGIS 空間查詢和 SRID 一致性 ⭐ 重點

**Q: PostGIS 空間查詢為什麼會出現 SRID 錯誤？**

**A: 座標系統不匹配問題：**

```sql
-- ❌ 錯誤：沒有指定座標系統
ST_Point(121.5654, 25.0330)  -- 預設 SRID = 0
-- ERROR: Operation on mixed SRID geometries (Point, 4326) != (Point, 0)

-- ✅ 正確：指定 SRID 4326
ST_SetSRID(ST_Point(121.5654, 25.0330), 4326)
```

**修正後的空間查詢語法**：

```sql
-- 距離查詢（修正版）
SELECT earthquake_id, magnitude, location,
    ST_Distance(geom, ST_SetSRID(ST_Point(121.5654, 25.0330), 4326)) / 1000 as distance_km
FROM earthquakes
WHERE ST_DWithin(geom, ST_SetSRID(ST_Point(121.5654, 25.0330), 4326), 50000)
ORDER BY ST_Distance(geom, ST_SetSRID(ST_Point(121.5654, 25.0330), 4326));

-- 範圍查詢（修正版）
SELECT earthquake_id, magnitude, location
FROM earthquakes
WHERE ST_Within(geom, ST_SetSRID(ST_MakeEnvelope(119.0, 21.5, 122.5, 25.5), 4326))
ORDER BY datetime DESC;
```

**SRID 一致性原則**：

- ✅ **明確指定 SRID**：使用 ST_SetSRID 明確指定座標系統
- ✅ **統一座標系統**：確保所有幾何物件都使用相同的 SRID (4326)
- ✅ **檢查現有資料**：`SELECT ST_SRID(geom) FROM earthquakes LIMIT 1`

## 🔍 PostgreSQL 系統資料表

### 三大系統檢視表

1. **information_schema.tables** - 所有資料表目錄（SQL 標準）
2. **information_schema.columns** - 所有欄位目錄（SQL 標準）
3. **geometry_columns** - 地理空間欄位目錄（PostGIS 專用）

### 命名差異原因

- **SQL 標準**：`table_name`、`column_name`
- **PostGIS 傳統**：`f_table_name`、`f_geometry_column`（f = feature table）

### 使用場景

```sql
-- 查看所有資料表
SELECT table_name FROM information_schema.tables WHERE table_schema = 'public';

-- 查看資料表結構
SELECT column_name, data_type FROM information_schema.columns WHERE table_name = 'earthquakes';

-- 查看地理空間欄位
SELECT f_table_name, f_geometry_column, srid FROM geometry_columns;
```

### 系統表關係圖

```
information_schema.tables     ← SQL 標準，所有資料表
├── earthquakes
├── users
└── ...

information_schema.columns    ← SQL 標準，所有欄位
├── earthquakes.id
├── earthquakes.geom
└── ...

geometry_columns             ← PostGIS 專用，只有地理欄位
└── earthquakes.geom         (只記錄 geometry 欄位)
```

## 💻 實作記錄

### 建立的檔案

- `scripts/migrations/001_create_earthquakes_table.sql`
- `scripts/migrations/002_create_intensity_stations_table.sql`
- `scripts/migrations/003_fix_intensity_constraints.sql`
- `scripts/migrations/004_create_performance_indexes.sql`

### 資料表結構

```sql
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
    source VARCHAR(50) DEFAULT 'CWB',
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- intensity_stations 資料表
CREATE TABLE intensity_stations (
    id SERIAL PRIMARY KEY,
    earthquake_id INTEGER NOT NULL,
    station_name VARCHAR(100) NOT NULL,
    station_code VARCHAR(20),
    intensity INTEGER NOT NULL CHECK (intensity >= 0 AND intensity <= 7),
    latitude DECIMAL(10, 7) NOT NULL,
    longitude DECIMAL(10, 7) NOT NULL,
    geom GEOMETRY(POINT, 4326) NOT NULL,
    created_at TIMESTAMP DEFAULT NOW(),

    -- 外鍵約束
    CONSTRAINT fk_intensity_stations_earthquake
        FOREIGN KEY (earthquake_id)
        REFERENCES earthquakes(id)
        ON DELETE CASCADE
);
```

### 重要設計特點

- **外鍵約束**：確保 earthquake_id 必須對應存在的地震記錄
- **檢查約束**：震度值限制在 0-7 之間（台灣震度分級制度）
- **CASCADE 刪除**：刪除地震時自動刪除相關觀測站記錄
- **空間索引**：支援地理位置查詢
- **代理鍵設計**：使用整數 ID 關聯，提升查詢效能
- **防呆機制**：統一震度約束，防止無效資料進入
- **效能索引**：建立 10+ 個索引，查詢時間降至 0.0X ms
- **SRID 一致性**：所有空間查詢使用統一的座標系統 (4326)

### 執行方式

- [x] 使用 pgAdmin 4 執行 SQL
- [ ] 使用 WSL2 psql 執行 SQL

### 驗證命令

```sql
\dt                           -- 列出資料表
\d earthquakes               -- 查看資料表結構
SELECT PostGIS_Version();    -- 確認 PostGIS 版本

-- 系統資料表查詢
SELECT table_name FROM information_schema.tables WHERE table_schema = 'public';
SELECT column_name, data_type FROM information_schema.columns WHERE table_name = 'earthquakes';
SELECT f_table_name, f_geometry_column, srid, type FROM geometry_columns;

-- 外鍵約束檢查
SELECT
    tc.constraint_name,
    tc.table_name,
    kcu.column_name,
    ccu.table_name AS foreign_table_name
FROM information_schema.table_constraints AS tc
JOIN information_schema.key_column_usage AS kcu ON tc.constraint_name = kcu.constraint_name
JOIN information_schema.constraint_column_usage AS ccu ON ccu.constraint_name = tc.constraint_name
WHERE tc.constraint_type = 'FOREIGN KEY' AND tc.table_name = 'intensity_stations';

-- 效能分析命令
EXPLAIN ANALYZE
SELECT earthquake_id, magnitude, location,
    ST_Distance(geom, ST_SetSRID(ST_Point(121.5654, 25.0330), 4326)) / 1000 as distance_km
FROM earthquakes
WHERE ST_DWithin(geom, ST_SetSRID(ST_Point(121.5654, 25.0330), 4326), 50000)
ORDER BY ST_Distance(geom, ST_SetSRID(ST_Point(121.5654, 25.0330), 4326));
```

## 🤔 我的疑問與解答

### Q1: 為什麼需要 geom 欄位？

**已解答** ✅ - PostGIS 空間套件的專用資料型別，提供強大的地理計算功能

### Q2: geom 是空間索引套件的概念？

**已解答** ✅ - 正確！就像 VARCHAR 給文字用，GEOMETRY 給地理空間用

### Q3: information_schema 和 geometry_columns 的差異？

**已解答** ✅ - information_schema 是 SQL 標準系統表，geometry_columns 是 PostGIS 專用表，命名慣例不同

### Q4: Foreign Key Constraint 名稱可以任意命名嗎？

**已解答** ✅ - 可以任意命名，只是識別標籤，主要用於資料庫管理和錯誤訊息，不影響約束功能

### Q5: 為什麼不需要獨立的觀測站主檔？

**已解答** ✅ - 符合業務需求（地震視覺化非觀測站管理）、符合資料來源格式、簡化架構、提升效能

### Q6: 為什麼外鍵關聯 id 而不是 earthquake_id？

**已解答** ✅ - 代理鍵比自然鍵效能更好：整數比較快 3-5 倍、儲存空間小、索引效率高、不受業務變更影響

### Q7: 003 檔案的防呆機制是什麼？

**已解答** ✅ - 統一震度約束，防止前端或爬蟲傳入無效震度（>7），確保資料完整性和業務邏輯一致

### Q8: 索引如何提升查詢效能？

**已解答** ✅ - 索引將查詢時間從秒級降至毫秒級（0.0X ms），避免全表掃描，特別是 PostGIS GIST 索引大幅提升空間查詢效能

### Q9: PostGIS 空間查詢的 SRID 錯誤如何解決？

**已解答** ✅ - 使用 ST_SetSRID 明確指定座標系統，確保所有幾何物件都使用相同的 SRID (4326)，避免座標系統不匹配錯誤

## 📋 下一步計劃

- [ ] 執行 SQL 建立資料表
- [ ] 驗證 PostGIS 功能
- [ ] 建立震度觀測站資料表
- [ ] 建立空間索引和效能索引
- [ ] 測試空間查詢功能

## 💡 重要提醒

- PostGIS 功能會在開發過程中逐步體驗
- 現階段重點：建立基礎，理解概念
- 系統資料表是資料庫管理的重要工具
- 實際威力會在後續 Task 中展現

## 🎯 Task 進度追蹤

### Task 1: 建立專案基礎架構 ✅ 已完成

- [x] Go 專案結構建立
- [x] Docker 開發環境設定
- [x] Gin HTTP 伺服器基礎
- [x] 環境變數管理

### Task 2.1: 建立 PostgreSQL 資料庫結構 ✅ 已完成

- [x] 撰寫 earthquakes 資料表 SQL
- [x] 建立震度觀測站資料表 SQL
- [x] 建立震度約束修正 SQL（防呆機制）
- [x] 建立效能索引 SQL（10+ 個索引）
- [x] 執行所有 SQL 遷移檔案
- [x] 驗證 PostGIS 空間查詢功能
- [x] 實作資料庫連線管理

---

_筆記更新於 Task 2.1 第五階段 - 2025/01/27_
