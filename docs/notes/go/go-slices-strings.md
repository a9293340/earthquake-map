# Go Slices 和 Strings 常用方法指南

## 📋 概述

Go 的 `slice` 和 `string` 提供了豐富的操作方法，類似於 TypeScript 的 Array 和 String 方法，但有 Go 特有的設計哲學和使用模式。

---

## 🔢 Slices（切片）操作

### **基本概念**

```go
// 宣告和初始化
var numbers []int                    // nil slice
numbers = []int{1, 2, 3}            // 字面量初始化
numbers = make([]int, 5)            // 建立長度為 5 的 slice
numbers = make([]int, 5, 10)        // 長度 5，容量 10
```

### **與 TypeScript Array 對比**

| 功能     | TypeScript              | Go                          |
| -------- | ----------------------- | --------------------------- |
| 建立     | `const arr = [1, 2, 3]` | `slice := []int{1, 2, 3}`   |
| 長度     | `arr.length`            | `len(slice)`                |
| 添加元素 | `arr.push(4)`           | `slice = append(slice, 4)`  |
| 切片     | `arr.slice(1, 3)`       | `slice[1:3]`                |
| 查找     | `arr.includes(2)`       | `slices.Contains(slice, 2)` |

---

## 📚 Slices 常用方法

### **1. 基本操作**

#### **append - 添加元素**

```go
// 類似 TypeScript 的 push()
slice := []int{1, 2, 3}
slice = append(slice, 4)           // [1, 2, 3, 4]
slice = append(slice, 5, 6, 7)     // [1, 2, 3, 4, 5, 6, 7]

// 合併 slice（類似 TypeScript 的 concat）
slice1 := []int{1, 2}
slice2 := []int{3, 4}
combined := append(slice1, slice2...)  // [1, 2, 3, 4]
```

#### **切片操作**

```go
// 類似 TypeScript 的 slice()
slice := []int{0, 1, 2, 3, 4, 5}
sub := slice[1:4]      // [1, 2, 3] - 從索引 1 到 3
sub = slice[:3]        // [0, 1, 2] - 從開始到索引 2
sub = slice[2:]        // [2, 3, 4, 5] - 從索引 2 到結尾
sub = slice[:]         // [0, 1, 2, 3, 4, 5] - 完整複製
```

#### **copy - 複製元素**

```go
// 深度複製（TypeScript 需要 [...arr]）
source := []int{1, 2, 3, 4, 5}
dest := make([]int, len(source))
copy(dest, source)     // dest 現在是 [1, 2, 3, 4, 5]

// 部分複製
copy(dest[1:3], source[2:4])  // 複製 source[2:4] 到 dest[1:3]
```

### **2. Go 1.21+ slices 套件方法**

```go
import "slices"
```

#### **Contains - 查找元素**

```go
// 類似 TypeScript 的 includes()
numbers := []int{1, 2, 3, 4, 5}
found := slices.Contains(numbers, 3)  // true

// 字串 slice
names := []string{"Alice", "Bob", "Charlie"}
hasAlice := slices.Contains(names, "Alice")  // true
```

#### **Index - 查找索引**

```go
// 類似 TypeScript 的 indexOf()
numbers := []int{10, 20, 30, 20, 40}
index := slices.Index(numbers, 20)     // 1 (第一個匹配的索引)
index = slices.Index(numbers, 99)      // -1 (找不到)
```

#### **Sort - 排序**

```go
// 類似 TypeScript 的 sort()
numbers := []int{3, 1, 4, 1, 5}
slices.Sort(numbers)                   // [1, 1, 3, 4, 5]

// 自訂排序
slices.SortFunc(numbers, func(a, b int) int {
    return b - a  // 降序排列
})
```

#### **Reverse - 反轉**

```go
// 類似 TypeScript 的 reverse()
numbers := []int{1, 2, 3, 4, 5}
slices.Reverse(numbers)                // [5, 4, 3, 2, 1]
```

#### **Equal - 比較**

```go
// TypeScript 需要手動比較
slice1 := []int{1, 2, 3}
slice2 := []int{1, 2, 3}
equal := slices.Equal(slice1, slice2)  // true
```

#### **Max/Min - 最大最小值**

