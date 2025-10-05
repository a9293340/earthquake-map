# Go Repository 設計模式和介面定義

> **課程**：Task 2.2 第二課 - Repository 設計模式和介面定義  
> **學習日期**：2025/01/27  
> **進度**：第一小節完成

---

## 🎯 課程目標

學習 Go 中的 Repository 設計模式，理解如何透過介面（interface）建立可測試、可維護的資料存取層。

---

## 📖 第一小節：Repository 模式概念和優勢

### 什麼是 Repository 模式？

Repository 模式是一種設計模式，用來封裝資料存取邏輯，提供統一的介面來操作資料，無論資料來源是資料庫、API、檔案系統或記憶體。

### Repository 模式的核心概念

```go
// Repository 模式的基本概念
// 1. 定義介面（契約）
type UserRepository interface {
    Create(user *User) error
    FindByID(id int) (*User, error)
    FindByEmail(email string) (*User, error)
    Update(user *User) error
    Delete(id int) error
}

// 2. 實作具體的資料存取
type PostgreSQLUserRepository struct {
    db *sql.DB
}

// 3. 業務邏輯只依賴介面，不依賴具體實作
type UserService struct {
    userRepo UserRepository  // 依賴介面，不是具體實作
}
```

### 與 TypeScript/JavaScript 的對比

#### TypeScript 中的 Repository 模式

```typescript
// TypeScript 中的 Repository 模式
interface UserRepository {
  create(user: User): Promise<User>;
  findById(id: number): Promise<User | null>;
  findByEmail(email: string): Promise<User | null>;
  update(user: User): Promise<User>;
  delete(id: number): Promise<void>;
}

// 具體實作
class PostgreSQLUserRepository implements UserRepository {
  constructor(private db: Database) {}

  async create(user: User): Promise<User> {
    // 實作邏輯
  }

  async findById(id: number): Promise<User | null> {
    // 實作邏輯
  }
}

// 業務邏輯服務
class UserService {
  constructor(private userRepository: UserRepository) {}

  async createUser(userData: CreateUserData): Promise<User> {
    // 使用 repository 介面
    return this.userRepository.create(userData);
  }
}
```

#### JavaScript 的傳統做法（沒有介面）

```javascript
// JavaScript 傳統做法（較不結構化）
class UserService {
  constructor(database) {
    this.db = database; // 直接依賴資料庫
  }

  async createUser(userData) {
    // 直接寫 SQL 或資料庫操作
    const result = await this.db.query('INSERT INTO users...');
    return result;
  }
}

// 問題：業務邏輯和資料存取邏輯混在一起
// 難以測試、難以更換資料來源
```

### Repository 模式的優勢

#### 1. 關注點分離（Separation of Concerns）

```go
// ❌ 沒有 Repository 模式：業務邏輯和資料存取混合
type UserService struct {
    db *sql.DB
}

func (s *UserService) CreateUser(userData CreateUserData) (*User, error) {
    // 業務邏輯驗證
    if err := validateUserData(userData); err != nil {
        return nil, err
    }

    // 資料庫操作直接寫在業務邏輯中
    query := `INSERT INTO users (name, email) VALUES ($1, $2) RETURNING id`
    var userID int
    err := s.db.QueryRow(query, userData.Name, userData.Email).Scan(&userID)
    if err != nil {
        return nil, err
    }

    // 更多業務邏輯...
    return &User{ID: userID, Name: userData.Name, Email: userData.Email}, nil
}
```

```go
// ✅ 使用 Repository 模式：清楚分離
type UserService struct {
    userRepo UserRepository  // 只依賴介面
}

func (s *UserService) CreateUser(userData CreateUserData) (*User, error) {
    // 專注於業務邏輯
    if err := validateUserData(userData); err != nil {
        return nil, err
    }

    user := &User{
        Name:  userData.Name,
        Email: userData.Email,
    }

    // 資料存取委託給 Repository
    if err := s.userRepo.Create(user); err != nil {
        return nil, fmt.Errorf("建立使用者失敗: %w", err)
    }

    // 更多業務邏輯...
    return user, nil
}
```

#### 2. 可測試性（Testability）

```go
// 測試時可以使用 Mock Repository
type MockUserRepository struct {
    users map[int]*User
    nextID int
}

func (m *MockUserRepository) Create(user *User) error {
    m.nextID++
    user.ID = m.nextID
    m.users[user.ID] = user
    return nil
}

func (m *MockUserRepository) FindByID(id int) (*User, error) {
    if user, exists := m.users[id]; exists {
        return user, nil
    }
    return nil, fmt.Errorf("使用者不存在")
}

// 測試業務邏輯，不需要真實資料庫
func TestUserService_CreateUser(t *testing.T) {
    mockRepo := &MockUserRepository{
        users: make(map[int]*User),
        nextID: 0,
    }

    userService := &UserService{userRepo: mockRepo}

    userData := CreateUserData{
        Name:  "測試使用者",
        Email: "test@example.com",
    }

    user, err := userService.CreateUser(userData)

    assert.NoError(t, err)
    assert.Equal(t, "測試使用者", user.Name)
    assert.Equal(t, 1, user.ID)
}
```

#### TypeScript 的測試對比

