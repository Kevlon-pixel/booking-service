package http

import (
	"encoding/json"
	nethttp "net/http"

	domainerrors "test-backend-1-kevlon-pixel/internal/core/domain/errors"
	domaintypes "test-backend-1-kevlon-pixel/internal/core/domain/types"
	"test-backend-1-kevlon-pixel/internal/core/mappers"
	serviceports "test-backend-1-kevlon-pixel/internal/core/ports/services"
	"test-backend-1-kevlon-pixel/internal/dto"
	"test-backend-1-kevlon-pixel/internal/middleware"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type RoomHandler struct {
	service     serviceports.RoomService
	authService serviceports.AuthService
	logger      *zap.Logger
}

func NewRoomHandler(service serviceports.RoomService, authService serviceports.AuthService, logger *zap.Logger) *RoomHandler {
	return &RoomHandler{
		service:     service,
		authService: authService,
		logger:      logger,
	}
}

func (h *RoomHandler) Register(router *gin.Engine) {
	if router == nil || h.service == nil || h.authService == nil {
		return
	}

	rooms := router.Group("/rooms")
	rooms.Use(middleware.RequireAuth(h.authService))
	rooms.GET("/list", h.List)
	rooms.POST("/create", middleware.RequireRole(domaintypes.RoleAdmin), h.Create)
}

func (h *RoomHandler) List(c *gin.Context) {
	claims, ok := middleware.GetClaims(c)
	if !ok {
		handleError(c, h.logger, domainerrors.Unauthorized("authentication is required"))
		return
	}

	rooms, err := h.service.List(c.Request.Context(), claims.Role)
	if err != nil {
		handleError(c, h.logger, err)
		return
	}

	c.JSON(nethttp.StatusOK, dto.RoomsResponse{
		Rooms: mappers.RoomsToDTO(rooms),
	})
}

func (h *RoomHandler) Create(c *gin.Context) {
	claims, ok := middleware.GetClaims(c)
	if !ok {
		handleError(c, h.logger, domainerrors.Unauthorized("authentication is required"))
		return
	}

	var request dto.CreateRoomRequest

	decoder := json.NewDecoder(c.Request.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&request); err != nil {
		handleError(c, h.logger, domainerrors.InvalidRequest("invalid request body"))
		return
	}

	room, err := h.service.Create(c.Request.Context(), serviceports.CreateRoomInput{
		Name:        request.Name,
		Description: request.Description,
		Capacity:    request.Capacity,
	}, claims.Role)
	if err != nil {
		handleError(c, h.logger, err)
		return
	}

	c.JSON(nethttp.StatusCreated, dto.RoomResponse{
		Room: mappers.RoomToDTO(room),
	})
}
