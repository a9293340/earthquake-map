package crawler

import (
	"github.com/gin-gonic/gin"

	"earthquake-visualization/internal/logger"
)

type CrawlerHandler struct {
	service    *crawlerServiceImpl
	usgsClient *USGSClient
	logger     logger.Logger
}

func NewCrawlerHandler(service *crawlerServiceImpl, usgsClient *USGSClient, logger logger.Logger) *CrawlerHandler {
	return &CrawlerHandler{service: service, usgsClient: usgsClient, logger: logger}
}

// TestUSGSAPI 測試 USGS API 連接
// @Summary 測試 USGS API 連接
// @Description 測試爬蟲系統是否能正常連接 USGS 地震 API 並獲取台灣地震資料
// @Tags crawler
// @Accept json
// @Produce json
// @Success 200 {object} object "USGS API 原始回應 (GeoJSON 格式)"
// @Failure 500 {object} object "內部伺服器錯誤"
// @Router /admin/crawler/test-usgs [get]go run cmd/api/main.go
func (h *CrawlerHandler) TestUSGSAPI(c *gin.Context) {
	ctxLogger := h.logger.WithContext(c.Request.Context())
	ctxLogger.Info("Testing USGS API")

	crawlResult := h.usgsClient.CrawlEarthquakes()
	if crawlResult.Error != nil {
		ctxLogger.Error("Failed to crawl earthquakes", logger.Error(crawlResult.Error))
		c.JSON(500, gin.H{"error": "Internal server error"})
		return
	}

	ctxLogger.Info("Successfully crawled earthquakes", logger.Int("response_size", len(crawlResult.Data)))

	// 修正：直接回傳原始 JSON
	c.Data(200, "application/json", crawlResult.Data)
}

// ExecuteFullCrawl 執行完整的地震資料爬蟲流程
// @Summary 執行完整的地震資料爬蟲流程
// @Description 執行完整的爬蟲流程：爬取 → 處理 → 轉換 → 儲存，並回傳詳細統計
// @Tags crawler
// @Accept json
// @Produce json
// @Success 200 {object} CrawlExecutionResult "爬蟲執行結果"
// @Failure 500 {object} object "內部伺服器錯誤"
// @Router /admin/crawler/execute [post]
func (h *CrawlerHandler) ExecuteFullCrawl(c *gin.Context) {
	// TODO: 你來實作這個方法
	//
	// 步驟：
	// 1. 建立帶上下文的 logger
	// 2. 記錄開始執行的日誌
	// 3. 調用 h.crawlerService.ExecuteCrawl(c.Request.Context())
	// 4. 處理錯誤情況
	// 5. 記錄完成日誌
	// 6. 回傳 JSON 結果
}
