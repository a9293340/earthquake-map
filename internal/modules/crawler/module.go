package crawler

import (
	"fmt"

	"github.com/gin-gonic/gin"

	"earthquake-visualization/internal/app"
	"earthquake-visualization/internal/config"
	"earthquake-visualization/internal/logger"
)

type CrawlerModule struct {
	logger logger.Logger  // 日誌記錄
	cfg    *config.Config // 配置 (可能需要 API keys 等)
}

func NewCrawlerModule(logger logger.Logger, cfg *config.Config) *CrawlerModule {
	return &CrawlerModule{logger: logger, cfg: cfg}
}

func (m *CrawlerModule) Name() string {
	return "crawler"
}

func (m *CrawlerModule) RegisterServices(container *app.Container) error {
	container.Register("usgsClient", &app.ServiceFactory{
		Factory: func(c *app.Container) any {
			return NewUSGSClient(m.logger, nil)
		},
		Lifecycle: app.Singleton,
	})

	usgsClient, err := app.ResolveAs[*USGSClient](container, "usgsClient")
	if err != nil {
		return fmt.Errorf("failed to resolve usgsClient: %w", err)
	}

	container.Register("crawlerHandler", &app.ServiceFactory{
		Factory: func(c *app.Container) any {
			return NewCrawlerHandler(usgsClient, m.logger)
		},
		Lifecycle: app.Singleton,
	})

	return nil
}

func (m *CrawlerModule) RegisterRoutes(router gin.IRouter, container *app.Container) error {
	// 取得 CrawlerHandler
	crawlerHandler, err := app.ResolveAs[*CrawlerHandler](container, "crawlerHandler")
	if err != nil {
		return fmt.Errorf("failed to resolve crawlerHandler: %w", err)
	}

	// 註冊路由
	admin := router.Group("/admin")
	{
		admin.GET("/crawler/test-usgs", crawlerHandler.TestUSGSAPI)
	}

	return nil
}
