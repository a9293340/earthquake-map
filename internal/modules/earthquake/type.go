package earthquake

import (
	"time"

	"earthquake-visualization/internal/models"
)

// === 業務資料結構定義 ===

// CreateEarthquakeData 建立地震的業務資料
// 注意：不包含 ID、CreatedAt 等技術欄位
type CreateEarthquakeData struct {
	EarthquakeID string    `json:"earthquake_id" validate:"required"`
	DateTime     time.Time `json:"datetime" validate:"required"`
	Latitude     float64   `json:"latitude" validate:"required,min=-90,max=90"`
	Longitude    float64   `json:"longitude" validate:"required,min=-180,max=180"`
	Depth        float64   `json:"depth" validate:"required,min=0"`
	Magnitude    float64   `json:"magnitude" validate:"required,min=0,max=10"`
	Location     string    `json:"location" validate:"required"`
	IntensityMax *int      `json:"intensity_max,omitempty" validate:"omitempty,min=0,max=7"`
	Source       string    `json:"source" validate:"required"`
}

// UpdateEarthquakeData 更新地震的業務資料
type UpdateEarthquakeData struct {
	DateTime     *time.Time `json:"datetime,omitempty"`
	Latitude     *float64   `json:"latitude,omitempty" validate:"omitempty,min=-90,max=90"`
	Longitude    *float64   `json:"longitude,omitempty" validate:"omitempty,min=-180,max=180"`
	Depth        *float64   `json:"depth,omitempty" validate:"omitempty,min=0"`
	Magnitude    *float64   `json:"magnitude,omitempty" validate:"omitempty,min=0,max=10"`
	Location     *string    `json:"location,omitempty"`
	IntensityMax *int       `json:"intensity_max,omitempty" validate:"omitempty,min=0,max=7"`
	Source       *string    `json:"source,omitempty"`
}

// EarthquakeDetail 地震詳細資訊（含計算欄位）
// 這是 Service 層的業務模型，比 Repository 的 models.Earthquake 更豐富
type EarthquakeDetail struct {
	*models.Earthquake          // 嵌入基礎模型
	DangerLevel        string   `json:"danger_level"`                  // 危險等級：safe, warning, dangerous
	DistanceFromUser   *float64 `json:"distance_from_user,omitempty"`  // 與使用者的距離（公里）
	EstimatedIntensity *int     `json:"estimated_intensity,omitempty"` // 預估震度
}

// DangerousEarthquakeOptions 危險地震查詢選項
type DangerousEarthquakeOptions struct {
	MinMagnitude float64    `json:"min_magnitude"`
	MaxDepth     float64    `json:"max_depth"`
	TimeRange    *TimeRange `json:"time_range,omitempty"`
	Region       *Region    `json:"region,omitempty"`
	Limit        int        `json:"limit"`
}

// NearbyEarthquakeOptions 附近地震查詢選項
type NearbyEarthquakeOptions struct {
	UserLatitude  float64 `json:"user_latitude" validate:"required,min=-90,max=90"`
	UserLongitude float64 `json:"user_longitude" validate:"required,min=-180,max=180"`
	RadiusKM      float64 `json:"radius_km" validate:"required,min=1,max=1000"`
	Limit         int     `json:"limit" validate:"min=1,max=100"`
	IncludeStats  bool    `json:"include_stats"`
}

// NearbyEarthquakeResponse 附近地震回應
type NearbyEarthquakeResponse struct {
	Earthquakes    []EarthquakeDetail `json:"earthquakes"`
	TotalCount     int                `json:"total_count"`
	DangerousCount int                `json:"dangerous_count"`
	Statistics     *NearbyStatistics  `json:"statistics,omitempty"`
}

// SearchCriteria 地震搜尋條件
type SearchCriteria struct {
	models.FindOptions          // 嵌入基礎查詢選項
	DangerLevelFilter  []string `json:"danger_level_filter,omitempty"`
	LocationKeyword    string   `json:"location_keyword,omitempty"`
}

// EarthquakeSearchResponse 地震搜尋回應
type EarthquakeSearchResponse struct {
	Earthquakes []EarthquakeDetail `json:"earthquakes"`
	TotalCount  int                `json:"total_count"`
	Page        int                `json:"page"`
	PageSize    int                `json:"page_size"`
	Facets      *SearchFacets      `json:"facets,omitempty"`
}

// === 輔助資料結構 ===

// TimeRange 時間範圍
type TimeRange struct {
	StartDate time.Time `json:"start_date"`
	EndDate   time.Time `json:"end_date"`
}

