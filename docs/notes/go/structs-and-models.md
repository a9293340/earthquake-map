# Go 結構體和資料模型學習筆記

## 📚 學習目標

- 理解 Go 結構體（struct）的定義和使用
- 掌握結構體的不同建立方式
- 學會結構體方法和接收器
- 了解值接收器和指標接收器的差異
- 掌握結構體的最佳實踐

## 🏗️ 什麼是結構體？

**結構體（struct）** 是 Go 語言中用來**組合不同類型資料**的方式，類似其他語言的 class 或 object。

### 基本語法

```go
// 定義結構體
type Person struct {
    Name string
    Age  int
}

// 建立結構體實例
person := Person{
    Name: "張三",
    Age:  30,
}

// 存取欄位
fmt.Println(person.Name) // 輸出：張三
person.Age = 31          // 修改欄位
```

### 與其他語言的對比

**JavaScript 物件**：

```javascript
const person = {
  name: '張三',
  age: 30,
};
```

**Go 結構體**：

```go
type Person struct {
    Name string
    Age  int
}

person := Person{Name: "張三", Age: 30}
```

## 🔧 結構體的不同建立方式

### 四種建立方式

```go
type Person struct {
    Name string
    Age  int
}

// 方式1：指定欄位名稱（推薦）
person1 := Person{
    Name: "張三",
    Age:  30,
}

// 方式2：按順序賦值（不推薦，容易出錯）
person2 := Person{"李四", 25}

// 方式3：建立指標
person3 := &Person{
    Name: "王五",
    Age:  35,
}

// 方式4：先建立再賦值
var person4 Person
person4.Name = "趙六"
person4.Age = 40
```

### 方式 1 vs 方式 3 的重要差異

#### **記憶體差異圖解**

```
方式1（值）：
person1 變數 → [記憶體位址 0x1000] Person{Name: "張三", Age: 30}

方式3（指標）：
person3 變數 → [記憶體位址 0x2000] → 指向 → [記憶體位址 0x3000] Person{Name: "王五", Age: 35}
```

#### **實際使用差異**

```go
// 方式1：值類型
person1 := Person{Name: "張三", Age: 30}
fmt.Printf("person1 的類型: %T\n", person1)  // Person
fmt.Printf("person1 的值: %+v\n", person1)   // {Name:張三 Age:30}

// 方式3：指標類型
person3 := &Person{Name: "王五", Age: 35}
fmt.Printf("person3 的類型: %T\n", person3)  // *Person
fmt.Printf("person3 的值: %+v\n", person3)   // &{Name:王五 Age:35}
fmt.Printf("person3 指向的值: %+v\n", *person3) // {Name:王五 Age:35}
```

#### **存取方式的差異**

```go
// 值類型：直接存取
person1 := Person{Name: "張三", Age: 30}
fmt.Println(person1.Name)  // 直接存取

// 指標類型：Go 會自動解參考
person3 := &Person{Name: "王五", Age: 35}
fmt.Println(person3.Name)  // Go 自動轉換為 (*person3).Name
fmt.Println((*person3).Name) // 明確的解參考寫法（等同上面）
```

## 🔄 零值（Zero Value）

```go
var person Person
fmt.Println(person.Name) // 輸出：""（空字串）
fmt.Println(person.Age)  // 輸出：0
```

**Go 的零值規則**：

- `string` → `""`（空字串）
- `int` → `0`
- `bool` → `false`
- `pointer` → `nil`
- `slice` → `nil`
- `map` → `nil`

## 🌍 實際範例：簡單的地震資料

```go
// 定義簡單的地震結構體
type SimpleEarthquake struct {
    ID        int
    Location  string
    Magnitude float64
}

// 使用範例
earthquake := SimpleEarthquake{
    ID:        1,
    Location:  "台北市",
    Magnitude: 5.2,
}

fmt.Printf("地震 %d：%s，規模 %.1f\n",
    earthquake.ID, earthquake.Location, earthquake.Magnitude)
// 輸出：地震 1：台北市，規模 5.2
```

## 🔧 結構體方法（Methods）

### 基本方法定義

```go
type SimpleEarthquake struct {
    ID        int
    Location  string
    Magnitude float64
}

// 為結構體定義方法
func (e SimpleEarthquake) GetDescription() string {
    return fmt.Sprintf("地震規模 %.1f 發生在 %s", e.Magnitude, e.Location)
}

// 使用方法
earthquake := SimpleEarthquake{ID: 1, Location: "台北市", Magnitude: 5.2}
fmt.Println(earthquake.GetDescription())
// 輸出：地震規模 5.2 發生在 台北市
```

## ⚡ 值接收器 vs 指標接收器

### 核心差異

**差別就是會不會修改記憶體位置的值**

```go
type Counter struct {
    Value int
}

// 值接收器：不會修改原始資料
func (c Counter) IncrementValue() {
    c.Value++  // 只修改副本
    fmt.Printf("方法內部: %d\n", c.Value)
}

// 指標接收器：會修改原始資料
func (c *Counter) IncrementPointer() {
    c.Value++  // 修改原始資料
    fmt.Printf("方法內部: %d\n", c.Value)
}

// 測試
counter := Counter{Value: 10}

fmt.Printf("初始值: %d\n", counter.Value)        // 10

counter.IncrementValue()
fmt.Printf("值接收器後: %d\n", counter.Value)     // 10（沒有改變）

counter.IncrementPointer()
fmt.Printf("指標接收器後: %d\n", counter.Value)   // 11（已改變）
```

### 詳細範例

```go
type SimpleEarthquake struct {
    ID        int
    Location  string
    Magnitude float64
}

// 值接收器（不能修改原始資料）
func (e SimpleEarthquake) SetMagnitudeValue(mag float64) {
    e.Magnitude = mag // 只修改副本，不影響原始資料
}

// 指標接收器（可以修改原始資料）
func (e *SimpleEarthquake) SetMagnitudePointer(mag float64) {
    e.Magnitude = mag // 修改原始資料
}

// 使用範例
earthquake := SimpleEarthquake{Magnitude: 5.0}

earthquake.SetMagnitudeValue(6.0)
fmt.Println(earthquake.Magnitude) // 輸出：5.0（沒有改變）

earthquake.SetMagnitudePointer(6.0)
fmt.Println(earthquake.Magnitude) // 輸出：6.0（已改變）
```

## 🎯 最佳實踐建議

### 建議使用指標接收器的情況

**大多數情況下建議使用指標接收器**，原因如下：

#### ✅ 建議使用指標接收器