```go
// TypeScript 使用 Math.max(...arr)
numbers := []int{3, 1, 4, 1, 5}
maxVal := slices.Max(numbers)          // 5
minVal := slices.Min(numbers)          // 1
```

### **3. 進階操作**

#### **刪除元素**

```go
// 刪除指定索引的元素（類似 TypeScript 的 splice）
slice := []int{1, 2, 3, 4, 5}
index := 2  // 刪除索引 2 的元素

// 方法 1：使用 slices.Delete (Go 1.21+)
slice = slices.Delete(slice, index, index+1)  // [1, 2, 4, 5]

// 方法 2：手動切片
slice = append(slice[:index], slice[index+1:]...)
```

#### **插入元素**

```go
// 在指定位置插入元素
slice := []int{1, 2, 4, 5}
index := 2
value := 3

// 方法 1：使用 slices.Insert (Go 1.21+)
slice = slices.Insert(slice, index, value)  // [1, 2, 3, 4, 5]

// 方法 2：手動實作
slice = append(slice[:index], append([]int{value}, slice[index:]...)...)
```

#### **去重**

```go
// 去除重複元素（TypeScript 使用 [...new Set(arr)]）
slice := []int{1, 2, 2, 3, 3, 4}
slices.Sort(slice)                     // 先排序
unique := slices.Compact(slice)        // [1, 2, 3, 4]
```

---

## 🔤 Strings（字串）操作

### **基本概念**

```go
// 字串是不可變的（immutable）
str := "Hello, World!"
// str[0] = 'h'  // 錯誤！不能修改字串
```

### **與 TypeScript String 對比**

| 功能   | TypeScript                  | Go                                       |
| ------ | --------------------------- | ---------------------------------------- |
| 長度   | `str.length`                | `len(str)`                               |
| 包含   | `str.includes("test")`      | `strings.Contains(str, "test")`          |
| 分割   | `str.split(",")`            | `strings.Split(str, ",")`                |
| 替換   | `str.replace("old", "new")` | `strings.Replace(str, "old", "new", -1)` |
| 大小寫 | `str.toLowerCase()`         | `strings.ToLower(str)`                   |

---

## 📚 Strings 常用方法

```go
import "strings"
```

### **1. 查找和檢查**

#### **Contains - 包含檢查**

```go
// 類似 TypeScript 的 includes()
text := "Hello, World!"
hasWorld := strings.Contains(text, "World")     // true
hasworld := strings.Contains(text, "world")     // false (大小寫敏感)
```

#### **HasPrefix/HasSuffix - 前綴後綴檢查**

```go
// 類似 TypeScript 的 startsWith/endsWith
text := "hello.txt"
isHello := strings.HasPrefix(text, "hello")     // true
isTxt := strings.HasSuffix(text, ".txt")        // true
```

#### **Index - 查找位置**

```go
// 類似 TypeScript 的 indexOf()
text := "Hello, World!"
index := strings.Index(text, "World")           // 7
index = strings.Index(text, "xyz")              // -1 (找不到)

// 最後出現的位置（類似 lastIndexOf）
index = strings.LastIndex(text, "l")            // 10
```

#### **Count - 計算出現次數**

```go
// TypeScript 需要手動實作
text := "hello world hello"
count := strings.Count(text, "hello")           // 2
count = strings.Count(text, "l")                // 3
```

### **2. 分割和合併**

#### **Split - 分割字串**

```go
// 類似 TypeScript 的 split()
text := "apple,banana,cherry"
fruits := strings.Split(text, ",")              // ["apple", "banana", "cherry"]

// 限制分割次數
parts := strings.SplitN(text, ",", 2)           // ["apple", "banana,cherry"]

// 按空白字符分割
text = "hello   world  go"
words := strings.Fields(text)                   // ["hello", "world", "go"]
```

#### **Join - 合併字串**

```go
// 類似 TypeScript 的 join()
fruits := []string{"apple", "banana", "cherry"}
text := strings.Join(fruits, ", ")              // "apple, banana, cherry"
```

### **3. 替換和修改**

#### **Replace - 替換**

