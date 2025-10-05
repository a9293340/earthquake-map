package crawler

import (
	"testing"
	"time"
)

func TestEstimateIntensity(t *testing.T) {
	// 建立測試用的震度估算器
	estimator := NewIntensityEstimator(defaultIntensityRanges)

	// 測試案例
	testCases := []struct {
		name           string
		magnitude      float64
		expectedResult *int
		expectError    bool
	}{
		{
			name:           "微震 - 規模 1.5",
			magnitude:      1.5,
			expectedResult: intPtr(1),
			expectError:    false,
		},
		{
			name:           "中震 - 規模 4.0 (邊界測試)",
			magnitude:      4.0,
			expectedResult: intPtr(4),
			expectError:    false,
		},
		{
			name:           "烈震 - 規模 6.5",
			magnitude:      6.5,
			expectedResult: intPtr(6),
			expectError:    false,
		},
		{
			name:           "容差測試 - 規模 3.9999999",
			magnitude:      3.9999999,
			expectedResult: intPtr(3),
			expectError:    false,
		},
		{
			name:           "負數規模 - 應該錯誤",
			magnitude:      -1.0,
			expectedResult: nil,
			expectError:    true,
		},
		{
			name:           "超大規模 - 應該錯誤",
			magnitude:      15.0,
			expectedResult: nil,
			expectError:    true,
		},
	}

	// 執行測試
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result, err := estimator.EstimateIntensity(tc.magnitude)

			// 檢查錯誤預期
			if tc.expectError {
				if err == nil {
					t.Errorf("預期會有錯誤，但沒有收到錯誤")
				}
				return
			}

			// 檢查沒有意外錯誤
			if err != nil {
				t.Errorf("未預期的錯誤: %v", err)
				return
			}

			// 檢查結果
			if result == nil && tc.expectedResult != nil {
				t.Errorf("預期結果 %d，但得到 nil", *tc.expectedResult)
			} else if result != nil && tc.expectedResult == nil {
				t.Errorf("預期 nil，但得到 %d", *result)
			} else if result != nil && tc.expectedResult != nil && *result != *tc.expectedResult {
				t.Errorf("預期結果 %d，但得到 %d", *tc.expectedResult, *result)
			}
		})
	}
}

// 輔助函數：建立 int 指標
func intPtr(i int) *int {
	return &i
}

func TestMapBatchToCreateEarthquakeData(t *testing.T) {
	// 建立測試用的 mapper
	estimator := NewIntensityEstimator(defaultIntensityRanges)
	mapper := NewEarthquakeMapper(estimator)

	// 準備測試資料：包含正常和異常資料
	testEvents := []ValidEarthquakeEvent{
		{
			USGSEventID: "event1",
			DateTime:    time.Now(),
			Latitude:    34.0,
			Longitude:   -118.0,
			Depth:       10.0,
			Magnitude:   4.5, // 正常規模
			Location:    "Los Angeles",
			Source:      "USGS",
		},
		{
			USGSEventID: "event2",
			DateTime:    time.Now(),
			Latitude:    35.0,
			Longitude:   -119.0,
			Depth:       15.0,
			Magnitude:   -1.0, // 異常規模，會導致轉換失敗
			Location:    "Invalid Location",
			Source:      "USGS",
		},
		{
			USGSEventID: "event3",
			DateTime:    time.Now(),
			Latitude:    36.0,
			Longitude:   -120.0,
			Depth:       20.0,
			Magnitude:   5.2, // 正常規模
			Location:    "San Francisco",
			Source:      "USGS",
		},
	}

	// 執行批次轉換
	successResults, mapErrors, err := mapper.MapBatchToCreateEarthquakeData(testEvents)

	// 檢查沒有系統錯誤
	if err != nil {
		t.Errorf("未預期的系統錯誤: %v", err)
	}

	// 檢查成功結果數量
	expectedSuccessCount := 2 // event1 和 event3 應該成功
	if len(successResults) != expectedSuccessCount {
		t.Errorf("預期成功 %d 筆，實際 %d 筆", expectedSuccessCount, len(successResults))
	}

	// 檢查錯誤結果數量
	expectedErrorCount := 1 // event2 應該失敗
	if len(mapErrors) != expectedErrorCount {
		t.Errorf("預期錯誤 %d 筆，實際 %d 筆", expectedErrorCount, len(mapErrors))
	}

	// 檢查錯誤詳細資訊
	if len(mapErrors) > 0 {
		firstError := mapErrors[0]
		if firstError.Index != 1 { // event2 是索引 1
			t.Errorf("預期錯誤索引 1，實際 %d", firstError.Index)
		}
		if firstError.ErrorType != "MapToCreateEarthquakeData" {
			t.Errorf("預期錯誤類型 'MapToCreateEarthquakeData'，實際 '%s'", firstError.ErrorType)
		}
	}

	// 檢查成功結果的內容
	if len(successResults) >= 2 {
		// 第一個成功結果應該是 event1
		if successResults[0].EarthquakeID != "event1" {
			t.Errorf("預期第一個成功結果是 event1，實際 %s", successResults[0].EarthquakeID)
		}
		// 第二個成功結果應該是 event3
		if successResults[1].EarthquakeID != "event3" {
			t.Errorf("預期第二個成功結果是 event3，實際 %s", successResults[1].EarthquakeID)
		}
	}
}
