package crawler

import (
	"time"
)

// === USGS API 回應結構定義 ===

// USGSAPIResponse USGS 地震 API 的完整回應結構
// 對應 https://earthquake.usgs.gov/fdsnws/event/1/query 的 GeoJSON 格式
type USGSAPIResponse struct {
	Type     string        `json:"type"`     // "FeatureCollection"
	Metadata USGSMetadata  `json:"metadata"` // API 元資料
	Features []USGSFeature `json:"features"` // 地震資料陣列
}

// USGSMetadata USGS API 回應的元資料
type USGSMetadata struct {
	Generated int64  `json:"generated"` // 產生時間戳記
	URL       string `json:"url"`       // API 請求 URL
	Title     string `json:"title"`     // 資料標題
	Status    int    `json:"status"`    // HTTP 狀態碼
	API       string `json:"api"`       // API 版本
	Count     int    `json:"count"`     // 資料筆數
	Limit     int    `json:"limit"`     // 限制筆數
	Offset    int    `json:"offset"`    // 偏移量
}

// USGSFeature 單筆地震資料的 GeoJSON Feature
type USGSFeature struct {
	Type       string         `json:"type"`       // "Feature"
	Properties USGSProperties `json:"properties"` // 地震屬性
	Geometry   USGSGeometry   `json:"geometry"`   // 地理資訊
	ID         string         `json:"id"`         // USGS 唯一識別碼
}

// USGSProperties 地震的詳細屬性
type USGSProperties struct {
	Magnitude     *float64 `json:"mag"`     // 地震規模 (可能為 null)
	Place         string   `json:"place"`   // 地震地點描述
	Time          int64    `json:"time"`    // 地震發生時間 (Unix 毫秒)
	Updated       int64    `json:"updated"` // 資料更新時間 (Unix 毫秒)
	URL           string   `json:"url"`     // USGS 詳細頁面
	Status        string   `json:"status"`  // 資料狀態 ("automatic", "reviewed")
	Type          string   `json:"type"`    // 事件類型 ("earthquake")
	MagnitudeType string   `json:"magType"` // 規模類型 ("ml", "mw", "mb")

	// 可選欄位
	Felt         *int    `json:"felt,omitempty"`    // 感受報告數量
	Alert        *string `json:"alert,omitempty"`   // 警報等級
	Tsunami      *int    `json:"tsunami,omitempty"` // 海嘯警報
	Significance *int    `json:"sig,omitempty"`     // 重要性分數
}

// USGSGeometry 地震的地理位置資訊
type USGSGeometry struct {
	Type        string    `json:"type"`        // "Point"
	Coordinates []float64 `json:"coordinates"` // [經度, 緯度, 深度]
}

// === 查詢參數結構定義 ===

// TaiwanEarthquakeQueryParams 台灣地震查詢參數
// 用於爬蟲服務的業務邏輯層
type TaiwanEarthquakeQueryParams struct {
	StartDate    time.Time `json:"start_date"`              // 查詢開始日期
	EndDate      time.Time `json:"end_date"`                // 查詢結束日期
	MinMagnitude float64   `json:"min_magnitude"`           // 最小規模
	MaxMagnitude float64   `json:"max_magnitude,omitempty"` // 最大規模
	MinDepth     float64   `json:"min_depth,omitempty"`     // 最小深度
	MaxDepth     float64   `json:"max_depth,omitempty"`     // 最大深度
	Limit        int       `json:"limit"`                   // 資料筆數限制
	Offset       int       `json:"offset,omitempty"`        // 資料偏移
}

// USGSQueryParams USGS API 的實際查詢參數
// 對應 USGS API 的 URL 參數格式
type USGSQueryParams struct {
	Format       string  `url:"format"`                 // "geojson"
	StartTime    string  `url:"starttime"`              // "2025-01-20"
	EndTime      string  `url:"endtime"`                // "2025-01-27"
	MinLatitude  float64 `url:"minlatitude"`            // 21.9 (台灣南界)
	MaxLatitude  float64 `url:"maxlatitude"`            // 25.3 (台灣北界)
	MinLongitude float64 `url:"minlongitude"`           // 119.3 (台灣西界)
	MaxLongitude float64 `url:"maxlongitude"`           // 122.0 (台灣東界)
	MinMagnitude float64 `url:"minmagnitude"`           // 最小規模
	MaxMagnitude float64 `url:"maxmagnitude,omitempty"` // 最大規模
	MinDepth     float64 `url:"mindepth,omitempty"`     // 最小深度
	MaxDepth     float64 `url:"maxdepth,omitempty"`     // 最大深度
	Limit        int     `url:"limit"`                  // 資料筆數限制
	Offset       int     `url:"offset,omitempty"`       // 資料偏移
}

