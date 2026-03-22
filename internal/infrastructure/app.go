package infrastructure

import (
	"fmt"
	"net/http"

	adapterhttp "test-backend-1-kevlon-pixel/internal/adapters/input/http"
	"test-backend-1-kevlon-pixel/internal/config"
	coreservices "test-backend-1-kevlon-pixel/internal/core/services"
	"test-backend-1-kevlon-pixel/internal/infrastructure/database/postgres"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"
)

type App struct {
	cfg        *config.Config
	logger     *zap.Logger
	httpServer *http.Server
	dbPool     *pgxpool.Pool
}

func NewApp(cfg *config.Config, logger *zap.Logger) (*App, error) {
	if cfg == nil {
		return nil, fmt.Errorf("config is required")
	}

	gin.SetMode(cfg.Server.Mode)

	dbPool, err := postgres.NewConnection(&cfg.Database, logger)
	if err != nil {
		return nil, fmt.Errorf("connect database: %w", err)
	}

	authService := coreservices.NewAuthService(cfg.Auth.JWTSecret, logger)

	healthHandler := adapterhttp.NewHealthHandler()
	authHandler := adapterhttp.NewAuthHandler(authService, logger)
	router := NewRouter(logger, healthHandler, authHandler)

	server := &http.Server{
		Addr:    ":" + cfg.Server.Port,
		Handler: router,
	}

	return &App{
		cfg:        cfg,
		logger:     logger,
		httpServer: server,
		dbPool:     dbPool,
	}, nil
}

func (a *App) HTTPServer() *http.Server {
	return a.httpServer
}

func (a *App) Close() {
	if a.dbPool != nil {
		a.dbPool.Close()
	}
}