```typescript
// TypeScript 中的 Mock Repository
class MockUserRepository implements UserRepository {
  private users = new Map<number, User>();
  private nextId = 1;

  async create(user: User): Promise<User> {
    user.id = this.nextId++;
    this.users.set(user.id, user);
    return user;
  }

  async findById(id: number): Promise<User | null> {
    return this.users.get(id) || null;
  }
}

// Jest 測試
describe('UserService', () => {
  it('should create user successfully', async () => {
    const mockRepo = new MockUserRepository();
    const userService = new UserService(mockRepo);

    const userData = {
      name: '測試使用者',
      email: 'test@example.com',
    };

    const user = await userService.createUser(userData);

    expect(user.name).toBe('測試使用者');
    expect(user.id).toBe(1);
  });
});
```

#### 3. 靈活性和可擴展性

```go
// 可以輕鬆切換不同的資料來源
func main() {
    var userRepo UserRepository

    // 根據環境選擇不同的實作
    switch os.Getenv("DATA_SOURCE") {
    case "postgres":
        userRepo = NewPostgreSQLUserRepository(db)
    case "mongodb":
        userRepo = NewMongoUserRepository(mongoClient)
    case "memory":
        userRepo = NewInMemoryUserRepository()
    case "redis":
        userRepo = NewRedisUserRepository(redisClient)
    default:
        userRepo = NewPostgreSQLUserRepository(db)
    }

    // 業務邏輯完全不需要改變
    userService := &UserService{userRepo: userRepo}
}
```

#### 4. 依賴反轉原則（Dependency Inversion Principle）

```go
// 高層模組（業務邏輯）不依賴低層模組（資料存取）
// 兩者都依賴抽象（介面）

// 抽象層
type UserRepository interface {
    Create(user *User) error
    FindByID(id int) (*User, error)
}

// 高層模組（業務邏輯）
type UserService struct {
    userRepo UserRepository  // 依賴抽象
}

// 低層模組（資料存取）
type PostgreSQLUserRepository struct {
    db *sql.DB
}

func (r *PostgreSQLUserRepository) Create(user *User) error {
    // 具體的資料庫操作
}
```

### Go vs JavaScript/TypeScript Repository 模式比較

| 特性           | Go                  | TypeScript          | JavaScript          |
| -------------- | ------------------- | ------------------- | ------------------- |
| **介面定義**   | 原生 interface 支援 | 原生 interface 支援 | 需要文件或註解      |
| **編譯時檢查** | ✅ 強制實作介面     | ✅ 強制實作介面     | ❌ 執行時才發現錯誤 |
| **依賴注入**   | 手動或使用 DI 框架  | 手動或使用 DI 框架  | 通常手動            |
| **測試友好度** | ✅ Mock 容易        | ✅ Mock 容易        | 需要額外工具        |
| **效能**       | 編譯時優化          | 需要轉譯            | 解釋執行            |

### 實際應用場景

#### 地震資料的 Repository 設計

```go
// 地震資料的 Repository 介面
type EarthquakeRepository interface {
    // 基本 CRUD 操作
    Create(earthquake *Earthquake) error
    FindByID(id int) (*Earthquake, error)
    Update(earthquake *Earthquake) error
    Delete(id int) error

    // 業務相關查詢
    FindByDateRange(start, end time.Time) ([]*Earthquake, error)
    FindByMagnitudeRange(minMag, maxMag float64) ([]*Earthquake, error)
    FindNearby(lat, lng float64, radiusKm float64) ([]*Earthquake, error)

    // 統計查詢
    CountByDateRange(start, end time.Time) (int, error)
    GetMagnitudeStats() (*MagnitudeStats, error)
}
```

```typescript
// 對應的 TypeScript 介面
interface EarthquakeRepository {
  // 基本 CRUD 操作
  create(earthquake: Earthquake): Promise<Earthquake>;
  findById(id: number): Promise<Earthquake | null>;
  update(earthquake: Earthquake): Promise<Earthquake>;
  delete(id: number): Promise<void>;

  // 業務相關查詢
  findByDateRange(start: Date, end: Date): Promise<Earthquake[]>;
  findByMagnitudeRange(minMag: number, maxMag: number): Promise<Earthquake[]>;
  findNearby(lat: number, lng: number, radiusKm: number): Promise<Earthquake[]>;

  // 統計查詢
  countByDateRange(start: Date, end: Date): Promise<number>;
  getMagnitudeStats(): Promise<MagnitudeStats>;
}
```

## 🔄 架構層級對比：TypeScript DAL vs Go Repository

### TypeScript DAL 模式（學員熟悉的架構）

```typescript
// 1. DAL Service 封裝所有資料庫操作
class UserDALService {
  constructor(private db: Database) {}

  async createUser(userData: CreateUserData): Promise<User> {
    const query = 'INSERT INTO users (name, email) VALUES ($1, $2) RETURNING *';
    const result = await this.db.query(query, [userData.name, userData.email]);
    return result.rows[0];
  }

  async findUserById(id: number): Promise<User | null> {
    const query = 'SELECT * FROM users WHERE id = $1';
    const result = await this.db.query(query, [id]);
    return result.rows[0] || null;
  }
}

// 2. Business Service 依賴 DAL Service
class UserService {
  constructor(private userDAL: UserDALService) {}

  async registerUser(userData: RegisterUserData): Promise<User> {
    // 商業邏輯：驗證、處理、轉換
    if (!this.isValidEmail(userData.email)) {
      throw new Error('Invalid email format');
    }

    // 委託給 DAL 處理資料庫操作
    const user = await this.userDAL.createUser({
      name: userData.name,
      email: userData.email.toLowerCase(),
    });

    // 更多商業邏輯：發送歡迎郵件等
    await this.sendWelcomeEmail(user);

    return user;
  }
}

// 3. Handler 依賴 Business Service
class UserHandler {
  constructor(private userService: UserService) {}

  async register(req: Request, res: Response) {
    try {
      const user = await this.userService.registerUser(req.body);
      res.json({ success: true, user });
    } catch (error) {
      res.status(400).json({ error: error.message });
    }
  }
}
```