```go
// 類似 TypeScript 的 replace/replaceAll
text := "hello world hello"
newText := strings.Replace(text, "hello", "hi", 1)   // "hi world hello" (只替換第一個)
newText = strings.Replace(text, "hello", "hi", -1)   // "hi world hi" (替換全部)

// 替換全部（Go 1.12+）
newText = strings.ReplaceAll(text, "hello", "hi")    // "hi world hi"
```

#### **Trim - 去除空白**

```go
// 類似 TypeScript 的 trim()
text := "  hello world  "
trimmed := strings.TrimSpace(text)              // "hello world"

// 去除指定字符
text = "...hello..."
trimmed = strings.Trim(text, ".")               // "hello"
trimmed = strings.TrimLeft(text, ".")           // "hello..."
trimmed = strings.TrimRight(text, ".")          // "...hello"
```

### **4. 大小寫轉換**

```go
text := "Hello World"
lower := strings.ToLower(text)                  // "hello world"
upper := strings.ToUpper(text)                  // "HELLO WORLD"
title := strings.ToTitle(text)                  // "HELLO WORLD" (全大寫)
title = strings.Title(text)                     // "Hello World" (標題格式)
```

### **5. 進階操作**

#### **Builder - 高效字串建構**

```go
// 類似 TypeScript 的陣列 join，但更高效
var builder strings.Builder
builder.WriteString("Hello")
builder.WriteString(", ")
builder.WriteString("World!")
result := builder.String()                      // "Hello, World!"

// 用於迴圈中建構字串
var builder strings.Builder
for i := 0; i < 5; i++ {
    builder.WriteString(fmt.Sprintf("Item %d ", i))
}
result = builder.String()                       // "Item 0 Item 1 Item 2 Item 3 Item 4 "
```

#### **Reader - 字串讀取器**

```go
// 將字串當作 io.Reader 使用
text := "Hello, World!"
reader := strings.NewReader(text)
buffer := make([]byte, 5)
n, err := reader.Read(buffer)                   // 讀取前 5 個字節
```

---

## 🔄 實際應用範例

### **1. 地點關鍵字搜尋（大小寫不敏感）**

```go
// TypeScript 版本
function searchLocation(location: string, keyword: string): boolean {
    return location.toLowerCase().includes(keyword.toLowerCase());
}

// Go 版本
func searchLocation(location, keyword string) bool {
    return strings.Contains(
        strings.ToLower(location),
        strings.ToLower(keyword),
    )
}
```

### **2. 危險等級篩選**

```go
// TypeScript 版本
const dangerLevels = ["dangerous", "warning"];
const isAllowed = dangerLevels.includes(currentLevel);

// Go 版本
dangerLevels := []string{"dangerous", "warning"}
isAllowed := slices.Contains(dangerLevels, currentLevel)
```

### **3. 資料處理管道**

```go
// 處理 CSV 資料
csvLine := "apple,banana,cherry,date"
fruits := strings.Split(csvLine, ",")           // 分割
for i, fruit := range fruits {
    fruits[i] = strings.TrimSpace(fruit)        // 去空白
}
slices.Sort(fruits)                             // 排序
result := strings.Join(fruits, " | ")           // 合併
// 結果: "apple | banana | cherry | date"
```

### **4. 字串建構（效能優化）**

```go
// 低效率方式（每次都建立新字串）
var result string
for i := 0; i < 1000; i++ {
    result += fmt.Sprintf("Item %d ", i)  // 每次都重新分配記憶體
}

// 高效率方式（使用 Builder）
var builder strings.Builder
builder.Grow(1000 * 10)  // 預先分配記憶體
for i := 0; i < 1000; i++ {
    builder.WriteString(fmt.Sprintf("Item %d ", i))
}
result := builder.String()
```

---

## 💡 最佳實踐

### **1. 效能考量**

- **字串連接**：大量字串操作使用 `strings.Builder`
- **切片操作**：預先分配容量 `make([]T, 0, expectedSize)`
- **記憶體管理**：注意切片共享底層陣列的特性

### **2. 安全性**

- **輸入驗證**：使用 `strings.TrimSpace` 清理使用者輸入
- **大小寫處理**：搜尋時使用 `strings.ToLower` 統一大小寫
- **空值檢查**：檢查 slice 長度避免 panic

