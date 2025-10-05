# Handler 驗證邏輯重構筆記

## 📋 重構概述

**重構目標**: 將 Earthquake Handler 中重複的參數驗證邏輯提取為可重用的輔助方法，提升代碼可維護性和一致性。

**重構範圍**:

- `GetDangerousEarthquakes` 方法
- `GetNearbyEarthquakes` 方法
- 新增 4 個驗證輔助方法

**完成時間**: 2025/01/27

---

## 🎯 重構前的問題分析

### 1. 語義不清晰的問題

```go
// ❌ 問題代碼：語義不對，magnitude 不是座標
minMagnitude, err := h.parseAndValidateCoordinate(c.Query("min_magnitude"), "min_magnitude", false)

// ❌ 問題代碼：false 參數不直觀
regionLongitude, err := h.parseAndValidateCoordinate(c.Query("region_longitude"), "region_longitude", false)
```

### 2. 重複的驗證邏輯

```go
// 每個座標驗證都需要 8-10 行重複代碼
regionLatitude, err := h.parsingToFloat(c.Query("region_latitude"), 64)
if err != nil {
    c.JSON(400, ErrorResponse{Error: "Invalid region_latitude"})
    return
}
if regionLatitude < -90 || regionLatitude > 90 {
    h.logger.Warn("region_latitude must be between -90 and 90")
    c.JSON(400, ErrorResponse{Error: "region_latitude must be between -90 and 90"})
    return
}
```

### 3. 錯誤訊息不一致

```go
// 硬編碼的錯誤訊息，難以維護
c.JSON(400, ErrorResponse{Error: "Invalid min_magnitude"})
c.JSON(400, ErrorResponse{Error: "Invalid region_latitude"})
```

---

## 🛠️ 重構解決方案

### 1. 創建語義清晰的驗證方法

#### `parseAndValidateLatitude` - 緯度驗證

```go
// parseAndValidateLatitude 解析並驗證緯度 (-90 到 90)
func (h *EarthquakeHandler) parseAndValidateLatitude(queryValue, paramName string) (float64, error) {
    value, err := h.parsingToFloat(queryValue, 64)
    if err != nil {
        h.logger.Warn("Failed to parse latitude", logger.String("param_name", paramName), logger.Error(err))
        return 0, fmt.Errorf("%s must be a valid number", paramName)
    }

    if value < -90 || value > 90 {
        h.logger.Warn("Latitude out of range", logger.String("param_name", paramName), logger.Float64("value", value))
        return 0, fmt.Errorf("%s must be between -90 and 90", paramName)
    }

    return value, nil
}
```

**設計原則**:

- ✅ **單一職責**: 只處理緯度驗證
- ✅ **語義明確**: 方法名直接說明功能
- ✅ **具體錯誤**: 錯誤訊息包含參數名和具體要求

#### `parseAndValidateLongitude` - 經度驗證

```go
// parseAndValidateLongitude 解析並驗證經度 (-180 到 180)
func (h *EarthquakeHandler) parseAndValidateLongitude(queryValue, paramName string) (float64, error) {
    value, err := h.parsingToFloat(queryValue, 64)
    if err != nil {
        h.logger.Warn("Failed to parse longitude", logger.String("param_name", paramName), logger.Error(err))
        return 0, fmt.Errorf("%s must be a valid number", paramName)
    }

    if value < -180 || value > 180 {
        h.logger.Warn("Longitude out of range", logger.String("param_name", paramName), logger.Float64("value", value))
        return 0, fmt.Errorf("%s must be between -180 and 180", paramName)
    }

    return value, nil
}
```

#### `parseAndValidatePositiveNumber` - 正數驗證

```go
// parseAndValidatePositiveNumber 解析並驗證正數 (> 0)
func (h *EarthquakeHandler) parseAndValidatePositiveNumber(queryValue, paramName string) (float64, error) {
    value, err := h.parsingToFloat(queryValue, 64)
    if err != nil {
        h.logger.Warn("Failed to parse positive number", logger.String("param_name", paramName), logger.Error(err))
        return 0, fmt.Errorf("%s must be a valid number", paramName)
    }

    if value <= 0 {
        h.logger.Warn("Number must be positive", logger.String("param_name", paramName), logger.Float64("value", value))
        return 0, fmt.Errorf("%s must be greater than 0", paramName)
    }

    return value, nil
}
```