```go
// 1. 需要修改結構體
func (e *Earthquake) UpdateMagnitude(mag float64) {
    e.Magnitude = mag  // 需要修改，必須用指標
}

// 2. 結構體很大（避免複製）
type LargeStruct struct {
    Data [1000000]int  // 很大的資料
}

func (ls *LargeStruct) Process() {  // 用指標避免複製大量資料
    // 處理邏輯...
}

// 3. 保持一致性（同一個類型的方法都用指標）
func (e *Earthquake) GetInfo() string {     // 雖然不修改，但為了一致性
    return fmt.Sprintf("規模: %.1f", e.Magnitude)
}

func (e *Earthquake) SetLocation(loc string) {  // 需要修改
    e.Location = loc
}
```

#### ✅ 可以使用值接收器的情況

```go
// 1. 結構體很小且不需要修改
type Point struct {
    X, Y int
}

func (p Point) Distance() float64 {  // 小結構體，不修改，可以用值
    return math.Sqrt(float64(p.X*p.X + p.Y*p.Y))
}

// 2. 基本類型的別名
type Temperature float64

func (t Temperature) Celsius() float64 {  // 基本類型，用值接收器
    return float64(t)
}
```

### 統一使用指標接收器的範例

```go
type Earthquake struct {
    ID        int
    Location  string
    Magnitude float64
}

// ✅ 推薦：統一使用指標接收器
func (e *Earthquake) GetInfo() string {        // 讀取操作
    return fmt.Sprintf("地震規模: %.1f", e.Magnitude)
}

func (e *Earthquake) UpdateMagnitude(mag float64) {  // 修改操作
    e.Magnitude = mag
}

func (e *Earthquake) IsStrong() bool {         // 判斷操作
    return e.Magnitude >= 6.0
}
```

### 為什麼建議統一使用指標接收器？

1. **效能考量**：避免大結構體的複製
2. **一致性**：同一個類型的所有方法保持一致
3. **未來擴展**：如果後來需要修改，不用改接收器類型
4. **介面實作**：指標和值實作的介面是不同的

```go
type Processor interface {
    Process()
}

// 如果用值接收器實作
func (e Earthquake) Process() { }

// 只有值類型能滿足介面
var p Processor = earthquake     // ✅ 可以
var p Processor = &earthquake    // ❌ 不行

// 如果用指標接收器實作
func (e *Earthquake) Process() { }

// 值和指標都能滿足介面
var p Processor = earthquake     // ✅ 可以
var p Processor = &earthquake    // ✅ 也可以
```

## 💡 重要觀念總結

### 1. 結構體特性

- **結構體是值類型**：賦值時會複製整個結構體
- **零值安全**：未初始化的結構體有預設的零值
- **方法接收器**：值接收器不能修改，指標接收器可以修改

### 2. 命名慣例

- **結構體名稱**：使用 PascalCase（如 `Person`, `SimpleEarthquake`）
- **欄位名稱**：使用 PascalCase（如 `Name`, `Age`）
- **方法名稱**：使用 PascalCase（如 `GetInfo`, `UpdateMagnitude`）

### 3. 建立方式選擇

- **值 vs 指標**：
  - `Person{}` → 建立值
  - `&Person{}` → 建立指標
- **大多數情況建議使用指標**，特別是在方法接收器中

### 4. 接收器選擇

- **優先使用指標接收器** `func (e *Earthquake)`
- **統一性很重要**：同一個類型的所有方法保持一致
- **除非是很小的結構體且確定不會修改**

## 🏷️ JSON 標籤和資料庫標籤

### 什麼是標籤（Tags）？

**標籤（Tags）** 是 Go 結構體欄位的**元資料**，用來告訴不同的套件如何處理這個欄位。

#### 基本語法

```go
type Person struct {
    Name string `json:"name" db:"full_name"`
    Age  int    `json:"age" db:"person_age"`
}
```

**標籤的格式**：

- 用**反引號**包圍：`` `json:"name"` ``
- 多個標籤用**空格**分隔：`` `json:"name" db:"full_name"` ``
- 標籤格式：`key:"value"`

### JSON 標籤詳解

#### 基本 JSON 標籤

```go
type Earthquake struct {
    ID        int     `json:"id"`
    Location  string  `json:"location"`
    Magnitude float64 `json:"magnitude"`
}

// 序列化為 JSON
jsonData, _ := json.Marshal(earthquake)
// 輸出：{"id":1,"location":"台北市","magnitude":5.2}
```

#### JSON 標籤選項

| 選項                    | 說明                     | 範例                     |
| ----------------------- | ------------------------ | ------------------------ |
| `json:"name"`           | 指定 JSON 欄位名稱       | `json:"earthquake_id"`   |
| `json:"name,omitempty"` | 零值時省略此欄位         | `json:"depth,omitempty"` |
| `json:"-"`              | 完全忽略此欄位           | `json:"-"`               |
| `json:",omitempty"`     | 保持原欄位名，零值時省略 | `json:",omitempty"`      |

#### 完整範例

```go
type Earthquake struct {
    ID        int     `json:"id"`                    // 基本映射
    Location  string  `json:"location,omitempty"`    // 空值時省略
    Magnitude float64 `json:"magnitude"`
    Depth     float64 `json:"depth,omitempty"`       // 空值時省略
    Private   string  `json:"-"`                     // 完全忽略
    Internal  string  `json:"internal,omitempty"`    // 空值時省略
}
```

### 資料庫標籤詳解

#### 重要觀念

**`db` 標籤不是 `database/sql` 定義的！**

- `database/sql`（標準庫）：**不支援**標籤，需要手動映射
- `sqlx`、`gorm` 等第三方套件：**支援** `db` 標籤

#### 標準 database/sql 用法

```go
// 目前我們的做法（手動映射）
func GetEarthquake(db *sql.DB, id int) (*Earthquake, error) {
    query := "SELECT id, earthquake_id, location, magnitude FROM earthquakes WHERE id = $1"

    var earthquake Earthquake
    err := db.QueryRow(query).Scan(
        &earthquake.ID,           // 手動對應
        &earthquake.EarthquakeID, // 手動對應
        &earthquake.Location,     // 手動對應
        &earthquake.Magnitude,    // 手動對應
    )

    return &earthquake, err
}
```

#### sqlx 套件用法

```go
import "github.com/jmoiron/sqlx"

type Earthquake struct {
    ID           int    `db:"id"`
    EarthquakeID string `db:"earthquake_id"`  // 自動映射！
    Location     string `db:"location"`
    Magnitude    float64 `db:"magnitude"`
}

// sqlx 會自動根據 db 標籤映射欄位
err := db.Get(&earthquake, query, id)
```