### **3. 可讀性**

- **語義化方法**：使用 `slices.Contains` 而非手動迴圈
- **明確意圖**：使用 `strings.HasPrefix` 而非 `strings.Index() == 0`
- **一致性**：團隊內統一使用相同的字串處理模式

---

## 🔄 Go vs TypeScript 總結

| 特性         | TypeScript      | Go                        | 備註                               |
| ------------ | --------------- | ------------------------- | ---------------------------------- |
| **可變性**   | 可變            | Slice 可變，String 不可變 | Go 字串修改需建立新字串            |
| **方法位置** | 物件方法        | 套件函數                  | Go 使用 `strings.` 和 `slices.`    |
| **錯誤處理** | 異常            | 返回值                    | Go 的 `Index` 返回 -1 而非拋出異常 |
| **型別安全** | 編譯時 + 執行時 | 編譯時                    | Go 在編譯時檢查型別                |
| **效能**     | V8 優化         | 原生編譯                  | Go 通常有更好的記憶體控制          |

**Go 的設計哲學**：明確、簡潔、高效。雖然語法可能比 TypeScript 稍微冗長，但提供了更好的效能和記憶體控制。

---

## 🗺️ Maps（映射）操作

### **基本概念**

```go
// 宣告和初始化
var userMap map[string]int                    // nil map
userMap = make(map[string]int)               // 空 map
userMap = map[string]int{                    // 字面量初始化
    "Alice": 25,
    "Bob":   30,
}
```

### **與 TypeScript Object/Map 對比**

| 功能     | TypeScript Object            | TypeScript Map                | Go Map                              |
| -------- | ---------------------------- | ----------------------------- | ----------------------------------- |
| 建立     | `const obj = {key: "value"}` | `new Map([["key", "value"]])` | `map[string]string{"key": "value"}` |
| 取值     | `obj.key` 或 `obj["key"]`    | `map.get("key")`              | `value := m["key"]`                 |
| 設值     | `obj.key = "value"`          | `map.set("key", "value")`     | `m["key"] = "value"`                |
| 刪除     | `delete obj.key`             | `map.delete("key")`           | `delete(m, "key")`                  |
| 檢查存在 | `"key" in obj`               | `map.has("key")`              | `_, exists := m["key"]`             |
| 大小     | `Object.keys(obj).length`    | `map.size`                    | `len(m)`                            |

---

## 📚 Maps 常用操作

### **1. 基本操作**

#### **建立和初始化**

```go
// 方式 1：make 函數
userAges := make(map[string]int)
userAges["Alice"] = 25
userAges["Bob"] = 30

// 方式 2：字面量語法
userAges := map[string]int{
    "Alice": 25,
    "Bob":   30,
    "Carol": 28,
}

// 方式 3：指定容量（效能優化）
userAges := make(map[string]int, 100)  // 預期 100 個元素
```

#### **取值和存在檢查**

```go
// 基本取值
age := userAges["Alice"]  // 如果不存在，返回零值 0

// 安全取值（檢查是否存在）
age, exists := userAges["Alice"]
if exists {
    fmt.Printf("Alice is %d years old\n", age)
} else {
    fmt.Println("Alice not found")
}

// 簡化寫法
if age, exists := userAges["Alice"]; exists {
    fmt.Printf("Alice is %d years old\n", age)
}
```

#### **設值和刪除**

```go
// 設值
userAges["David"] = 35

// 刪除
delete(userAges, "Bob")

// 檢查刪除後的狀態
_, exists := userAges["Bob"]  // false
```

### **2. 迭代操作**

#### **遍歷 key-value**

```go
// 類似 TypeScript 的 Object.entries() 或 Map.entries()
userAges := map[string]int{
    "Alice": 25,
    "Bob":   30,
    "Carol": 28,
}

// 遍歷所有 key-value
for name, age := range userAges {
    fmt.Printf("%s is %d years old\n", name, age)
}

// 只遍歷 key（類似 Object.keys()）
for name := range userAges {
    fmt.Printf("User: %s\n", name)
}

// 只遍歷 value（類似 Object.values()）
for _, age := range userAges {
    fmt.Printf("Age: %d\n", age)
}
```