### Go Repository 模式（相同概念，不同實作）

```go
// 1. Repository Interface（對應 DAL Service 介面）
type UserRepository interface {
    Create(user *User) error
    FindByID(id int) (*User, error)
    Update(id int, updates map[string]interface{}) (*User, error)
}

// 2. Repository Implementation（對應 DAL Service 實作）
type PostgreSQLUserRepository struct {
    db *sql.DB
}

func (r *PostgreSQLUserRepository) Create(user *User) error {
    query := `INSERT INTO users (name, email) VALUES ($1, $2) RETURNING id`
    err := r.db.QueryRow(query, user.Name, user.Email).Scan(&user.ID)
    return err
}

func (r *PostgreSQLUserRepository) FindByID(id int) (*User, error) {
    query := `SELECT id, name, email FROM users WHERE id = $1`
    user := &User{}
    err := r.db.QueryRow(query, id).Scan(&user.ID, &user.Name, &user.Email)
    if err != nil {
        return nil, err
    }
    return user, nil
}

// 3. Business Service（對應 Business Service）
type UserService struct {
    userRepo UserRepository  // 依賴 Repository 介面
}

func (s *UserService) RegisterUser(userData RegisterUserData) (*User, error) {
    // 商業邏輯：驗證、處理、轉換
    if !s.isValidEmail(userData.Email) {
        return nil, fmt.Errorf("invalid email format")
    }

    user := &User{
        Name:  userData.Name,
        Email: strings.ToLower(userData.Email),
    }

    // 委託給 Repository 處理資料庫操作
    if err := s.userRepo.Create(user); err != nil {
        return nil, fmt.Errorf("failed to create user: %w", err)
    }

    // 更多商業邏輯：發送歡迎郵件等
    if err := s.sendWelcomeEmail(user); err != nil {
        // 記錄錯誤但不影響註冊流程
        log.Printf("Failed to send welcome email: %v", err)
    }

    return user, nil
}

// 4. Handler（對應 Handler）
type UserHandler struct {
    userService *UserService
}

func (h *UserHandler) Register(c *gin.Context) {
    var userData RegisterUserData
    if err := c.ShouldBindJSON(&userData); err != nil {
        c.JSON(400, gin.H{"error": "Invalid request data"})
        return
    }

    user, err := h.userService.RegisterUser(userData)
    if err != nil {
        c.JSON(400, gin.H{"error": err.Error()})
        return
    }

    c.JSON(200, gin.H{"success": true, "user": user})
}
```

### 架構層級對比

#### TypeScript 架構

```
Handler → Business Service → DAL Service → Database
   ↓           ↓              ↓
API 層     商業邏輯層      資料存取層
```

#### Go Repository 架構

```
Handler → Business Service → Repository → Database
   ↓           ↓              ↓
API 層     商業邏輯層      資料存取層
```

### 核心概念完全一樣！

| 概念             | TypeScript DAL   | Go Repository   |
| ---------------- | ---------------- | --------------- |
| **資料存取封裝** | DAL Service      | Repository      |
| **商業邏輯分離** | Business Service | Service         |
| **依賴注入**     | Constructor DI   | Interface DI    |
| **測試隔離**     | Mock DAL         | Mock Repository |
| **關注點分離**   | ✅               | ✅              |

### 主要差異點

#### 1. 介面定義方式

```typescript
// TypeScript：通常直接依賴具體 Class
class UserService {
  constructor(private userDAL: UserDALService) {} // 依賴具體類別
}

// 或者使用 Interface（較少見）
interface IUserDAL {
  createUser(data: CreateUserData): Promise<User>;
}

class UserService {
  constructor(private userDAL: IUserDAL) {} // 依賴介面
}
```

```go
// Go：強制使用 Interface
type UserRepository interface {  // 必須定義介面
    Create(user *User) error
}

type UserService struct {
    userRepo UserRepository  // 只能依賴介面
}
```

#### 2. 錯誤處理方式

```typescript
// TypeScript：Exception 機制
class UserDALService {
  async createUser(userData: CreateUserData): Promise<User> {
    try {
      const result = await this.db.query(query, params);
      return result.rows[0];
    } catch (error) {
      throw new DatabaseError('Failed to create user', error);
    }
  }
}
```

```go
// Go：明確的錯誤回傳
func (r *PostgreSQLUserRepository) Create(user *User) error {
    err := r.db.QueryRow(query, user.Name, user.Email).Scan(&user.ID)
    if err != nil {
        return fmt.Errorf("failed to create user: %w", err)
    }
    return nil
}
```

#### 3. 依賴注入實作

```typescript
// TypeScript：通常使用 DI 容器或手動注入
// 使用 InversifyJS 或類似框架
@injectable()
class UserService {
  constructor(@inject('UserDAL') private userDAL: IUserDAL) {}
}

// 或手動注入
const userDAL = new UserDALService(database);
const userService = new UserService(userDAL);
const userHandler = new UserHandler(userService);
```