// Region 地理區域
type Region struct {
	Name      string  `json:"name"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	RadiusKM  float64 `json:"radius_km"`
}

// TimePeriod 時間週期
type TimePeriod struct {
	StartDate time.Time `json:"start_date"`
	EndDate   time.Time `json:"end_date"`
	Interval  string    `json:"interval"` // daily, weekly, monthly
}

// TrendAnalysis 趨勢分析結果
type TrendAnalysis struct {
	Period           TimePeriod       `json:"period"`
	TotalEarthquakes int              `json:"total_earthquakes"`
	AverageMagnitude float64          `json:"average_magnitude"`
	TrendDirection   string           `json:"trend_direction"` // increasing, decreasing, stable
	DataPoints       []TrendDataPoint `json:"data_points"`
	Insights         []string         `json:"insights"`
}

// TrendDataPoint 趨勢資料點
type TrendDataPoint struct {
	Date             time.Time `json:"date"`
	EarthquakeCount  int       `json:"earthquake_count"`
	AverageMagnitude float64   `json:"average_magnitude"`
	MaxMagnitude     float64   `json:"max_magnitude"`
}

// StatisticsOptions 統計選項
type StatisticsOptions struct {
	TimeRange      TimeRange `json:"time_range"`
	Region         *Region   `json:"region,omitempty"`
	GroupBy        string    `json:"group_by"` // magnitude, depth, location
	IncludeDetails bool      `json:"include_details"`
}

// EarthquakeStatistics 地震統計資料
type EarthquakeStatistics struct {
	*models.EarthquakeStats                  // 嵌入基礎統計
	DangerousCount          int              `json:"dangerous_count"`
	SafeCount               int              `json:"safe_count"`
	MagnitudeDistribution   []MagnitudeRange `json:"magnitude_distribution"`
	DepthDistribution       []DepthRange     `json:"depth_distribution"`
	LocationDistribution    []LocationStats  `json:"location_distribution"`
}

// NearbyStatistics 附近地震統計
type NearbyStatistics struct {
	AverageDistance  float64 `json:"average_distance"`
	ClosestDistance  float64 `json:"closest_distance"`
	FarthestDistance float64 `json:"farthest_distance"`
	AverageMagnitude float64 `json:"average_magnitude"`
	MaxMagnitude     float64 `json:"max_magnitude"`
}

// SearchFacets 搜尋面向統計
type SearchFacets struct {
	MagnitudeRanges []FacetCount `json:"magnitude_ranges"`
	DangerLevels    []FacetCount `json:"danger_levels"`
	Locations       []FacetCount `json:"locations"`
}

// MagnitudeRange 規模範圍統計
type MagnitudeRange struct {
	Range string `json:"range"` // "0-2", "2-4", "4-6", "6+"
	Count int    `json:"count"`
}

// DepthRange 深度範圍統計
type DepthRange struct {
	Range string `json:"range"` // "0-10", "10-50", "50-100", "100+"
	Count int    `json:"count"`
}

// LocationStats 地點統計
type LocationStats struct {
	Location string `json:"location"`
	Count    int    `json:"count"`
}

// FacetCount 面向計數
type FacetCount struct {
	Value string `json:"value"`
	Count int    `json:"count"`
}

// === 批次操作相關結構 ===

// BatchCreateResult 批次建立地震記錄的結果
type BatchCreateResult struct {
	SuccessCount   int                    `json:"success_count"`   // 成功建立的數量
	FailureCount   int                    `json:"failure_count"`   // 失敗的數量
	CreatedList    []models.Earthquake    `json:"created_list"`    // 成功建立的記錄
	ErrorList      []BatchError           `json:"error_list"`      // 失敗的記錄和錯誤
	ProcessingTime time.Duration          `json:"processing_time"` // 處理時間
	Summary        BatchProcessingSummary `json:"summary"`         // 處理摘要
}

// BatchError 批次操作中的錯誤資訊
type BatchError struct {
	Index        int                  `json:"index"`         // 原始資料索引
	ErrorType    string               `json:"error_type"`    // 錯誤類型
	ErrorMessage string               `json:"error_message"` // 錯誤訊息
	ErrorCode    string               `json:"error_code"`    // 錯誤代碼
	OriginalData CreateEarthquakeData `json:"original_data"` // 原始資料
	Timestamp    time.Time            `json:"timestamp"`     // 錯誤發生時間
}

// BatchProcessingSummary 批次處理摘要
type BatchProcessingSummary struct {
	TotalRecords     int `json:"total_records"`     // 總記錄數
	DuplicateCount   int `json:"duplicate_count"`   // 重複資料數量
	ValidationErrors int `json:"validation_errors"` // 驗證錯誤數量
	DatabaseErrors   int `json:"database_errors"`   // 資料庫錯誤數量
	UnknownErrors    int `json:"unknown_errors"`    // 未知錯誤數量
}
