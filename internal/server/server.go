package server

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	"earthquake-visualization/internal/app"
	"earthquake-visualization/internal/config"
	"earthquake-visualization/internal/database"
	"earthquake-visualization/internal/logger"
	"earthquake-visualization/internal/middleware"
	"earthquake-visualization/internal/modules/crawler"
	"earthquake-visualization/internal/modules/earthquake"
	"earthquake-visualization/internal/modules/health"
)

type Server struct {
	config    *config.Config
	db        *database.DB
	container *app.Container
	router    *gin.Engine
	server    *http.Server
	logger    logger.Logger
}

func New(cfg *config.Config, db *database.DB, container *app.Container, appLogger logger.Logger) *Server {
	// Set Gin mode based on environment
	if cfg.Server.Environment == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.New()

	// Add middleware
	router.Use(gin.Logger())
	router.Use(gin.Recovery())
	router.Use(middleware.RequestID()) // 加入 Request ID 中間件
	router.Use(middleware.CORS())
	router.Use(middleware.RequestValidator(appLogger, middleware.ValidationConfig{
		RequireJSON:    false,       // 🔧 改為 false，不強制要求 JSON
		MaxBodySize:    1024 * 1024, // 1MB
		SanitizeHTML:   true,
		CheckSQL:       true,
		AllowedMethods: []string{"GET", "POST", "PUT", "DELETE"},
	}))
	router.Use(middleware.RateLimiter(appLogger)) // 加入 Rate Limiter 中間件
	router.Use(middleware.ErrorHandler())

	server := &Server{
		config:    cfg,
		db:        db,
		container: container,
		router:    router,
		logger:    appLogger,
	}

	server.setupRoutes()
	appLogger.Info("Server initialized successfully")
	return server
}

func (s *Server) setupRoutes() {
	// Get health handler from DI container
	healthModule, err := app.ResolveAs[*health.HealthModule](s.container, "healthModule")
	if err != nil {
		s.logger.Error("Failed to resolve healthModule", logger.Error(err))
		panic("Failed to resolve healthModule")
	}

	// Get earthquake module from DI container
	earthquakeModule, err := app.ResolveAs[*earthquake.EarthquakeModule](s.container, "earthquakeModule")
	if err != nil {
		s.logger.Error("Failed to resolve earthquakeModule", logger.Error(err))
		panic("Failed to resolve earthquakeModule")
	}

	crawlerModule, err := app.ResolveAs[*crawler.CrawlerModule](s.container, "crawlerModule")
	if err != nil {
		s.logger.Error("Failed to resolve crawlerModule", logger.Error(err))
		panic("Failed to resolve crawlerModule")
	}

	// === API 版本控制 ===
	// 建立 API v1 路由群組
	v1 := s.router.Group("/api/v1")
	{
		// 註冊模組路由到版本化群組
		healthModule.RegisterRoutes(v1, s.container)
		earthquakeModule.RegisterRoutes(v1, s.container)
		// crawlerModule.RegisterRoutes(v1, s.container)
	}

	// === 非版本化路由 ===
	// Swagger UI (不需要版本控制)
	s.router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	crawlerModule.RegisterRoutes(s.router, s.container)

	// WebSocket endpoint for real-time updates (不需要版本控制)
	// TODO: 實作 WebSocket handler (目前暫時註解)
	// s.router.GET("/ws/realtime", handlers.HandleWebSocket)

	// Static files (for serving frontend in production)
	s.router.Static("/static", "./web/static")
	s.router.StaticFile("/", "./web/index.html")

	s.logger.Info("Routes setup completed with API versioning")
}

func (s *Server) Start(addr string) error {
	s.server = &http.Server{
		Addr:    addr,
		Handler: s.router,
	}
	return s.server.ListenAndServe()
}

func (s *Server) Shutdown(ctx context.Context) error {
	if s.server != nil {
		return s.server.Shutdown(ctx)
	}
	return nil
}
