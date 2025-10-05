-- 地震資料主表
-- 用於儲存每個地震事件的基本資訊

CREATE TABLE IF NOT EXISTS earthquakes (
    -- 主鍵：自動遞增的唯一識別碼
    id SERIAL PRIMARY KEY,
    
    -- 地震事件ID：來自氣象署的唯一識別碼
    earthquake_id VARCHAR(50) UNIQUE NOT NULL,
    
    -- 地震發生時間（含時區資訊）
    datetime TIMESTAMP WITH TIME ZONE NOT NULL,
    
    -- 地震位置：經緯度（小數點後7位精度）
    latitude DECIMAL(10, 7) NOT NULL,
    longitude DECIMAL(10, 7) NOT NULL,
    
    -- 震源深度（公里，小數點後2位）
    depth DECIMAL(6, 2) NOT NULL,
    
    -- 地震規模（小數點後1位）
    magnitude DECIMAL(3, 1) NOT NULL,
    
    -- 地震位置描述（如：花蓮縣近海）
    location VARCHAR(200),
    
    -- 最大震度（整數，0-7級）
    intensity_max INTEGER,
    
    -- PostGIS 幾何欄位：儲存地理位置
    geom GEOMETRY(POINT, 4326) NOT NULL,
    
    -- 資料來源（預設為中央氣象署）
    source VARCHAR(50) DEFAULT 'CWB',
    
    -- 記錄建立和更新時間
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- 建立註解說明每個欄位的用途
COMMENT ON TABLE earthquakes IS '地震事件主表';
COMMENT ON COLUMN earthquakes.earthquake_id IS '氣象署地震事件唯一識別碼';
COMMENT ON COLUMN earthquakes.datetime IS '地震發生時間（UTC+8）';
COMMENT ON COLUMN earthquakes.geom IS 'PostGIS幾何點，座標系統為WGS84 (SRID 4326)';