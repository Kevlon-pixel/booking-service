package http

import (
	"encoding/json"
	nethttp "net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.uber.org/zap"

	domainerrors "test-backend-1-kevlon-pixel/internal/core/domain/errors"
	domaintypes "test-backend-1-kevlon-pixel/internal/core/domain/types"
	"test-backend-1-kevlon-pixel/internal/core/mappers"
	serviceports "test-backend-1-kevlon-pixel/internal/core/ports/services"
	"test-backend-1-kevlon-pixel/internal/dto"
	"test-backend-1-kevlon-pixel/internal/middleware"
)

type ScheduleHandler struct {
	service     serviceports.ScheduleService
	authService serviceports.AuthService
	logger      *zap.Logger
}

func NewScheduleHandler(service serviceports.ScheduleService, authService serviceports.AuthService, logger *zap.Logger) *ScheduleHandler {
	return &ScheduleHandler{
		service:     service,
		authService: authService,
		logger:      logger,
	}
}

func (h *ScheduleHandler) Register(router *gin.Engine) {
	if router == nil || h.service == nil || h.authService == nil {
		return
	}

	rooms := router.Group("/rooms")
	rooms.Use(middleware.RequireAuth(h.authService))
	rooms.POST("/:roomId/schedule/create", middleware.RequireRole(domaintypes.RoleAdmin), h.Create)
}

// Create godoc
// @Summary Create room schedule
// @Description Creates room availability schedule once. Admin role required.
// @Tags Schedules
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param roomId path string true "Room ID" format(uuid)
// @Param request body dto.CreateScheduleRequest true "Create schedule request"
// @Success 201 {object} dto.ScheduleResponse
// @Failure 400 {object} dto.ErrorResponse
// @Failure 401 {object} dto.ErrorResponse
// @Failure 403 {object} dto.ErrorResponse
// @Failure 404 {object} dto.ErrorResponse
// @Failure 409 {object} dto.ErrorResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /rooms/{roomId}/schedule/create [post]
func (h *ScheduleHandler) Create(c *gin.Context) {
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

	var request dto.CreateScheduleRequest

	decoder := json.NewDecoder(c.Request.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&request); err != nil {
		handleError(c, h.logger, domainerrors.InvalidRequest("invalid request body"))
		return
	}

	schedule, err := h.service.Create(c.Request.Context(), serviceports.CreateScheduleInput{
		RoomID:     roomID,
		DaysOfWeek: request.DaysOfWeek,
		StartTime:  request.StartTime,
		EndTime:    request.EndTime,
	}, claims.Role)
	if err != nil {
		handleError(c, h.logger, err)
		return
	}

	c.JSON(nethttp.StatusCreated, dto.ScheduleResponse{
		Schedule: mappers.ScheduleToDTO(schedule),
	})
}
