package infrastructure

import (
	"fmt"
	"net/http"

	adapterhttp "test-backend-1-kevlon-pixel/internal/adapters/input/http"
	"test-backend-1-kevlon-pixel/internal/config"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type App struct {
	cfg        *config.Config
	logger     *zap.Logger
	httpServer *http.Server
}

func NewApp(cfg *config.Config, logger *zap.Logger) (*App, error) {
	if cfg == nil {
		return nil, fmt.Errorf("config is required")
	}

	gin.SetMode(cfg.Server.Mode)

	healthHandler := adapterhttp.NewHealthHandler()
	router := NewRouter(logger, healthHandler)

	server := &http.Server{
		Addr:    ":" + cfg.Server.Port,
		Handler: router,
	}

	return &App{
		cfg:        cfg,
		logger:     logger,
		httpServer: server,
	}, nil
}

func (a *App) HTTPServer() *http.Server {
	return a.httpServer
}

func (a *App) Close() {}