```go
// Go：通常手動注入或使用簡單的 DI
func main() {
    // 手動依賴注入
    db := database.Connect(config)
    userRepo := NewPostgreSQLUserRepository(db)
    userService := NewUserService(userRepo)
    userHandler := NewUserHandler(userService)

    // 或使用 Wire 等 DI 工具
}
```

## 💡 重點總結

1. **Repository 模式**：封裝資料存取邏輯，提供統一介面
2. **關注點分離**：業務邏輯和資料存取邏輯分開
3. **可測試性**：透過 Mock Repository 輕鬆測試業務邏輯
4. **靈活性**：可以輕鬆切換不同的資料來源
5. **依賴反轉**：高層模組依賴抽象，不依賴具體實作
6. **與 TypeScript DAL 相同**：概念完全一樣，只是實作方式不同

---

## 📖 第二小節：Go Interface 的詳細使用方式

### Go Interface 基礎概念

Go 的 Interface 是一種類型，它定義了一組方法的簽名（signature）。任何類型只要實作了這些方法，就自動滿足該 Interface，這稱為「隱式實作」（Implicit Implementation）。

### 基本語法

```go
// 定義 Interface
type Writer interface {
    Write([]byte) (int, error)
}

type Reader interface {
    Read([]byte) (int, error)
}

// 組合 Interface
type ReadWriter interface {
    Reader
    Writer
}
```

### 與 TypeScript Interface 的對比

#### TypeScript Interface

```typescript
// TypeScript 需要明確實作 Interface
interface Writer {
  write(data: Uint8Array): Promise<number>;
}

interface Reader {
  read(buffer: Uint8Array): Promise<number>;
}

// 明確實作
class FileHandler implements Writer, Reader {
  async write(data: Uint8Array): Promise<number> {
    // 實作邏輯
    return data.length;
  }

  async read(buffer: Uint8Array): Promise<number> {
    // 實作邏輯
    return buffer.length;
  }
}

// 組合 Interface
interface ReadWriter extends Reader, Writer {}
```

#### Go Interface（隱式實作）

```go
// Go 不需要明確聲明實作 Interface
type FileHandler struct {
    filename string
}

// 只要實作了方法，就自動滿足 Interface
func (f *FileHandler) Write(data []byte) (int, error) {
    // 實作邏輯
    return len(data), nil
}

func (f *FileHandler) Read(data []byte) (int, error) {
    // 實作邏輯
    return len(data), nil
}

// FileHandler 自動滿足 Writer, Reader, ReadWriter Interface
// 不需要明確聲明 "implements"
```

### Duck Typing（鴨子類型）

**"如果它走路像鴨子，叫聲像鴨子，那它就是鴨子"**

```go
// 定義 Interface
type Duck interface {
    Quack() string
    Walk() string
}

// 真正的鴨子
type RealDuck struct {
    name string
}

func (d *RealDuck) Quack() string {
    return "Quack! Quack!"
}

func (d *RealDuck) Walk() string {
    return "waddle waddle"
}

// 機器鴨子
type RobotDuck struct {
    model string
}

func (r *RobotDuck) Quack() string {
    return "BEEP QUACK BEEP"
}

func (r *RobotDuck) Walk() string {
    return "mechanical steps"
}

// 使用 Duck Interface
func MakeDuckSound(d Duck) {
    fmt.Println(d.Quack())
    fmt.Println(d.Walk())
}

func main() {
    real := &RealDuck{name: "Donald"}
    robot := &RobotDuck{model: "DX-2000"}

    // 兩者都滿足 Duck Interface
    MakeDuckSound(real)   // Quack! Quack! \n waddle waddle
    MakeDuckSound(robot)  // BEEP QUACK BEEP \n mechanical steps
}
```

#### TypeScript 的類似概念

```typescript
// TypeScript 也有 Duck Typing，但需要明確型別
interface Duck {
  quack(): string;
  walk(): string;
}

class RealDuck implements Duck {
  constructor(private name: string) {}

  quack(): string {
    return 'Quack! Quack!';
  }

  walk(): string {
    return 'waddle waddle';
  }
}

class RobotDuck implements Duck {
  constructor(private model: string) {}

  quack(): string {
    return 'BEEP QUACK BEEP';
  }

  walk(): string {
    return 'mechanical steps';
  }
}

// 使用 Duck Interface
function makeDuckSound(duck: Duck): void {
  console.log(duck.quack());
  console.log(duck.walk());
}

// TypeScript 也支援結構化類型（Structural Typing）
const fakeDuck = {
  quack: () => 'Fake quack',
  walk: () => 'Fake walk',
};

makeDuckSound(fakeDuck); // 也能工作，不需要明確實作 Interface
```

### Interface 的實際應用

#### Repository 模式中的 Interface

