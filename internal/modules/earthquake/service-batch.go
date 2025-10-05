package earthquake

import (
	"context"
	"strings"
	"time"

	"earthquake-visualization/internal/models"
)

// BatchCreateEarthquakes 批次建立地震記錄
// @description 實作高效批次處理，支援 UPSERT 策略和詳細錯誤分類
func (s *earthquakeServiceImpl) BatchCreateEarthquakes(ctx context.Context, earthquakeList []CreateEarthquakeData) (*BatchCreateResult, error) {
	startTime := time.Now()

	// 步驟 1: 轉換資料
	earthquakes := s.convertToModels(earthquakeList)

	// 步驟 2: 嘗試批次插入
	createdEarthquakes, err := s.repo.BatchCreate(ctx, earthquakes)
	if err == nil {
		// 批次成功：組裝成功結果
		return &BatchCreateResult{
			SuccessCount:   len(createdEarthquakes),
			FailureCount:   0,
			CreatedList:    createdEarthquakes,
			ErrorList:      []BatchError{},
			ProcessingTime: time.Since(startTime),
			Summary: BatchProcessingSummary{
				TotalRecords: len(earthquakeList),
			},
		}, nil
	}

	// 步驟 3: 批次失敗，降級到逐筆處理
	return s.fallbackToIndividualCreate(ctx, earthquakeList, startTime)
}

func (s *earthquakeServiceImpl) fallbackToIndividualCreate(ctx context.Context, earthquakeList []CreateEarthquakeData, startTime time.Time) (*BatchCreateResult, error) {
	result := &BatchCreateResult{
		CreatedList: make([]models.Earthquake, 0),
		ErrorList:   make([]BatchError, 0),
		Summary: BatchProcessingSummary{
			TotalRecords: len(earthquakeList),
		},
	}

	// 逐筆處理，詳細記錄
	for i, earthquakeData := range earthquakeList {
		earthquake, err := s.CreateEarthquakeAlert(ctx, earthquakeData)
		if err != nil {
			// 記錄失敗
			errorType, errorCode := s.classifyBatchError(err)
			result.ErrorList = append(result.ErrorList, BatchError{
				Index:        i,
				ErrorType:    errorType,
				ErrorCode:    errorCode,
				ErrorMessage: err.Error(),
				OriginalData: earthquakeData,
				Timestamp:    time.Now(),
			})
			result.FailureCount++
			s.updateBatchSummary(&result.Summary, errorType)
		} else {
			// 記錄成功
			result.CreatedList = append(result.CreatedList, *earthquake)
			result.SuccessCount++
		}
	}

	result.ProcessingTime = time.Since(startTime)
	return result, nil
}

// classifyBatchError 分類批次處理錯誤
// @description 根據錯誤訊息和類型判斷錯誤分類
// @param err 原始錯誤
// @returns 錯誤類型和錯誤代碼
func (s *earthquakeServiceImpl) classifyBatchError(err error) (errorType, errorCode string) {
	// TODO: 你來實作錯誤分類邏輯
	//
	// 分類規則：
	// 1. 檢查錯誤訊息關鍵字
	// 2. 檢查錯誤類型
	// 3. 回傳對應的分類
	//
	// 錯誤類型定義：
	// - "VALIDATION_ERROR": 資料驗證失敗
	// - "DUPLICATE_ERROR": 重複資料
	// - "DATABASE_ERROR": 資料庫操作失敗
	// - "UNKNOWN_ERROR": 未知錯誤
	//
	// 錯誤代碼範例：
	// - "INVALID_MAGNITUDE": 規模超出範圍
	// - "DUPLICATE_EARTHQUAKE_ID": 地震 ID 重複
	// - "DB_CONNECTION_FAILED": 資料庫連線失敗

	errorMessage := err.Error()

	// 檢查重複錯誤
	if strings.Contains(errorMessage, "duplicate") ||
		strings.Contains(errorMessage, "UNIQUE constraint") ||
		strings.Contains(errorMessage, "already exists") {
		return "DUPLICATE_ERROR", "DUPLICATE_EARTHQUAKE_ID"
	}

	// 檢查驗證錯誤
	if strings.Contains(errorMessage, "validation") ||
		strings.Contains(errorMessage, "invalid") ||
		strings.Contains(errorMessage, "out of range") {
		return "VALIDATION_ERROR", "INVALID_DATA"
	}

	// 檢查資料庫錯誤
	if strings.Contains(errorMessage, "database") ||
		strings.Contains(errorMessage, "connection") ||
		strings.Contains(errorMessage, "timeout") {
		return "DATABASE_ERROR", "DB_OPERATION_FAILED"
	}

	// 預設為未知錯誤
	return "UNKNOWN_ERROR", "UNCLASSIFIED"
}

// updateBatchSummary 更新批次處理摘要統計
// @description 根據錯誤類型更新對應的統計計數
// @param summary 批次處理摘要（指標，會被修改）
// @param errorType 錯誤類型
func (s *earthquakeServiceImpl) updateBatchSummary(summary *BatchProcessingSummary, errorType string) {
	// TODO: 你來實作統計更新邏輯
	//
	// 根據 errorType 更新對應的計數器：
	// - "DUPLICATE_ERROR" → summary.DuplicateCount++
	// - "VALIDATION_ERROR" → summary.ValidationErrors++
	// - "DATABASE_ERROR" → summary.DatabaseErrors++
	// - "UNKNOWN_ERROR" → summary.UnknownErrors++

	switch errorType {
	case "DUPLICATE_ERROR":
		summary.DuplicateCount++
	case "VALIDATION_ERROR":
		summary.ValidationErrors++
	case "DATABASE_ERROR":
		summary.DatabaseErrors++
	case "UNKNOWN_ERROR":
		summary.UnknownErrors++
	}
}

// convertToModels 將業務層資料轉換為資料庫模型
// @description 批次轉換 CreateEarthquakeData 為 models.Earthquake
// @param earthquakeList 業務層地震資料列表
// @returns 資料庫模型列表
func (s *earthquakeServiceImpl) convertToModels(earthquakeList []CreateEarthquakeData) []models.Earthquake {
	earthquakes := make([]models.Earthquake, 0, len(earthquakeList))

	for _, earthquakeData := range earthquakeList {
		earthquake := models.Earthquake{
			EarthquakeID: earthquakeData.EarthquakeID,
			DateTime:     earthquakeData.DateTime,
			Latitude:     earthquakeData.Latitude,
			Longitude:    earthquakeData.Longitude,
			Depth:        earthquakeData.Depth,
			Magnitude:    earthquakeData.Magnitude,
			Location:     earthquakeData.Location,
			IntensityMax: earthquakeData.IntensityMax,
			Source:       earthquakeData.Source,
			// ID, CreatedAt, UpdatedAt 會由資料庫自動生成
		}
		earthquakes = append(earthquakes, earthquake)
	}

	return earthquakes
}
