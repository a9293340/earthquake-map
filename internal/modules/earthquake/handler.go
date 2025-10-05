package earthquake

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"earthquake-visualization/internal/config"
	"earthquake-visualization/internal/logger"
)

// === Swagger 回應類型定義 ===

// ErrorResponse 標準錯誤回應格式
type ErrorResponse struct {
	Error string `json:"error" example:"錯誤訊息"`
}

// SuccessResponse 標準成功回應格式
type SuccessResponse struct {
	Message string `json:"message" example:"操作成功"`
}

type EarthquakeHandler struct {
	service EarthquakeService
	logger  logger.Logger
	cfg     *config.Config
}

func NewEarthquakeHandler(service EarthquakeService, logger logger.Logger, cfg *config.Config) *EarthquakeHandler {
	return &EarthquakeHandler{service: service, logger: logger, cfg: cfg}
}

// === CRUD 操作 ===

// CreateEarthquake 建立地震記錄
// @Summary 建立地震記錄
// @Tags earthquakes
// @Accept json
// @Produce json
// @Param earthquake body CreateEarthquakeData true "地震資料"
// @Success 201 {object} models.Earthquake
// @Failure 400 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/earthquakes [post]
func (h *EarthquakeHandler) CreateEarthquake(c *gin.Context) {
	ctxLogger := h.logger.WithContext(c.Request.Context())
	ctxLogger.Info("Creating new earthquake")
	requestBody := CreateEarthquakeData{}
	if err := c.ShouldBindJSON(&requestBody); err != nil {
		ctxLogger.Warn("Failed to bind request body", logger.Error(err))
		c.JSON(400, ErrorResponse{Error: "Invalid request body"})
		return
	}

	earthquake, err := h.service.CreateEarthquakeAlert(c.Request.Context(), requestBody)
	if err != nil {
		ctxLogger.Error("Failed to create earthquake", logger.Error(err))
		c.JSON(500, ErrorResponse{Error: "Internal server error"})
		return
	}

	ctxLogger.Info("Successfully created earthquake", logger.Int("id", earthquake.ID))
	c.JSON(201, earthquake)
}

// GetEarthquake 根據 ID 獲取地震詳細資訊
// @Summary 獲取地震詳細資訊
// @Tags earthquakes
// @Produce json
// @Param id path int true "地震 ID"
// @Success 200 {object} EarthquakeDetail
// @Failure 400 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/earthquakes/{id} [get]
func (h *EarthquakeHandler) GetEarthquake(c *gin.Context) {
	ctxLogger := h.logger.WithContext(c.Request.Context())
	ctxLogger.Info("Getting earthquake by ID", logger.String("id", c.Param("id")))
	id, err := h.checkId(c.Param("id"))
	if err != nil {
		c.JSON(400, ErrorResponse{Error: "Invalid earthquake ID"})
		return
	}

	earthquake, err := h.service.GetEarthquakeById(c.Request.Context(), id)
	if err != nil {
		ctxLogger.Error("Failed to get earthquake", logger.Int("id", id), logger.Error(err))
		c.JSON(500, ErrorResponse{Error: "Internal server error"})
		return
	}
	ctxLogger.Info("Successfully retrieved earthquake", logger.Int("id", id))
	c.JSON(200, earthquake)
}

// UpdateEarthquake 更新地震資訊
// @Summary 更新地震資訊
// @Tags earthquakes
// @Accept json
// @Produce json
// @Param id path int true "地震 ID"
// @Param earthquake body UpdateEarthquakeData true "更新資料"
// @Success 200 {object} models.Earthquake
// @Failure 400 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/earthquakes/{id} [put]
func (h *EarthquakeHandler) UpdateEarthquake(c *gin.Context) {
	ctxLogger := h.logger.WithContext(c.Request.Context())
	ctxLogger.Info("Updating earthquake by ID", logger.String("id", c.Param("id")))
	id, err := h.checkId(c.Param("id"))
	if err != nil {
		c.JSON(400, ErrorResponse{Error: "Invalid earthquake ID"})
		return
	}

	updateEarthquakeData := UpdateEarthquakeData{}
	if err := c.ShouldBindJSON(&updateEarthquakeData); err != nil {
		ctxLogger.Warn("Failed to bind request body", logger.Error(err))
		c.JSON(400, ErrorResponse{Error: "Invalid request body"})
		return
	}

	earthquake, err := h.service.UpdateEarthquake(c.Request.Context(), id, updateEarthquakeData)
	if err != nil {
		ctxLogger.Error("Failed to update earthquake", logger.Int("id", id), logger.Error(err))
		c.JSON(500, ErrorResponse{Error: "Internal server error"})
		return
	}

	ctxLogger.Info("Successfully updated earthquake", logger.Int("id", id))
	c.JSON(200, earthquake)
}

