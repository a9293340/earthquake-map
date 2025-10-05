-- 震度觀測站資料表
-- 用於儲存每個地震在各觀測站的震度記錄

CREATE TABLE IF NOT EXISTS intensity_stations (
    -- 主鍵：自動遞增的唯一識別碼
    id SERIAL PRIMARY KEY,
    
    -- 外鍵：關聯到地震主表
    earthquake_id INTEGER NOT NULL,
    
    -- 觀測站資訊
    station_name VARCHAR(100) NOT NULL,
    station_code VARCHAR(20),
    
    -- 觀測到的震度（0-7級）
    intensity INTEGER NOT NULL CHECK (intensity >= 0 AND intensity <= 7),
    
    -- 觀測站位置：經緯度
    latitude DECIMAL(10, 7) NOT NULL,
    longitude DECIMAL(10, 7) NOT NULL,
    
    -- PostGIS 幾何欄位：觀測站地理位置
    geom GEOMETRY(POINT, 4326) NOT NULL,
    
    -- 記錄建立時間
    created_at TIMESTAMP DEFAULT NOW(),
    
    -- 建立外鍵約束
    CONSTRAINT fk_intensity_stations_earthquake 
        FOREIGN KEY (earthquake_id) 
        REFERENCES earthquakes(id) 
        ON DELETE CASCADE
);

-- 建立註解說明
COMMENT ON TABLE intensity_stations IS '地震震度觀測站記錄表';
COMMENT ON COLUMN intensity_stations.earthquake_id IS '關聯的地震事件ID';
COMMENT ON COLUMN intensity_stations.intensity IS '觀測站記錄的震度值（0-7級）';
COMMENT ON COLUMN intensity_stations.station_name IS '觀測站名稱';
COMMENT ON COLUMN intensity_stations.geom IS '觀測站位置的PostGIS幾何點';

-- 建立索引提升查詢效能
CREATE INDEX IF NOT EXISTS idx_intensity_stations_earthquake_id 
    ON intensity_stations(earthquake_id);

CREATE INDEX IF NOT EXISTS idx_intensity_stations_intensity 
    ON intensity_stations(intensity);

CREATE INDEX IF NOT EXISTS idx_intensity_stations_geom 
    ON intensity_stations USING GIST (geom);