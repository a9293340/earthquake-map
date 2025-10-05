package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"earthquake-visualization/internal/database"
	"earthquake-visualization/internal/models"
	"earthquake-visualization/internal/repository"
)

// PostgreSQLEarthquakeRepository PostgreSQL 實作的地震資料存取
type PostgreSQLEarthquakeRepository struct {
	db *database.DB
}

// NewPostgreSQLEarthquakeRepository 建立新的 PostgreSQL 地震 Repository
func NewPostgreSQLEarthquakeRepository(db *database.DB) repository.EarthquakeRepository {
	return &PostgreSQLEarthquakeRepository{
		db: db,
	}
}

// 實作你想要的方法
func (r *PostgreSQLEarthquakeRepository) Create(ctx context.Context, earthquake *models.Earthquake) error {
	query := `
        INSERT INTO earthquakes (
            earthquake_id, datetime, latitude, longitude, depth,
            magnitude, location, intensity_max, source, created_at, updated_at
        ) VALUES (
            $1, $2, $3, $4, $5, $6, $7, $8, $9, NOW(), NOW()
        ) RETURNING id`

	// 處理 IntensityMax 指標型別
	var intensityMax any
	if earthquake.IntensityMax != nil {
		intensityMax = *earthquake.IntensityMax
	}

	// 執行查詢
	var newID int
	err := r.db.QueryRowContext(ctx, query,
		earthquake.EarthquakeID,
		earthquake.DateTime,
		earthquake.Latitude,
		earthquake.Longitude,
		earthquake.Depth,
		earthquake.Magnitude,
		earthquake.Location,
		intensityMax,
		earthquake.Source,
	).Scan(&newID)

	if err != nil {
		return fmt.Errorf("failed to create earthquake: %w", err)
	}

	// 更新結構體的 ID
	earthquake.ID = newID

	return nil
}

func (r *PostgreSQLEarthquakeRepository) FindByID(ctx context.Context, id int) (*models.Earthquake, error) {
	query := `
        SELECT id, earthquake_id, datetime, latitude, longitude, depth,
               magnitude, location, intensity_max, source, created_at, updated_at
        FROM earthquakes 
        WHERE id = $1`

	earthquake := &models.Earthquake{}
	var intensityMax sql.NullInt32

	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&earthquake.ID,
		&earthquake.EarthquakeID,
		&earthquake.DateTime,
		&earthquake.Latitude,
		&earthquake.Longitude,
		&earthquake.Depth,
		&earthquake.Magnitude,
		&earthquake.Location,
		&intensityMax,
		&earthquake.Source,
		&earthquake.CreatedAt,
		&earthquake.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil // 找不到記錄，返回 nil（不是錯誤）
		}
		return nil, fmt.Errorf("failed to find earthquake by ID %d: %w", id, err)
	}

	if intensityMax.Valid {
		value := int(intensityMax.Int32)
		earthquake.IntensityMax = &value
	}

	return earthquake, nil
}

func (r *PostgreSQLEarthquakeRepository) Update(ctx context.Context, earthquake *models.Earthquake) error {
	query := `
		UPDATE earthquakes SET
		earthquake_id = $1, datetime = $2, latitude = $3, longitude = $4, depth = $5,
		magnitude = $6, location = $7, intensity_max = $8, source = $9, updated_at = NOW()
		WHERE id = $10
	`
	var intensityMax any
	if earthquake.IntensityMax != nil {
		intensityMax = *earthquake.IntensityMax
	}

	result, err := r.db.ExecContext(ctx, query,
		earthquake.EarthquakeID,
		earthquake.DateTime,
		earthquake.Latitude,
		earthquake.Longitude,
		earthquake.Depth,
		earthquake.Magnitude,
		earthquake.Location,
		intensityMax,
		earthquake.Source,
		earthquake.ID,
	)

	if err != nil {
		return fmt.Errorf("failed to update earthquake: %w", err)
	}

	rowsAffected, err := result.RowsAffected()

	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}
	if rowsAffected == 0 {
		return fmt.Errorf("earthquake with ID %d not found", earthquake.ID)
	}

	return nil
}

func (r *PostgreSQLEarthquakeRepository) Delete(ctx context.Context, id int) error {
	query := `
		DELETE FROM earthquakes WHERE id = $1
	`

	result, err := r.db.ExecContext(ctx, query, id)

	if err != nil {
		return fmt.Errorf("failed to delete earthquake: %w", err)
	}

	rowsAffected, err := result.RowsAffected()

	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}
	if rowsAffected == 0 {
		return fmt.Errorf("earthquake with ID %d not found", id)
	}

	return nil
}

func (r *PostgreSQLEarthquakeRepository) FindAll(ctx context.Context, options models.FindOptions) ([]models.Earthquake, error) {
	query, args := buildQuery(options, false)

	rows, err := r.db.QueryContext(ctx, query, args...)

	if err != nil {
		return nil, fmt.Errorf("failed to find all earthquakes: %w", err)
	}

	defer rows.Close()

	earthquakes, err := r.scanEarthquakes(rows)

	if err != nil {
		return nil, fmt.Errorf("failed to scan earthquakes: %w", err)
	}

	return earthquakes, nil
}

