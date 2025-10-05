package repository

import (
	"context"
	"time"

	"earthquake-visualization/internal/models"
)

// EarthquakeRepository 定義地震資料存取的抽象介面
// 這個介面將被 PostgreSQL 和 InMemory 實作
type EarthquakeRepository interface {
	// === 基本 CRUD 操作 ===

	// Create 建立新的地震記錄
	Create(ctx context.Context, earthquake *models.Earthquake) error

	// FindByID 根據 ID 查找地震記錄
	FindByID(ctx context.Context, id int) (*models.Earthquake, error)

	// Update 更新地震記錄
	Update(ctx context.Context, earthquake *models.Earthquake) error

	// Delete 刪除地震記錄
	Delete(ctx context.Context, id int) error

	// === 查詢操作 ===

	// FindAll 根據選項查找地震記錄列表
	FindAll(ctx context.Context, options models.FindOptions) ([]models.Earthquake, error)

	// FindNearby 查找附近的地震記錄
	FindNearby(ctx context.Context, options models.NearbyOptions) ([]models.Earthquake, error)

	// FindByDateRange 根據時間範圍查找地震記錄
	FindByDateRange(ctx context.Context, startDate, endDate time.Time) ([]models.Earthquake, error)

	// Count 計算符合條件的地震記錄數量
	Count(ctx context.Context, options models.FindOptions) (int, error)

	// === 統計操作 ===

	// GetStatsByDateRange 獲取指定時間範圍內的地震統計資料
	GetStatsByDateRange(ctx context.Context, startDate, endDate time.Time) (*models.EarthquakeStats, error)

	// === 批次操作 ===

	// BatchCreate 批次建立地震記錄
	// @description 高效批次插入多筆地震記錄，使用單一 SQL 語句和事務處理
	// @param ctx 請求上下文，用於取消和超時控制
	// @param earthquakes 待插入的地震記錄列表
	// @returns 成功插入的地震記錄列表（包含生成的 ID）
	// @returns error 批次操作失敗時的錯誤
	BatchCreate(ctx context.Context, earthquakes []models.Earthquake) ([]models.Earthquake, error)
}