```go
// 地震資料的 Repository Interface
type EarthquakeRepository interface {
    // 基本 CRUD
    Create(earthquake *Earthquake) error
    FindByID(id int) (*Earthquake, error)
    Update(earthquake *Earthquake) error
    Delete(id int) error

    // 業務查詢
    FindByDateRange(start, end time.Time) ([]*Earthquake, error)
    FindNearby(lat, lng float64, radiusKm float64) ([]*Earthquake, error)
}

// PostgreSQL 實作
type PostgreSQLEarthquakeRepository struct {
    db *sql.DB
}

func (r *PostgreSQLEarthquakeRepository) Create(earthquake *Earthquake) error {
    query := `
        INSERT INTO earthquakes (datetime, latitude, longitude, magnitude, depth, location, source)
        VALUES ($1, $2, $3, $4, $5, $6, $7)
        RETURNING id
    `

    err := r.db.QueryRow(
        query,
        earthquake.DateTime,
        earthquake.Latitude,
        earthquake.Longitude,
        earthquake.Magnitude,
        earthquake.Depth,
        earthquake.Location,
        earthquake.Source,
    ).Scan(&earthquake.ID)

    if err != nil {
        return fmt.Errorf("failed to create earthquake: %w", err)
    }

    return nil
}

func (r *PostgreSQLEarthquakeRepository) FindByID(id int) (*Earthquake, error) {
    query := `
        SELECT id, datetime, latitude, longitude, magnitude, depth, location, source, created_at, updated_at
        FROM earthquakes
        WHERE id = $1
    `

    earthquake := &Earthquake{}
    err := r.db.QueryRow(query, id).Scan(
        &earthquake.ID,
        &earthquake.DateTime,
        &earthquake.Latitude,
        &earthquake.Longitude,
        &earthquake.Magnitude,
        &earthquake.Depth,
        &earthquake.Location,
        &earthquake.Source,
        &earthquake.CreatedAt,
        &earthquake.UpdatedAt,
    )

    if err != nil {
        if err == sql.ErrNoRows {
            return nil, fmt.Errorf("earthquake not found")
        }
        return nil, fmt.Errorf("failed to find earthquake: %w", err)
    }

    return earthquake, nil
}

func (r *PostgreSQLEarthquakeRepository) FindNearby(lat, lng float64, radiusKm float64) ([]*Earthquake, error) {
    query := `
        SELECT id, datetime, latitude, longitude, magnitude, depth, location, source, created_at, updated_at
        FROM earthquakes
        WHERE ST_DWithin(
            ST_SetSRID(ST_Point(longitude, latitude), 4326),
            ST_SetSRID(ST_Point($2, $1), 4326),
            $3 * 1000  -- 轉換為公尺
        )
        ORDER BY datetime DESC
    `

    rows, err := r.db.Query(query, lat, lng, radiusKm)
    if err != nil {
        return nil, fmt.Errorf("failed to find nearby earthquakes: %w", err)
    }
    defer rows.Close()

    var earthquakes []*Earthquake
    for rows.Next() {
        earthquake := &Earthquake{}
        err := rows.Scan(
            &earthquake.ID,
            &earthquake.DateTime,
            &earthquake.Latitude,
            &earthquake.Longitude,
            &earthquake.Magnitude,
            &earthquake.Depth,
            &earthquake.Location,
            &earthquake.Source,
            &earthquake.CreatedAt,
            &earthquake.UpdatedAt,
        )
        if err != nil {
            return nil, fmt.Errorf("failed to scan earthquake: %w", err)
        }
        earthquakes = append(earthquakes, earthquake)
    }

    return earthquakes, nil
}

// Memory 實作（用於測試）
type InMemoryEarthquakeRepository struct {
    earthquakes map[int]*Earthquake
    nextID      int
    mu          sync.RWMutex
}

func NewInMemoryEarthquakeRepository() *InMemoryEarthquakeRepository {
    return &InMemoryEarthquakeRepository{
        earthquakes: make(map[int]*Earthquake),
        nextID:      1,
    }
}

func (r *InMemoryEarthquakeRepository) Create(earthquake *Earthquake) error {
    r.mu.Lock()
    defer r.mu.Unlock()

    r.nextID++
    earthquake.ID = r.nextID
    earthquake.CreatedAt = time.Now()
    earthquake.UpdatedAt = time.Now()

    r.earthquakes[earthquake.ID] = earthquake
    return nil
}

func (r *InMemoryEarthquakeRepository) FindByID(id int) (*Earthquake, error) {
    r.mu.RLock()
    defer r.mu.RUnlock()

    earthquake, exists := r.earthquakes[id]
    if !exists {
        return nil, fmt.Errorf("earthquake not found")
    }

    return earthquake, nil
}

func (r *InMemoryEarthquakeRepository) FindNearby(lat, lng float64, radiusKm float64) ([]*Earthquake, error) {
    r.mu.RLock()
    defer r.mu.RUnlock()

    var nearby []*Earthquake

    for _, earthquake := range r.earthquakes {
        // 簡單的距離計算（實際應用中應使用更精確的地理計算）
        distance := calculateDistance(lat, lng, earthquake.Latitude, earthquake.Longitude)
        if distance <= radiusKm {
            nearby = append(nearby, earthquake)
        }
    }

    // 按時間排序
    sort.Slice(nearby, func(i, j int) bool {
        return nearby[i].DateTime.After(nearby[j].DateTime)
    })

    return nearby, nil
}
```

### Interface 組合和嵌入

#### Interface 嵌入

```go
// 基礎 Interface
type Reader interface {
    Read([]byte) (int, error)
}

type Writer interface {
    Write([]byte) (int, error)
}

type Closer interface {
    Close() error
}

// 組合 Interface
type ReadWriter interface {
    Reader
    Writer
}

type ReadWriteCloser interface {
    Reader
    Writer
    Closer
}

// 或者更簡潔的方式
type ReadWriteCloser2 interface {
    ReadWriter
    Closer
}
```

