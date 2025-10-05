package earthquake

import (
	"context"

	"earthquake-visualization/internal/models"
	"earthquake-visualization/internal/repository"
)

// EarthquakeService 定義地震業務邏輯的介面
// 與 TypeScript 不同，Go 的介面通常較小且專注
type EarthquakeService interface {
	// === 基本業務操作 ===

	// CreateEarthquakeAlert 建立地震記錄並處理警報邏輯
	CreateEarthquakeAlert(ctx context.Context, data CreateEarthquakeData) (*models.Earthquake, error)

	// GetEarthquakeById 根據 ID 獲取地震詳細資訊
	GetEarthquakeById(ctx context.Context, id int) (*EarthquakeDetail, error)

	// UpdateEarthquake 更新地震資訊
	UpdateEarthquake(ctx context.Context, id int, data UpdateEarthquakeData) (*models.Earthquake, error)

	// DeleteEarthquake 刪除地震記錄
	DeleteEarthquake(ctx context.Context, id int) error

	// === 業務查詢操作 ===

	// GetDangerousEarthquakes 獲取危險等級的地震
	GetDangerousEarthquakes(ctx context.Context, options DangerousEarthquakeOptions) ([]EarthquakeDetail, error)

	// GetNearbyEarthquakes 獲取附近的地震（含業務邏輯處理）
	GetNearbyEarthquakes(ctx context.Context, options NearbyEarthquakeOptions) (*NearbyEarthquakeResponse, error)

	// SearchEarthquakes 根據條件搜尋地震
	SearchEarthquakes(ctx context.Context, criteria SearchCriteria) (*EarthquakeSearchResponse, error)

	// === 業務統計操作 ===

	// AnalyzeSeismicTrends 分析地震趨勢
	AnalyzeSeismicTrends(ctx context.Context, region Region, period TimePeriod) (*TrendAnalysis, error)

	// GetEarthquakeStatistics 獲取地震統計資料
	GetEarthquakeStatistics(ctx context.Context, options StatisticsOptions) (*EarthquakeStatistics, error)

	// === 批次操作 ===

	// BatchCreateEarthquakes 批次建立地震記錄
	// @description 高效批次處理多筆地震資料，支援部分成功策略和詳細錯誤報告
	// @param ctx 請求上下文，用於取消和超時控制
	// @param earthquakeList 待建立的地震資料列表
	// @returns 批次處理結果，包含成功/失敗統計和詳細錯誤資訊
	// @returns error 系統級錯誤（如資料庫連線失敗）
	BatchCreateEarthquakes(ctx context.Context, earthquakeList []CreateEarthquakeData) (*BatchCreateResult, error)
}

// earthquakeServiceImpl 實作 EarthquakeService 介面
// 注意：結構體名稱使用小寫，表示 package 內部使用
type earthquakeServiceImpl struct {
	repo repository.EarthquakeRepository
}

// NewEarthquakeService 建立新的地震服務實例
// 這是標準的 Go 建構函數模式，函數名以 New 開頭
// 回傳介面類型而非具體實作，符合依賴反轉原則
func NewEarthquakeService(repo repository.EarthquakeRepository) EarthquakeService {
	return &earthquakeServiceImpl{
		repo: repo,
	}
}
