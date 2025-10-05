package crawler

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"strings"
	"time"

	"earthquake-visualization/internal/logger"
	"earthquake-visualization/internal/modules/earthquake"
)

// CrawlerService 定義爬蟲服務的介面
type CrawlerService interface {
	// ExecuteCrawl 執行完整的爬蟲流程
	// @description 從 USGS API 爬取資料，經過處理、轉換後批次儲存到資料庫
	// @param ctx 請求上下文，用於取消和超時控制
	// @returns 完整的執行結果統計
	// @returns error 系統級錯誤 (如服務不可用)
	ExecuteCrawl(ctx context.Context) (*CrawlExecutionResult, error)
}

// crawlerServiceImpl 爬蟲服務實作
type crawlerServiceImpl struct {
	usgsClient        *USGSClient
	processor         *USGSProcessor
	mapper            *EarthquakeMapper
	earthquakeService earthquake.EarthquakeService
	logger            logger.Logger
}

// NewCrawlerService 建立新的爬蟲服務實例
func NewCrawlerService(
	usgsClient *USGSClient,
	processor *USGSProcessor,
	mapper *EarthquakeMapper,
	earthquakeService earthquake.EarthquakeService,
	logger logger.Logger,
) CrawlerService {
	return &crawlerServiceImpl{
		usgsClient:        usgsClient,
		processor:         processor,
		mapper:            mapper,
		earthquakeService: earthquakeService,
		logger:            logger,
	}
}

// ExecuteCrawl 執行完整的爬蟲流程
func (s *crawlerServiceImpl) ExecuteCrawl(ctx context.Context) (*CrawlExecutionResult, error) {
	// TODO: 你來實作這個核心方法
	//
	// 實作步驟：
	// 1. 初始化執行結果和上下文
	// 2. 階段 1: 爬取原始資料 (USGSClient)
	// 3. 階段 2: 處理和驗證 (Processor)
	// 4. 階段 3: 資料轉換 (Mapper)
	// 5. 階段 4: 批次儲存 (EarthquakeService)
	// 6. 彙總結果和錯誤統計
	//
	// 錯誤處理策略 (基於你的選擇 C)：
	// - 部分失敗時繼續執行下一階段
	// - 完全失敗時停止並回傳錯誤
	// - 收集所有階段的錯誤和統計
	//
	// 日誌記錄：
	// - 每個階段開始和結束都要記錄
	// - 錯誤要詳細記錄
	// - 統計資訊要記錄

	startTime := time.Now()

	result := &CrawlExecutionResult{
		Timestamp: startTime,
		ErrorSummary: ErrorSummary{
			ErrorsByStage: make(map[string]int),
			ErrorsByType:  make(map[string]int),
		},
	}

	s.logger.Info("Starting crawler execution")

	// 建立執行上下文
	execCtx := &ExecutionContext{
		StartTime:    startTime,
		CurrentStage: "initialization",
		Results:      make(map[string]*StageResult),
		ErrorList:    make([]ErrorExample, 0),
	}

	// TODO: 實作各階段執行邏輯
	// Stage 1: Crawl
	crawlResult := s.executeCrawlStage(ctx, execCtx)
	if !s.shouldContinueAfterError(crawlResult, "crawl") {
		// 處理致命錯誤，停止執行
		result.Success = false
		return result, crawlResult.Error
	}
	// Stage 2: Process
	processResult := s.executeProcessStage(ctx, execCtx, crawlResult.Data.([]byte))
	if !s.shouldContinueAfterError(processResult, "process") {
		// 處理致命錯誤，停止執行
		result.Success = false
		return result, processResult.Error
	}
	// Stage 3: Map
	mapResult := s.executeMappingStage(ctx, execCtx, processResult.Data.([]ValidEarthquakeEvent))
	if !s.shouldContinueAfterError(mapResult, "mapping") {
		// 處理致命錯誤，停止執行
		result.Success = false
		return result, mapResult.Error
	}
	// Stage 4: Store
	storeResult := s.executeStorageStage(ctx, execCtx, mapResult.Data.([]earthquake.CreateEarthquakeData))
	if !s.shouldContinueAfterError(storeResult, "storage") {
		// 處理致命錯誤，停止執行
		result.Success = false
		return result, storeResult.Error
	}
	// Final: Summarize
	result.CrawlStats = crawlResult.Stats.(CrawlStageStats)
	result.ProcessStats = processResult.Stats.(ProcessStageStats)
	result.MappingStats = mapResult.Stats.(MappingStageStats)
	result.StorageStats = storeResult.Stats.(StorageStageStats)

	result.ExecutionTime = time.Since(startTime)
	result.Success = true
	result.TotalProcessed = processResult.Stats.(ProcessStageStats).ValidEvents
	result.TotalSuccessful = storeResult.Stats.(StorageStageStats).SuccessCount
	result.TotalFailed = result.TotalProcessed - result.TotalSuccessful
	result.ErrorSummary = s.buildErrorSummary(execCtx)

	s.logger.Info("Crawler execution completed",
		logger.Duration("execution_time", result.ExecutionTime),
		logger.Bool("success", result.Success))

	return result, nil
}