// DeleteEarthquake 刪除地震記錄
// @Summary 刪除地震記錄
// @Tags earthquakes
// @Param id path int true "地震 ID"
// @Success 204 {object} SuccessResponse
// @Failure 400 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/earthquakes/{id} [delete]
func (h *EarthquakeHandler) DeleteEarthquake(c *gin.Context) {
	ctxLogger := h.logger.WithContext(c.Request.Context())
	ctxLogger.Info("Deleting earthquake by ID", logger.String("id", c.Param("id")))
	id, err := h.checkId(c.Param("id"))
	if err != nil {
		c.JSON(400, ErrorResponse{Error: "Invalid earthquake ID"})
		return
	}

	err = h.service.DeleteEarthquake(c.Request.Context(), id)
	if err != nil {
		ctxLogger.Error("Failed to delete earthquake", logger.Int("id", id), logger.Error(err))
		c.JSON(500, ErrorResponse{Error: "Internal server error"})
		return
	}

	ctxLogger.Info("Successfully deleted earthquake", logger.Int("id", id))
	c.JSON(200, SuccessResponse{Message: "Earthquake deleted successfully"})
}

// === 業務查詢操作 ===

// GetDangerousEarthquakes 獲取危險等級的地震
// @Summary 獲取危險等級的地震
// @Tags earthquakes
// @Produce json
// @Param min_magnitude query number false "最小規模"
// @Param max_depth query number false "最大深度"
// @Param start_date query string false "時間範圍 (YYYY-MM-DD)"
// @Param end_date query string false "時間範圍 (YYYY-MM-DD)"
// @Param region_name query string false "地區名稱"
// @Param region_latitude query number false "地區緯度"
// @Param region_longitude query number false "地區經度"
// @Param region_radius_km query number false "地區半徑(公里)"
// @Param limit query int false "限制數量"
// @Success 200 {array} EarthquakeDetail
// @Failure 400 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/earthquakes/dangerous [get]
func (h *EarthquakeHandler) GetDangerousEarthquakes(c *gin.Context) {
	ctxLogger := h.logger.WithContext(c.Request.Context())
	ctxLogger.Info("Getting dangerous earthquakes", logger.String("min_magnitude", c.Query("min_magnitude")), logger.String("max_depth", c.Query("max_depth")), logger.String("limit", c.Query("limit")))
	options := DangerousEarthquakeOptions{}

	// 驗證最小規模參數
	if c.Query("min_magnitude") != "" {
		minMagnitude, err := h.parseAndValidatePositiveNumber(c.Query("min_magnitude"), "min_magnitude")
		if err != nil {
			c.JSON(400, ErrorResponse{Error: err.Error()})
			return
		}
		options.MinMagnitude = minMagnitude
	}

	// 驗證最大深度參數
	if c.Query("max_depth") != "" {
		maxDepth, err := h.parseAndValidatePositiveNumber(c.Query("max_depth"), "max_depth")
		if err != nil {
			c.JSON(400, ErrorResponse{Error: err.Error()})
			return
		}
		options.MaxDepth = maxDepth
	}

	// 驗證時間範圍參數
	timeRange, err := h.validateAndParseTimeRange(c)
	if err != nil {
		c.JSON(400, ErrorResponse{Error: err.Error()})
		return
	}
	options.TimeRange = &timeRange

	// 驗證地理區域參數 (全部必須同時提供)
	region, err := h.validateAndParseRegion(c)
	if err != nil {
		c.JSON(400, ErrorResponse{Error: err.Error()})
		return
	}
	options.Region = &region

	// 驗證限制數量參數
	if c.Query("limit") != "" {
		limit, err := h.parseAndValidateNonNegativeInt(c.Query("limit"), "limit")
		if err != nil {
			c.JSON(400, ErrorResponse{Error: err.Error()})
			return
		}
		options.Limit = limit
	}

	dangerousEarthquakes, err := h.service.GetDangerousEarthquakes(c.Request.Context(), options)
	if err != nil {
		ctxLogger.Error("Failed to get dangerous earthquakes", logger.Error(err))
		c.JSON(500, ErrorResponse{Error: "Internal server error"})
		return
	}
	ctxLogger.Info("Successfully retrieved dangerous earthquakes")
	c.JSON(200, dangerousEarthquakes)
}

