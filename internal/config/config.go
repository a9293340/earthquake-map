package config

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"time"
)

// Config 應用程式總配置
type Config struct {
	Server   ServerConfig   `json:"server"`
	Database DatabaseConfig `json:"database"`
	Modules  ModulesConfig  `json:"modules"`
	Logging  LoggingConfig  `json:"logging"`
}

// ServerConfig HTTP 伺服器配置
type ServerConfig struct {
	Host         string        `json:"host"`
	Port         int           `json:"port"`
	Environment  string        `json:"environment"` // 新增 Environment 欄位
	ReadTimeout  time.Duration `json:"read_timeout" swaggertype:"integer"`
	WriteTimeout time.Duration `json:"write_timeout" swaggertype:"integer"`
}

// DatabaseConfig 資料庫配置
type DatabaseConfig struct {
	Host         string `json:"host"`
	Port         int    `json:"port"`
	User         string `json:"user"` // 改為 User (與 database.Connect 匹配)
	Password     string `json:"password"`
	DBName       string `json:"dbname"`  // 改為 DBName (與 database.Connect 匹配)
	SSLMode      string `json:"sslmode"` // 改為 SSLMode (與 database.Connect 匹配)
	MaxOpenConns int    `json:"max_open_conns"`
	MaxIdleConns int    `json:"max_idle_conns"`
}

// ModulesConfig 模組配置
type ModulesConfig struct {
	Health     HealthModuleConfig     `json:"health"`
	Earthquake EarthquakeModuleConfig `json:"earthquake"`
}

// HealthModuleConfig 健康檢查模組配置
type HealthModuleConfig struct {
	Enabled         bool          `json:"enabled"`
	CheckInterval   time.Duration `json:"check_interval"`
	DatabaseTimeout time.Duration `json:"database_timeout"`
}

// EarthquakeModuleConfig 地震模組配置
type EarthquakeModuleConfig struct {
	Enabled         bool          `json:"enabled"`
	MaxPageSize     int           `json:"max_page_size"`
	DefaultPageSize int           `json:"default_page_size"`
	CacheEnabled    bool          `json:"cache_enabled"`
	CacheTTL        time.Duration `json:"cache_ttl"`
}

// LoggingConfig 日誌配置
type LoggingConfig struct {
	Level   string `json:"level"`   // "debug", "info", "warn", "error"
	Format  string `json:"format"`  // "json", "text"
	Output  string `json:"output"`  // "stdout", "stderr", "file"
	Service string `json:"service"` // 服務名稱
}

// getDefaultConfig 返回預設配置（內部使用）
func getDefaultConfig() *Config {
	return &Config{
		Server: ServerConfig{
			Host:         "localhost",
			Port:         8080,
			Environment:  "development",
			ReadTimeout:  30 * time.Second,
			WriteTimeout: 30 * time.Second,
		},
		Database: DatabaseConfig{
			Host:         "localhost",
			Port:         5432,
			User:         "postgres", // 使用 User
			Password:     "",
			DBName:       "earthquake_db", // 使用 DBName
			SSLMode:      "disable",       // 使用 SSLMode
			MaxOpenConns: 25,
			MaxIdleConns: 5,
		},
		Modules: ModulesConfig{
			Health: HealthModuleConfig{
				Enabled:         true,
				CheckInterval:   30 * time.Second,
				DatabaseTimeout: 5 * time.Second,
			},
			Earthquake: EarthquakeModuleConfig{
				Enabled:         true,
				MaxPageSize:     100,
				DefaultPageSize: 20,
				CacheEnabled:    false,
				CacheTTL:        5 * time.Minute,
			},
		},
		Logging: LoggingConfig{
			Level:   "info",
			Format:  "json",
			Output:  "stdout",
			Service: "earthquake-visualization",
		},
	}
}

// LoadConfig 載入配置（支援環境變數覆蓋）
func LoadConfig() (*Config, error) {
	// 1. 載入預設配置
	config := getDefaultConfig()

	// 2. 嘗試從 JSON 檔案載入（可選）
	if data, err := os.ReadFile("config.json"); err == nil {
		if err := json.Unmarshal(data, config); err != nil {
			return nil, err
		}
	}

	// 3. 環境變數覆蓋（優先級最高）
	overrideFromEnv(config)

	return config, nil
}

// overrideFromEnv 使用環境變數覆蓋配置
func overrideFromEnv(config *Config) {
	// Server 配置
	if host := os.Getenv("SERVER_HOST"); host != "" {
		config.Server.Host = host
	}
	if port := os.Getenv("SERVER_PORT"); port != "" {
		if p, err := strconv.Atoi(port); err == nil {
			config.Server.Port = p
		}
	}
	if env := os.Getenv("ENVIRONMENT"); env != "" {
		config.Server.Environment = env
	}

	// Database 配置 - 使用統一的環境變數名稱
	if dbHost := os.Getenv("DB_HOST"); dbHost != "" {
		config.Database.Host = dbHost
	}
	if dbPort := os.Getenv("DB_PORT"); dbPort != "" {
		if p, err := strconv.Atoi(dbPort); err == nil {
			config.Database.Port = p
		}
	}
	if dbName := os.Getenv("DB_NAME"); dbName != "" {
		config.Database.DBName = dbName
	}
	if dbUser := os.Getenv("DB_USER"); dbUser != "" {
		config.Database.User = dbUser
	}
	if dbPassword := os.Getenv("DB_PASSWORD"); dbPassword != "" {
		config.Database.Password = dbPassword
	}
	if sslMode := os.Getenv("DB_SSLMODE"); sslMode != "" {
		config.Database.SSLMode = sslMode
	}

	// Logging 配置
	if logLevel := os.Getenv("LOG_LEVEL"); logLevel != "" {
		config.Logging.Level = logLevel
	}
	if logFormat := os.Getenv("LOG_FORMAT"); logFormat != "" {
		config.Logging.Format = logFormat
	}
	if logOutput := os.Getenv("LOG_OUTPUT"); logOutput != "" {
		config.Logging.Output = logOutput
	}
	if serviceName := os.Getenv("SERVICE_NAME"); serviceName != "" {
		config.Logging.Service = serviceName
	}
}

// DatabaseURL 生成資料庫連線字串（保持向後相容）
func (c *Config) DatabaseURL() string {
	return fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=%s",
		c.Database.User,
		c.Database.Password,
		c.Database.Host,
		c.Database.Port,
		c.Database.DBName,
		c.Database.SSLMode,
	)
}