// executeCrawlStage 執行爬取階段
func (s *crawlerServiceImpl) executeCrawlStage(ctx context.Context, execCtx *ExecutionContext) *StageResult {
	// TODO: 你來實作爬取階段邏輯
	//
	// 步驟：
	// 1. 調用 s.usgsClient.CrawlEarthquakesWithRetry(ctx)
	// 2. 記錄統計資訊 (資料大小、回應時間、記錄數)
	// 3. 處理錯誤情況
	// 4. 回傳 StageResult

	s.logger.Info("Starting crawl stage")
	execCtx.CurrentStage = "crawl"
	recordCount := 1

	result := &StageResult{
		Success: false,
		Error:   nil,
		Data:    nil,
		Stats:   CrawlStageStats{},
	}

	startTime := time.Now()

	data, err := s.usgsClient.CrawlEarthquakesWithRetry(ctx)
	responseTime := time.Since(startTime)

	if err != nil {
		result.Error = err
		// 加入錯誤到上下文
		execCtx.ErrorList = append(execCtx.ErrorList, ErrorExample{
			Stage:       "crawl",
			ErrorType:   "API_ERROR",
			Message:     err.Error(),
			Timestamp:   time.Now(),
			RecordIndex: -1,
		})
		execCtx.Results["crawl"] = result
		return result
	}

	result.Success = true
	result.Data = data
	result.Stats = CrawlStageStats{
		DataSize:     len(data),
		ResponseTime: responseTime,
		RecordCount:  recordCount,
	}

	execCtx.Results["crawl"] = result

	s.logger.Info("Crawl stage completed",
		logger.Int("record_count", recordCount),
		logger.Int("data_size", len(data)),
		logger.Duration("response_time", responseTime))

	return result

}

// executeProcessStage 執行處理階段
func (s *crawlerServiceImpl) executeProcessStage(ctx context.Context, execCtx *ExecutionContext, rawData []byte) *StageResult {
	// TODO: 你來實作處理階段邏輯
	//
	// 步驟：
	// 1. 調用 s.processor.ProcessEarthquakes(rawData)
	// 2. 統計有效/無效事件數量
	// 3. 收集處理錯誤
	// 4. 回傳 StageResult
	s.logger.Info("Starting process stage")
	execCtx.CurrentStage = "process"

	result := &StageResult{
		Success: false,
		Error:   nil,
		Data:    nil,
		Stats:   ProcessStageStats{},
	}

	processResult, err := s.processor.ProcessEarthquakes(rawData)
	if err != nil {
		result.Error = err
		execCtx.ErrorList = append(execCtx.ErrorList, ErrorExample{
			Stage:       "process",
			ErrorType:   "PROCESS_ERROR",
			Message:     err.Error(),
			Timestamp:   time.Now(),
			RecordIndex: -1,
		})
		execCtx.Results["process"] = result
		return result
	}

	result.Success = true
	result.Data = processResult.ValidEventList

	outOfBounds := 0
	if count, exists := processResult.ErrorStats[ErrorCategoryDataValidation]; exists {
		outOfBounds = count
	}

	result.Stats = ProcessStageStats{
		Success:       true,
		InputRecords:  processResult.SourceInfo.TotalRecords,
		ValidEvents:   len(processResult.ValidEventList),
		InvalidEvents: len(processResult.ErrorList),
		OutOfBounds:   outOfBounds,
	}

	execCtx.Results["process"] = result

	for i, processError := range processResult.ErrorList {
		execCtx.ErrorList = append(execCtx.ErrorList, ErrorExample{
			Stage:       "process",
			ErrorType:   "PROCESS_ERROR",
			Message:     processError.ErrorMsg,
			Timestamp:   time.Now(),
			RecordIndex: i,
		})
	}

	s.logger.Info("Process stage completed",
		logger.Int("input_records", processResult.SourceInfo.TotalRecords),
		logger.Int("valid_events", len(processResult.ValidEventList)),
		logger.Int("invalid_events", len(processResult.ErrorList)),
		logger.Int("out_of_bounds", outOfBounds))

	return result
}