// GetNearbyEarthquakes 獲取附近的地震
// @Summary 獲取附近的地震
// @Tags earthquakes
// @Produce json
// @Param user_latitude query number true "使用者緯度"
// @Param user_longitude query number true "使用者經度"
// @Param radius_km query number true "搜尋半徑(公里)"
// @Param limit query int false "限制數量"
// @Param include_stats query bool false "包含統計資料"
// @Success 200 {object} NearbyEarthquakeResponse
// @Failure 400 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/earthquakes/nearby [get]
func (h *EarthquakeHandler) GetNearbyEarthquakes(c *gin.Context) {
	ctxLogger := h.logger.WithContext(c.Request.Context())
	ctxLogger.Info("Getting nearby earthquakes", logger.String("user_latitude", c.Query("user_latitude")), logger.String("user_longitude", c.Query("user_longitude")), logger.String("radius_km", c.Query("radius_km")), logger.String("limit", c.Query("limit")), logger.String("include_stats", c.Query("include_stats")))

	// 驗證必要參數
	if c.Query("user_latitude") == "" {
		ctxLogger.Warn("user_latitude is required")
		c.JSON(400, ErrorResponse{Error: "user_latitude is required"})
		return
	}
	if c.Query("user_longitude") == "" {
		ctxLogger.Warn("user_longitude is required")
		c.JSON(400, ErrorResponse{Error: "user_longitude is required"})
		return
	}
	if c.Query("radius_km") == "" {
		ctxLogger.Warn("radius_km is required")
		c.JSON(400, ErrorResponse{Error: "radius_km is required"})
		return
	}

	options := NearbyEarthquakeOptions{}

	// 驗證使用者緯度
	userLatitude, err := h.parseAndValidateLatitude(c.Query("user_latitude"), "user_latitude")
	if err != nil {
		c.JSON(400, ErrorResponse{Error: err.Error()})
		return
	}
	options.UserLatitude = userLatitude

	// 驗證使用者經度
	userLongitude, err := h.parseAndValidateLongitude(c.Query("user_longitude"), "user_longitude")
	if err != nil {
		c.JSON(400, ErrorResponse{Error: err.Error()})
		return
	}
	options.UserLongitude = userLongitude

	// 驗證搜尋半徑
	radiusKM, err := h.parseAndValidatePositiveNumber(c.Query("radius_km"), "radius_km")
	if err != nil {
		c.JSON(400, ErrorResponse{Error: err.Error()})
		return
	}
	options.RadiusKM = radiusKM

	// 驗證可選的限制數量參數
	if c.Query("limit") != "" {
		limit, err := h.parseAndValidateNonNegativeInt(c.Query("limit"), "limit")
		if err != nil {
			c.JSON(400, ErrorResponse{Error: err.Error()})
			return
		}
		options.Limit = limit
	}

	// 處理統計資料選項
	if c.Query("include_stats") != "" {
		includeStats := c.Query("include_stats") == "true"
		options.IncludeStats = includeStats
	}

	nearbyEarthquakes, err := h.service.GetNearbyEarthquakes(c.Request.Context(), options)
	if err != nil {
		ctxLogger.Error("Failed to get nearby earthquakes", logger.Error(err))
		c.JSON(500, ErrorResponse{Error: "Internal server error"})
		return
	}
	ctxLogger.Info("Successfully retrieved nearby earthquakes", logger.Int("total_count", nearbyEarthquakes.TotalCount), logger.Int("dangerous_count", nearbyEarthquakes.DangerousCount))
	c.JSON(200, nearbyEarthquakes)
}

