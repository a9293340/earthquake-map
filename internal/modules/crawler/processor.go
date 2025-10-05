package crawler

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"earthquake-visualization/internal/logger"
)

/**
 * USGSProcessor 負責將 USGS API 的原始 JSON 資料轉換為內部 Earthquake 模型
 * @description 實作資料解析、格式轉換、基礎驗證和錯誤修復功能
 * @example
 * ```go
 * processor := NewUSGSProcessor(logger)
 * earthquakes, errors := processor.ProcessEarthquakes(rawJSON)
 * ```
 */
type USGSProcessor struct {
	logger logger.Logger
}

/**
 * NewUSGSProcessor 建立新的 USGS 資料處理器
 * @description 初始化處理器並設定日誌記錄器
 * @param logger 結構化日誌記錄器
 * @returns 新的 USGSProcessor 實例
 */
func NewUSGSProcessor(logger logger.Logger) *USGSProcessor {
	return &USGSProcessor{
		logger: logger,
	}
}

/**
 * ProcessEarthquakes 處理 USGS API 回傳的地震資料
 * @description 解析 JSON、轉換資料格式、進行基礎驗證，並收集處理錯誤
 * @param rawData USGS API 回傳的原始 JSON 資料
 * @returns 處理結果包含有效地震資料和處理錯誤列表
 * @throws 當 JSON 解析完全失敗時拋出錯誤
 */
func (p *USGSProcessor) ProcessEarthquakes(rawData []byte) (*CrawlProcessingResult, error) {
	p.logger.Info("Starting USGS data processing", logger.Int("raw_data_size", len(rawData)))
	startTime := time.Now()

	// 步驟 1: 解析 USGS JSON 回應
	// - 呼叫 parseUSGSResponse 方法
	// - 如果解析失敗，回傳錯誤
	usgsResponse, err := p.parseUSGSResponse(rawData)
	if err != nil {
		return nil, fmt.Errorf("failed to parse USGS API response: %w", err)
	}

	// 步驟 2: 初始化處理結果結構
	// - 建立 CrawlProcessingResult
	// - 設定 SourceInfo 的基本資訊
	sourceInfo := CrawlSourceInfo{
		API:          "USGS",
		QueryURL:     usgsResponse.Metadata.URL,
		QueryTime:    time.UnixMilli(usgsResponse.Metadata.Generated),
		TotalRecords: usgsResponse.Metadata.Count,
	}
	processingResult := &CrawlProcessingResult{
		SuccessCount:   0,
		ValidEventList: make([]ValidEarthquakeEvent, 0),
		ErrorList:      make([]ProcessingError, 0),
		ErrorStats:     make(map[ProcessingErrorCategory]int),
		ProcessingTime: time.Duration(0),
		SourceInfo:     sourceInfo,
	}

	// 步驟 3: 逐筆處理地震資料
	// - 遍歷 usgsResponse.Features
	// - 呼叫 convertFeatureToEarthquake 轉換每筆資料
	// - 成功的加入 ValidEarthquakes，失敗的記錄到 ProcessingErrors
	for i, feature := range usgsResponse.Features {
		validEarthquakeEvent, err := p.convertFeatureToEarthquake(feature, i)
		if err != nil {
			processingResult.ErrorList = append(processingResult.ErrorList, ProcessingError{
				Category:  ErrorCategoryDataValidation,
				RawData:   feature,
				ErrorMsg:  err.Error(),
				Timestamp: time.Now(),
				SourceAPI: "USGS",
				FieldName: "feature",
			})
			processingResult.ErrorStats[ErrorCategoryDataValidation]++
			continue
		}
		processingResult.ValidEventList = append(processingResult.ValidEventList, *validEarthquakeEvent)
		processingResult.SuccessCount++
	}

	// 步驟 4: 記錄處理結果並回傳
	processingResult.ProcessingTime = time.Since(startTime)

	return processingResult, nil
}

// parseUSGSResponse 解析 USGS API 回應的 JSON 資料
func (p *USGSProcessor) parseUSGSResponse(rawData []byte) (*USGSAPIResponse, error) {
	// 步驟 1: 建立 USGSAPIResponse 變數
	var usgsResponse USGSAPIResponse
	// 步驟 2: 使用 json.Unmarshal 解析
	// 步驟 3: 檢查解析錯誤
	if err := json.Unmarshal(rawData, &usgsResponse); err != nil {
		p.logger.Error("Failed to unmarshal USGS API response", logger.Error(err))
		return nil, fmt.Errorf("failed to unmarshal USGS API response: %w", err)
	}
	// 步驟 4: 基礎驗證 (檢查 Features 是否存在 若為空則警告但仍回傳)
	if usgsResponse.Features == nil {
		p.logger.Error("Features is nil in USGS API response")
		return nil, fmt.Errorf("features is nil in USGS API response")
	}
	if len(usgsResponse.Features) == 0 {
		p.logger.Warn("No features found in USGS API response")
	}
	// 步驟 5: 記錄解析結果日誌
	p.logger.Info("Successfully parsed USGS API response", logger.Int("features_count", len(usgsResponse.Features)))
	// 步驟 6: 回傳結果

	return &usgsResponse, nil
}

