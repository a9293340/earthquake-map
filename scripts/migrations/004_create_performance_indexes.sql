-- 效能索引建立
-- 針對常用查詢模式建立索引，提升查詢效能

-- ==================== earthquakes 資料表索引 ====================

-- 1. 時間範圍查詢索引（最常用）
CREATE INDEX IF NOT EXISTS idx_earthquakes_datetime 
    ON earthquakes(datetime DESC);
COMMENT ON INDEX idx_earthquakes_datetime IS '地震時間索引，支援時間範圍查詢和排序';

-- 2. 規模查詢索引
CREATE INDEX IF NOT EXISTS idx_earthquakes_magnitude 
    ON earthquakes(magnitude DESC);
COMMENT ON INDEX idx_earthquakes_magnitude IS '地震規模索引，支援規模篩選和排序';

-- 3. 深度查詢索引
CREATE INDEX IF NOT EXISTS idx_earthquakes_depth 
    ON earthquakes(depth);
COMMENT ON INDEX idx_earthquakes_depth IS '震源深度索引，支援深度範圍查詢';

-- 4. 最大震度查詢索引
CREATE INDEX IF NOT EXISTS idx_earthquakes_intensity_max 
    ON earthquakes(intensity_max DESC) 
    WHERE intensity_max IS NOT NULL;
COMMENT ON INDEX idx_earthquakes_intensity_max IS '最大震度索引，支援震度篩選（部分索引，排除 NULL）';

-- 5. 複合索引：時間 + 規模（常見組合查詢）
CREATE INDEX IF NOT EXISTS idx_earthquakes_datetime_magnitude 
    ON earthquakes(datetime DESC, magnitude DESC);
COMMENT ON INDEX idx_earthquakes_datetime_magnitude IS '時間規模複合索引，支援時間範圍內的規模查詢';

-- 6. 地理空間索引（PostGIS GIST 索引）
CREATE INDEX IF NOT EXISTS idx_earthquakes_geom 
    ON earthquakes USING GIST (geom);
COMMENT ON INDEX idx_earthquakes_geom IS 'PostGIS 空間索引，支援地理範圍查詢和距離計算';

-- ==================== intensity_stations 資料表索引 ====================

-- 7. 外鍵索引（已在 002 中建立，這裡確保存在）
CREATE INDEX IF NOT EXISTS idx_intensity_stations_earthquake_id 
    ON intensity_stations(earthquake_id);

-- 8. 震度查詢索引
CREATE INDEX IF NOT EXISTS idx_intensity_stations_intensity 
    ON intensity_stations(intensity DESC);
COMMENT ON INDEX idx_intensity_stations_intensity IS '觀測站震度索引，支援震度篩選和排序';

-- 9. 觀測站地理空間索引
CREATE INDEX IF NOT EXISTS idx_intensity_stations_geom 
    ON intensity_stations USING GIST (geom);
COMMENT ON INDEX idx_intensity_stations_geom IS '觀測站位置空間索引，支援地理範圍查詢';

-- 10. 複合索引：地震 + 震度（常見組合查詢）
CREATE INDEX IF NOT EXISTS idx_intensity_stations_earthquake_intensity 
    ON intensity_stations(earthquake_id, intensity DESC);
COMMENT ON INDEX idx_intensity_stations_earthquake_intensity IS '地震震度複合索引，支援特定地震的震度查詢';

-- ==================== 查詢效能分析 ====================

-- 顯示所有建立的索引
SELECT 
    schemaname,
    tablename,
    indexname,
    indexdef
FROM pg_indexes 
WHERE schemaname = 'public' 
    AND (tablename = 'earthquakes' OR tablename = 'intensity_stations')
ORDER BY tablename, indexname;