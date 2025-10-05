package earthquake

import (
	"context"
	"fmt"

	"earthquake-visualization/internal/models"
)

// === 基本 CRUD 業務操作 ===

// CreateEarthquakeAlert 建立地震記錄並處理警報邏輯
func (s *earthquakeServiceImpl) CreateEarthquakeAlert(ctx context.Context, data CreateEarthquakeData) (*models.Earthquake, error) {

	if err := validateEarthquakeData(data); err != nil {
		return nil, fmt.Errorf("invalid earthquake data: %w", err)
	}

	earthquake := &models.Earthquake{
		EarthquakeID: data.EarthquakeID,
		DateTime:     data.DateTime,
		Latitude:     data.Latitude,
		Longitude:    data.Longitude,
		Depth:        data.Depth,
		Magnitude:    data.Magnitude,
		Location:     data.Location,
		Source:       data.Source,
	}

	if data.IntensityMax != nil {
		earthquake.IntensityMax = data.IntensityMax
	}

	err := s.repo.Create(ctx, earthquake)

	if err != nil {
		return nil, fmt.Errorf("failed to create earthquake: %w", err)
	}

	if earthquake.ID == 0 {
		return nil, fmt.Errorf("earthquake creation failed: no ID assigned by database")
	}

	if calculateDangerLevel(data.Magnitude, data.Depth) == "dangerous" {
		// TODO: 發送警報 - 現在使用結構化日誌記錄
		// 注意：這裡應該從 DI 容器注入 Logger，暫時使用 TODO 標記
		// s.logger.Warn("Dangerous earthquake detected",
		//     logger.String("earthquake_id", earthquake.EarthquakeID),
		//     logger.Float64("magnitude", earthquake.Magnitude),
		//     logger.Float64("depth", earthquake.Depth),
		//     logger.String("danger_level", "dangerous"),
		// )
	}

	return earthquake, nil
}

// GetEarthquakeById 根據 ID 獲取地震詳細資訊
func (s *earthquakeServiceImpl) GetEarthquakeById(ctx context.Context, id int) (*EarthquakeDetail, error) {

	if id <= 0 {
		return nil, fmt.Errorf("invalid earthquake id")
	}

	earthquake, err := s.repo.FindByID(ctx, id)

	if err != nil {
		return nil, fmt.Errorf("failed to get earthquake by id: %w", err)
	}

	if earthquake == nil {
		return nil, fmt.Errorf("earthquake not found")
	}

	dangerLevel := calculateDangerLevel(earthquake.Magnitude, earthquake.Depth)

	return &EarthquakeDetail{
		Earthquake:  earthquake,
		DangerLevel: dangerLevel,
	}, nil
}

// UpdateEarthquake 更新地震資訊
func (s *earthquakeServiceImpl) UpdateEarthquake(ctx context.Context, id int, data UpdateEarthquakeData) (*models.Earthquake, error) {
	if id <= 0 {
		return nil, fmt.Errorf("invalid earthquake id")
	}

	earthquake, err := s.repo.FindByID(ctx, id)

	if err != nil {
		return nil, fmt.Errorf("failed to get earthquake by id: %w", err)
	}

	if earthquake == nil {
		return nil, fmt.Errorf("earthquake not found")
	}

	updates := []struct {
		condition bool
		update    func()
	}{
		{data.DateTime != nil, func() { earthquake.DateTime = *data.DateTime }},
		{data.Latitude != nil, func() { earthquake.Latitude = *data.Latitude }},
		{data.Longitude != nil, func() { earthquake.Longitude = *data.Longitude }},
		{data.Depth != nil, func() { earthquake.Depth = *data.Depth }},
		{data.Magnitude != nil, func() { earthquake.Magnitude = *data.Magnitude }},
		{data.Location != nil, func() { earthquake.Location = *data.Location }},
		{data.IntensityMax != nil, func() { earthquake.IntensityMax = data.IntensityMax }},
		{data.Source != nil, func() { earthquake.Source = *data.Source }},
	}

	for _, update := range updates {
		if update.condition {
			update.update()
		}
	}

	err = s.repo.Update(ctx, earthquake)

	if err != nil {
		return nil, fmt.Errorf("failed to update earthquake: %w", err)
	}

	return earthquake, nil
}

// DeleteEarthquake 刪除地震記錄
func (s *earthquakeServiceImpl) DeleteEarthquake(ctx context.Context, id int) error {
	if id <= 0 {
		return fmt.Errorf("invalid earthquake id")
	}

	err := s.repo.Delete(ctx, id)

	if err != nil {
		return fmt.Errorf("failed to delete earthquake: %w", err)
	}

	return nil
}