// SearchEarthquakes 根據條件搜尋地震
// @Summary 根據條件搜尋地震
// @Tags earthquakes
// @Produce json
// @Param page query int false "頁數" default(1)
// @Param page_size query int false "每頁數量" default(20)
// @Param sort_by query string false "排序欄位" Enums(datetime, magnitude, depth, location)
// @Param sort_order query string false "排序方向" Enums(asc, desc)
// @Param location_keyword query string false "地點關鍵字"
// @Param danger_level_filter query string false "危險等級篩選 (逗號分隔: safe,warning,dangerous)"
// @Param min_magnitude query number false "最小規模"
// @Param max_magnitude query number false "最大規模"
// @Param start_date query string false "開始日期 (YYYY-MM-DD)"
// @Param end_date query string false "結束日期 (YYYY-MM-DD)"
// @Success 200 {object} EarthquakeSearchResponse
// @Failure 400 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /api/v1/earthquakes/search [get]
func (h *EarthquakeHandler) SearchEarthquakes(c *gin.Context) {
	ctxLogger := h.logger.WithContext(c.Request.Context())
	ctxLogger.Info("Searching earthquakes", logger.String("page", c.Query("page")), logger.String("page_size", c.Query("page_size")), logger.String("sort_by", c.Query("sort_by")), logger.String("sort_order", c.Query("sort_order")), logger.String("location_keyword", c.Query("location_keyword")), logger.String("danger_level_filter", c.Query("danger_level_filter")), logger.String("min_magnitude", c.Query("min_magnitude")), logger.String("max_magnitude", c.Query("max_magnitude")), logger.String("start_date", c.Query("start_date")), logger.String("end_date", c.Query("end_date")))
	options := SearchCriteria{}

	// 參數驗證
	if c.Query("page_size") != "" {
		pageSize, err := h.parseAndValidateNonNegativeInt(c.Query("page_size"), "page_size")
		if err != nil {
			c.JSON(400, ErrorResponse{Error: "page_size must be a valid integer"})
			return
		}
		options.Limit = pageSize
		if c.Query("page") != "" {
			page, err := h.parseAndValidateNonNegativeInt(c.Query("page"), "page")
			if err != nil {
				c.JSON(400, ErrorResponse{Error: "page must be a valid integer"})
				return
			}
			options.Offset = (page - 1) * pageSize
		}
	}

	if c.Query("sort_by") != "" {
		if c.Query("sort_by") != "datetime" && c.Query("sort_by") != "magnitude" && c.Query("sort_by") != "depth" && c.Query("sort_by") != "location" {
			c.JSON(400, ErrorResponse{Error: "sort_by must be datetime, magnitude, depth, or location"})
			return
		}
		options.SortBy = c.Query("sort_by")
	}
	if c.Query("sort_order") != "" {
		if c.Query("sort_order") != "asc" && c.Query("sort_order") != "desc" {
			c.JSON(400, ErrorResponse{Error: "sort_order must be asc or desc"})
			return
		}
		options.SortOrder = c.Query("sort_order")
	}
	if c.Query("location_keyword") != "" {
		options.LocationKeyword = c.Query("location_keyword")
	}
	if c.Query("danger_level_filter") != "" {
		levels := strings.Split(c.Query("danger_level_filter"), ",")
		for _, level := range levels {
			if level != "safe" && level != "warning" && level != "dangerous" {
				c.JSON(400, ErrorResponse{Error: "danger_level_filter must contain only: safe, warning, dangerous"})
				return
			}
		}
		options.DangerLevelFilter = levels
	}
	if c.Query("min_magnitude") != "" {
		minMagnitude, err := h.parseAndValidatePositiveNumber(c.Query("min_magnitude"), "min_magnitude")
		if err != nil {
			c.JSON(400, ErrorResponse{Error: err.Error()})
			return
		}
		options.MinMagnitude = &minMagnitude
	}
	if c.Query("max_magnitude") != "" {
		maxMagnitude, err := h.parseAndValidatePositiveNumber(c.Query("max_magnitude"), "max_magnitude")
		if err != nil {
			c.JSON(400, ErrorResponse{Error: err.Error()})
			return
		}
		options.MaxMagnitude = &maxMagnitude
	}
	timeRange, err := h.validateAndParseTimeRange(c)
	if err != nil {
		c.JSON(400, ErrorResponse{Error: err.Error()})
		return
	}
	options.StartDate = &timeRange.StartDate
	options.EndDate = &timeRange.EndDate

	earthquakes, err := h.service.SearchEarthquakes(c.Request.Context(), options)
	if err != nil {
		ctxLogger.Error("Failed to search earthquakes", logger.Error(err))
		c.JSON(500, ErrorResponse{Error: "Internal server error"})
		return
	}
	ctxLogger.Info("Successfully searched earthquakes", logger.Int("total_count", earthquakes.TotalCount), logger.Int("page", earthquakes.Page), logger.Int("page_size", earthquakes.PageSize))
	c.JSON(200, earthquakes)
}