**適用場景**: `min_magnitude`, `max_depth`, `region_radius_km`, `radius_km`

#### `parseAndValidateNonNegativeInt` - 非負整數驗證

```go
// parseAndValidateNonNegativeInt 解析並驗證非負整數 (>= 0)
func (h *EarthquakeHandler) parseAndValidateNonNegativeInt(queryValue, paramName string) (int, error) {
    value, err := h.parsingToInt(queryValue)
    if err != nil {
        h.logger.Warn("Failed to parse integer", logger.String("param_name", paramName), logger.Error(err))
        return 0, fmt.Errorf("%s must be a valid integer", paramName)
    }

    if value < 0 {
        h.logger.Warn("Integer must be non-negative", logger.String("param_name", paramName), logger.Int("value", value))
        return 0, fmt.Errorf("%s must be greater than or equal to 0", paramName)
    }

    return value, nil
}
```

**適用場景**: `limit` 參數（0 表示不限制，是合理的）

---

## 🔄 重構後的使用方式

### GetDangerousEarthquakes 重構對比

#### 重構前 (問題代碼)

```go
// ❌ 語義不對：magnitude 不是座標
minMagnitude, err := h.parseAndValidateCoordinate(c.Query("min_magnitude"), "min_magnitude", false)
if err != nil {
    c.JSON(400, ErrorResponse{Error: "Invalid min_magnitude"})  // 硬編碼錯誤
    return
}

// ❌ 重複的座標驗證邏輯 (8-10 行)
regionLatitude, err := h.parsingToFloat(c.Query("region_latitude"), 64)
if err != nil {
    c.JSON(400, ErrorResponse{Error: "Invalid region_latitude"})
    return
}
if regionLatitude < -90 || regionLatitude > 90 {
    h.logger.Warn("region_latitude must be between -90 and 90")
    c.JSON(400, ErrorResponse{Error: "region_latitude must be between -90 and 90"})
    return
}
```

#### 重構後 (優化代碼)

```go
// ✅ 語義正確：使用正數驗證
minMagnitude, err := h.parseAndValidatePositiveNumber(c.Query("min_magnitude"), "min_magnitude")
if err != nil {
    c.JSON(400, ErrorResponse{Error: err.Error()})  // 使用具體錯誤訊息
    return
}

// ✅ 簡潔的座標驗證 (3 行)
regionLatitude, err := h.parseAndValidateLatitude(c.Query("region_latitude"), "region_latitude")
if err != nil {
    c.JSON(400, ErrorResponse{Error: err.Error()})
    return
}
```

### 完整的參數驗證模式

```go
// 驗證最小規模參數
if c.Query("min_magnitude") != "" {
    minMagnitude, err := h.parseAndValidatePositiveNumber(c.Query("min_magnitude"), "min_magnitude")
    if err != nil {
        c.JSON(400, ErrorResponse{Error: err.Error()})
        return
    }
    options.MinMagnitude = minMagnitude
}

// 驗證地理區域參數 (全部必須同時提供)
if c.Query("region_name") != "" && c.Query("region_latitude") != "" && c.Query("region_longitude") != "" && c.Query("region_radius_km") != "" {
    regionLatitude, err := h.parseAndValidateLatitude(c.Query("region_latitude"), "region_latitude")
    if err != nil {
        c.JSON(400, ErrorResponse{Error: err.Error()})
        return
    }

    regionLongitude, err := h.parseAndValidateLongitude(c.Query("region_longitude"), "region_longitude")
    if err != nil {
        c.JSON(400, ErrorResponse{Error: err.Error()})
        return
    }

    regionRadiusKM, err := h.parseAndValidatePositiveNumber(c.Query("region_radius_km"), "region_radius_km")
    if err != nil {
        c.JSON(400, ErrorResponse{Error: err.Error()})
        return
    }

    options.Region = &Region{
        Name:      c.Query("region_name"),
        Latitude:  regionLatitude,
        Longitude: regionLongitude,
        RadiusKM:  regionRadiusKM,
    }
}
```

---

## 📊 重構效果分析

### 1. 代碼量減少

