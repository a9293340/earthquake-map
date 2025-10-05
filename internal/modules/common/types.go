package common

import "time"

// ModuleInfo 提供模組的詳細資訊和元數據
// 用於模組註冊、監控、除錯和文件生成
type ModuleInfo struct {
	// 必填欄位
	Name        string `json:"name"`        // 模組名稱（必填）
	Version     string `json:"version"`     // 模組版本（必填，如 "1.0.0"）
	Description string `json:"description"` // 模組功能描述（必填）

	// 選填欄位 - 使用指標表示可選
	Author       *string           `json:"author,omitempty"`       // 模組作者或團隊
	License      *string           `json:"license,omitempty"`      // 授權協議（如 "MIT"）
	Homepage     *string           `json:"homepage,omitempty"`     // 專案首頁或文件連結
	Repository   *string           `json:"repository,omitempty"`   // 原始碼倉庫連結
	Tags         []string          `json:"tags,omitempty"`         // 模組標籤（如 ["api", "database"]）
	Dependencies []string          `json:"dependencies,omitempty"` // 依賴的其他模組名稱
	CreatedAt    *time.Time        `json:"created_at,omitempty"`   // 模組建立時間
	UpdatedAt    *time.Time        `json:"updated_at,omitempty"`   // 最後更新時間
	Metadata     map[string]string `json:"metadata,omitempty"`     // 自定義元數據
}

// ModuleStatus 模組運行狀態
type ModuleStatus string

const (
	ModuleStatusUnknown      ModuleStatus = "unknown"      // 未知狀態
	ModuleStatusInitializing ModuleStatus = "initializing" // 初始化中
	ModuleStatusRunning      ModuleStatus = "running"      // 正常運行
	ModuleStatusStopping     ModuleStatus = "stopping"     // 停止中
	ModuleStatusStopped      ModuleStatus = "stopped"      // 已停止
	ModuleStatusError        ModuleStatus = "error"        // 錯誤狀態
)

// ModuleHealth 模組健康狀態詳情
type ModuleHealth struct {
	Status     ModuleStatus      `json:"status"`      // 模組狀態
	Healthy    bool              `json:"healthy"`     // 是否健康
	LastCheck  time.Time         `json:"last_check"`  // 最後檢查時間
	Message    string            `json:"message"`     // 狀態訊息
	Details    map[string]string `json:"details"`     // 詳細資訊
	Uptime     time.Duration     `json:"uptime"`      // 運行時間
	CheckCount int64             `json:"check_count"` // 檢查次數
	ErrorCount int64             `json:"error_count"` // 錯誤次數
}

// AdvancedModule 提供更豐富的模組功能（可選實作）
// 模組可以選擇實作此介面來提供更多進階功能
type AdvancedModule interface {
	Module // 繼承基本 Module 介面

	// 模組資訊 - 返回模組的詳細資訊
	Info() ModuleInfo

	// 依賴檢查 - 確保所需依賴都已載入
	// loadedModules: 已載入的模組名稱列表
	CheckDependencies(loadedModules []string) error

	// 配置驗證 - 驗證模組所需的配置是否正確
	ValidateConfig() error

	// 詳細健康檢查 - 返回模組的詳細健康狀態
	DetailedHealthCheck() ModuleHealth

	// 模組統計資訊 - 返回模組的運行統計
	GetStats() map[string]interface{}
}

// ConfigurableModule 支援動態配置的模組介面
type ConfigurableModule interface {
	Module

	// 重新載入配置 - 支援熱更新配置
	ReloadConfig(config interface{}) error

	// 取得當前配置 - 返回模組當前使用的配置
	GetConfig() interface{}
}

// ModuleRegistry 模組註冊表介面
// 定義模組註冊和管理的標準介面
type ModuleRegistry interface {
	// 註冊模組
	RegisterModule(module Module) error

	// 取得模組
	GetModule(name string) Module

	// 取得所有模組
	GetAllModules() []Module

	// 移除模組
	UnregisterModule(name string) error

	// 檢查模組是否已註冊
	IsRegistered(name string) bool
}