// executeMappingStage 執行轉換階段
func (s *crawlerServiceImpl) executeMappingStage(ctx context.Context, execCtx *ExecutionContext, validEvents []ValidEarthquakeEvent) *StageResult {
	// TODO: 你來實作轉換階段邏輯
	//
	// 步驟：
	// 1. 調用 s.mapper.MapBatchToCreateEarthquakeData(validEvents)
	// 2. 統計轉換成功/失敗數量
	// 3. 收集轉換錯誤
	// 4. 回傳 StageResult

	s.logger.Info("starting mapping stage")
	execCtx.CurrentStage = "mapping"

	result := &StageResult{
		Success: false,
		Error:   nil,
		Data:    nil,
		Stats:   MappingStageStats{},
	}

	createEarthquakeData, mapErrors, err := s.mapper.MapBatchToCreateEarthquakeData(validEvents)
	if err != nil {
		result.Error = err
		execCtx.ErrorList = append(execCtx.ErrorList, ErrorExample{
			Stage:       "mapping",
			ErrorType:   "MAP_ERROR",
			Message:     err.Error(),
			Timestamp:   time.Now(),
			RecordIndex: -1,
		})
		execCtx.Results["mapping"] = result
		return result
	}

	result.Success = true
	result.Data = createEarthquakeData
	result.Stats = MappingStageStats{
		Success:     true,
		InputCount:  len(validEvents),
		OutputCount: len(createEarthquakeData),
		ErrorCount:  len(mapErrors),
	}

	execCtx.Results["mapping"] = result

	for _, mapError := range mapErrors {
		execCtx.ErrorList = append(execCtx.ErrorList, ErrorExample{
			Stage:       "mapping",
			ErrorType:   "MAP_ERROR",
			Message:     mapError.ErrorMessage,
			Timestamp:   time.Now(),
			RecordIndex: mapError.Index,
		})
	}

	s.logger.Info("Mapping stage completed",
		logger.Int("input_count", len(validEvents)),
		logger.Int("output_count", len(createEarthquakeData)),
		logger.Int("error_count", len(mapErrors)))

	return result
}