- **重構前**: 每個座標驗證需要 8-10 行代碼
- **重構後**: 每個座標驗證只需要 3 行代碼
- **減少比例**: 約 70% 的代碼量減少

### 2. 可維護性提升

- ✅ **集中管理**: 驗證邏輯集中在輔助方法中
- ✅ **單點修改**: 修改驗證規則只需要改一個地方
- ✅ **重用性**: 新的 API 可以直接使用這些驗證方法

### 3. 錯誤處理一致性

- ✅ **統一格式**: 所有錯誤訊息格式一致
- ✅ **具體描述**: 錯誤訊息包含參數名和具體要求
- ✅ **用戶友善**: 明確告訴用戶問題和解決方案

### 4. 代碼可讀性

- ✅ **語義清晰**: 方法名直接說明功能
- ✅ **類型安全**: 每種數據類型有專門的驗證
- ✅ **自我解釋**: 不需要查看實作就知道方法功能

---

## 🎓 設計原則總結

### 1. 單一職責原則 (SRP)

每個驗證方法只負責一種特定類型的驗證：

- `parseAndValidateLatitude`: 只處理緯度
- `parseAndValidateLongitude`: 只處理經度
- `parseAndValidatePositiveNumber`: 只處理正數
- `parseAndValidateNonNegativeInt`: 只處理非負整數

### 2. 開放封閉原則 (OCP)

- **對擴展開放**: 可以輕鬆添加新的驗證方法
- **對修改封閉**: 現有的驗證邏輯不需要修改

### 3. 依賴反轉原則 (DIP)

- Handler 依賴於抽象的驗證介面
- 具體的驗證邏輯封裝在輔助方法中

### 4. DRY 原則 (Don't Repeat Yourself)

- 消除了重複的驗證代碼
- 相同的驗證邏輯只寫一次

---

## 🚀 最佳實踐建議

### 1. 命名規範

```go
// ✅ 好的命名：動詞 + 具體類型
parseAndValidateLatitude()
parseAndValidatePositiveNumber()

// ❌ 不好的命名：太籠統
parseAndValidateCoordinate(isLatitude bool)  // 需要額外參數才能理解
validateNumber()  // 不知道驗證什麼類型的數字
```

### 2. 錯誤訊息設計

```go
// ✅ 好的錯誤訊息：具體、可操作
return fmt.Errorf("%s must be between -90 and 90", paramName)
return fmt.Errorf("%s must be a valid number", paramName)

// ❌ 不好的錯誤訊息：籠統、不具體
return fmt.Errorf("invalid coordinate")
return fmt.Errorf("invalid value")
```

### 3. 日誌記錄

```go
// ✅ 結構化日誌：包含上下文信息
h.logger.Warn("Latitude out of range",
    logger.String("param_name", paramName),
    logger.Float64("value", value))

// ❌ 簡單日誌：缺少上下文
h.logger.Warn("Invalid latitude")
```

### 4. 方法設計

```go
// ✅ 好的方法設計：輸入輸出明確
func (h *EarthquakeHandler) parseAndValidateLatitude(queryValue, paramName string) (float64, error)

// ❌ 不好的方法設計：需要額外參數判斷行為
func (h *EarthquakeHandler) parseAndValidateCoordinate(queryValue, paramName string, isLatitude bool) (float64, error)
```

---

## 🔄 後續改進建議

### 1. 可以考慮的進一步優化

- **驗證器模式**: 創建 `Validator` 介面，支援更複雜的驗證邏輯
- **鏈式驗證**: 支援多個驗證規則的組合
- **自定義錯誤類型**: 創建結構化的錯誤類型，支援錯誤碼和多語言

### 2. 測試建議

- 為每個驗證方法編寫單元測試
- 測試邊界值和異常情況
- 驗證錯誤訊息的正確性

### 3. 文檔建議

- 在 Swagger 註解中引用具體的錯誤訊息
- 創建 API 錯誤碼對照表
- 提供驗證規則的詳細說明

---

## 📝 相關文件

- **實作文件**: `internal/modules/earthquake/handler.go`
- **相關筆記**:
  - `docs/notes/go/` (Go 語言特性筆記)
  - 其他 Handler 相關筆記

---

**筆記建立時間**: 2025/01/27  
**最後更新時間**: 2025/01/27  
**作者**: AI Assistant (教學導向)