### **3. 進階操作**

#### **複製 Map**

```go
// 淺複製（類似 TypeScript 的 {...obj}）
original := map[string]int{"Alice": 25, "Bob": 30}
copied := make(map[string]int)

for key, value := range original {
    copied[key] = value
}

// 或使用 maps 套件（Go 1.21+）
import "maps"
copied := maps.Clone(original)
```

#### **合併 Map**

```go
// 類似 TypeScript 的 Object.assign() 或 {...obj1, ...obj2}
map1 := map[string]int{"Alice": 25, "Bob": 30}
map2 := map[string]int{"Carol": 28, "Alice": 26}  // Alice 會被覆蓋

// 手動合併
for key, value := range map2 {
    map1[key] = value
}
// 結果：map1 = {"Alice": 26, "Bob": 30, "Carol": 28}

// 使用 maps 套件（Go 1.21+）
maps.Copy(map1, map2)  // 將 map2 複製到 map1
```

#### **篩選和轉換**

```go
// 篩選（類似 TypeScript 的 filter）
userAges := map[string]int{
    "Alice": 25,
    "Bob":   17,
    "Carol": 30,
}

adults := make(map[string]int)
for name, age := range userAges {
    if age >= 18 {
        adults[name] = age
    }
}

// 轉換值（類似 TypeScript 的 map）
ageInMonths := make(map[string]int)
for name, age := range userAges {
    ageInMonths[name] = age * 12
}
```

### **4. 實際應用範例**

#### **計數器（Counter）**

```go
// 類似 TypeScript 的 Map 用法
text := "hello world"
charCount := make(map[rune]int)

for _, char := range text {
    charCount[char]++  // 自動處理零值
}
// 結果：{'h': 1, 'e': 1, 'l': 3, 'o': 2, ' ': 1, 'w': 1, 'r': 1, 'd': 1}
```

#### **索引建立**

```go
// 建立 ID 到使用者的索引
users := []User{
    {ID: 1, Name: "Alice"},
    {ID: 2, Name: "Bob"},
    {ID: 3, Name: "Carol"},
}

userIndex := make(map[int]User)
for _, user := range users {
    userIndex[user.ID] = user
}

// 快速查找
if user, exists := userIndex[2]; exists {
    fmt.Printf("Found user: %s\n", user.Name)
}
```

#### **集合操作（Set）**

```go
// Go 沒有內建 Set，使用 map[T]bool 模擬
// 類似 TypeScript 的 Set
uniqueWords := make(map[string]bool)
words := []string{"apple", "banana", "apple", "cherry", "banana"}

for _, word := range words {
    uniqueWords[word] = true
}

// 檢查是否存在
if uniqueWords["apple"] {
    fmt.Println("Apple exists in set")
}

// 轉換回 slice
var result []string
for word := range uniqueWords {
    result = append(result, word)
}
// 結果：["apple", "banana", "cherry"]（順序不保證）
```

#### **分組操作**

```go
// 按年齡分組使用者
users := []User{
    {Name: "Alice", Age: 25},
    {Name: "Bob", Age: 25},
    {Name: "Carol", Age: 30},
}

ageGroups := make(map[int][]User)
for _, user := range users {
    ageGroups[user.Age] = append(ageGroups[user.Age], user)
}
// 結果：{25: [{Alice, 25}, {Bob, 25}], 30: [{Carol, 30}]}
```

### **5. Maps 套件（Go 1.21+）**

```go
import "maps"

// 複製
original := map[string]int{"a": 1, "b": 2}
copied := maps.Clone(original)

// 比較
map1 := map[string]int{"a": 1, "b": 2}
map2 := map[string]int{"a": 1, "b": 2}
equal := maps.Equal(map1, map2)  // true

// 清空
maps.Clear(original)  // original 變成空 map

// 獲取所有 keys（Go 1.23+）
keys := maps.Keys(map1)    // []string{"a", "b"}
values := maps.Values(map1) // []int{1, 2}
```

---

## 🔄 Map vs TypeScript 對比總結

### **語法對比**