#### 實際應用：資料庫連線 Interface

```go
// 基礎資料庫操作
type Querier interface {
    Query(query string, args ...interface{}) (*sql.Rows, error)
    QueryRow(query string, args ...interface{}) *sql.Row
}

type Executer interface {
    Exec(query string, args ...interface{}) (sql.Result, error)
}

// 事務操作
type Transactioner interface {
    Begin() (*sql.Tx, error)
}

// 健康檢查
type HealthChecker interface {
    Ping() error
    PingContext(ctx context.Context) error
}

// 組合成完整的資料庫 Interface
type Database interface {
    Querier
    Executer
    Transactioner
    HealthChecker
    Close() error
}

// sql.DB 自動滿足 Database Interface
func NewRepository(db Database) *Repository {
    return &Repository{db: db}
}

// 可以傳入 *sql.DB 或任何滿足 Database Interface 的類型
func main() {
    db, _ := sql.Open("postgres", connectionString)
    repo := NewRepository(db)  // *sql.DB 自動滿足 Database Interface
}
```

#### TypeScript 的 Interface 組合對比

```typescript
// TypeScript Interface 組合
interface Reader {
  read(buffer: Uint8Array): Promise<number>;
}

interface Writer {
  write(data: Uint8Array): Promise<number>;
}

interface Closer {
  close(): Promise<void>;
}

// 使用 extends 組合
interface ReadWriter extends Reader, Writer {}

interface ReadWriteCloser extends ReadWriter, Closer {}

// 或使用交集類型
type ReadWriteCloser2 = Reader & Writer & Closer;

// 實作
class FileStream implements ReadWriteCloser {
  async read(buffer: Uint8Array): Promise<number> {
    // 實作
    return 0;
  }

  async write(data: Uint8Array): Promise<number> {
    // 實作
    return data.length;
  }

  async close(): Promise<void> {
    // 實作
  }
}
```

### 空 Interface 和類型斷言

#### 空 Interface（interface{}）

```go
// interface{} 可以接受任何類型
func PrintAnything(value interface{}) {
    fmt.Printf("Value: %v, Type: %T\n", value, value)
}

func main() {
    PrintAnything(42)           // Value: 42, Type: int
    PrintAnything("hello")      // Value: hello, Type: string
    PrintAnything([]int{1,2,3}) // Value: [1 2 3], Type: []int
    PrintAnything(true)         // Value: true, Type: bool
}

// Go 1.18+ 可以使用 any（interface{} 的別名）
func PrintAnything2(value any) {
    fmt.Printf("Value: %v, Type: %T\n", value, value)
}
```

#### 類型斷言（Type Assertion）

```go
// 類型斷言語法：value.(Type)
func ProcessValue(value interface{}) {
    // 安全的類型斷言
    if str, ok := value.(string); ok {
        fmt.Printf("String value: %s (length: %d)\n", str, len(str))
        return
    }

    if num, ok := value.(int); ok {
        fmt.Printf("Integer value: %d (squared: %d)\n", num, num*num)
        return
    }

    if slice, ok := value.([]int); ok {
        fmt.Printf("Slice value: %v (sum: %d)\n", slice, sum(slice))
        return
    }

    fmt.Printf("Unknown type: %T\n", value)
}

// 使用 switch 進行類型斷言
func ProcessValueSwitch(value interface{}) {
    switch v := value.(type) {
    case string:
        fmt.Printf("String: %s\n", v)
    case int:
        fmt.Printf("Integer: %d\n", v)
    case []int:
        fmt.Printf("Slice: %v\n", v)
    case bool:
        fmt.Printf("Boolean: %t\n", v)
    default:
        fmt.Printf("Unknown type: %T\n", v)
    }
}

func main() {
    ProcessValue("Hello Go")     // String value: Hello Go (length: 8)
    ProcessValue(42)             // Integer value: 42 (squared: 1764)
    ProcessValue([]int{1,2,3,4}) // Slice value: [1 2 3 4] (sum: 10)
    ProcessValue(3.14)           // Unknown type: float64

    ProcessValueSwitch("TypeScript") // String: TypeScript
    ProcessValueSwitch(true)         // Boolean: true
}
```

#### TypeScript 的類型檢查對比

```typescript
// TypeScript 使用 typeof 和 instanceof
function processValue(value: unknown): void {
  if (typeof value === 'string') {
    console.log(`String: ${value} (length: ${value.length})`);
  } else if (typeof value === 'number') {
    console.log(`Number: ${value} (squared: ${value * value})`);
  } else if (Array.isArray(value)) {
    console.log(`Array: ${value} (length: ${value.length})`);
  } else if (typeof value === 'boolean') {
    console.log(`Boolean: ${value}`);
  } else {
    console.log(`Unknown type: ${typeof value}`);
  }
}

// 使用類型守衛（Type Guards）
function isString(value: unknown): value is string {
  return typeof value === 'string';
}

function isNumber(value: unknown): value is number {
  return typeof value === 'number';
}

function processValueWithGuards(value: unknown): void {
  if (isString(value)) {
    // TypeScript 知道這裡 value 是 string
    console.log(value.toUpperCase());
  } else if (isNumber(value)) {
    // TypeScript 知道這裡 value 是 number
    console.log(value.toFixed(2));
  }
}
```

### Interface 最佳實踐

#### 1. 保持 Interface 小而專注