// === 錯誤處理和分類結構 ===

// ProcessingErrorCategory 資料處理錯誤分類
// 對應你提到的錯誤分類策略
type ProcessingErrorCategory string

const (
	ErrorCategoryTimeFormat       ProcessingErrorCategory = "TIME_FORMAT"
	ErrorCategoryMissingCoords    ProcessingErrorCategory = "MISSING_COORDINATES"
	ErrorCategoryInvalidMagnitude ProcessingErrorCategory = "INVALID_MAGNITUDE"
	ErrorCategoryMissingRequired  ProcessingErrorCategory = "MISSING_REQUIRED_FIELD"
	ErrorCategoryGeometryFormat   ProcessingErrorCategory = "GEOMETRY_FORMAT"
	ErrorCategoryDataValidation   ProcessingErrorCategory = "DATA_VALIDATION"
)

// ProcessingError 資料處理錯誤記錄
type ProcessingError struct {
	Category  ProcessingErrorCategory `json:"category"`             // 錯誤分類
	RawData   interface{}             `json:"raw_data"`             // 原始資料
	ErrorMsg  string                  `json:"error_message"`        // 錯誤訊息
	Timestamp time.Time               `json:"timestamp"`            // 錯誤發生時間
	SourceAPI string                  `json:"source_api"`           // 資料來源 API
	FieldName string                  `json:"field_name,omitempty"` // 問題欄位名稱
}

// CrawlProcessingResult 爬蟲處理結果
// 實作你提到的「錯誤分類集中，正確資料歸檔」策略
type CrawlProcessingResult struct {
	SuccessCount   int                             `json:"success_count"`   // 成功處理筆數
	ValidEventList []ValidEarthquakeEvent          `json:"valid_events"`    // 有效地震事件
	ErrorList      []ProcessingError               `json:"errors"`          // 錯誤列表
	ErrorStats     map[ProcessingErrorCategory]int `json:"error_stats"`     // 錯誤統計
	ProcessingTime time.Duration                   `json:"processing_time"` // 處理耗時
	SourceInfo     CrawlSourceInfo                 `json:"source_info"`     // 來源資訊
}

// ValidEarthquakeEvent 驗證通過的地震事件
// 準備轉換為 Domain Model 的中間格式
type ValidEarthquakeEvent struct {
	USGSEventID   string    `json:"usgs_event_id"`    // USGS 事件 ID
	DateTime      time.Time `json:"datetime"`         // 地震發生時間
	Latitude      float64   `json:"latitude"`         // 緯度
	Longitude     float64   `json:"longitude"`        // 經度
	Depth         float64   `json:"depth"`            // 深度 (公里)
	Magnitude     float64   `json:"magnitude"`        // 規模
	Location      string    `json:"location"`         // 地點描述
	MagnitudeType string    `json:"magnitude_type"`   // 規模類型
	Status        string    `json:"status"`           // 資料狀態
	Source        string    `json:"source"`           // 固定為 "USGS"
	IsOutOfBounds bool      `json:"is_out_of_bounds"` // 是否超出範圍
}

// CrawlSourceInfo 爬蟲來源資訊
type CrawlSourceInfo struct {
	API          string        `json:"api"`           // "USGS"
	QueryURL     string        `json:"query_url"`     // 實際查詢的 URL
	QueryTime    time.Time     `json:"query_time"`    // 查詢時間
	ResponseTime time.Duration `json:"response_time"` // API 回應時間
	TotalRecords int           `json:"total_records"` // API 回傳總筆數
}

// CrawlResult 爬蟲結果
type CrawlResult struct {
	Data       []byte
	StatusCode int
	Error      error
}