```typescript
// TypeScript Object
const userAges = {
  Alice: 25,
  Bob: 30,
};
const age = userAges['Alice'];
delete userAges['Bob'];

// TypeScript Map
const userAges = new Map([
  ['Alice', 25],
  ['Bob', 30],
]);
const age = userAges.get('Alice');
userAges.delete('Bob');
```

```go
// Go Map
userAges := map[string]int{
    "Alice": 25,
    "Bob":   30,
}
age := userAges["Alice"]
delete(userAges, "Bob")
```

### **特性對比**

| 特性         | TypeScript Object   | TypeScript Map  | Go Map         |
| ------------ | ------------------- | --------------- | -------------- |
| **key 型別** | string/symbol       | 任意型別        | 任意可比較型別 |
| **順序保證** | 插入順序（ES2015+） | 插入順序        | 無順序保證     |
| **效能**     | 屬性存取快          | 大量 key 時較快 | 原生實作，很快 |
| **序列化**   | JSON.stringify      | 需手動轉換      | 需手動轉換     |
| **型別安全** | 編譯時檢查          | 編譯時檢查      | 編譯時檢查     |

---

## 💡 Map 最佳實踐

### **1. 效能優化**

```go
// 預先分配容量
userMap := make(map[string]int, expectedSize)

// 避免在迴圈中重複檢查存在性
if users, exists := groupedUsers[department]; exists {
    // 直接操作 users
} else {
    groupedUsers[department] = []User{user}
}
```

### **2. 安全性**

```go
// 總是檢查 key 是否存在
if value, exists := myMap[key]; exists {
    // 安全使用 value
} else {
    // 處理不存在的情況
}

// 避免併發讀寫（使用 sync.RWMutex 或 sync.Map）
var mu sync.RWMutex
mu.Lock()
myMap[key] = value
mu.Unlock()
```

### **3. 記憶體管理**

```go
// 刪除大量元素後，考慮重建 map
if len(myMap) < originalSize/4 {
    newMap := make(map[string]int, len(myMap))
    for k, v := range myMap {
        newMap[k] = v
    }
    myMap = newMap
}
```

### **4. 常見模式**

```go
// 計數器模式
counts := make(map[string]int)
for _, item := range items {
    counts[item]++
}

// 索引模式
index := make(map[int]Item)
for _, item := range items {
    index[item.ID] = item
}

// 集合模式
set := make(map[string]bool)
for _, item := range items {
    set[item] = true
}

// 分組模式
groups := make(map[string][]Item)
for _, item := range items {
    groups[item.Category] = append(groups[item.Category], item)
}
```

**Go Maps 提供了高效、型別安全的鍵值對存儲，是處理索引、計數、分組等場景的理想選擇！** 🗺️

---

## **🏗️ Go Package 系統和可見性規則**

### **📚 Package 基本概念**

#### **1. Package 定義**

```go
// 所有檔案都必須聲明 package
package service  // package 名稱

// 同一個目錄下的所有 .go 檔案必須屬於同一個 package
```

#### **2. 可見性規則**

```go
// 大寫開頭 = Public (外部可見)
type EarthquakeService interface { ... }  // 外部可使用
func NewEarthquakeService(...) { ... }    // 外部可建立

// 小寫開頭 = Package-private (內部可見)
func calculateDangerLevel(...) { ... }    // 只有 service package 內可用
func validateEarthquakeData(...) { ... }  // 封裝實作細節
```

### **🔄 Go vs TypeScript 模組系統對比**

| 特性           | Go Package     | TypeScript Module  |
| -------------- | -------------- | ------------------ |
| **檔案關係**   | 共享命名空間   | 獨立模組           |
| **引用方式**   | 直接使用       | 明確 import/export |
| **可見性控制** | 大小寫命名     | export 關鍵字      |
| **編譯檢查**   | Package 為單位 | 檔案為單位         |

#### **TypeScript 範例**

```typescript
// helpers.ts
export function calculateDangerLevel(...) { ... }  // 明確 export
function internalHelper(...) { ... }               // 不 export = 私有

// crud.ts
import { calculateDangerLevel } from './helpers';   // 明確 import

export class EarthquakeService {
    createAlert() {
        const level = calculateDangerLevel(...);     // 需要 import
        // const result = internalHelper(...);       // ❌ 無法使用
    }
}
```

