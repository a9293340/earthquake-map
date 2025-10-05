package crawler

import (
	"time"

	"earthquake-visualization/internal/modules/earthquake"
)

// CrawlExecutionResult 爬蟲執行結果
// @description 完整的爬蟲執行統計和結果摘要
type CrawlExecutionResult struct {
	// 執行狀態
	Success       bool          `json:"success"`        // 整體是否成功
	ExecutionTime time.Duration `json:"execution_time"` // 總執行時間
	Timestamp     time.Time     `json:"timestamp"`      // 執行時間戳

	// 各階段統計 (簡化版)
	CrawlStats   CrawlStageStats   `json:"crawl_stats"`   // 爬取階段
	ProcessStats ProcessStageStats `json:"process_stats"` // 處理階段
	MappingStats MappingStageStats `json:"mapping_stats"` // 轉換階段
	StorageStats StorageStageStats `json:"storage_stats"` // 儲存階段

	// 整體統計
	TotalProcessed  int `json:"total_processed"`  // 總處理筆數
	TotalSuccessful int `json:"total_successful"` // 成功儲存筆數
	TotalFailed     int `json:"total_failed"`     // 失敗筆數

	// 錯誤摘要 (簡化版)
	ErrorSummary ErrorSummary `json:"error_summary"` // 錯誤統計摘要
}

// CrawlStageStats 爬取階段統計
type CrawlStageStats struct {
	Success      bool          `json:"success"`       // 是否成功
	DataSize     int           `json:"data_size"`     // 回傳資料大小 (bytes)
	ResponseTime time.Duration `json:"response_time"` // API 回應時間
	RecordCount  int           `json:"record_count"`  // API 回傳記錄數
}

// ProcessStageStats 處理階段統計
type ProcessStageStats struct {
	Success       bool `json:"success"`        // 是否成功
	InputRecords  int  `json:"input_records"`  // 輸入記錄數
	ValidEvents   int  `json:"valid_events"`   // 有效事件數
	InvalidEvents int  `json:"invalid_events"` // 無效事件數
	OutOfBounds   int  `json:"out_of_bounds"`  // 超出範圍數
}

// MappingStageStats 轉換階段統計
type MappingStageStats struct {
	Success     bool `json:"success"`      // 是否成功
	InputCount  int  `json:"input_count"`  // 輸入數量
	OutputCount int  `json:"output_count"` // 輸出數量
	ErrorCount  int  `json:"error_count"`  // 轉換錯誤數
}

// StorageStageStats 儲存階段統計
type StorageStageStats struct {
	Success        bool                          `json:"success"`                // 是否成功
	SuccessCount   int                           `json:"success_count"`          // 成功儲存數
	FailureCount   int                           `json:"failure_count"`          // 失敗數
	DuplicateCount int                           `json:"duplicate_count"`        // 重複資料數
	ProcessingTime time.Duration                 `json:"processing_time"`        // 處理時間
	BatchResult    *earthquake.BatchCreateResult `json:"batch_result,omitempty"` // 詳細批次結果 (可選)
}

// ErrorSummary 錯誤摘要 (簡化版)
type ErrorSummary struct {
	TotalErrors       int            `json:"total_errors"`       // 總錯誤數
	ErrorsByStage     map[string]int `json:"errors_by_stage"`    // 各階段錯誤數
	ErrorsByType      map[string]int `json:"errors_by_type"`     // 各類型錯誤數
	CriticalErrors    int            `json:"critical_errors"`    // 嚴重錯誤數 (導致停止)
	RecoverableErrors int            `json:"recoverable_errors"` // 可恢復錯誤數 (部分失敗)

	// 錯誤範例 (最多保留 5 個)
	ErrorExamples []ErrorExample `json:"error_examples,omitempty"`
}

// ErrorExample 錯誤範例
type ErrorExample struct {
	Stage       string    `json:"stage"`        // 發生階段
	ErrorType   string    `json:"error_type"`   // 錯誤類型
	Message     string    `json:"message"`      // 錯誤訊息
	Timestamp   time.Time `json:"timestamp"`    // 發生時間
	RecordIndex int       `json:"record_index"` // 記錄索引 (如果適用)
}

// StageResult 階段執行結果 (內部使用)
type StageResult struct {
	Success bool
	Error   error
	Data    interface{} // 階段輸出資料
	Stats   interface{} // 階段統計
	Errors  []ErrorExample
}

// ExecutionContext 執行上下文 (內部使用)
type ExecutionContext struct {
	StartTime    time.Time
	CurrentStage string
	Results      map[string]*StageResult
	ErrorList    []ErrorExample
}