### 欄位可見性規則

#### 重要：小寫 = 私有，大寫 = 公開

```go
type Earthquake struct {
    ID       int    `json:"id"`        // ✅ 公開欄位（大寫開頭）
    location string `json:"location"`  // ❌ 私有欄位（小寫開頭）
    Magnitude float64 `json:"magnitude"` // ✅ 公開欄位（大寫開頭）
}

// JSON 序列化結果
// 輸出：{"id":1,"magnitude":5.2}
// 注意：location 不會出現，因為是私有欄位！
```

**重要**：即使私有欄位有 JSON 標籤，也**不會被序列化**！

### 標籤系統工作原理

#### 不同套件讀取不同標籤

```go
type Earthquake struct {
    ID int `json:"id" db:"id" xml:"ID" yaml:"id" validate:"required"`
}
```

**標籤使用者**：

- `encoding/json` → 讀取 `json` 標籤
- `sqlx` → 讀取 `db` 標籤
- `encoding/xml` → 讀取 `xml` 標籤
- `gopkg.in/yaml.v2` → 讀取 `yaml` 標籤
- `github.com/go-playground/validator` → 讀取 `validate` 標籤

### 實際應用範例

```go
type Earthquake struct {
    // 主鍵
    ID int `json:"id" db:"id"`

    // 氣象署地震 ID
    EarthquakeID string `json:"earthquake_id" db:"earthquake_id"`

    // 基本資訊
    DateTime  time.Time `json:"datetime" db:"datetime"`
    Location  string    `json:"location" db:"location"`
    Magnitude float64   `json:"magnitude" db:"magnitude"`
    Depth     float64   `json:"depth" db:"depth"`

    // 震度資訊（可能為空）
    IntensityMax *int `json:"intensity_max,omitempty" db:"intensity_max"`

    // 地理資訊
    Latitude  float64 `json:"latitude" db:"latitude"`
    Longitude float64 `json:"longitude" db:"longitude"`

    // 系統欄位
    Source    string    `json:"source" db:"source"`
    CreatedAt time.Time `json:"created_at" db:"created_at"`
    UpdatedAt time.Time `json:"updated_at" db:"updated_at"`

    // 私有欄位（不會序列化到 JSON）
    InternalNotes string `json:"-" db:"internal_notes"`
}
```

### 如何查找標籤用法

#### 每個套件的文件都會說明標籤用法

**查找步驟**：

