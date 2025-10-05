package crawler

import (
	"context"
	"fmt"
	"io"
	"math"
	"math/rand"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"earthquake-visualization/internal/logger"
)

const (
	// 改為加州座標
	RegionMinLatitude  = 32.0   // 加州南界
	RegionMaxLatitude  = 42.0   // 加州北界
	RegionMinLongitude = -125.0 // 加州西界
	RegionMaxLongitude = -114.0 // 加州東界

	// 重試機制常數
	DefaultTimeout   = 10 * time.Second // 預設超時時間
	MaxRetryAttempts = 5                // 最大重試次數
	BaseRetryDelay   = 1 * time.Second  // 基礎重試延遲
	MaxRetryDelay    = 30 * time.Second // 最大重試延遲
)

type USGSClient struct {
	baseURL    string
	httpClient *http.Client
	logger     logger.Logger
	hoursBack  int
}

func NewUSGSClient(logger logger.Logger, hoursBack *int) *USGSClient {
	if hoursBack == nil {
		hoursBack = new(int)
		*hoursBack = 24
	}
	return &USGSClient{
		baseURL: "https://earthquake.usgs.gov/fdsnws/event/1/query", // 注意：加了 /query
		httpClient: &http.Client{
			Timeout: 30 * time.Second, // 30秒超時
		},
		logger:    logger,
		hoursBack: *hoursBack, // 預設24小時
	}
}

// CrawlEarthquakes 爬取地震資料
func (c *USGSClient) CrawlEarthquakes() *CrawlResult {
	now := time.Now()
	startTime := now.Add(-time.Duration(c.hoursBack) * time.Hour)
	endTime := now

	startTimeStr := startTime.Format("2006-01-02")
	endTimeStr := endTime.Format("2006-01-02")

	c.logger.Info("Crawling earthquakes", logger.String("start_time", startTimeStr), logger.String("end_time", endTimeStr))

	// 建立查詢參數
	params := url.Values{}
	params.Set("format", "geojson")
	params.Set("starttime", startTimeStr)
	params.Set("endtime", endTimeStr)
	params.Set("minlatitude", fmt.Sprintf("%.1f", RegionMinLatitude))
	params.Set("maxlatitude", fmt.Sprintf("%.1f", RegionMaxLatitude))
	params.Set("minlongitude", fmt.Sprintf("%.1f", RegionMinLongitude))
	params.Set("maxlongitude", fmt.Sprintf("%.1f", RegionMaxLongitude))

	// 建立完整 URL
	fullURL := c.baseURL + "?" + params.Encode()

	// 發送 request
	resp, err := c.httpClient.Get(fullURL)
	if err != nil {
		c.logger.Error("Failed to send request to USGS API", logger.Error(err))
		return &CrawlResult{
			Data:       nil,
			StatusCode: http.StatusInternalServerError,
			Error:      fmt.Errorf("failed to send request to USGS API: %w", err),
		}
	}

	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		c.logger.Error("Failed to read response body", logger.Error(err))
		return &CrawlResult{
			Data:       nil,
			StatusCode: resp.StatusCode,
			Error:      fmt.Errorf("failed to read response: %w", err),
		}
	}

	// 檢查 HTTP 狀態碼
	if resp.StatusCode != http.StatusOK {
		c.logger.Warn("API returned non-200 status",
			logger.Int("status_code", resp.StatusCode),
			logger.String("response", string(body)))
		return &CrawlResult{
			Data:       nil,
			StatusCode: resp.StatusCode,
			Error:      fmt.Errorf("API returned status %d: %s", resp.StatusCode, string(body)),
		}
	}

	// 記錄成功日誌
	c.logger.Info("Successfully fetched earthquake data",
		logger.String("url", fullURL),
		logger.Int("response_size", len(body)))

	return &CrawlResult{
		Data:       body,
		StatusCode: resp.StatusCode,
		Error:      nil,
	}
}