// === 統計分析操作 ===

// AnalyzeSeismicTrends 分析地震趨勢
// @Summary 分析地震趨勢
// @Description 根據指定區域和時間範圍分析地震活動趨勢，提供趨勢方向和數據點
// @Tags earthquakes
// @Produce json
// @Param region_name query string false "地理區域名稱"
// @Param region_latitude query number false "地理區域緯度"
// @Param region_longitude query number false "地理區域經度"
// @Param region_radius_km query number false "地理區域半徑(公里)"
// @Param start_date query string false "開始日期 (YYYY-MM-DD)"
// @Param end_date query string false "結束日期 (YYYY-MM-DD)"
// @Param interval query string false "時間間隔 (daily/weekly/monthly)" Enums(daily, weekly, monthly)
// @Success 200 {object} TrendAnalysis "趨勢分析結果"
// @Failure 400 {object} ErrorResponse "請求參數錯誤"
// @Failure 500 {object} ErrorResponse "伺服器內部錯誤"
// @Router /api/v1/earthquakes/trends [get]
func (h *EarthquakeHandler) AnalyzeSeismicTrends(c *gin.Context) {
	ctxLogger := h.logger.WithContext(c.Request.Context())
	ctxLogger.Info("Analyzing seismic trends", logger.String("region_name", c.Query("region_name")), logger.String("region_latitude", c.Query("region_latitude")), logger.String("region_longitude", c.Query("region_longitude")), logger.String("region_radius_km", c.Query("region_radius_km")), logger.String("start_date", c.Query("start_date")), logger.String("end_date", c.Query("end_date")), logger.String("interval", c.Query("interval")))

	region, err := h.validateAndParseRegion(c)
	if err != nil {
		c.JSON(400, ErrorResponse{Error: err.Error()})
		return
	}

	timePeriod := TimePeriod{}

	timeRange, err := h.validateAndParseTimeRange(c)
	if err != nil {
		c.JSON(400, ErrorResponse{Error: err.Error()})
		return
	}
	timePeriod.StartDate = timeRange.StartDate
	timePeriod.EndDate = timeRange.EndDate
	if c.Query("interval") != "" {
		interval := c.Query("interval")
		if interval != "daily" && interval != "weekly" && interval != "monthly" {
			c.JSON(400, ErrorResponse{Error: "interval must be daily, weekly, or monthly"})
			return
		}
		timePeriod.Interval = interval
	}

	trendAnalysis, err := h.service.AnalyzeSeismicTrends(c.Request.Context(), region, timePeriod)
	if err != nil {
		ctxLogger.Error("Failed to analyze seismic trends", logger.Error(err))
		c.JSON(500, ErrorResponse{Error: "Internal server error"})
		return
	}

	ctxLogger.Info("Successfully analyzed seismic trends", logger.Int("total_earthquakes", trendAnalysis.TotalEarthquakes), logger.Float64("average_magnitude", trendAnalysis.AverageMagnitude), logger.String("trend_direction", trendAnalysis.TrendDirection))
	c.JSON(200, trendAnalysis)
}