```go
// ✅ 好的設計：小而專注的 Interface
type Reader interface {
    Read([]byte) (int, error)
}

type Writer interface {
    Write([]byte) (int, error)
}

// ❌ 不好的設計：過大的 Interface
type FileManager interface {
    Read([]byte) (int, error)
    Write([]byte) (int, error)
    Open(string) error
    Close() error
    Seek(int64, int) (int64, error)
    Stat() (os.FileInfo, error)
    Chmod(os.FileMode) error
    Chown(int, int) error
    // ... 太多方法
}
```

#### 2. 接受 Interface，回傳具體類型

```go
// ✅ 好的設計：接受 Interface
func ProcessData(reader io.Reader) (*ProcessedData, error) {
    // 接受任何實作 io.Reader 的類型
    data, err := io.ReadAll(reader)
    if err != nil {
        return nil, err
    }

    // 回傳具體類型
    return &ProcessedData{
        Content: string(data),
        Size:    len(data),
    }, nil
}

// ❌ 不好的設計：接受具體類型
func ProcessFile(file *os.File) (*ProcessedData, error) {
    // 只能接受 *os.File，限制了靈活性
}
```

#### 3. 在需要的地方定義 Interface

```go
// ✅ 好的設計：在使用者端定義 Interface
package service

// 在 service 包中定義需要的 Interface
type UserRepository interface {
    FindByID(id int) (*User, error)
    Create(user *User) error
}

type UserService struct {
    repo UserRepository
}

// ❌ 不好的設計：在實作端定義 Interface
package repository

// 在 repository 包中定義 Interface（不推薦）
type UserRepository interface {
    FindByID(id int) (*User, error)
    Create(user *User) error
}

type PostgreSQLUserRepository struct {
    db *sql.DB
}

func (r *PostgreSQLUserRepository) FindByID(id int) (*User, error) {
    // 實作
}
```

### Go Interface 重要概念總結

#### 1. Go 中的 type 定義

```go
// 單純的型別定義（沒有方法就只是型別）
type UserID int           // 基於 int 的新型別
type Username string      // 基於 string 的新型別
type Config struct {      // 結構體型別定義
    Host string
    Port int
}

// 加上方法後就有行為了
type UserID int

func (u UserID) String() string {
    return fmt.Sprintf("user-%d", int(u))
}

func (u UserID) IsValid() bool {
    return int(u) > 0
}
```

#### 2. 跨套件的隱式 Interface 實作

```go
// A 套件定義 Interface
package packageA

type Writer interface {
    Write(data []byte) (int, error)
    Flush() error
}

// B 套件的型別（完全不知道 A 套件的存在）
package packageB

type MyLogger struct {
    filename string
}

// 碰巧實作了相同的方法簽名
func (m *MyLogger) Write(data []byte) (int, error) {
    // 寫入檔案邏輯
    return len(data), nil
}

func (m *MyLogger) Flush() error {
    // 刷新緩衝區邏輯
    return nil
}

// 在 C 套件中使用
package packageC

func ProcessData(writer packageA.Writer) {
    writer.Write([]byte("hello"))
    writer.Flush()
}

func main() {
    logger := &packageB.MyLogger{filename: "app.log"}

    // MyLogger 自動滿足 packageA.Writer Interface！
    ProcessData(logger)  // 完全可以工作！
}
```

#### 3. 目前程式碼的 Interface 符合度

| 檔案                 | Interface 使用 | 評分 | 說明                           |
| -------------------- | -------------- | ---- | ------------------------------ |
| `connection.go`      | ✅ 很好        | 9/10 | 透過嵌入擴展 sql.DB，設計優良  |
| `health.go`          | ✅ 很好        | 8/10 | 方法設計清晰，回傳具體型別     |
| `handlers/health.go` | ✅ 可接受      | 7/10 | 依賴具體型別，但在當前階段合理 |
| `main.go`            | ✅ 很好        | 9/10 | 依賴注入做得很好               |

**目前程式碼符合最佳實踐，現階段不需要 refactor。**

**未來考慮 Interface 的時機**：

- 需要多種資料庫實作時
- 需要 Mock 進行測試時
- 需要不同的健康檢查策略時

---

## 📖 第三小節：Repository 介面設計和實作（精華版）

### 🎯 核心概念

**Repository Interface 設計原則**：

- 涵蓋完整業務需求（CRUD + 業務查詢 + 統計）
- 方法命名清晰（`FindByID`, `FindNearby`, `GetStats`）
- 支援 `context.Context` 進行超時控制

### 📋 地震資料 Repository Interface

```go
type EarthquakeRepository interface {
    // 基本 CRUD
    Create(ctx context.Context, earthquake *Earthquake) error
    FindByID(ctx context.Context, id int) (*Earthquake, error)

    // 業務查詢
    FindNearby(ctx context.Context, lat, lng float64, radiusKm float64) ([]*Earthquake, error)
    FindByDateRange(ctx context.Context, start, end time.Time) ([]*Earthquake, error)

    // 統計查詢
    GetStatsByDateRange(ctx context.Context, start, end time.Time) (*EarthquakeStats, error)
}
```

### 🏗️ 雙重實作策略

#### PostgreSQL Repository（生產環境）

