package registry

import (
	"earthquake-visualization/internal/app"
	"earthquake-visualization/internal/config"
	"earthquake-visualization/internal/database"
	"earthquake-visualization/internal/logger"
	"earthquake-visualization/internal/modules/crawler"
	"earthquake-visualization/internal/modules/earthquake"
	"earthquake-visualization/internal/modules/health"
)

// RegisterServices 註冊所有服務到 DI 容器
// 這是應用程式的服務註冊入口點，定義了所有服務的建立方式和生命週期
func RegisterServices(container *app.Container) {
	// 按順序註冊不同類型的服務
	registerInfrastructure(container)
	registerBusinessServices(container)
}

// registerInfrastructure 註冊基礎設施服務
// 這些服務是應用程式的基礎，通常是 Singleton 或 Transient
func registerInfrastructure(container *app.Container) {
	container.Register("config", &app.ServiceFactory{
		Factory: func(c *app.Container) any {
			// 使用統一的 config 包 LoadConfig 函數
			cfg, err := config.LoadConfig()
			if err != nil {
				panic("Failed to load config: " + err.Error())
			}
			return cfg
		},
		Lifecycle: app.Singleton,
	})

	// 先解析 config
	cfg, err := app.ResolveAs[*config.Config](container, "config")
	if err != nil {
		panic("Failed to resolve config: " + err.Error())
	}

	// 再註冊其他依賴的服務
	container.Register("logger", &app.ServiceFactory{
		Factory: func(c *app.Container) any {
			// 建立 Logger 配置
			loggerConfig := logger.LoggerConfig{
				Level:   cfg.Logging.Level,
				Format:  cfg.Logging.Format,
				Output:  cfg.Logging.Output,
				Service: cfg.Logging.Service,
			}

			// 建立結構化 Logger
			return logger.NewStructuredLogger(loggerConfig)
		},
		Lifecycle: app.Singleton,
	})

	container.Register("database", &app.ServiceFactory{
		Factory: func(c *app.Container) any {

			db, err := database.Connect(&cfg.Database)
			if err != nil {
				panic("Failed to connect to database: " + err.Error())
			}
			return db
		},
		Lifecycle: app.Singleton,
	})

}

// registerBusinessServices 註冊業務服務
// 這些服務是應用程式的業務邏輯，通常是 Singleton 或 Transient
func registerBusinessServices(container *app.Container) {
	db, err := app.ResolveAs[*database.DB](container, "database")
	if err != nil {
		panic("Failed to resolve database: " + err.Error())
	}

	appLogger, err := app.ResolveAs[logger.Logger](container, "logger")
	if err != nil {
		panic("Failed to resolve logger: " + err.Error())
	}

	cfg, err := app.ResolveAs[*config.Config](container, "config")
	if err != nil {
		panic("Failed to resolve config: " + err.Error())
	}

	// 註冊 Health 模組
	container.Register("healthModule", &app.ServiceFactory{
		Factory: func(c *app.Container) any {
			return health.NewHealthModule(db, appLogger, cfg)
		},
		Lifecycle: app.Singleton,
	})

	healthModule, err := app.ResolveAs[*health.HealthModule](container, "healthModule")
	if err != nil {
		panic("Failed to resolve healthModule: " + err.Error())
	}

	healthModule.RegisterServices(container)

	// 註冊 Earthquake 模組
	container.Register("earthquakeModule", &app.ServiceFactory{
		Factory: func(c *app.Container) any {
			return earthquake.NewEarthquakeModule(db, appLogger, cfg)
		},
		Lifecycle: app.Singleton,
	})

	earthquakeModule, err := app.ResolveAs[*earthquake.EarthquakeModule](container, "earthquakeModule")
	if err != nil {
		panic("Failed to resolve earthquakeModule: " + err.Error())
	}

	earthquakeModule.RegisterServices(container)

	// 註冊 Crawler 模組
	container.Register("crawlerModule", &app.ServiceFactory{
		Factory: func(c *app.Container) any {
			return crawler.NewCrawlerModule(appLogger, cfg)
		},
		Lifecycle: app.Singleton,
	})

	crawlerModule, err := app.ResolveAs[*crawler.CrawlerModule](container, "crawlerModule")
	if err != nil {
		panic("Failed to resolve crawlerModule: " + err.Error())
	}

	crawlerModule.RegisterServices(container)

}