// GetEarthquakeStatistics 獲取地震統計資料
// @Summary 獲取地震統計資料
// @Description 根據時間範圍和分組方式獲取地震統計資料，包含規模分布、深度分布等
// @Tags earthquakes
// @Produce json
// @Param start_date query string true "開始日期 (YYYY-MM-DD)"
// @Param end_date query string true "結束日期 (YYYY-MM-DD)"
// @Param group_by query string false "分組方式 (magnitude/depth/location)" Enums(magnitude, depth, location)
// @Param include_details query bool false "是否包含詳細資料" default(false)
// @Success 200 {object} EarthquakeStatistics "地震統計資料"
// @Failure 400 {object} ErrorResponse "請求參數錯誤"
// @Failure 500 {object} ErrorResponse "伺服器內部錯誤"
// @Router /api/v1/earthquakes/statistics [get]
func (h *EarthquakeHandler) GetEarthquakeStatistics(c *gin.Context) {
	ctxLogger := h.logger.WithContext(c.Request.Context())
	ctxLogger.Info("Getting earthquake statistics", logger.String("start_date", c.Query("start_date")), logger.String("end_date", c.Query("end_date")), logger.String("group_by", c.Query("group_by")), logger.String("include_details", c.Query("include_details")))

	options := StatisticsOptions{}

	timeRange, err := h.validateAndParseTimeRange(c)
	if err != nil {
		c.JSON(400, ErrorResponse{Error: err.Error()})
		return
	}
	options.TimeRange = timeRange

	region, err := h.validateAndParseRegion(c)
	if err != nil {
		c.JSON(400, ErrorResponse{Error: err.Error()})
		return
	}
	options.Region = &region

	if c.Query("group_by") != "" {
		groupBy := c.Query("group_by")
		if groupBy != "magnitude" && groupBy != "depth" && groupBy != "location" {
			c.JSON(400, ErrorResponse{Error: "group_by must be magnitude, depth, or location"})
			return
		}
		options.GroupBy = groupBy
	}

	options.IncludeDetails = c.Query("include_details") == "true"

	earthquakeStatistics, err := h.service.GetEarthquakeStatistics(c.Request.Context(), options)
	if err != nil {
		ctxLogger.Error("Failed to get earthquake statistics", logger.Error(err))
		c.JSON(500, ErrorResponse{Error: "Internal server error"})
		return
	}

	ctxLogger.Info("Successfully got earthquake statistics", logger.Int("total_count", earthquakeStatistics.TotalCount), logger.String("group_by", options.GroupBy))
	c.JSON(200, earthquakeStatistics)
}

// === helper methods ===

// checkId 檢查 ID 是否有效
func (h *EarthquakeHandler) checkId(idString string) (int, error) {
	id, err := strconv.Atoi(idString)
	if err != nil {
		return 0, fmt.Errorf("invalid earthquake ID")
	}
	if id <= 0 {
		return 0, fmt.Errorf("invalid earthquake ID")
	}

	return id, nil
}

// parsing to float
func (h *EarthquakeHandler) parsingToFloat(value string, bitSize int) (float64, error) {
	parsedValue, err := strconv.ParseFloat(value, bitSize)
	if err != nil {
		return 0, fmt.Errorf("invalid value")
	}
	return parsedValue, nil
}

// parsing to int
func (h *EarthquakeHandler) parsingToInt(value string) (int, error) {
	parsedValue, err := strconv.Atoi(value)
	if err != nil {
		return 0, fmt.Errorf("invalid value")
	}
	return parsedValue, nil
}

