package crawler

import (
	"fmt"
	"time"

	"earthquake-visualization/internal/modules/earthquake"
)

// 浮點數比較容差
const FloatTolerance = 1e-9

// 預設震度範圍配置（基於加州地震特性）
var defaultIntensityRanges = []IntensityRange{
	{0.0, 2.0, 1, "微震"},
	{2.0, 3.0, 2, "輕震"},
	{3.0, 4.0, 3, "弱震"},
	{4.0, 5.0, 4, "中震"},
	{5.0, 6.0, 5, "強震"},
	{6.0, 7.0, 6, "烈震"},
	{7.0, 10.0, 7, "劇震"},
}

// EarthquakeMapper 負責將爬蟲資料轉換為業務層資料
// 實現關注點分離：爬蟲層 → 業務層的資料轉換
type EarthquakeMapper struct {
	intensityEstimator *IntensityEstimator
}

// NewEarthquakeMapper 建立新的資料映射器
func NewEarthquakeMapper(estimator *IntensityEstimator) *EarthquakeMapper {
	return &EarthquakeMapper{
		intensityEstimator: estimator,
	}
}

// MapToCreateEarthquakeData 將 ValidEarthquakeEvent 轉換為 CreateEarthquakeData
// @description 處理資料格式轉換，包含欄位映射和資料清理
// @param event 已驗證的地震事件
// @returns 業務層建立地震資料結構
// @returns error 轉換過程中的錯誤
func (m *EarthquakeMapper) MapToCreateEarthquakeData(event ValidEarthquakeEvent) (earthquake.CreateEarthquakeData, error) {
	// 使用震度估算器計算 IntensityMax
	intensityMax, err := m.intensityEstimator.EstimateIntensity(event.Magnitude)
	if err != nil {
		return earthquake.CreateEarthquakeData{}, fmt.Errorf("failed to estimate intensity for magnitude %.2f: %w", event.Magnitude, err)
	}

	return earthquake.CreateEarthquakeData{
		EarthquakeID: event.USGSEventID,
		DateTime:     event.DateTime,
		Latitude:     event.Latitude,
		Longitude:    event.Longitude,
		Depth:        event.Depth,
		Magnitude:    event.Magnitude,
		Location:     event.Location,
		Source:       event.Source,
		IntensityMax: intensityMax,
	}, nil
}

// MapBatchToCreateEarthquakeData 批次轉換多個地震事件
// @description 批次處理多個事件，提供統一的錯誤處理
// @param events 已驗證的地震事件列表
// @returns 成功轉換的業務層資料列表
// @returns 轉換失敗的事件索引和錯誤資訊
func (m *EarthquakeMapper) MapBatchToCreateEarthquakeData(events []ValidEarthquakeEvent) ([]earthquake.CreateEarthquakeData, []MapError, error) {
	// TODO: 實作批次轉換邏輯
	//
	// 需要處理：
	// 1. 遍歷所有事件
	// 2. 逐一轉換，收集錯誤
	// 3. 分離成功和失敗的結果
	// 4. 回傳詳細的錯誤資訊
	//
	// 思考問題：
	// - 如果部分轉換失敗，如何處理？
	// - 錯誤資訊如何記錄？
	// - 是否需要設定最大失敗容忍度？
	var createEarthquakeDataList []earthquake.CreateEarthquakeData
	var mapErrorList []MapError
	for i, event := range events {
		createEarthquakeData, err := m.MapToCreateEarthquakeData(event)
		if err != nil {
			mapErrorList = append(mapErrorList, MapError{Index: i, ErrorType: "MapToCreateEarthquakeData", ErrorMessage: err.Error(), OriginalData: event, Timestamp: time.Now()})
			continue
		}
		createEarthquakeDataList = append(createEarthquakeDataList, createEarthquakeData)
	}

	return createEarthquakeDataList, mapErrorList, nil
}

// MapError 映射錯誤資訊
type MapError struct {
	Index        int                  // 錯誤的資料索引
	ErrorType    string               // 錯誤類型
	ErrorMessage string               // 錯誤原因
	OriginalData ValidEarthquakeEvent // 錯誤的資料
	Timestamp    time.Time            // 錯誤發生時間
}

// IntensityEstimator 震度估算器
type IntensityEstimator struct {
	ranges []IntensityRange
}

// NewIntensityEstimator 建立新的震度估算器
func NewIntensityEstimator(ranges []IntensityRange) *IntensityEstimator {
	return &IntensityEstimator{
		ranges: ranges,
	}
}

// IntensityRange 震度範圍配置
type IntensityRange struct {
	MinMagnitude float64 // 最小規模（包含）
	MaxMagnitude float64 // 最大規模（不包含）
	Intensity    int     // 對應震度
	Description  string  // 描述（用於除錯）
}

// EstimateIntensity 根據規模估算震度
// @description 基於配置的範圍表估算震度，使用容差比較處理浮點數精度
// @param magnitude 地震規模
// @returns 估算的震度指標，異常情況回傳 nil
// @returns error 規模超出有效範圍時的錯誤
func (e *IntensityEstimator) EstimateIntensity(magnitude float64) (*int, error) {
	// TODO: 你來實作這個邏輯
	//
	// 步驟：
	// 1. 檢查規模是否在有效範圍內 (0-10)
	// 2. 遍歷 e.ranges
	// 3. 使用容差比較找到符合條件的範圍 [MinMagnitude, MaxMagnitude)
	// 4. 回傳對應的震度
	// 5. 如果沒找到，回傳錯誤
	//
	// 容差比較函數：
	// isInRange := magnitude >= (range.MinMagnitude - FloatTolerance) &&
	//              magnitude < (range.MaxMagnitude + FloatTolerance)
	//
	// 異常處理：
	// - magnitude < 0 或 > 10: 回傳錯誤
	// - 沒有匹配的範圍: 回傳錯誤
	if magnitude < 0 || magnitude > 10 {
		return nil, fmt.Errorf("magnitude out of range: %f", magnitude)
	}

	for _, intensityRange := range e.ranges {
		isInRange := magnitude >= (intensityRange.MinMagnitude-FloatTolerance) &&
			magnitude < intensityRange.MaxMagnitude

		if isInRange {
			return &intensityRange.Intensity, nil
		}
	}

	return nil, fmt.Errorf("no matching range found for magnitude: %f", magnitude)
}
