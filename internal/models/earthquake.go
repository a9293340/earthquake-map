package models

import (
	"time"
)

// Earthquake 代表地震資料的核心模型
// 對應資料庫中的 earthquakes 資料表
type Earthquake struct {
	// 主鍵 ID，對應資料庫的 id 欄位
	ID int `json:"id" db:"id"`

	// 地震唯一識別碼，對應資料庫的 earthquake_id 欄位
	EarthquakeID string `json:"earthquake_id" db:"earthquake_id"`

	// 地震發生時間，對應資料庫的 datetime 欄位
	DateTime time.Time `json:"datetime" db:"datetime"`

	// 你來完成其他欄位...
	// 提示：需要包含 latitude, longitude, depth, magnitude, location, intensity_max, source, created_at, updated_at
	// 注意：intensity_max 可能為 NULL，所以要使用指標型別
	Latitude     float64   `json:"latitude" db:"latitude"`
	Longitude    float64   `json:"longitude" db:"longitude"`
	Depth        float64   `json:"depth" db:"depth"`
	Magnitude    float64   `json:"magnitude" db:"magnitude"`
	Location     string    `json:"location" db:"location"`
	IntensityMax *int      `json:"intensity_max" db:"intensity_max"`
	Source       string    `json:"source" db:"source"`
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
	UpdatedAt    time.Time `json:"updated_at" db:"updated_at"`
}

// FindOptions 用於地震資料查詢的選項
type FindOptions struct {
	// 分頁參數
	Limit  int `json:"limit"`
	Offset int `json:"offset"`

	// 排序參數
	SortBy    string `json:"sort_by"`    // "datetime", "magnitude", "depth"
	SortOrder string `json:"sort_order"` // "asc", "desc"

	// 篩選條件
	MinMagnitude *float64   `json:"min_magnitude,omitempty"`
	MaxMagnitude *float64   `json:"max_magnitude,omitempty"`
	StartDate    *time.Time `json:"start_date,omitempty"`
	EndDate      *time.Time `json:"end_date,omitempty"`
}

// NearbyOptions 用於附近地震查詢
type NearbyOptions struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	RadiusKM  float64 `json:"radius_km"`
	Limit     int     `json:"limit"`
}

// EarthquakeStats 地震統計資料
type EarthquakeStats struct {
	TotalCount       int     `json:"total_count"`
	AverageMagnitude float64 `json:"average_magnitude"`
	MaxMagnitude     float64 `json:"max_magnitude"`
	MinMagnitude     float64 `json:"min_magnitude"`
	AverageDepth     float64 `json:"average_depth"`
}

// EarthquakeListResponse API 回應格式
type EarthquakeListResponse struct {
	Data       []Earthquake `json:"data"`
	TotalCount int          `json:"total_count"`
	Page       int          `json:"page"`
	PageSize   int          `json:"page_size"`
}
