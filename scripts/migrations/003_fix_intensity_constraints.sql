-- 修正震度約束問題
-- 確保 earthquakes.intensity_max 也遵循台灣震度分級制度

-- 為 earthquakes 表的 intensity_max 欄位加入檢查約束
ALTER TABLE earthquakes 
ADD CONSTRAINT chk_earthquakes_intensity_max 
CHECK (intensity_max IS NULL OR (intensity_max >= 0 AND intensity_max <= 7));

-- 建立註解說明台灣震度分級
COMMENT ON CONSTRAINT chk_earthquakes_intensity_max ON earthquakes IS 
'台灣震度分級：0-7級，其中5級分為5弱/5強，6級分為6弱/6強';

COMMENT ON COLUMN earthquakes.intensity_max IS 
'地震的最大震度（0-7級），對應台灣中央氣象署震度分級制度';

COMMENT ON COLUMN intensity_stations.intensity IS 
'觀測站記錄的震度（0-7級），對應台灣中央氣象署震度分級制度';

-- 驗證現有資料是否符合新約束（目前應該沒有資料）
SELECT COUNT(*) as invalid_intensity_count
FROM earthquakes 
WHERE intensity_max IS NOT NULL AND (intensity_max < 0 OR intensity_max > 7);