// executeStorageStage 執行儲存階段
func (s *crawlerServiceImpl) executeStorageStage(ctx context.Context, execCtx *ExecutionContext, earthquakeData []earthquake.CreateEarthquakeData) *StageResult {
	// TODO: 你來實作儲存階段邏輯
	//
	// 步驟：
	// 1. 調用 s.earthquakeService.BatchCreateEarthquakes(ctx, earthquakeData)
	// 2. 統計儲存成功/失敗數量
	// 3. 分析重複資料情況
	// 4. 回傳 StageResult
	s.logger.Info("starting storage stage")
	execCtx.CurrentStage = "storage"

	result := &StageResult{
		Success: false,
		Error:   nil,
		Data:    nil,
		Stats:   StorageStageStats{},
	}

	storageResult, err := s.earthquakeService.BatchCreateEarthquakes(ctx, earthquakeData)
	if err != nil {
		result.Error = err
		execCtx.ErrorList = append(execCtx.ErrorList, ErrorExample{
			Stage:       "storage",
			ErrorType:   "STORAGE_ERROR",
			Message:     err.Error(),
			Timestamp:   time.Now(),
			RecordIndex: -1,
		})
		execCtx.Results["storage"] = result
		return result
	}

	result.Success = true
	result.Data = storageResult.SuccessCount
	result.Stats = StorageStageStats{
		Success:        true,
		SuccessCount:   storageResult.SuccessCount,
		FailureCount:   storageResult.FailureCount,
		DuplicateCount: storageResult.Summary.DuplicateCount,
		ProcessingTime: storageResult.ProcessingTime,
		BatchResult:    storageResult,
	}

	execCtx.Results["storage"] = result
	for _, error := range storageResult.ErrorList {
		execCtx.ErrorList = append(execCtx.ErrorList, ErrorExample{
			Stage:       "storage",
			ErrorType:   "STORAGE_ERROR",
			Message:     error.ErrorMessage,
			Timestamp:   time.Now(),
			RecordIndex: error.Index,
		})
	}

	s.logger.Info("Storage stage completed",
		logger.Int("success_count", storageResult.SuccessCount),
		logger.Int("failure_count", storageResult.FailureCount),
		logger.Int("duplicate_count", storageResult.Summary.DuplicateCount),
		logger.Duration("processing_time", storageResult.ProcessingTime))

	return result
}

// shouldContinueAfterError 判斷錯誤後是否繼續執行
// @description 實作你選擇的策略 C: 部分失敗時繼續，完全失敗時停止
func (s *crawlerServiceImpl) shouldContinueAfterError(stageResult *StageResult, stageName string) bool {
	if stageResult.Error == nil {
		return true // 沒有錯誤，繼續執行
	}

	// 記錄錯誤資訊
	s.logger.Error("階段執行發生錯誤",
		logger.String("stage", stageName),
		logger.String("error", stageResult.Error.Error()))

	// 步驟 1: 檢查是否為致命錯誤 (網路、資料庫連線等)
	if s.isCriticalError(stageResult.Error, stageName) {
		s.logger.Error("偵測到致命錯誤，停止執行")
		return false
	}

	// 步驟 2: 檢查是否有部分成功的資料
	if s.hasPartialSuccess(stageResult, stageName) {
		s.logger.Warn("部分失敗但有成功資料，繼續執行")
		return true
	}

	// 步驟 3: 預設為停止執行
	s.logger.Error("無部分成功資料，停止執行")
	return false
}