func (r *PostgreSQLEarthquakeRepository) FindNearby(ctx context.Context, options models.NearbyOptions) ([]models.Earthquake, error) {
	if options.Latitude < -90 || options.Latitude > 90 {
		return nil, fmt.Errorf("latitude must be between -90 and 90")
	}

	if options.Longitude < -180 || options.Longitude > 180 {
		return nil, fmt.Errorf("longitude must be between -180 and 180")
	}
	if options.RadiusKM <= 0 {
		return nil, fmt.Errorf("radius must be greater than 0")
	}

	radiusInDegrees := options.RadiusKM / 111.32

	limit := options.Limit
	if limit <= 0 {
		limit = 20
	}

	query := `
        SELECT id, earthquake_id, datetime, latitude, longitude, depth,
               magnitude, location, intensity_max, source, created_at, updated_at
        FROM earthquakes 
        WHERE ST_DWithin(
            geom,
            ST_SetSRID(ST_Point($1, $2), 4326),
            $3
        )
        ORDER BY ST_Distance(
            geom,
            ST_SetSRID(ST_Point($1, $2), 4326)
        ) ASC
        LIMIT $4`

	rows, err := r.db.QueryContext(ctx, query, options.Latitude, options.Longitude, radiusInDegrees, limit)

	if err != nil {
		return nil, fmt.Errorf("failed to find nearby earthquakes: %w", err)
	}

	defer rows.Close()

	earthquakes, err := r.scanEarthquakes(rows)

	if err != nil {
		return nil, fmt.Errorf("failed to scan earthquakes: %w", err)
	}

	return earthquakes, nil
}

func (r *PostgreSQLEarthquakeRepository) FindByDateRange(ctx context.Context, startDate, endDate time.Time) ([]models.Earthquake, error) {
	query := `
		SELECT id, earthquake_id, datetime, latitude, longitude, depth,
		magnitude, location, intensity_max, source, created_at, updated_at
		FROM earthquakes
		WHERE datetime BETWEEN $1 AND $2
	`

	rows, err := r.db.QueryContext(ctx, query, startDate, endDate)

	if err != nil {
		return nil, fmt.Errorf("failed to find earthquakes by date range: %w", err)
	}

	defer rows.Close()

	earthquakes, err := r.scanEarthquakes(rows)

	if err != nil {
		return nil, fmt.Errorf("failed to scan earthquakes: %w", err)
	}

	return earthquakes, nil
}

func (r *PostgreSQLEarthquakeRepository) Count(ctx context.Context, options models.FindOptions) (int, error) {
	query, args := buildQuery(options, true)

	var count int
	err := r.db.QueryRowContext(ctx, query, args...).Scan(&count)

	if err != nil {
		return 0, fmt.Errorf("failed to count earthquakes: %w", err)
	}

	return count, nil
}

func (r *PostgreSQLEarthquakeRepository) GetStatsByDateRange(ctx context.Context, startDate, endDate time.Time) (*models.EarthquakeStats, error) {
	query := `
		SELECT COUNT(*) as total_count, AVG(magnitude) as average_magnitude, MAX(magnitude) as max_magnitude, MIN(magnitude) as min_magnitude
		FROM earthquakes
		WHERE datetime BETWEEN $1 AND $2
	`

	stats := &models.EarthquakeStats{}

	err := r.db.QueryRowContext(ctx, query, startDate, endDate).Scan(
		&stats.TotalCount,
		&stats.AverageMagnitude,
		&stats.MaxMagnitude,
		&stats.MinMagnitude,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to get stats by date range: %w", err)
	}

	return stats, nil
}

// 掃描地震資料
func (r *PostgreSQLEarthquakeRepository) scanEarthquakes(rows *sql.Rows) ([]models.Earthquake, error) {
	var earthquakes []models.Earthquake

	for rows.Next() {
		var earthquake models.Earthquake
		var intensityMax sql.NullInt32

		err := rows.Scan(
			&earthquake.ID,
			&earthquake.EarthquakeID,
			&earthquake.DateTime,
			&earthquake.Latitude,
			&earthquake.Longitude,
			&earthquake.Depth,
			&earthquake.Magnitude,
			&earthquake.Location,
			&intensityMax,
			&earthquake.Source,
			&earthquake.CreatedAt,
			&earthquake.UpdatedAt,
		)

		if err != nil {
			return nil, fmt.Errorf("failed to scan earthquake: %w", err)
		}

		if intensityMax.Valid {
			value := int(intensityMax.Int32)
			earthquake.IntensityMax = &value
		}

		earthquakes = append(earthquakes, earthquake)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate over rows: %w", err)
	}

	return earthquakes, nil
}

