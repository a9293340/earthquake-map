package earthquake

import (
	"fmt"

	"github.com/gin-gonic/gin"

	"earthquake-visualization/internal/app"
	"earthquake-visualization/internal/config"
	"earthquake-visualization/internal/database"
	"earthquake-visualization/internal/logger"
	"earthquake-visualization/internal/repository"
	"earthquake-visualization/internal/repository/postgres"
)

type EarthquakeModule struct {
	db     *database.DB
	logger logger.Logger
	cfg    *config.Config
}

func NewEarthquakeModule(db *database.DB, logger logger.Logger, cfg *config.Config) *EarthquakeModule {
	return &EarthquakeModule{db: db, logger: logger, cfg: cfg}
}

func (m *EarthquakeModule) Name() string {
	return "earthquake"
}

func (m *EarthquakeModule) RegisterServices(container *app.Container) error {
	container.Register("postgresRepository", &app.ServiceFactory{
		Factory: func(c *app.Container) any {
			return postgres.NewPostgreSQLEarthquakeRepository(m.db)
		},
		Lifecycle: app.Singleton,
	})

	postgresRepository, err := app.ResolveAs[repository.EarthquakeRepository](container, "postgresRepository")
	if err != nil {
		return fmt.Errorf("failed to resolve postgresRepository: %w", err)
	}

	container.Register("earthquakeService", &app.ServiceFactory{
		Factory: func(c *app.Container) any {
			return NewEarthquakeService(postgresRepository)
		},
		Lifecycle: app.Singleton,
	})

	earthquakeService, err := app.ResolveAs[EarthquakeService](container, "earthquakeService")
	if err != nil {
		return fmt.Errorf("failed to resolve earthquakeService: %w", err)
	}

	container.Register("earthquakeHandler", &app.ServiceFactory{
		Factory: func(c *app.Container) any {
			return NewEarthquakeHandler(earthquakeService, m.logger, m.cfg)
		},
		Lifecycle: app.Singleton,
	})

	return nil
}

func (m *EarthquakeModule) RegisterRoutes(router gin.IRouter, container *app.Container) error {
	earthquakeHandler, err := app.ResolveAs[*EarthquakeHandler](container, "earthquakeHandler")
	if err != nil {
		return fmt.Errorf("failed to resolve earthquakeHandler: %w", err)
	}

	RegisterRoutes(router, earthquakeHandler)
	return nil
}

func (m *EarthquakeModule) Initialize() error {
	if m.logger == nil {
		return fmt.Errorf("logger is nil")
	}

	m.logger.Info("Initializing earthquake module")

	if m.cfg == nil {
		return fmt.Errorf("config is nil")
	}

	if err := m.db.Ping(); err != nil {
		return fmt.Errorf("failed to ping database: %w", err)
	}

	m.logger.Info("Earthquake module initialized")
	return nil
}

func (m *EarthquakeModule) Shutdown() error {
	m.logger.Info("Shutting down earthquake module")
	m.logger.Info("Earthquake module shut down")
	return nil
}

func (m *EarthquakeModule) HealthCheck() error {
	m.logger.Info("Checking health of earthquake module")
	if err := m.db.Ping(); err != nil {
		return fmt.Errorf("failed to ping database: %w", err)
	}
	m.logger.Info("Earthquake module is healthy")
	return nil
}
