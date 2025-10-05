package earthquake

import (
	"context"
	"fmt"

	"earthquake-visualization/internal/models"
)

// === 業務統計操作 ===

// AnalyzeSeismicTrends 分析地震趨勢
func (s *earthquakeServiceImpl) AnalyzeSeismicTrends(ctx context.Context, region Region, period TimePeriod) (*TrendAnalysis, error) {
	// 時間範圍驗證
	if period.EndDate.Before(period.StartDate) {
		return nil, fmt.Errorf("end date must be after start date")
	}

	// 間隔類型驗證
	validIntervals := map[string]bool{
		"daily": true, "weekly": true, "monthly": true,
	}
	if !validIntervals[period.Interval] {
		return nil, fmt.Errorf("invalid interval: %s", period.Interval)
	}

	// 區域參數驗證
	if region.RadiusKM <= 0 {
		return nil, fmt.Errorf("radius must be greater than 0")
	}

	nearbyOptions := models.NearbyOptions{
		Latitude:  region.Latitude,
		Longitude: region.Longitude,
		RadiusKM:  region.RadiusKM,
		Limit:     1000,
	}

	earthquakes, err := s.repo.FindNearby(ctx, nearbyOptions)

	if err != nil {
		return nil, fmt.Errorf("failed to find nearby earthquakes: %w", err)
	}
	var filteredEarthquakes []models.Earthquake
	for _, eq := range earthquakes {
		if eq.DateTime.After(period.StartDate) && eq.DateTime.Before(period.EndDate) {
			filteredEarthquakes = append(filteredEarthquakes, eq)
		}
	}

	groups := groupByInterval(filteredEarthquakes, period.Interval)

	dataPoints := calculateDataPoints(groups, period.Interval)

	trendDirection := calculateTrendDirection(dataPoints)

	analysis := &TrendAnalysis{
		TotalEarthquakes: len(filteredEarthquakes),
		DataPoints:       dataPoints,
		TrendDirection:   trendDirection,
		AverageMagnitude: calculateAverageMagnitude(filteredEarthquakes),
		Period:           period,
	}

	analysis.Insights = generateInsights(analysis)

	return analysis, nil
}

// GetEarthquakeStatistics 獲取地震統計資料
func (s *earthquakeServiceImpl) GetEarthquakeStatistics(ctx context.Context, options StatisticsOptions) (*EarthquakeStatistics, error) {

	if options.TimeRange.EndDate.Before(options.TimeRange.StartDate) {
		return nil, fmt.Errorf("end date must be after start date")
	}

	if options.GroupBy != "magnitude" && options.GroupBy != "depth" && options.GroupBy != "location" {
		return nil, fmt.Errorf("invalid group_by value: %s", options.GroupBy)
	}

	findOptions := models.FindOptions{
		StartDate: &options.TimeRange.StartDate,
		EndDate:   &options.TimeRange.EndDate,
	}

	earthquakes, err := s.repo.FindAll(ctx, findOptions)

	if err != nil {
		return nil, fmt.Errorf("failed to find earthquakes: %w", err)
	}
	stats, err := s.repo.GetStatsByDateRange(ctx, options.TimeRange.StartDate, options.TimeRange.EndDate)

	if err != nil {
		return nil, fmt.Errorf("failed to get stats by date range: %w", err)
	}
	safeCount, dangerousCount := calculateSafeAndDangerousCount(earthquakes)

	earthquakeStats := &EarthquakeStatistics{
		EarthquakeStats: stats,
		DangerousCount:  dangerousCount,
		SafeCount:       safeCount,
	}

	if options.IncludeDetails {
		earthquakeStats.MagnitudeDistribution = generateMagnitudeDistribution(earthquakes)
		earthquakeStats.DepthDistribution = generateDepthDistribution(earthquakes)
		earthquakeStats.LocationDistribution = generateLocationDistribution(earthquakes)
		return earthquakeStats, nil
	} else {
		switch options.GroupBy {
		case "magnitude":
			earthquakeStats.MagnitudeDistribution = generateMagnitudeDistribution(earthquakes)
		case "depth":
			earthquakeStats.DepthDistribution = generateDepthDistribution(earthquakes)
		case "location":
			earthquakeStats.LocationDistribution = generateLocationDistribution(earthquakes)
		}

		return earthquakeStats, nil
	}
}

// === 統計輔助函數 ===

// generateLocationDistribution 生成地點分布
func generateLocationDistribution(earthquakes []models.Earthquake) []LocationStats {
	distribution := make(map[string]int)
	for _, eq := range earthquakes {
		distribution[eq.Location]++
	}

	var result []LocationStats
	for location, count := range distribution {
		result = append(result, LocationStats{Location: location, Count: count})
	}

	return result
}

// generateDepthDistribution 生成深度分布
func generateDepthDistribution(earthquakes []models.Earthquake) []DepthRange {
	distribution := []DepthRange{
		{Range: "0-10", Count: 0},
		{Range: "10-50", Count: 0},
		{Range: "50-100", Count: 0},
		{Range: "100+", Count: 0},
	}

	for _, eq := range earthquakes {
		if eq.Depth >= 0 && eq.Depth < 10 {
			distribution[0].Count++
		} else if eq.Depth >= 10 && eq.Depth < 50 {
			distribution[1].Count++
		} else if eq.Depth >= 50 && eq.Depth < 100 {
			distribution[2].Count++
		} else {
			distribution[3].Count++
		}
	}

	return distribution
}

// generateMagnitudeDistribution 生成規模分布
func generateMagnitudeDistribution(earthquakes []models.Earthquake) []MagnitudeRange {
	distribution := []MagnitudeRange{
		{Range: "0-2", Count: 0},
		{Range: "2-4", Count: 0},
		{Range: "4-6", Count: 0},
		{Range: "6-8", Count: 0},
		{Range: "8+", Count: 0},
	}

	for _, eq := range earthquakes {
		if eq.Magnitude >= 0 && eq.Magnitude < 2 {
			distribution[0].Count++
		} else if eq.Magnitude >= 2 && eq.Magnitude < 4 {
			distribution[1].Count++
		} else if eq.Magnitude >= 4 && eq.Magnitude < 6 {
			distribution[2].Count++
		} else if eq.Magnitude >= 6 && eq.Magnitude < 8 {
			distribution[3].Count++
		} else {
			distribution[4].Count++
		}
	}

	return distribution
}

// calculateSafeAndDangerousCount 計算安全和危險等級的地震數量
func calculateSafeAndDangerousCount(earthquakes []models.Earthquake) (int, int) {
	safeCount := 0
	dangerousCount := 0
	for _, eq := range earthquakes {
		if calculateDangerLevel(eq.Magnitude, eq.Depth) == "safe" {
			safeCount++
		} else if calculateDangerLevel(eq.Magnitude, eq.Depth) == "dangerous" {
			dangerousCount++
		}
	}
	return safeCount, dangerousCount
}