// buildErrorSummary 建立錯誤摘要
func (s *crawlerServiceImpl) buildErrorSummary(execCtx *ExecutionContext) ErrorSummary {
	// TODO: 你來實作錯誤摘要邏輯
	//
	// 統計：
	// - 各階段錯誤數量
	// - 各類型錯誤數量
	// - 嚴重/可恢復錯誤分類
	// - 錯誤範例 (最多 5 個)

	errorSummary := ErrorSummary{
		ErrorsByStage:     make(map[string]int),
		ErrorsByType:      make(map[string]int),
		ErrorExamples:     make([]ErrorExample, 0),
		CriticalErrors:    0,
		RecoverableErrors: 0,
	}

	for _, error := range execCtx.ErrorList {
		errorSummary.ErrorsByStage[error.Stage]++
		errorSummary.ErrorsByType[error.ErrorType]++
		if len(errorSummary.ErrorExamples) < 5 {
			errorSummary.ErrorExamples = append(errorSummary.ErrorExamples, error)
		}
	}

	for _, result := range execCtx.Results {
		if result.Error != nil {
			if s.isCriticalError(result.Error, execCtx.CurrentStage) {
				errorSummary.CriticalErrors++
			} else {
				errorSummary.RecoverableErrors++
			}
		}
	}

	errorSummary.TotalErrors = len(execCtx.ErrorList)

	// log 成功率
	if errorSummary.TotalErrors > 0 {
		// 錯誤率 = (嚴重錯誤 + 可恢復錯誤) / 總錯誤數
		errorRate := float64(errorSummary.CriticalErrors+errorSummary.RecoverableErrors) / float64(errorSummary.TotalErrors)

		s.logger.Info("錯誤統計",
			logger.Int("total_errors", errorSummary.TotalErrors),
			logger.Int("critical_errors", errorSummary.CriticalErrors),
			logger.Int("recoverable_errors", errorSummary.RecoverableErrors),
			logger.Float64("error_rate", errorRate),
			logger.Float64("critical_error_rate", float64(errorSummary.CriticalErrors)/float64(errorSummary.TotalErrors)),
			logger.Float64("recoverable_error_rate", float64(errorSummary.RecoverableErrors)/float64(errorSummary.TotalErrors)))
	}

	// 從 execCtx.ErrorList 中統計錯誤時間區間
	// firstErrorTime 給現在時間 lastErrorTime 給很久以前的時間
	// 當 ErrorList 中的時間比 firstErrorTime 早，則更新 firstErrorTime
	// 當 ErrorList 中的時間比 lastErrorTime 晚，則更新 lastErrorTime
	firstErrorTime := time.Now()
	lastErrorTime := time.Date(1970, 1, 1, 0, 0, 0, 0, time.UTC)
	for _, error := range execCtx.ErrorList {
		if error.Timestamp.Before(firstErrorTime) {
			firstErrorTime = error.Timestamp
		}
		if error.Timestamp.After(lastErrorTime) {
			lastErrorTime = error.Timestamp
		}
	}

	if len(execCtx.ErrorList) > 1 {
		s.logger.Info("錯誤時間分析",
			logger.String("first_error", firstErrorTime.Format(time.RFC3339)),
			logger.String("last_error", lastErrorTime.Format(time.RFC3339)),
			logger.Duration("error_timespan", lastErrorTime.Sub(firstErrorTime)))
	}

	return errorSummary
}

func (s *crawlerServiceImpl) isCriticalError(err error, stageName string) bool {
	// 步驟 1: 檢查網路相關錯誤類型
	if s.isNetworkError(err) {
		return true
	}

	// 步驟 2: 根據階段檢查特定錯誤
	switch stageName {
	case "crawl":
		return s.isCrawlCriticalError(err)
	case "process":
		return s.isProcessCriticalError(err)
	case "mapping":
		return s.isMappingCriticalError(err)
	case "storage":
		return s.isStorageCriticalError(err)
	}

	return false
}

func (s *crawlerServiceImpl) isNetworkError(err error) bool {
	// 1. 檢查 context 錯誤
	if errors.Is(err, context.DeadlineExceeded) ||
		errors.Is(err, context.Canceled) {
		return true
	}

	// 2. 檢查網路超時
	if netErr, ok := err.(net.Error); ok && netErr.Timeout() {
		return true
	}

	// 3. 檢查具體的網路錯誤類型

	// DNS 解析錯誤
	var dnsErr *net.DNSError
	if errors.As(err, &dnsErr) {
		return true
	}

	// 連線被拒絕
	var opErr *net.OpError
	if errors.As(err, &opErr) {
		return true
	}

	// 檢查錯誤訊息中的網路相關關鍵字
	errorMsg := strings.ToLower(err.Error())
	networkKeywords := []string{
		"connection refused",
		"no such host",
		"network unreachable",
		"connection reset",
		"connection timeout",
		"i/o timeout",
	}

	for _, keyword := range networkKeywords {
		if strings.Contains(errorMsg, keyword) {
			return true
		}
	}

	return false
}

func (s *crawlerServiceImpl) isCrawlCriticalError(err error) bool {
	// 提示：
	// - 檢查是否包含 HTTP 狀態碼資訊
	// - 5xx 錯誤是致命的
	// - 4xx 錯誤中，401/403 是致命的，404 可能不是

	errorMsg := err.Error()

	// 檢查 HTTP 5xx 錯誤
	if strings.Contains(errorMsg, "status code: 5") {
		return true
	}

	// 檢查認證相關錯誤
	if strings.Contains(errorMsg, "401") ||
		strings.Contains(errorMsg, "403") {
		return true
	}

	return false
}