```go
type PostgreSQLEarthquakeRepository struct {
    db *database.DB
}

func (r *PostgreSQLEarthquakeRepository) FindNearby(ctx context.Context, lat, lng float64, radiusKm float64) ([]*Earthquake, error) {
    query := `
        SELECT id, datetime, latitude, longitude, magnitude, depth, location, source
        FROM earthquakes
        WHERE ST_DWithin(
            ST_SetSRID(ST_Point(longitude, latitude), 4326),
            ST_SetSRID(ST_Point($2, $1), 4326),
            $3 * 1000
        )
        ORDER BY datetime DESC
    `
    // ... 實際 SQL 查詢邏輯
}
```

#### InMemory Repository（測試環境）

```go
type InMemoryEarthquakeRepository struct {
    earthquakes map[int]*Earthquake
    nextID      int
    mu          sync.RWMutex
}

func (r *InMemoryEarthquakeRepository) FindNearby(ctx context.Context, lat, lng float64, radiusKm float64) ([]*Earthquake, error) {
    r.mu.RLock()
    defer r.mu.RUnlock()

    var nearby []*Earthquake
    for _, earthquake := range r.earthquakes {
        distance := calculateDistance(lat, lng, earthquake.Latitude, earthquake.Longitude)
        if distance <= radiusKm {
            nearby = append(nearby, earthquake)
        }
    }
    return nearby, nil
}
```

### 🔗 完整依賴注入架構

```go
// Service 層依賴 Repository Interface
type EarthquakeService struct {
    repo   EarthquakeRepository  // 依賴介面，不是具體實作
    logger Logger
}

// Handler 層依賴 Service
type EarthquakeHandler struct {
    service *EarthquakeService
    logger  Logger
}

// main.go 組裝所有依賴
func main() {
    // 1. 基礎設施
    db := database.Connect(config)
    logger := setupLogger()

    // 2. Repository 層
    earthquakeRepo := repository.NewPostgreSQLEarthquakeRepository(db)

    // 3. Service 層
    earthquakeService := service.NewEarthquakeService(earthquakeRepo, logger)

    // 4. Handler 層
    earthquakeHandler := handlers.NewEarthquakeHandler(earthquakeService, logger)

    // 5. Server
    server := server.New(earthquakeHandler, healthHandler)
}
```

### 🧪 Go vs TypeScript 測試策略

#### Go 測試（使用 InMemory Repository）

```go
func TestEarthquakeService_CreateEarthquake(t *testing.T) {
    // 使用真實的 InMemory Repository（不是 Mock）
    mockRepo := NewInMemoryEarthquakeRepository()
    service := NewEarthquakeService(mockRepo, logger)

    // 測試業務邏輯
    err := service.CreateEarthquake(context.Background(), earthquake)
    assert.NoError(t, err)

    // 驗證資料確實被儲存
    found, _ := mockRepo.FindByID(context.Background(), earthquake.ID)
    assert.Equal(t, earthquake.Magnitude, found.Magnitude)
}
```

#### TypeScript 測試（使用 Jest Mock）

```typescript
it('should create earthquake', async () => {
  const mockRepo = {
    create: jest.fn().mockResolvedValue({ id: 1 }),
  } as jest.Mocked<EarthquakeRepository>;

  const service = new EarthquakeService(mockRepo);
  await service.createEarthquake(data);

  expect(mockRepo.create).toHaveBeenCalledWith(data);
});
```

**Go 優勢**：InMemory Repository 執行真實邏輯，更接近實際使用情況

### 🏆 Repository 模式核心優勢

1. **清晰分層**：`Handler → Service → Repository → Database`
2. **依賴反轉**：高層依賴介面，不依賴具體實作
3. **測試友好**：輕鬆切換 PostgreSQL ↔ InMemory
4. **靈活配置**：可根據環境選擇不同實作

### 💡 重要設計決策

#### 1. "New" 函數命名規範

```go
func NewEarthquakeService(repo EarthquakeRepository, logger Logger) *EarthquakeService
func NewEarthquakeHandler(service *EarthquakeService, logger Logger) *EarthquakeHandler
```

**Go 慣例**：建構函數統一使用 `New` 前綴

#### 2. 目前 server.go 的問題

```go
// ❌ 目前：Handler 直接在 server.go 中建立
func (s *Server) setupRoutes() {
    healthHandler := &handlers.HealthHandler{DB: s.db}  // 違反 DI 原則
}

// ✅ 未來：透過 DI 注入 Handler
type Server struct {
    earthquakeHandler *handlers.EarthquakeHandler
    healthHandler     *handlers.HealthHandler
}
```

#### 3. 大型專案的檔案組織

- **模組化組織**：`internal/modules/earthquake/`、`internal/modules/health/`
- **DI 容器**：統一管理所有依賴注入
- **Wire 工具**：自動化依賴注入程式碼生成

## 🎯 第二課總結

✅ **已完成學習**：

1. **Repository 模式概念**：封裝資料存取，提供統一介面
2. **Go Interface 使用**：隱式實作、Duck Typing、組合嵌入
3. **Repository 設計實作**：完整的地震資料 Repository 架構

✅ **核心收穫**：

- Repository 模式 = TypeScript DAL 模式（概念相同）
- Go 的 InMemory Repository > TypeScript 的 Jest Mock（更真實）
- 依賴注入讓測試和生產環境無縫切換

🎯 **下一步**：開始 **Task 2.2 實戰** 或繼續學習 **Task 2.3 模組化組織**

---

_學習日期：2025/01/27_  
_課程：Task 2.2 第二課 - Repository 設計模式和介面定義_  
_進度：全部三個小節完成 ✅_
