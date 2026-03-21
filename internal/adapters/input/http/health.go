package http

import (
	nethttp "net/http"

	"test-backend-1-kevlon-pixel/internal/dto"

	"github.com/gin-gonic/gin"
)

type HealthHandler struct{}

func NewHealthHandler() *HealthHandler {
	return &HealthHandler{}
}

func (h *HealthHandler) Register(router *gin.Engine) {
	router.GET("/", h.Status)
	router.GET("/_info", h.Status)
}

func (h *HealthHandler) Status(c *gin.Context) {
	c.JSON(nethttp.StatusOK, dto.StatusResponse{
		Status: "ok",
	})
}