// 建構查詢字串
func buildQuery(options models.FindOptions, isCount bool) (string, []any) {
	query := ""

	if isCount {
		query = "SELECT COUNT(*) FROM earthquakes"
	} else {
		query = `
            SELECT id, earthquake_id, datetime, latitude, longitude, depth,
                   magnitude, location, intensity_max, source, created_at, updated_at
            FROM earthquakes`
	}

	var conditions []string // 收集所有 WHERE 條件
	var args []any
	argIndex := 1

	// 建構 WHERE 條件
	if options.MinMagnitude != nil {
		conditions = append(conditions, fmt.Sprintf("magnitude >= $%d", argIndex))
		args = append(args, *options.MinMagnitude)
		argIndex++
	}

	if options.MaxMagnitude != nil {
		conditions = append(conditions, fmt.Sprintf("magnitude <= $%d", argIndex))
		args = append(args, *options.MaxMagnitude)
		argIndex++
	}

	if options.StartDate != nil {
		conditions = append(conditions, fmt.Sprintf("datetime >= $%d", argIndex))
		args = append(args, *options.StartDate)
		argIndex++
	}

	if options.EndDate != nil {
		conditions = append(conditions, fmt.Sprintf("datetime <= $%d", argIndex))
		args = append(args, *options.EndDate)
		argIndex++
	}

	// 一次性加入 WHERE 子句
	if len(conditions) > 0 {
		query += " WHERE " + strings.Join(conditions, " AND ")
	}

	if !isCount {
		// 排序
		sortBy := "datetime"
		if options.SortBy != "" {
			sortBy = options.SortBy
		}

		sortOrder := "DESC"
		if options.SortOrder != "" {
			sortOrder = strings.ToUpper(options.SortOrder)
		}

		query += fmt.Sprintf(" ORDER BY %s %s", sortBy, sortOrder)

		// 分頁 - LIMIT
		limit := 20
		if options.Limit > 0 {
			limit = options.Limit
		}
		query += fmt.Sprintf(" LIMIT $%d", argIndex)
		args = append(args, limit)
		argIndex++

		// 分頁 - OFFSET
		if options.Offset > 0 {
			query += fmt.Sprintf(" OFFSET $%d", argIndex)
			args = append(args, options.Offset)
		}
	}

	return query, args
}

// BatchCreate 批次建立地震記錄
// @description 使用單一 SQL 語句高效插入多筆地震記錄，支援 UPSERT 處理重複資料
func (r *PostgreSQLEarthquakeRepository) BatchCreate(ctx context.Context, earthquakes []models.Earthquake) ([]models.Earthquake, error) {
	//
	// 實作步驟：
	// 1. 檢查輸入參數
	// 2. 建立批次 INSERT SQL
	// 3. 準備參數列表
	// 4. 執行批次插入
	// 5. 處理回傳結果
	//
	// SQL 範例：
	// INSERT INTO earthquakes (earthquake_id, datetime, latitude, longitude, depth, magnitude, location, intensity_max, source)
	// VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9),
	//        ($10, $11, $12, $13, $14, $15, $16, $17, $18),
	//        ($19, $20, $21, $22, $23, $24, $25, $26, $27)
	// ON CONFLICT (earthquake_id) DO UPDATE SET
	//    magnitude = EXCLUDED.magnitude,
	//    updated_at = NOW()
	// RETURNING id, earthquake_id, datetime, latitude, longitude, depth, magnitude, location, intensity_max, source, created_at, updated_at;
	//
	// 思考問題：
	// - 如何動態建立 VALUES 子句？
	// - 如何處理參數綁定？
	// - 如何處理 RETURNING 結果？
	// - 如何處理空列表？

	if len(earthquakes) == 0 {
		return []models.Earthquake{}, nil
	}

	baseQuery := `INSERT INTO earthquakes (earthquake_id, datetime, latitude, longitude, depth, magnitude, location, intensity_max, source, geom) VALUES `
	valuePlaceHolders := make([]string, len(earthquakes))
	args := make([]any, 0, len(earthquakes)*10) // 10 個欄位 (加入 geom)
	for i, earthquake := range earthquakes {
		valuePlaceHolders[i] = fmt.Sprintf("($%d, $%d, $%d, $%d, $%d, $%d, $%d, $%d, $%d, ST_SetSRID(ST_MakePoint($%d, $%d), 4326))",
			i*10+1, i*10+2, i*10+3, i*10+4, i*10+5, i*10+6, i*10+7, i*10+8, i*10+9, i*10+4, i*10+3) // longitude, latitude

		// 處理 IntensityMax 指標型別
		var intensityMax any
		if earthquake.IntensityMax != nil {
			intensityMax = *earthquake.IntensityMax
		}

		args = append(args, earthquake.EarthquakeID, earthquake.DateTime, earthquake.Latitude, earthquake.Longitude, earthquake.Depth, earthquake.Magnitude, earthquake.Location, intensityMax, earthquake.Source)
	}

	query := baseQuery + strings.Join(valuePlaceHolders, ",")
	query += ` ON CONFLICT (earthquake_id) DO UPDATE SET 
    magnitude = EXCLUDED.magnitude,
    location = EXCLUDED.location,
    intensity_max = EXCLUDED.intensity_max,
    updated_at = NOW()`
	query += ` RETURNING id, earthquake_id, datetime, latitude, longitude, depth, magnitude, location, intensity_max, source, created_at, updated_at`

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to batch create earthquakes: %w", err)
	}
	defer rows.Close()

	return r.scanEarthquakes(rows)
}
