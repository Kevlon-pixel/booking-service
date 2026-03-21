package infrastructure

import (
	adapterhttp "test-backend-1-kevlon-pixel/internal/adapters/input/http"
	"test-backend-1-kevlon-pixel/internal/middleware"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func NewRouter(logger *zap.Logger, health *adapterhttp.HealthHandler) *gin.Engine {
	router := gin.New()
	router.Use(gin.Recovery())

	if logger != nil {
		router.Use(middleware.RequestLogger(logger))
	}

	if health != nil {
		health.Register(router)
	}

	return router
}
