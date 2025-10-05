package earthquake

import (
	"fmt"
	"math"
	"sort"
	"time"

	"earthquake-visualization/internal/models"
)

// === 計算相關函數 ===

// calculateDangerLevel 計算地震危險等級
func calculateDangerLevel(magnitude float64, depth float64) string {
	if magnitude >= 5.0 && depth <= 50.0 {
		return "dangerous"
	} else if magnitude >= 4.0 && depth <= 100.0 {
		return "warning"
	}
	return "safe"
}

// calculateDistance 計算兩點之間的距離（使用 Haversine 公式）
func calculateDistance(userLatitude float64, userLongitude float64, earthquakeLatitude float64, earthquakeLongitude float64) float64 {
	earthquakeLatitude = math.Pi / 180 * earthquakeLatitude
	earthquakeLongitude = math.Pi / 180 * earthquakeLongitude
	userLatitude = math.Pi / 180 * userLatitude
	userLongitude = math.Pi / 180 * userLongitude

	deltaLatitude := userLatitude - earthquakeLatitude
	deltaLongitude := userLongitude - earthquakeLongitude

	distance := math.Sin(deltaLatitude/2)*math.Sin(deltaLatitude/2) + math.Cos(userLatitude)*math.Cos(earthquakeLatitude)*math.Sin(deltaLongitude/2)*math.Sin(deltaLongitude/2)

	return 2 * math.Asin(math.Sqrt(distance)) * 6371
}

// calculateDistanceByType 計算距離的平均值、最近值或最遠值
func calculateDistanceByType(earthquakes []EarthquakeDetail, distanceType string) float64 {
	switch distanceType {
	case "average":
		totalDistance := 0.0
		count := 0
		for _, earthquake := range earthquakes {
			if earthquake.DistanceFromUser != nil {
				totalDistance += *earthquake.DistanceFromUser
			}
			count++
		}
		if count > 0 {
			return totalDistance / float64(count)
		}
		return 0
	case "closest":
		closestDistance := math.MaxFloat64
		for _, earthquake := range earthquakes {
			if earthquake.DistanceFromUser != nil && *earthquake.DistanceFromUser < closestDistance {
				closestDistance = *earthquake.DistanceFromUser
			}
		}
		return closestDistance
	case "farthest":
		farthestDistance := 0.0
		for _, earthquake := range earthquakes {
			if earthquake.DistanceFromUser != nil && *earthquake.DistanceFromUser > farthestDistance {
				farthestDistance = *earthquake.DistanceFromUser
			}
		}
		return farthestDistance
	}
	return 0
}

// calculateEstimatedIntensityAdvanced 計算預估震度（考慮深度影響）
func calculateEstimatedIntensityAdvanced(magnitude float64, distanceKM float64, depth float64) int {
	if distanceKM <= 0 {
		distanceKM = 1
	}

	// 考慮深度的影響
	// 震源距離 = sqrt(水平距離² + 深度²)
	hypoDistance := math.Sqrt(distanceKM*distanceKM + depth*depth)

	// 修正的震度公式
	intensity := magnitude - 3.0*math.Log10(hypoDistance) + 1.5

	// 深度修正：淺層地震震度較強
	if depth < 30 {
		intensity += 0.5
	} else if depth > 100 {
		intensity -= 0.3
	}

	intensityInt := int(math.Round(intensity))

	// 限制範圍
	if intensityInt < 0 {
		return 0
	}
	if intensityInt > 7 {
		return 7
	}

	return intensityInt
}

// calculateAverageMagnitude 計算平均規模
func calculateAverageMagnitude(earthquakes []models.Earthquake) float64 {
	total := 0.0
	for _, eq := range earthquakes {
		total += eq.Magnitude
	}
	return total / float64(len(earthquakes))
}

// === 驗證相關函數 ===

// validateEarthquakeData 驗證地震資料
func validateEarthquakeData(data CreateEarthquakeData) error {
	if data.EarthquakeID == "" {
		return fmt.Errorf("earthquake_id is required")
	}

	if data.DateTime.IsZero() {
		return fmt.Errorf("datetime is required")
	}

	if data.Latitude < -90 || data.Latitude > 90 {
		return fmt.Errorf("latitude must be between -90 and 90")
	}

	if data.Longitude < -180 || data.Longitude > 180 {
		return fmt.Errorf("longitude must be between -180 and 180")
	}

	if data.Depth < 0 {
		return fmt.Errorf("depth must be greater than 0")
	}

	if data.Magnitude < 0 || data.Magnitude > 10 {
		return fmt.Errorf("magnitude must be between 0 and 10")
	}

	if data.Location == "" {
		return fmt.Errorf("location is required")
	}

	if data.Source == "" {
		return fmt.Errorf("source is required")
	}

	return nil
}

