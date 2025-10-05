package earthquake

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"earthquake-visualization/internal/models"
)

// === 業務查詢操作 ===

// GetDangerousEarthquakes 獲取危險等級的地震
func (s *earthquakeServiceImpl) GetDangerousEarthquakes(ctx context.Context, options DangerousEarthquakeOptions) ([]EarthquakeDetail, error) {
	if options.MinMagnitude < 0 {
		return nil, fmt.Errorf("min_magnitude must be greater than 0")
	}

	if options.MaxDepth < 0 {
		return nil, fmt.Errorf("max_depth must be greater than 0")
	}

	limit := options.Limit
	if limit <= 0 {
		limit = 20
	}

	repoOptions := models.FindOptions{
		MinMagnitude: &options.MinMagnitude,
		Limit:        limit,
	}

	if options.TimeRange != nil {
		repoOptions.StartDate = &options.TimeRange.StartDate
		repoOptions.EndDate = &options.TimeRange.EndDate
	}

	earthquakes, err := s.repo.FindAll(ctx, repoOptions)

	if err != nil {
		return nil, fmt.Errorf("failed to find dangerous earthquakes: %w", err)
	}

	earthquakeDetails := make([]EarthquakeDetail, 0)
	for _, earthquake := range earthquakes {
		if earthquake.Depth > options.MaxDepth {
			continue
		}
		dangerLevel := calculateDangerLevel(earthquake.Magnitude, earthquake.Depth)
		detail := EarthquakeDetail{
			Earthquake:  &earthquake,
			DangerLevel: dangerLevel,
		}
		if options.Region != nil {
			distance := calculateDistance(options.Region.Latitude, options.Region.Longitude, earthquake.Latitude, earthquake.Longitude)
			if distance > options.Region.RadiusKM {
				continue
			}
			detail.DistanceFromUser = &distance
		}

		if dangerLevel == "dangerous" {
			earthquakeDetails = append(earthquakeDetails, detail)
		}

	}

	return earthquakeDetails, nil
}

// GetNearbyEarthquakes 獲取附近的地震（含業務邏輯處理）
func (s *earthquakeServiceImpl) GetNearbyEarthquakes(ctx context.Context, options NearbyEarthquakeOptions) (*NearbyEarthquakeResponse, error) {
	if options.UserLatitude < -90 || options.UserLatitude > 90 {
		return nil, fmt.Errorf("user latitude must be between -90 and 90")
	}

	if options.UserLongitude < -180 || options.UserLongitude > 180 {
		return nil, fmt.Errorf("user longitude must be between -180 and 180")
	}

	if options.RadiusKM <= 0 {
		return nil, fmt.Errorf("radius must be greater than 0")
	}

	limit := options.Limit
	if limit <= 0 {
		limit = 20
	}

	repoOptions := models.NearbyOptions{
		Latitude:  options.UserLatitude,
		Longitude: options.UserLongitude,
		RadiusKM:  options.RadiusKM,
		Limit:     limit,
	}

	earthquakes, err := s.repo.FindNearby(ctx, repoOptions)

	if err != nil {
		return nil, fmt.Errorf("failed to find nearby earthquakes: %w", err)
	}

	dangerCount := 0
	earthquakeDetails := make([]EarthquakeDetail, 0)
	for _, earthquake := range earthquakes {
		distance := calculateDistance(options.UserLatitude, options.UserLongitude, earthquake.Latitude, earthquake.Longitude)
		dangerLevel := calculateDangerLevel(earthquake.Magnitude, earthquake.Depth)

		estimatedIntensity := calculateEstimatedIntensityAdvanced(earthquake.Magnitude, distance, earthquake.Depth)

		detail := EarthquakeDetail{
			Earthquake:         &earthquake,
			DangerLevel:        dangerLevel,
			DistanceFromUser:   &distance,
			EstimatedIntensity: &estimatedIntensity,
		}

		if dangerLevel == "dangerous" {
			dangerCount++
		}
		earthquakeDetails = append(earthquakeDetails, detail)
	}

	response := &NearbyEarthquakeResponse{
		Earthquakes:    earthquakeDetails,
		TotalCount:     len(earthquakes),
		DangerousCount: dangerCount,
	}

	if options.IncludeStats {
		response.Statistics = &NearbyStatistics{
			AverageDistance:  calculateDistanceByType(earthquakeDetails, "average"),
			ClosestDistance:  calculateDistanceByType(earthquakeDetails, "closest"),
			FarthestDistance: calculateDistanceByType(earthquakeDetails, "farthest"),
		}
	}

	return response, nil
}

// SearchEarthquakes 根據條件搜尋地震
func (s *earthquakeServiceImpl) SearchEarthquakes(ctx context.Context, criteria SearchCriteria) (*EarthquakeSearchResponse, error) {
	if criteria.Limit <= 0 {
		criteria.Limit = 20
	}

	if criteria.Offset < 0 {
		criteria.Offset = 0
	}

	validSortBy := map[string]bool{
		"datetime":  true,
		"magnitude": true,
		"depth":     true,
		"location":  true,
	}

	if criteria.SortBy != "" && !validSortBy[criteria.SortBy] {
		return nil, fmt.Errorf("invalid sort_by value: %s", criteria.SortBy)
	}

	totalCount, err := s.repo.Count(ctx, criteria.FindOptions)

	if err != nil {
		return nil, fmt.Errorf("failed to count earthquakes: %w", err)
	}

	earthquakes, err := s.repo.FindAll(ctx, criteria.FindOptions)

	if err != nil {
		return nil, fmt.Errorf("failed to find earthquakes: %w", err)
	}

	earthquakeDetails := make([]EarthquakeDetail, 0)
	for _, earthquake := range earthquakes {
		if criteria.LocationKeyword != "" {
			validateIsLocationInRegion := strings.Contains(strings.ToLower(earthquake.Location), strings.ToLower(criteria.LocationKeyword))
			if !validateIsLocationInRegion {
				continue
			}
		}

		dangerLevel := calculateDangerLevel(earthquake.Magnitude, earthquake.Depth)

		if len(criteria.DangerLevelFilter) > 0 {
			if !slices.Contains(criteria.DangerLevelFilter, dangerLevel) {
				continue
			}
		}

		detail := EarthquakeDetail{
			Earthquake:  &earthquake,
			DangerLevel: dangerLevel,
		}

		earthquakeDetails = append(earthquakeDetails, detail)
	}

	page := (criteria.Offset / criteria.Limit) + 1

	response := &EarthquakeSearchResponse{
		Earthquakes: earthquakeDetails,
		TotalCount:  totalCount,
		Page:        page,
		PageSize:    criteria.Limit,
	}

	return response, nil
}