#### **Go 範例**

```go
// earthquake_helpers.go
package service

func calculateDangerLevel(...) { ... }  // 小寫 = package 內部可見
func CalculateDangerLevel(...) { ... }   // 大寫 = 外部也可見

// earthquake_crud.go
package service  // 同一個 package

func (s *earthquakeServiceImpl) CreateAlert() {
    level := calculateDangerLevel(...)   // ✅ 直接使用，不需要 import
    level2 := CalculateDangerLevel(...)  // ✅ 也可以使用
}
```

### **🎯 Package 內檔案互相引用**

#### **同一 Package 內的檔案**

```go
// internal/service/earthquake_helpers.go
package service

func calculateDangerLevel(magnitude, depth float64) string {
    if magnitude >= 5.0 && depth <= 50.0 {
        return "dangerous"
    }
    return "safe"
}

// internal/service/earthquake_crud.go
package service

func (s *earthquakeServiceImpl) CreateAlert(...) {
    // ✅ 可以直接使用 calculateDangerLevel()
    dangerLevel := calculateDangerLevel(earthquake.Magnitude, earthquake.Depth)
}
```

#### **不同 Package 間的使用**

```go
// main.go (在不同的 package)
package main

import "earthquake-visualization/internal/service"

func main() {
    // ❌ 編譯錯誤：calculateDangerLevel 不可見（小寫）
    // level := service.calculateDangerLevel(5.0, 10.0)

    // ✅ 如果函數是大寫開頭，就可以使用
    // level := service.CalculateDangerLevel(5.0, 10.0)

    // ✅ 正確的使用方式：使用公開的 API
    earthquakeService := service.NewEarthquakeService(repo)
    detail, err := earthquakeService.GetEarthquakeById(ctx, 1)
}
```

### **🏗️ 檔案組織最佳實踐**

#### **1. 檔案命名規範**

```go
// 推薦：功能前綴 + 描述
earthquake_crud.go      // CRUD 操作
earthquake_query.go     // 查詢操作
earthquake_stats.go     // 統計分析
earthquake_helpers.go   // 輔助函數
earthquake_types.go     // 型別定義

// 避免：過於簡化
crud.go    // 不清楚是哪個領域的 CRUD
utils.go   // 太泛化，不知道包含什麼
```

#### **2. 檔案大小控制**

```go
// Go 社群建議的檔案大小
✅ 理想範圍: 200-500 行
⚠️  注意範圍: 500-800 行
❌ 需要重構: 800+ 行
🚨 立即重構: 1000+ 行
```

#### **3. 職責分離原則**

```go
// 主檔案：介面定義
type EarthquakeService interface { ... }
func NewEarthquakeService(...) EarthquakeService { ... }

// 型別檔案：資料結構
type CreateEarthquakeData struct { ... }
type EarthquakeDetail struct { ... }

// 功能檔案：具體實作
func (s *Service) CreateAlert(...) { ... }
func (s *Service) GetById(...) { ... }

// 輔助檔案：純函數
func calculateDangerLevel(...) { ... }
func validateData(...) { ... }
```

### **💡 設計哲學和優勢**

#### **1. Go 的設計哲學**

- **簡單明確**：大小寫就決定可見性，不需要額外關鍵字
- **Package 為單位**：同一個 package 內完全共享
- **強制封裝**：外部無法存取內部實作

#### **2. 與其他語言的差異**

- **TypeScript**：需要明確 export/import，更靈活但更複雜
- **Java**：使用 public/private 關鍵字，更明確但更冗長
- **Go**：自動根據命名規則，更簡單但更嚴格

#### **3. 實際應用優勢**

```go
// 重構友善：移動函數到不同檔案不需要修改 import
// 從 earthquake.go 移動到 earthquake_helpers.go
func calculateDangerLevel(...) { ... }  // 其他檔案仍可直接使用

// 編譯保證：Package 內所有檔案一起編譯檢查
// 確保所有引用都是有效的

// 團隊協作：不同開發者可以同時修改不同檔案
// 不會因為 import 路徑衝突而產生合併問題
```

**下一步**：學習 Go 的其他重要概念，如 channels、goroutines 等！ 🚀