// convertFeatureToEarthquake 將 USGS Feature 轉換為內部 Earthquake 模型
func (p *USGSProcessor) convertFeatureToEarthquake(feature USGSFeature, index int) (*ValidEarthquakeEvent, error) {
	// 步驟 1: 提取並驗證規模資料
	// - 檢查 feature.Properties.Magnitude 是否為 nil
	// - 如果為 nil，回傳錯誤 (根據你的策略：跳過但記錄)
	// - 如果有值，檢查範圍是否合理 (0-10)
	if feature.Properties.Magnitude == nil {
		p.logger.Error("Magnitude is nil in USGS API response")
		return nil, fmt.Errorf("magnitude is nil in USGS API response")
	}
	mag := *feature.Properties.Magnitude
	if mag < 0 || mag > 10 {
		p.logger.Error("Magnitude is out of range in USGS API response")
		return nil, fmt.Errorf("magnitude is out of range in USGS API response")
	}
	p.logger.Info("Magnitude is valid in USGS API response", logger.Float64("magnitude", *feature.Properties.Magnitude))

	// 步驟 2: 提取並驗證時間資料
	// - 將 feature.Properties.Time (Unix 毫秒) 轉換為 time.Time
	// - 檢查時間是否合理 (不能是未來時間)
	// - 如果轉換失敗，嘗試其他格式 (你的策略：嘗試多種格式)
	featTime := feature.Properties.Time
	if featTime == 0 {
		p.logger.Error("Time is 0 in USGS API response")
		return nil, fmt.Errorf("time is 0 in USGS API response")
	}

	earthquakeTime := time.UnixMilli(featTime)

	if earthquakeTime.After(time.Now()) {
		p.logger.Error("Time is in the future in USGS API response")
		return nil, fmt.Errorf("time is in the future in USGS API response")
	}

	p.logger.Info("Time is valid in USGS API response", logger.Int64("time", earthquakeTime.Unix()))

	// 步驟 3: 提取並驗證座標資料
	// - 從 feature.Geometry.Coordinates 提取經緯度
	// - 檢查座標格式 [longitude, latitude, depth]
	// - 驗證座標是否在合理範圍內
	// - 檢查是否在加州範圍內 (你的策略：超出範圍保留但標記)
	// 步驟 4: 提取並驗證深度資料
	// - 從座標陣列或 Properties 中提取深度
	// - 檢查深度是否為合理值 (通常 0-700km)
	coords := feature.Geometry.Coordinates
	if len(coords) != 3 {
		p.logger.Error("Coordinates is not 3 in USGS API response")
		return nil, fmt.Errorf("coordinates is not 3 in USGS API response")
	}
	longitude := coords[0]
	latitude := coords[1]
	depth := coords[2]

	if longitude < -180 || longitude > 180 {
		p.logger.Error("Longitude is out of range in USGS API response")
		return nil, fmt.Errorf("longitude is out of range in USGS API response")
	}
	if latitude < -90 || latitude > 90 {
		p.logger.Error("Latitude is out of range in USGS API response")
		return nil, fmt.Errorf("latitude is out of range in USGS API response")
	}
	if depth < 0 || depth > 700 {
		p.logger.Error("Depth is out of range in USGS API response")
		return nil, fmt.Errorf("depth is out of range in USGS API response")
	}

	var outOfBoundsReasons []string

	if longitude < RegionMinLongitude || longitude > RegionMaxLongitude {
		outOfBoundsReasons = append(outOfBoundsReasons, "longitude")
	}
	if latitude < RegionMinLatitude || latitude > RegionMaxLatitude {
		outOfBoundsReasons = append(outOfBoundsReasons, "latitude")
	}

	isOutOfBounds := len(outOfBoundsReasons) > 0

	if isOutOfBounds {
		p.logger.Warn("Coordinates out of California range",
			logger.String("out_of_bounds", strings.Join(outOfBoundsReasons, ", ")),
			logger.Float64("longitude", longitude),
			logger.Float64("latitude", latitude))
	}
	p.logger.Info("Coordinates are valid in USGS API response", logger.Float64("longitude", longitude), logger.Float64("latitude", latitude), logger.Float64("depth", depth))

	// 步驟 5: 建立 ValidEarthquakeEvent 結構
	// - 使用提取的資料建立結構體
	// - 設定 IsOutOfBounds 標記 (如果座標超出範圍)
	// - 設定其他必要欄位
	validEarthquakeEvent := &ValidEarthquakeEvent{
		USGSEventID:   feature.ID,
		DateTime:      earthquakeTime,
		Latitude:      latitude,
		Longitude:     longitude,
		Depth:         depth,
		Magnitude:     mag,
		Location:      feature.Properties.Place,
		MagnitudeType: feature.Properties.Type,
		Status:        feature.Properties.Status,
		Source:        "USGS",
		IsOutOfBounds: isOutOfBounds,
	}

	// 步驟 6: 回傳轉換結果
	// - 回傳成功建立的 ValidEarthquakeEvent

	return validEarthquakeEvent, nil
}