// CrawlEarthquakesWithRetry 帶重試機制的地震資料爬取
func (c *USGSClient) CrawlEarthquakesWithRetry(ctx context.Context) ([]byte, error) {
	// 步驟 1: 準備重試循環
	// - 設定重試次數和延遲計算
	// - 記錄開始重試的日誌

	// 步驟 2: 重試循環
	// - 呼叫原本的 CrawlEarthquakes 方法
	// - 檢查錯誤類型，決定是否重試
	// - 計算下次重試的延遲時間

	// 步驟 3: 指數退避等待
	// - 計算指數退避延遲
	// - 加入隨機 jitter
	// - 使用 context 控制等待時間
	c.logger.Info("Starting retry mechanism", logger.Int("max_attempts", MaxRetryAttempts))

	var lastError error
	for attempt := 0; attempt < MaxRetryAttempts; attempt++ {
		c.logger.Info("Attempting to crawl earthquakes", logger.Int("attempt", attempt+1))

		result := c.CrawlEarthquakes()

		if result.Error == nil {
			return result.Data, nil
		}

		lastError = result.Error
		c.logger.Warn("Retry failed", logger.Int("status_code", result.StatusCode), logger.Int("attempt", attempt+1), logger.Error(lastError))

		if !c.shouldRetry(lastError, result.StatusCode) {
			c.logger.Error("Error is not retryable", logger.Int("status_code", result.StatusCode), logger.Int("attempt", attempt+1), logger.Error(lastError))
			return nil, lastError
		}

		if attempt == MaxRetryAttempts-1 {
			c.logger.Error("Max retries exceeded", logger.Int("status_code", result.StatusCode), logger.Int("attempt", attempt+1), logger.Error(lastError))
			return nil, lastError
		}

		delay := c.calculateRetryDelay(attempt)
		c.logger.Info("Waiting for next attempt", logger.Int("attempt", attempt+1), logger.Duration("delay", delay))

		select {
		case <-ctx.Done():
			c.logger.Error("Context cancelled", logger.Int("status_code", result.StatusCode), logger.Int("attempt", attempt+1), logger.Error(lastError))
			return nil, lastError
		case <-time.After(delay):
			c.logger.Info("Waiting for next attempt", logger.Int("attempt", attempt+1), logger.Duration("delay", delay))
		}
	}

	return nil, lastError
}

// shouldRetry 判斷錯誤是否應該重試
func (c *USGSClient) shouldRetry(err error, statusCode int) bool {
	// 步驟 1: 檢查網路錯誤
	// - 超時錯誤 → 重試
	// - DNS 錯誤 → 重試
	// - 連線錯誤 → 重試
	if err == nil {
		return false
	}
	if netErr, ok := err.(net.Error); ok && (netErr.Timeout() || netErr.Temporary()) {
		return true
	}
	if strings.Contains(err.Error(), "DNS") {
		return true
	}
	if strings.Contains(err.Error(), "connection refused") {
		return true
	}

	// 步驟 2: 檢查 HTTP 狀態碼錯誤
	// - 4xx 錯誤 → 不重試
	// - 5xx 錯誤 → 重試
	// - 429 錯誤 → 重試（但需要更長延遲）
	if statusCode == 429 {
		return true
	}
	if statusCode >= 400 && statusCode < 500 {
		return false
	}
	if statusCode >= 500 {
		return true
	}

	return false
}

// calculateRetryDelay 計算重試延遲時間（指數退避 + jitter）
func (c *USGSClient) calculateRetryDelay(attempt int) time.Duration {
	// 步驟 1: 計算指數退避
	// - 使用公式：BaseDelay * 2^attempt
	// - 限制最大延遲時間
	delay := BaseRetryDelay * time.Duration(math.Pow(2, float64(attempt)))

	// 步驟 2: 加入隨機 jitter
	// - 避免雷群效應
	// - 隨機化 ±25% 的延遲時間
	jitterRange := delay / 4
	jitterOffset := time.Duration(rand.Intn(int(jitterRange*2))) - jitterRange
	delay = delay + jitterOffset

	if delay > MaxRetryDelay {
		delay = MaxRetryDelay
	}

	return delay
}
