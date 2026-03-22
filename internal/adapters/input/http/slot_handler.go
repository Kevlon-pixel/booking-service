package http

import (
	nethttp "net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.uber.org/zap"

	domainerrors "test-backend-1-kevlon-pixel/internal/core/domain/errors"
	"test-backend-1-kevlon-pixel/internal/core/mappers"
	serviceports "test-backend-1-kevlon-pixel/internal/core/ports/services"
	"test-backend-1-kevlon-pixel/internal/dto"
	"test-backend-1-kevlon-pixel/internal/middleware"
)

type SlotHandler struct {
	service     serviceports.SlotService
	authService serviceports.AuthService
	logger      *zap.Logger
}

func NewSlotHandler(service serviceports.SlotService, authService serviceports.AuthService, logger *zap.Logger) *SlotHandler {
	return &SlotHandler{
		service:     service,
		authService: authService,
		logger:      logger,
	}
}

func (h *SlotHandler) Register(router *gin.Engine) {
	if router == nil || h.service == nil || h.authService == nil {
		return
	}

	rooms := router.Group("/rooms")
	rooms.Use(middleware.RequireAuth(h.authService))
	rooms.GET("/:roomId/slots/list", h.List)
}

func (h *SlotHandler) List(c *gin.Context) {
	claims, ok := middleware.GetClaims(c)
	if !ok {
		handleError(c, h.logger, domainerrors.Unauthorized("authentication is required"))
		return
	}

	roomID := strings.TrimSpace(c.Param("roomId"))
	if _, err := uuid.Parse(roomID); err != nil {
		handleError(c, h.logger, domainerrors.InvalidRequest("roomId must be a valid UUID"))
		return
	}

	dateValue := strings.TrimSpace(c.Query("date"))
	if dateValue == "" {
		handleError(c, h.logger, domainerrors.InvalidRequest("date query parameter is required"))
		return
	}

	date, err := time.Parse("2006-01-02", dateValue)
	if err != nil {
		handleError(c, h.logger, domainerrors.InvalidRequest("date must have YYYY-MM-DD format"))
		return
	}

	slots, err := h.service.ListAvailableByRoomAndDate(c.Request.Context(), roomID, date, claims.Role)
	if err != nil {
		handleError(c, h.logger, err)
		return
	}

	c.JSON(nethttp.StatusOK, dto.SlotsResponse{
		Slots: mappers.SlotsToDTO(slots),
	})
}