1. **查看 README**：了解基本用法
2. **查看 examples/**：看完整範例
3. **查看 GoDoc**：了解詳細 API
4. **搜尋 "struct tag"**：找標籤相關說明

**常用資源**：

- **pkg.go.dev**：Go 套件官方文件
- **GitHub README**：套件介紹和範例
- **Stack Overflow**：實際使用問題

### 常見錯誤和注意事項

#### 1. 標籤語法錯誤

```go
// ❌ 錯誤：使用雙引號
type Person struct {
    Name string "json:name"  // 錯誤！應該用反引號
}

// ✅ 正確：使用反引號
type Person struct {
    Name string `json:"name"`
}
```

#### 2. 欄位可見性問題

```go
type Earthquake struct {
    ID       int    `json:"id"`        // ✅ 公開欄位，可以序列化
    location string `json:"location"`  // ❌ 私有欄位，無法序列化
}
```

#### 3. omitempty 的行為

- **零值會被省略**：`""`, `0`, `false`, `nil`
- **空的 slice/map 也會被省略**：`[]`, `map[]{}`
- **想要保留零值**：不要使用 `omitempty`

### 重要觀念總結

1. **標籤是編譯時資訊**：在編譯時就確定了
2. **不同套件讀取不同標籤**：`json` 套件讀取 `json` 標籤
3. **可見性很重要**：私有欄位不會被序列化
4. **查看套件文件**：每個套件都會說明標籤用法

## 🔗 結構體嵌入和組合

### 什麼是結構體嵌入？

**結構體嵌入（Struct Embedding）** 是 Go 語言的一個強大特性，允許一個結構體**包含**另一個結構體，實現類似繼承的效果。

#### 基本語法

```go
// 基礎結構體
type BaseModel struct {
    ID        int       `json:"id" db:"id"`
    CreatedAt time.Time `json:"created_at" db:"created_at"`
    UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}

// 嵌入 BaseModel
type Earthquake struct {
    BaseModel                    // ← 嵌入（沒有欄位名稱）
    EarthquakeID string         `json:"earthquake_id" db:"earthquake_id"`
    Location     string         `json:"location" db:"location"`
    Magnitude    float64        `json:"magnitude" db:"magnitude"`
}
```

#### 使用方式

```go
earthquake := Earthquake{
    BaseModel: BaseModel{
        ID:        1,
        CreatedAt: time.Now(),
        UpdatedAt: time.Now(),
    },
    EarthquakeID: "2025012701",
    Location:     "台北市",
    Magnitude:    5.2,
}

// 可以直接存取嵌入結構體的欄位
fmt.Println(earthquake.ID)        // 1（來自 BaseModel）
fmt.Println(earthquake.Location)  // 台北市（自己的欄位）
```

### 嵌入 vs 組合

#### 嵌入（Embedding）

```go
type Earthquake struct {
    BaseModel    // ← 嵌入：沒有欄位名稱
    Location string
    Magnitude float64
}

// 使用：可以直接存取
earthquake.ID        // 直接存取 BaseModel 的 ID
earthquake.CreatedAt // 直接存取 BaseModel 的 CreatedAt
```

#### 組合（Composition）

```go
type Earthquake struct {
    Base     BaseModel  // ← 組合：有欄位名稱
    Location string
    Magnitude float64
}

// 使用：需要透過欄位名稱
earthquake.Base.ID        // 透過 Base 存取 ID
earthquake.Base.CreatedAt // 透過 Base 存取 CreatedAt
```

### 實際應用：地震資料模型

#### 建立共用的基礎模型

```go
package models

import "time"

// 所有資料表的共用欄位
type BaseModel struct {
    ID        int       `json:"id" db:"id"`
    CreatedAt time.Time `json:"created_at" db:"created_at"`
    UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}

// 地理位置的共用欄位
type GeoLocation struct {
    Latitude  float64 `json:"latitude" db:"latitude"`
    Longitude float64 `json:"longitude" db:"longitude"`
}
```

#### 地震資料模型

```go
type Earthquake struct {
    BaseModel                    // 嵌入基礎模型
    GeoLocation                  // 嵌入地理位置

    // 地震特有欄位
    EarthquakeID string  `json:"earthquake_id" db:"earthquake_id"`
    DateTime     time.Time `json:"datetime" db:"datetime"`
    Location     string   `json:"location" db:"location"`
    Magnitude    float64  `json:"magnitude" db:"magnitude"`
    Depth        float64  `json:"depth" db:"depth"`
    IntensityMax *int     `json:"intensity_max,omitempty" db:"intensity_max"`
    Source       string   `json:"source" db:"source"`
}
```

#### 震度觀測站模型

```go
type IntensityStation struct {
    BaseModel                    // 嵌入基礎模型
    GeoLocation                  // 嵌入地理位置

    // 觀測站特有欄位
    EarthquakeID int    `json:"earthquake_id" db:"earthquake_id"`
    StationName  string `json:"station_name" db:"station_name"`
    StationCode  string `json:"station_code" db:"station_code"`
    Intensity    int    `json:"intensity" db:"intensity"`
}
```

### 嵌入的進階特性

#### 1. 方法提升（Method Promotion）

```go
// 為 BaseModel 定義方法
func (b *BaseModel) Touch() {
    b.UpdatedAt = time.Now()
}

func (b BaseModel) IsNew() bool {
    return b.ID == 0
}

// Earthquake 自動獲得這些方法
earthquake := Earthquake{}

earthquake.Touch()    // 呼叫 BaseModel 的方法
fmt.Println(earthquake.IsNew()) // true
```

#### 2. 介面滿足（Interface Satisfaction）

```go
// 定義介面
type Timestamped interface {
    Touch()
    IsNew() bool
}

// BaseModel 實作了 Timestamped 介面
// 所以嵌入 BaseModel 的結構體也自動滿足這個介面

var t Timestamped = &earthquake  // ✅ 可以賦值
```

#### 3. 多重嵌入

```go
type AuditInfo struct {
    CreatedBy string `json:"created_by" db:"created_by"`
    UpdatedBy string `json:"updated_by" db:"updated_by"`
}

type Earthquake struct {
    BaseModel    // 基礎欄位
    GeoLocation  // 地理位置
    AuditInfo    // 審計資訊

    // 自己的欄位
    EarthquakeID string `json:"earthquake_id" db:"earthquake_id"`
    Magnitude    float64 `json:"magnitude" db:"magnitude"`
}

// 可以存取所有嵌入結構體的欄位
earthquake.ID         // 來自 BaseModel
earthquake.Latitude   // 來自 GeoLocation
earthquake.CreatedBy  // 來自 AuditInfo
earthquake.Magnitude  // 自己的欄位
```

### 嵌入的注意事項

#### 1. 欄位名稱衝突

```go
type A struct {
    Name string
}

type B struct {
    Name string
}

type C struct {
    A
    B
    Name string  // 自己的 Name 欄位
}

c := C{}
c.Name   // 存取自己的 Name
c.A.Name // 存取 A 的 Name
c.B.Name // 存取 B 的 Name
```

#### 2. JSON 序列化的影響

```go
type BaseModel struct {
    ID        int       `json:"id"`
    CreatedAt time.Time `json:"created_at"`
}

type Earthquake struct {
    BaseModel
    Location string `json:"location"`
}

earthquake := Earthquake{
    BaseModel: BaseModel{ID: 1, CreatedAt: time.Now()},
    Location:  "台北市",
}

jsonData, _ := json.Marshal(earthquake)
// 輸出：{"id":1,"created_at":"2025-01-27T12:18:00Z","location":"台北市"}
// 注意：嵌入的欄位會被「提升」到頂層
```

#### 3. 初始化的方式

```go
// 方式1：分別初始化
earthquake := Earthquake{
    BaseModel: BaseModel{
        ID:        1,
        CreatedAt: time.Now(),
    },
    Location: "台北市",
}

// 方式2：直接初始化（推薦）
earthquake := Earthquake{}
earthquake.ID = 1
earthquake.CreatedAt = time.Now()
earthquake.Location = "台北市"
```

### TypeScript vs Go 的對比

#### TypeScript 的介面繼承

```typescript
// TypeScript 介面繼承
interface BaseModel {
  id: number;
  createdAt: Date;
  updatedAt: Date;
}

interface GeoLocation {
  latitude: number;
  longitude: number;
}

// 介面繼承（extends）
interface Earthquake extends BaseModel, GeoLocation {
  earthquakeId: string;
  location: string;
  magnitude: number;
  depth: number;
}
```

#### TypeScript 的類別繼承

```typescript
// 基礎類別
class BaseModel {
  id: number = 0;
  createdAt: Date = new Date();
  updatedAt: Date = new Date();

  touch(): void {
    this.updatedAt = new Date();
  }

  isNew(): boolean {
    return this.id === 0;
  }
}

// 類別繼承（只能單一繼承）
class Earthquake extends BaseModel {
  earthquakeId: string = '';
  location: string = '';
  magnitude: number = 0;

  isStrong(): boolean {
    return this.magnitude >= 6.0;
  }
}
```

#### 對比表格

| 特性           | Go 結構體嵌入          | TypeScript 介面繼承     | TypeScript 類別繼承 |
| -------------- | ---------------------- | ----------------------- | ------------------- |
| **語法**       | `struct { BaseModel }` | `interface A extends B` | `class A extends B` |
| **多重繼承**   | ✅ 支援多個嵌入        | ✅ 支援多個 extends     | ❌ 只能單一繼承     |
| **方法繼承**   | ✅ 方法提升            | ❌ 只有型別定義         | ✅ 方法繼承         |
| **執行時行為** | ✅ 真實的方法呼叫      | ❌ 編譯時檢查           | ✅ 真實的方法呼叫   |
| **記憶體結構** | 嵌入結構體             | 無（只是型別）          | 原型鏈繼承          |

### Go 介面的組合

```go
// Go 介面組合
type Reader interface {
    Read([]byte) (int, error)
}

type Writer interface {
    Write([]byte) (int, error)
}

// 介面組合
type ReadWriter interface {
    Reader  // 嵌入 Reader 介面
    Writer  // 嵌入 Writer 介面
}

// 等同於
type ReadWriter interface {
    Read([]byte) (int, error)
    Write([]byte) (int, error)
}
```

### 實際應用範例

```go
// models/base.go
package models

import "time"

type BaseModel struct {
    ID        int       `json:"id" db:"id"`
    CreatedAt time.Time `json:"created_at" db:"created_at"`
    UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}

func (b *BaseModel) Touch() {
    b.UpdatedAt = time.Now()
}

func (b BaseModel) IsNew() bool {
    return b.ID == 0
}

type GeoLocation struct {
    Latitude  float64 `json:"latitude" db:"latitude"`
    Longitude float64 `json:"longitude" db:"longitude"`
}

func (g GeoLocation) DistanceTo(other GeoLocation) float64 {
    // 計算兩點間距離的邏輯
    return 0.0 // 簡化實作
}
```

```go
// models/earthquake.go
package models

import "time"

type Earthquake struct {
    BaseModel
    GeoLocation

    EarthquakeID string    `json:"earthquake_id" db:"earthquake_id"`
    DateTime     time.Time `json:"datetime" db:"datetime"`
    Location     string    `json:"location" db:"location"`
    Magnitude    float64   `json:"magnitude" db:"magnitude"`
    Depth        float64   `json:"depth" db:"depth"`
    IntensityMax *int      `json:"intensity_max,omitempty" db:"intensity_max"`
    Source       string    `json:"source" db:"source"`
}

func (e *Earthquake) IsStrong() bool {
    return e.Magnitude >= 6.0
}

func (e *Earthquake) GetIntensityLevel() string {
    if e.IntensityMax == nil {
        return "未知"
    }

    switch *e.IntensityMax {
    case 0, 1:
        return "微震"
    case 2, 3:
        return "輕震"
    case 4, 5:
        return "中震"
    case 6, 7:
        return "強震"
    default:
        return "未知"
    }
}
```

### 重要觀念總結

#### Go 的優勢

- **組合優於繼承**的設計哲學
- **多重嵌入**：天然支援，語法簡潔
- **方法提升**：嵌入結構體的方法會被提升
- **明確的關係**：可以明確知道欄位來自哪個結構體

#### 與 TypeScript 的差異

- **TypeScript 介面繼承**：只是型別定義，沒有實際行為
- **TypeScript 類別繼承**：有實際行為，但只能單一繼承
- **Go 結構體嵌入**：既有型別定義，也有實際行為

## ✅ 資料驗證和約束

### 為什麼需要資料驗證？

在建立資料模型時，我們需要確保資料的**正確性**和**完整性**。Go 提供了多種方式來實作資料驗證。

#### 資料驗證的層級

```
1. 結構體層級驗證    ← 基本型別檢查
2. 欄位層級驗證      ← 個別欄位規則
3. 業務邏輯層級驗證  ← 複雜業務規則
4. 資料庫層級驗證    ← 約束和觸發器
```

### Go 內建的驗證方式

#### 1. 型別系統驗證

```go
type Earthquake struct {
    ID        int     `json:"id"`        // 只能是整數
    Magnitude float64 `json:"magnitude"` // 只能是浮點數
    Location  string  `json:"location"`  // 只能是字串
    DateTime  time.Time `json:"datetime"` // 只能是時間
}

// 編譯時就會檢查型別
earthquake := Earthquake{
    ID:        "abc",  // ❌ 編譯錯誤！不能將字串賦值給 int
    Magnitude: 5.2,    // ✅ 正確
}
```

#### 2. 指標類型處理可選欄位

```go
type Earthquake struct {
    ID           int    `json:"id"`
    Magnitude    float64 `json:"magnitude"`
    IntensityMax *int   `json:"intensity_max,omitempty"` // 可選欄位
}

// 使用方式
earthquake := Earthquake{
    ID:        1,
    Magnitude: 5.2,
    // IntensityMax 可以是 nil（表示沒有值）
}

// 設定可選欄位
intensity := 5
earthquake.IntensityMax = &intensity
```

### Go 的可選欄位處理方式

#### 方式 1：使用指標（推薦）

```go
type Earthquake struct {
    ID           int    `json:"id"`
    Magnitude    float64 `json:"magnitude"`
    IntensityMax *int   `json:"intensity_max,omitempty"` // 可選
}

// 輔助函數
func IntPtr(i int) *int {
    return &i
}

// 使用
earthquake := Earthquake{
    ID:           1,
    Magnitude:    5.2,
    IntensityMax: IntPtr(5), // 設定可選值
}
```

#### 方式 2：使用 sql.NullXxx 類型

```go
import "database/sql"

type Earthquake struct {
    ID           int            `json:"id" db:"id"`
    Magnitude    float64        `json:"magnitude" db:"magnitude"`
    IntensityMax sql.NullInt64  `json:"intensity_max" db:"intensity_max"`
    Description  sql.NullString `json:"description" db:"description"`
}

// 使用
earthquake := Earthquake{
    ID:        1,
    Magnitude: 5.2,
    IntensityMax: sql.NullInt64{
        Int64: 5,
        Valid: true, // 表示有值
    },
}

// 檢查是否有值
if earthquake.IntensityMax.Valid {
    fmt.Printf("震度: %d\n", earthquake.IntensityMax.Int64)
}
```

#### Go vs TypeScript 可選欄位對比

| 特性         | Go 指標         | TypeScript `?`           |
| ------------ | --------------- | ------------------------ |
| **表示方式** | `*string`       | `string?`                |
| **空值**     | `nil`           | `undefined`              |
| **記憶體**   | 真實的指標      | 編譯時概念               |
| **檢查方式** | `if ptr != nil` | `if value !== undefined` |
| **設定值**   | `ptr = &value`  | `obj.field = value`      |

### 使用第三方驗證套件

#### validator 套件

```bash
go get github.com/go-playground/validator/v10
```

```go
type Earthquake struct {
    ID           int       `json:"id" validate:"required,min=1"`
    EarthquakeID string    `json:"earthquake_id" validate:"required,min=3,max=50"`
    DateTime     time.Time `json:"datetime" validate:"required"`
    Location     string    `json:"location" validate:"required,min=2,max=200"`
    Magnitude    float64   `json:"magnitude" validate:"required,min=0,max=10"`
    Depth        float64   `json:"depth" validate:"required,min=0,max=1000"`
    Latitude     float64   `json:"latitude" validate:"required,min=-90,max=90"`
    Longitude    float64   `json:"longitude" validate:"required,min=-180,max=180"`
    IntensityMax *int      `json:"intensity_max,omitempty" validate:"omitempty,min=0,max=7"`
    Source       string    `json:"source" validate:"required,oneof=CWB USGS"`
}

func main() {
    validate := validator.New()

    earthquake := Earthquake{
        ID:           1,
        EarthquakeID: "2025012701",
        DateTime:     time.Now(),
        Location:     "台北市",
        Magnitude:    5.2,
        Depth:        10.5,
        Latitude:     25.0330,
        Longitude:    121.5654,
        Source:       "CWB",
    }

    err := validate.Struct(earthquake)
    if err != nil {
        fmt.Printf("驗證失敗: %v\n", err)
    } else {
        fmt.Println("驗證成功")
    }
}
```

#### 常用驗證標籤

| 標籤        | 說明           | 範例                         |
| ----------- | -------------- | ---------------------------- |
| `required`  | 必填欄位       | `validate:"required"`        |
| `min=n`     | 最小值/長度    | `validate:"min=0"`           |
| `max=n`     | 最大值/長度    | `validate:"max=10"`          |
| `email`     | 電子郵件格式   | `validate:"email"`           |
| `url`       | URL 格式       | `validate:"url"`             |
| `oneof`     | 枚舉值         | `validate:"oneof=CWB USGS"`  |
| `omitempty` | 空值時跳過驗證 | `validate:"omitempty,email"` |

### JSON Schema 支援

#### Go 確實支援 JSON Schema

```bash
go get github.com/xeipuuv/gojsonschema
```

```go
func main() {
    // JSON Schema 定義
    schemaJSON := `{
        "type": "object",
        "properties": {
            "id": {
                "type": "integer",
                "minimum": 1
            },
            "magnitude": {
                "type": "number",
                "minimum": 0,
                "maximum": 10
            },
            "source": {
                "type": "string",
                "enum": ["CWB", "USGS", "JMA"]
            }
        },
        "required": ["id", "magnitude", "source"]
    }`

    // 驗證資料
    schemaLoader := gojsonschema.NewStringLoader(schemaJSON)
    documentLoader := gojsonschema.NewStringLoader(documentJSON)

    result, err := gojsonschema.Validate(schemaLoader, documentLoader)
    if result.Valid() {
        fmt.Printf("文件驗證通過\n")
    } else {
        fmt.Printf("文件驗證失敗\n")
    }
}
```

### 方法層級的驗證設計（守門員模式）

#### 守門員模式概念

```go
type Earthquake struct {
    // 欄位定義...
}

// 守門員方法：基本驗證
func (e *Earthquake) Validate() error {
    if e.Magnitude < 0 || e.Magnitude > 10 {
        return fmt.Errorf("地震規模必須在 0-10 之間")
    }
    return nil
}

// 守門員方法：業務邏輯驗證
func (e *Earthquake) ValidateBusinessRules() error {
    now := time.Now()
    if e.DateTime.After(now) {
        return fmt.Errorf("地震時間不能是未來時間")
    }
    return nil
}

// 守門員方法：完整驗證
func (e *Earthquake) ValidateAll() error {
    if err := e.Validate(); err != nil {
        return fmt.Errorf("基本驗證失敗: %w", err)
    }

    if err := e.ValidateBusinessRules(); err != nil {
        return fmt.Errorf("業務邏輯驗證失敗: %w", err)
    }

    return nil
}
```

#### 多層守門員模式

```go
// 第一層守門員：型別檢查（編譯時）
type Earthquake struct {
    Magnitude float64 // 只能是 float64
}

// 第二層守門員：基本驗證
func (e *Earthquake) Validate() error {
    if e.Magnitude < 0 {
        return errors.New("規模不能為負數")
    }
    return nil
}

// 第三層守門員：業務邏輯驗證
func (e *Earthquake) ValidateBusinessRules() error {
    // 複雜的業務邏輯檢查
    return nil
}

// 第四層守門員：資料庫約束（插入時檢查）
func (repo *EarthquakeRepository) Create(eq *Earthquake) error {
    // 最後一層守門員
    if err := eq.ValidateAll(); err != nil {
        return err
    }

    // 插入資料庫（資料庫也有約束檢查）
    return repo.db.Insert(eq)
}
```

### Go vs JavaScript 錯誤處理哲學

#### JavaScript 的問題

```typescript
// TypeScript: 隱藏的錯誤處理
async function processEarthquake(data: any) {
  const earthquake = await fetchEarthquake(data.id); // 可能拋出錯誤
  const validation = validateData(earthquake); // 可能拋出錯誤
  const result = await saveToDatabase(validation); // 可能拋出錯誤
  return result;
}

// 使用時：開發者可能忘記處理錯誤
processEarthquake(data).then(result => console.log(result));
// .catch(error => console.error(error))  // ← 經常被忘記！
```

**問題**：

- ❌ **隱藏的錯誤**：方法簽名沒有明確表示會拋出錯誤
- ❌ **錯誤遺漏**：開發者容易忘記 `catch`
- ❌ **錯誤追蹤困難**：不知道錯誤來自哪一層
- ❌ **運行時崩潰**：未捕獲的錯誤導致程式崩潰

#### Go 的優勢

```go
// Go: 明確的錯誤處理
func processEarthquake(data EarthquakeData) (*Earthquake, error) {
    earthquake, err := fetchEarthquake(data.ID)  // 明確回傳錯誤
    if err != nil {
        return nil, fmt.Errorf("獲取地震資料失敗: %w", err)  // 包裝錯誤
    }

    if err := validateData(earthquake); err != nil {
        return nil, fmt.Errorf("驗證資料失敗: %w", err)     // 包裝錯誤
    }

    result, err := saveToDatabase(earthquake)
    if err != nil {
        return nil, fmt.Errorf("儲存資料失敗: %w", err)     // 包裝錯誤
    }

    return result, nil  // 明確表示成功
}
```

**優勢**：

- ✅ **明確的錯誤簽名**：每個函數都明確表示是否會回傳錯誤
- ✅ **強制檢查**：雖然不是編譯錯誤，但寫法特性讓你很難忽略
- ✅ **錯誤追蹤清楚**：每一層都可以包裝錯誤，形成清晰的錯誤鏈
- ✅ **不會意外崩潰**：沒有未捕獲異常的概念

### 錯誤處理對比總結

#### JavaScript/TypeScript 的問題

1. **隱藏的錯誤**：方法簽名不表示會拋出錯誤
2. **容易遺漏**：開發者容易忘記 `try/catch` 或 `.catch()`
3. **錯誤追蹤困難**：不知道錯誤來自哪一層
4. **運行時崩潰**：未捕獲的異常導致程式崩潰
5. **錯誤處理不一致**：有多種錯誤處理方式，容易混亂

#### Go 的優勢

1. **明確的錯誤簽名**：每個函數都明確表示是否回傳錯誤
2. **強制思考錯誤**：寫法特性讓你很難忽略錯誤處理
3. **清晰的錯誤鏈**：每一層都可以包裝錯誤，形成清晰的追蹤
4. **不會意外崩潰**：沒有未捕獲異常的概念
5. **一致的處理模式**：`if err != nil` 的統一模式

### 重要觀念總結

1. **Go 沒有 `?` 語法**：使用指標、`sql.NullXxx` 或自定義 `Optional` 類型處理可選欄位
2. **Go 支援 JSON Schema**：有多個套件可以驗證和生成 Schema
3. **守門員模式**：方法層級驗證透過 `error` 回傳來控制資料流
4. **錯誤處理哲學**：Go 的明確錯誤處理比 JavaScript 的異常機制更可靠
5. **驗證層級**：從型別系統到業務邏輯的多層驗證保護

## 🎯 下一步學習

## 🕐 第五小節：時間處理（time.Time vs 資料庫時間）

### Go 的 time.Time 基礎

Go 的 `time.Time` 是內建的時間類型，與 JavaScript 的 `Date` 相比有以下特點：

```go
import "time"

// Go 的時間處理
var now time.Time = time.Now()
fmt.Printf("類型: %T\n", now)        // time.Time
fmt.Printf("值: %v\n", now)          // 2025-01-27 12:32:00.123456 +0800 CST
fmt.Printf("UTC: %v\n", now.UTC())   // 2025-01-27 04:32:00.123456 +0000 UTC
```

```typescript
// JavaScript/TypeScript 對比
const now = new Date();
console.log(typeof now); // object
console.log(now.toString()); // Mon Jan 27 2025 12:32:00 GMT+0800 (CST)
console.log(now.toISOString()); // 2025-01-27T04:32:00.123Z
console.log(now.getTime()); // 1737964320123 (Unix timestamp in ms)
```

### 時間格式化：Go vs JavaScript

#### Go 的格式化（使用參考時間）

```go
now := time.Now()

// Go 使用固定參考時間：Mon Jan 2 15:04:05 MST 2006
// 數字排列：01/02 03:04:05PM '06 -0700 (1,2,3,4,5,6,7)
fmt.Println(now.Format("2006-01-02 15:04:05"))           // 2025-01-27 12:32:00
fmt.Println(now.Format("2006/01/02"))                    // 2025/01/27
fmt.Println(now.Format("15:04:05"))                      // 12:32:00
fmt.Println(now.Format(time.RFC3339))                    // 2025-01-27T12:32:00+08:00

// ❌ 錯誤：不能使用任意時間作為參考
fmt.Println(now.Format("2024-08-24"))                    // 永遠輸出 "2024-08-24"

// ✅ 正確：必須使用 Go 的固定參考時間
fmt.Println(now.Format("2006-01-02"))                    // 正確的日期格式
```

#### JavaScript 的格式化對比

```typescript
const now = new Date();

// JavaScript 格式化較複雜，需要手動拼接或使用庫
console.log(now.toISOString().slice(0, 19).replace('T', ' ')); // 2025-01-27 04:32:00

// 使用 Intl.DateTimeFormat
const formatter = new Intl.DateTimeFormat('zh-TW', {
  year: 'numeric',
  month: '2-digit',
  day: '2-digit',
  hour: '2-digit',
  minute: '2-digit',
  second: '2-digit',
  timeZone: 'Asia/Taipei',
});
console.log(formatter.format(now)); // 2025/01/27 12:32:00

// 使用第三方庫 (date-fns, dayjs)
import { format } from 'date-fns';
console.log(format(now, 'yyyy-MM-dd HH:mm:ss')); // 2025-01-27 12:32:00
```

**Go 的優勢**：格式化更直觀，看到什麼格式就寫什麼，不需要記憶抽象符號。

### 時區處理

#### Go 的時區處理

```go
// 載入不同時區
taipeiTZ, _ := time.LoadLocation("Asia/Taipei")
utcTZ := time.UTC
tokyoTZ, _ := time.LoadLocation("Asia/Tokyo")

// 建立特定時區的時間
taipeiTime := time.Date(2025, 1, 27, 12, 30, 0, 0, taipeiTZ)

// 轉換時區
utcTime := taipeiTime.UTC()
tokyoTime := taipeiTime.In(tokyoTZ)
```

#### JavaScript 的時區處理

```typescript
// JavaScript 時區處理較複雜
const taipeiTime = new Date('2025-01-27T12:30:00+08:00');

// 需要使用 Intl API 或第三方庫
const tokyoFormatter = new Intl.DateTimeFormat('ja-JP', {
  timeZone: 'Asia/Tokyo',
  year: 'numeric',
  month: '2-digit',
  day: '2-digit',
  hour: '2-digit',
  minute: '2-digit',
  second: '2-digit',
});
```

### 資料庫時間類型選擇

#### Go 生態系統推薦

```sql
-- Go 推薦使用 TIMESTAMPTZ（含時區）
CREATE TABLE earthquakes (
    id SERIAL PRIMARY KEY,
    datetime TIMESTAMPTZ NOT NULL,           -- ✅ 推薦：含時區資訊
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);
```

```go
type Earthquake struct {
    ID        int       `json:"id" db:"id"`
    DateTime  time.Time `json:"datetime" db:"datetime"`     // 對應 TIMESTAMPTZ
    CreatedAt time.Time `json:"created_at" db:"created_at"`
    UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}

// Go 的 time.Time 與 PostgreSQL TIMESTAMPTZ 完美整合
func (repo *EarthquakeRepository) Create(eq *Earthquake) error {
    query := `INSERT INTO earthquakes (datetime, created_at, updated_at) VALUES ($1, $2, $3)`
    now := time.Now()  // 自動處理時區轉換
    _, err := repo.db.Exec(query, eq.DateTime, now, now)
    return err
}
```

#### JavaScript 生態系統常見做法

```typescript
// 方法 1：也使用 TIMESTAMPTZ，但處理較複雜
interface Earthquake {
  id: number;
  datetime: Date; // JavaScript Date 對象
  created_at: Date;
  updated_at: Date;
}

// 方法 2：儲存為 VARCHAR + RFC3339 格式（更常見）
interface EarthquakeString {
  id: number;
  datetime: string; // "2025-01-27T12:33:00+08:00"
  created_at: string; // RFC3339 格式
  updated_at: string;
}
```

**為什麼有差異？**

| 特性            | Go + TIMESTAMPTZ   | JavaScript + RFC3339 字串 |
| --------------- | ------------------ | ------------------------- |
| **時區處理**    | 自動，透明         | 手動，需要庫支援          |
| **型別安全**    | 編譯時檢查         | 執行時可能出錯            |
| **JSON 序列化** | 需要自定義         | 天然支援                  |
| **資料庫查詢**  | 原生時間函數       | 需要轉換或字串比較        |
| **效能**        | 更好（二進位儲存） | 稍差（字串儲存）          |

### JSON 序列化中的時間處理

#### Go 的自定義時間序列化

```go
type Earthquake struct {
    ID        int       `json:"id"`
    DateTime  time.Time `json:"datetime"`
    Location  string    `json:"location"`
    CreatedAt time.Time `json:"created_at"`
}

// 自定義 JSON 序列化
func (e Earthquake) MarshalJSON() ([]byte, error) {
    type Alias Earthquake
    return json.Marshal(&struct {
        DateTime  string `json:"datetime"`
        CreatedAt string `json:"created_at"`
        *Alias
    }{
        DateTime:  e.DateTime.Format("2006-01-02 15:04:05"),
        CreatedAt: e.CreatedAt.Format("2006-01-02 15:04:05"),
        Alias:     (*Alias)(&e),
    })
}

// 自定義 JSON 反序列化
func (e *Earthquake) UnmarshalJSON(data []byte) error {
    type Alias Earthquake
    aux := &struct {
        DateTime  string `json:"datetime"`
        CreatedAt string `json:"created_at"`
        *Alias
    }{
        Alias: (*Alias)(e),
    }

    if err := json.Unmarshal(data, &aux); err != nil {
        return err
    }

    var err error
    if e.DateTime, err = time.Parse("2006-01-02 15:04:05", aux.DateTime); err != nil {
        return fmt.Errorf("解析 datetime 失敗: %w", err)
    }

    if e.CreatedAt, err = time.Parse("2006-01-02 15:04:05", aux.CreatedAt); err != nil {
        return fmt.Errorf("解析 created_at 失敗: %w", err)
    }

    return nil
}
```

#### JavaScript 的時間序列化

```typescript
class Earthquake {
  constructor(
    public id: number,
    public datetime: Date,
    public location: string,
    public createdAt: Date,
  ) {}

  // 自定義 JSON 序列化
  toJSON() {
    return {
      id: this.id,
      datetime: this.datetime.toLocaleString('sv-SE'), // YYYY-MM-DD HH:mm:ss
      location: this.location,
      created_at: this.createdAt.toLocaleString('sv-SE'),
    };
  }

  // 從 JSON 建立實例
  static fromJSON(data: any): Earthquake {
    return new Earthquake(
      data.id,
      new Date(data.datetime),
      data.location,
      new Date(data.created_at),
    );
  }
}
```

### 時間相關的業務方法

```go
// Go 的時間業務邏輯
func (e *Earthquake) IsRecent() bool {
    return time.Since(e.DateTime) < 24*time.Hour
}

func (e *Earthquake) GetAge() time.Duration {
    return time.Since(e.DateTime)
}

func (e *Earthquake) GetAgeString() string {
    age := e.GetAge()

    if age < time.Minute {
        return "剛剛"
    } else if age < time.Hour {
        return fmt.Sprintf("%d 分鐘前", int(age.Minutes()))
    } else if age < 24*time.Hour {
        return fmt.Sprintf("%d 小時前", int(age.Hours()))
    } else {
        return fmt.Sprintf("%d 天前", int(age.Hours()/24))
    }
}
```

```typescript
// TypeScript 的時間業務邏輯
class Earthquake {
  isRecent(): boolean {
    const now = new Date();
    const diff = now.getTime() - this.datetime.getTime();
    return diff < 24 * 60 * 60 * 1000; // 24 小時
  }

  getAge(): number {
    const now = new Date();
    return now.getTime() - this.datetime.getTime();
  }

  getAgeString(): string {
    const age = this.getAge();
    const minutes = Math.floor(age / (1000 * 60));
    const hours = Math.floor(age / (1000 * 60 * 60));
    const days = Math.floor(age / (1000 * 60 * 60 * 24));

    if (minutes < 1) return '剛剛';
    else if (hours < 1) return `${minutes} 分鐘前`;
    else if (days < 1) return `${hours} 小時前`;
    else return `${days} 天前`;
  }
}
```

### Go vs JavaScript 時間處理總結

#### Go 的優勢

1. **內建時區支援**：`time.Location` 和 `In()` 方法
2. **直觀的格式化**：使用參考時間而不是抽象符號
3. **型別安全**：`time.Time` 是專門的時間類型
4. **資料庫整合**：與 SQL 時間類型無縫整合
5. **一致的 API**：所有時間操作都使用相同的模式

#### JavaScript 的挑戰

1. **時區處理複雜**：需要 `Intl` API 或第三方庫
2. **格式化繁瑣**：需要手動拼接或使用庫
3. **型別不明確**：`Date` 對象可能包含無效日期
4. **解析問題**：字串解析容易有時區問題
5. **API 不一致**：不同的方法有不同的行為

### 重要概念總結

1. **Go 參考時間**：必須使用固定的 `Mon Jan 2 15:04:05 MST 2006`，不能任意更改
2. **資料庫選擇**：Go 推薦 `TIMESTAMPTZ` + `time.Time`，JavaScript 常用 `VARCHAR` + `RFC3339` 字串
3. **時區處理**：Go 的時區處理比 JavaScript 更直觀和自動化
4. **JSON 序列化**：Go 需要自定義方法，JavaScript 有天然支援但需要小心時區問題

## 🎯 第一課總結

完成「Go 結構體和資料模型設計」第一課，學習了：

1. **Go 結構體基礎**：定義、初始化、零值、方法、接收器類型
2. **JSON 和資料庫標籤**：序列化控制、ORM 映射、可見性規則
3. **結構體嵌入和組合**：方法提升、多重嵌入、與 TypeScript 繼承對比
4. **資料驗證和約束**：型別系統、第三方驗證、守門員模式、錯誤處理哲學
5. **時間處理**：time.Time vs JavaScript Date、格式化、時區、資料庫整合

---

下一課將學習：

- **第二課：Repository 設計模式和介面定義**

---

_學習日期：2025/01/27_  
_課程：Task 2.2 第一課 - Go 結構體和資料模型設計_  
_進度：全部五個小節完成 ✅_
