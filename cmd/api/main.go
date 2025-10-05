// @title Earthquake Visualization API
// @version 1.0
// @description 台灣地震資料視覺化 API 服務
// @termsOfService http://swagger.io/terms/

// @contact.name API Support
// @contact.url http://www.swagger.io/support
// @contact.email support@swagger.io

// @license.name MIT
// @license.url https://opensource.org/licenses/MIT

// @title Earthquake Visualization API
// @version 1.0.0-dev
// @description 台灣地震資料視覺化 API 服務
// @termsOfService http://swagger.io/terms/

// @contact.name API Support
// @contact.email support@example.com

// @license.name MIT
// @license.url https://opensource.org/licenses/MIT

// @host localhost:8080
// @BasePath /
// @schemes http

package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/joho/godotenv"

	"earthquake-visualization/internal/app"
	"earthquake-visualization/internal/config"
	"earthquake-visualization/internal/database"
	"earthquake-visualization/internal/logger"
	"earthquake-visualization/internal/registry"
	"earthquake-visualization/internal/server"

	_ "earthquake-visualization/docs" // 引入生成的 Swagger 文件
)

func main() {
	log.Println("🚀 Starting earthquake visualization API...")

	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using system environment variables")
	}

	// Initialize DI container
	container := app.NewContainer()
	registry.RegisterServices(container)

	// Get logger from DI container
	appLogger, err := app.ResolveAs[logger.Logger](container, "logger")
	if err != nil {
		log.Fatal("Failed to resolve logger:", err)
	}

	appLogger.Info("Application starting up")

	// Get configuration from DI container
	cfg, err := app.ResolveAs[*config.Config](container, "config")
	if err != nil {
		appLogger.Error("Failed to resolve config", logger.Error(err))
		log.Fatal("Failed to resolve config:", err)
	}

	// Get database from DI container
	db, err := app.ResolveAs[*database.DB](container, "database")
	if err != nil {
		appLogger.Error("Failed to resolve database", logger.Error(err))
		log.Fatal("Failed to resolve database:", err)
	}
	defer db.Close()

	// Test database connection
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := db.QuickHealthCheck(ctx); err != nil {
		appLogger.Error("Database health check failed", logger.Error(err))
		log.Fatal("Database health check failed:", err)
	}
	appLogger.Info("Database connection successful")

	// Create server with database, container, and logger
	srv := server.New(cfg, db, container, appLogger)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	// Start server in a goroutine
	go func() {
		appLogger.Info("Starting HTTP server",
			logger.String("port", port),
			logger.String("host", "localhost"),
			logger.String("url", "http://localhost:"+port),
		)
		if err := srv.Start(":" + port); err != nil {
			appLogger.Error("Failed to start server", logger.Error(err))
			log.Fatal("Failed to start server:", err)
		}
	}()

	appLogger.Info("🚀 Server startup completed",
		logger.String("health_endpoint", "http://localhost:"+port+"/health"),
		logger.String("swagger_endpoint", "http://localhost:"+port+"/swagger/index.html"),
	)

	// Wait for interrupt signal to gracefully shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	appLogger.Info("Shutting down server...")

	// Graceful shutdown with timeout
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		appLogger.Warn("Server forced to shutdown", logger.Error(err))
	}

	appLogger.Info("Server exited successfully")
}