// isProcessCriticalError 檢查 Process 階段錯誤
// @description 檢查 JSON 解析錯誤是致命的
// @param err 錯誤
// @returns 是否為致命錯誤
func (s *crawlerServiceImpl) isProcessCriticalError(err error) bool {
	// 提示：
	// - JSON 解析錯誤可以用 json.SyntaxError 或 json.UnmarshalTypeError
	// - 如果完全無法解析 JSON，那就是致命錯誤
	// - 如果只是部分欄位解析失敗，可能不是致命錯誤

	// 檢查 JSON 語法錯誤
	var syntaxErr *json.SyntaxError
	if errors.As(err, &syntaxErr) {
		return true // JSON 格式完全錯誤
	}

	// 檢查 JSON 類型錯誤 - 這個可能不是致命的
	var typeErr *json.UnmarshalTypeError
	if errors.As(err, &typeErr) {
		return false // 部分欄位類型錯誤，可能還有其他資料可用
	}

	return false
}

func (s *crawlerServiceImpl) isStorageCriticalError(err error) bool {
	// 提示：
	// - 資料庫連線錯誤是致命的
	// - 單筆資料驗證錯誤不是致命的
	// - 可以檢查錯誤是否來自 database/sql 套件

	errorMsg := err.Error()

	// 檢查資料庫連線相關錯誤
	if strings.Contains(errorMsg, "connection") &&
		(strings.Contains(errorMsg, "database") ||
			strings.Contains(errorMsg, "sql")) {
		return true
	}

	// 檢查事務錯誤
	if strings.Contains(errorMsg, "transaction") {
		return true
	}

	return false
}

// isMappingCriticalError 檢查 Mapping 階段錯誤
// @description 檢查震度估算器配置錯誤是致命的
// @param err 錯誤
// @returns 是否為致命錯誤
func (s *crawlerServiceImpl) isMappingCriticalError(err error) bool {
	// 提示：
	// - 震度估算器配置錯誤是致命的
	// - 單筆資料轉換錯誤不是致命的
	// - 系統資源錯誤是致命的

	errorMsg := err.Error()

	// 檢查震度估算器配置錯誤
	if strings.Contains(errorMsg, "intensity estimator") ||
		strings.Contains(errorMsg, "ranges") {
		return true
	}

	// 檢查系統資源錯誤
	if strings.Contains(errorMsg, "out of memory") ||
		strings.Contains(errorMsg, "system") {
		return true
	}

	// 檢查規模範圍錯誤 - 這個不是致命的，只是單筆資料問題
	if strings.Contains(errorMsg, "magnitude out of range") {
		return false
	}

	// 檢查轉換錯誤 - 這個不是致命的，只是單筆資料問題
	if strings.Contains(errorMsg, "mapping failed") {
		return false
	}

	return false
}

func (s *crawlerServiceImpl) hasPartialSuccess(stageResult *StageResult, stageName string) bool {
	// 檢查 stageResult.Data 是否有部分成功的資料

	switch stageName {
	case "crawl":
		// 提示：檢查 Data 是否為 []byte 且長度 > 0
		return stageResult.Data != nil && len(stageResult.Data.([]byte)) > 0

	case "process":
		// 提示：檢查 Data 是否為 *CrawlProcessingResult 且 ValidEventList 長度 > 0
		return stageResult.Data != nil && len(stageResult.Data.(*CrawlProcessingResult).ValidEventList) > 0
	case "mapping":
		// 提示：檢查 Data 是否為 []earthquake.CreateEarthquakeData 且長度 > 0
		return stageResult.Data != nil && len(stageResult.Data.([]earthquake.CreateEarthquakeData)) > 0
	case "storage":
		// 提示：檢查 Data 是否為 *earthquake.BatchCreateResult 且 SuccessCount > 0
		return stageResult.Data != nil && stageResult.Data.(*earthquake.BatchCreateResult).SuccessCount > 0
	}

	return false
}
