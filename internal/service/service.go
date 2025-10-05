package service

// Re-export earthquake service module
// 這個檔案作為主入口，保持外部 API 的相容性

import "earthquake-visualization/internal/service/earthquake"

// === 主要服務介面 Re-export ===

// EarthquakeService 地震業務邏輯服務介面
type EarthquakeService = earthquake.EarthquakeService

// NewEarthquakeService 建立新的地震服務實例
var NewEarthquakeService = earthquake.NewEarthquakeService

// === 業務資料型別 Re-export ===

// 輸入資料型別
type CreateEarthquakeData = earthquake.CreateEarthquakeData
type UpdateEarthquakeData = earthquake.UpdateEarthquakeData

// 輸出資料型別
type EarthquakeDetail = earthquake.EarthquakeDetail
type NearbyEarthquakeResponse = earthquake.NearbyEarthquakeResponse
type EarthquakeSearchResponse = earthquake.EarthquakeSearchResponse
type TrendAnalysis = earthquake.TrendAnalysis
type EarthquakeStatistics = earthquake.EarthquakeStatistics

// 查詢選項型別
type DangerousEarthquakeOptions = earthquake.DangerousEarthquakeOptions
type NearbyEarthquakeOptions = earthquake.NearbyEarthquakeOptions
type SearchCriteria = earthquake.SearchCriteria
type StatisticsOptions = earthquake.StatisticsOptions

// 輔助型別
type TimeRange = earthquake.TimeRange
type Region = earthquake.Region
type TimePeriod = earthquake.TimePeriod
type TrendDataPoint = earthquake.TrendDataPoint
type NearbyStatistics = earthquake.NearbyStatistics
type SearchFacets = earthquake.SearchFacets
type MagnitudeRange = earthquake.MagnitudeRange
type DepthRange = earthquake.DepthRange
type LocationStats = earthquake.LocationStats
type FacetCount = earthquake.FacetCount