// parsing to time
func (h *EarthquakeHandler) parsingToTime(value string) (time.Time, error) {
	parsedValue, err := time.Parse(time.DateOnly, value)
	if err != nil {
		return time.Time{}, fmt.Errorf("invalid value")
	}
	return parsedValue, nil
}

// === 參數驗證輔助方法 ===

// parseAndValidateLatitude 解析並驗證緯度 (-90 到 90)
func (h *EarthquakeHandler) parseAndValidateLatitude(queryValue, paramName string) (float64, error) {
	value, err := h.parsingToFloat(queryValue, 64)
	if err != nil {
		return 0, fmt.Errorf("%s must be a valid number", paramName)
	}

	if value < -90 || value > 90 {
		return 0, fmt.Errorf("%s must be between -90 and 90", paramName)
	}

	return value, nil
}

// parseAndValidateLongitude 解析並驗證經度 (-180 到 180)
func (h *EarthquakeHandler) parseAndValidateLongitude(queryValue, paramName string) (float64, error) {
	value, err := h.parsingToFloat(queryValue, 64)
	if err != nil {
		return 0, fmt.Errorf("%s must be a valid number", paramName)
	}

	if value < -180 || value > 180 {
		return 0, fmt.Errorf("%s must be between -180 and 180", paramName)
	}

	return value, nil
}

// parseAndValidatePositiveNumber 解析並驗證正數 (> 0)
func (h *EarthquakeHandler) parseAndValidatePositiveNumber(queryValue, paramName string) (float64, error) {
	value, err := h.parsingToFloat(queryValue, 64)
	if err != nil {
		return 0, fmt.Errorf("%s must be a valid number", paramName)
	}

	if value <= 0 {
		return 0, fmt.Errorf("%s must be greater than 0", paramName)
	}

	return value, nil
}

// parseAndValidateNonNegativeInt 解析並驗證非負整數 (>= 0)
func (h *EarthquakeHandler) parseAndValidateNonNegativeInt(queryValue, paramName string) (int, error) {
	value, err := h.parsingToInt(queryValue)
	if err != nil {
		return 0, fmt.Errorf("%s must be a valid integer", paramName)
	}

	if value < 0 {
		return 0, fmt.Errorf("%s must be greater than or equal to 0", paramName)
	}

	return value, nil
}

func (h *EarthquakeHandler) validateAndParseRegion(c *gin.Context) (Region, error) {
	region := Region{}

	if c.Query("region_name") != "" && c.Query("region_latitude") != "" && c.Query("region_longitude") != "" && c.Query("region_radius_km") != "" {
		region.Name = c.Query("region_name")
		latitude, err := h.parseAndValidateLatitude(c.Query("region_latitude"), "region_latitude")
		if err != nil {
			return region, fmt.Errorf("region_latitude must be a valid number")
		}
		longitude, err := h.parseAndValidateLongitude(c.Query("region_longitude"), "region_longitude")
		if err != nil {
			return region, fmt.Errorf("region_longitude must be a valid number")
		}
		radiusKM, err := h.parseAndValidatePositiveNumber(c.Query("region_radius_km"), "region_radius_km")
		if err != nil {
			return region, fmt.Errorf("region_radius_km must be a valid number")
		}

		region = Region{
			Name:      c.Query("region_name"),
			Latitude:  latitude,
			Longitude: longitude,
			RadiusKM:  radiusKM,
		}
	}

	return region, nil
}

func (h *EarthquakeHandler) validateAndParseTimeRange(c *gin.Context) (TimeRange, error) {
	timeRange := TimeRange{}

	if c.Query("start_date") != "" {
		startTime, err := h.parsingToTime(c.Query("start_date"))
		if err != nil {
			return timeRange, fmt.Errorf("start_date must be in YYYY-MM-DD format")
		}
		timeRange.StartDate = startTime
	}

	if c.Query("end_date") != "" {
		endTime, err := h.parsingToTime(c.Query("end_date"))
		if err != nil {
			return timeRange, fmt.Errorf("end_date must be in YYYY-MM-DD format")
		}
		timeRange.EndDate = endTime
	}

	return timeRange, nil
}
