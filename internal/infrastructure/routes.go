package infrastructure

import (
	adapterhttp "test-backend-1-kevlon-pixel/internal/adapters/input/http"
	"test-backend-1-kevlon-pixel/internal/middleware"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"go.uber.org/zap"
)

func NewRouter(
	logger *zap.Logger,
	health *adapterhttp.HealthHandler,
	auth *adapterhttp.AuthHandler,
	rooms *adapterhttp.RoomHandler,
	schedules *adapterhttp.ScheduleHandler,
	slots *adapterhttp.SlotHandler,
	bookings *adapterhttp.BookingHandler,
) *gin.Engine {
	router := gin.New()
	router.Use(gin.Recovery())

	if logger != nil {
		router.Use(middleware.RequestLogger(logger))
	}

	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	if health != nil {
		health.Register(router)
	}
	if auth != nil {
		auth.Register(router)
	}
	if rooms != nil {
		rooms.Register(router)
	}
	if schedules != nil {
		schedules.Register(router)
	}
	if slots != nil {
		slots.Register(router)
	}
	if bookings != nil {
		bookings.Register(router)
	}

	return router
}