// === 趨勢分析相關函數 ===

// groupByInterval 根據間隔類型分組
func groupByInterval(earthquakes []models.Earthquake, interval string) map[string][]models.Earthquake {
	groups := make(map[string][]models.Earthquake)
	for _, eq := range earthquakes {
		var key string
		switch interval {
		case "daily":
			key = eq.DateTime.Format("2006-01-02")
		case "weekly":
			year, week := eq.DateTime.ISOWeek()
			key = fmt.Sprintf("%d-W%02d", year, week)
		case "monthly":
			key = eq.DateTime.Format("2006-01")
		}

		groups[key] = append(groups[key], eq)
	}

	return groups
}

// calculateDataPoints 計算每個時間點的統計資料
func calculateDataPoints(groups map[string][]models.Earthquake, interval string) []TrendDataPoint {
	var dataPoints []TrendDataPoint

	for dateKey, earthquakes := range groups {
		if len(earthquakes) == 0 {
			continue
		}

		parseDate := func(dateKey, interval string) (time.Time, error) {
			switch interval {
			case "daily":
				return time.Parse("2006-01-02", dateKey)
			case "weekly":
				// 週格式比較複雜，先用簡化版本
				return time.Parse("2006-W02", dateKey)
			case "monthly":
				return time.Parse("2006-01", dateKey)
			default:
				return time.Time{}, fmt.Errorf("invalid interval: %s", interval)
			}
		}

		// 解析日期
		date, _ := parseDate(dateKey, interval)

		// 計算統計
		count := len(earthquakes)
		var totalMagnitude, maxMagnitude float64

		for _, eq := range earthquakes {
			totalMagnitude += eq.Magnitude
			if eq.Magnitude > maxMagnitude {
				maxMagnitude = eq.Magnitude
			}
		}

		avgMagnitude := totalMagnitude / float64(count)

		dataPoints = append(dataPoints, TrendDataPoint{
			Date:             date,
			EarthquakeCount:  count,
			AverageMagnitude: avgMagnitude,
			MaxMagnitude:     maxMagnitude,
		})
	}

	// 按日期排序
	sort.Slice(dataPoints, func(i, j int) bool {
		return dataPoints[i].Date.Before(dataPoints[j].Date)
	})

	return dataPoints
}

// calculateTrendDirection 簡單的線性趨勢分析
func calculateTrendDirection(dataPoints []TrendDataPoint) string {
	if len(dataPoints) < 2 {
		return "stable"
	}

	// 計算地震數量的趨勢
	firstHalf := dataPoints[:len(dataPoints)/2]
	secondHalf := dataPoints[len(dataPoints)/2:]

	firstAvg := calculateAverage(firstHalf)
	secondAvg := calculateAverage(secondHalf)

	diff := secondAvg - firstAvg
	threshold := firstAvg * 0.1 // 10% 變化閾值

	if diff > threshold {
		return "increasing"
	} else if diff < -threshold {
		return "decreasing"
	} else {
		return "stable"
	}
}

// calculateAverage 計算平均值
func calculateAverage(dataPoints []TrendDataPoint) float64 {
	total := 0.0
	for _, point := range dataPoints {
		total += float64(point.EarthquakeCount)
	}
	return total / float64(len(dataPoints))
}

// generateInsights 生成業務洞察
func generateInsights(analysis *TrendAnalysis) []string {
	var insights []string

	// 總體活動水平
	if analysis.TotalEarthquakes > 100 {
		insights = append(insights, "該區域地震活動頻繁，需要持續監控")
	}

	// 趨勢洞察
	switch analysis.TrendDirection {
	case "increasing":
		insights = append(insights, "地震活動呈現上升趨勢，建議加強防災準備")
	case "decreasing":
		insights = append(insights, "地震活動呈現下降趨勢，但仍需保持警戒")
	case "stable":
		insights = append(insights, "地震活動相對穩定")
	}

	// 規模洞察
	if analysis.AverageMagnitude > 4.0 {
		insights = append(insights, "平均規模較高，需要關注強震風險")
	}

	return insights
}
