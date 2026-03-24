package http

import (
	"encoding/json"
	nethttp "net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.uber.org/zap"

	domainerrors "test-backend-1-kevlon-pixel/internal/core/domain/errors"
	"test-backend-1-kevlon-pixel/internal/core/mappers"
	serviceports "test-backend-1-kevlon-pixel/internal/core/ports/services"
	"test-backend-1-kevlon-pixel/internal/dto"
	"test-backend-1-kevlon-pixel/internal/middleware"
)

type BookingHandler struct {
	service     serviceports.BookingService
	authService serviceports.AuthService
	logger      *zap.Logger
}

func NewBookingHandler(service serviceports.BookingService, authService serviceports.AuthService, logger *zap.Logger) *BookingHandler {
	return &BookingHandler{
		service:     service,
		authService: authService,
		logger:      logger,
	}
}

func (h *BookingHandler) Register(router *gin.Engine) {
	if router == nil || h.service == nil || h.authService == nil {
		return
	}

	bookings := router.Group("/bookings")
	bookings.Use(middleware.RequireAuth(h.authService))
	bookings.POST("/create", h.Create)
	bookings.GET("/list", h.List)
	bookings.GET("/my", h.ListMy)
	bookings.POST("/:bookingId/cancel", h.Cancel)
}

// Create godoc
// @Summary Create booking
// @Description Creates a booking for a slot. User role required.
// @Tags Bookings
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body dto.CreateBookingRequest true "Create booking request"
// @Success 201 {object} dto.BookingResponse
// @Failure 400 {object} dto.ErrorResponse
// @Failure 401 {object} dto.ErrorResponse
// @Failure 403 {object} dto.ErrorResponse
// @Failure 404 {object} dto.ErrorResponse
// @Failure 409 {object} dto.ErrorResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /bookings/create [post]
func (h *BookingHandler) Create(c *gin.Context) {
	claims, ok := middleware.GetClaims(c)
	if !ok {
		handleError(c, h.logger, domainerrors.Unauthorized("authentication is required"))
		return
	}

	var request dto.CreateBookingRequest

	decoder := json.NewDecoder(c.Request.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&request); err != nil {
		handleError(c, h.logger, domainerrors.InvalidRequest("invalid request body"))
		return
	}

	if _, err := uuid.Parse(strings.TrimSpace(request.SlotID)); err != nil {
		handleError(c, h.logger, domainerrors.InvalidRequest("slotId must be a valid UUID"))
		return
	}

	booking, err := h.service.Create(c.Request.Context(), serviceports.CreateBookingInput{
		SlotID:               request.SlotID,
		CreateConferenceLink: request.CreateConferenceLink,
	}, claims.UserID, claims.Role)
	if err != nil {
		handleError(c, h.logger, err)
		return
	}

	c.JSON(nethttp.StatusCreated, dto.BookingResponse{
		Booking: mappers.BookingToDTO(booking),
	})
}

// List godoc
// @Summary List all bookings
// @Description Returns all bookings with pagination. Admin role required.
// @Tags Bookings
// @Produce json
// @Security BearerAuth
// @Param page query int false "Page number"
// @Param pageSize query int false "Page size"
// @Success 200 {object} dto.BookingsResponse
// @Failure 400 {object} dto.ErrorResponse
// @Failure 401 {object} dto.ErrorResponse
// @Failure 403 {object} dto.ErrorResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /bookings/list [get]
func (h *BookingHandler) List(c *gin.Context) {
	claims, ok := middleware.GetClaims(c)
	if !ok {
		handleError(c, h.logger, domainerrors.Unauthorized("authentication is required"))
		return
	}

	page, err := parseQueryInt(c.Query("page"))
	if err != nil {
		handleError(c, h.logger, domainerrors.InvalidRequest("page must be a valid integer"))
		return
	}

	pageSize, err := parseQueryInt(c.Query("pageSize"))
	if err != nil {
		handleError(c, h.logger, domainerrors.InvalidRequest("pageSize must be a valid integer"))
		return
	}

	bookings, normalizedPage, normalizedPageSize, total, err := h.service.List(c.Request.Context(), page, pageSize, claims.Role)
	if err != nil {
		handleError(c, h.logger, err)
		return
	}

	c.JSON(nethttp.StatusOK, dto.BookingsResponse{
		Bookings: mappers.BookingsToDTO(bookings),
		Pagination: &dto.Pagination{
			Page:     normalizedPage,
			PageSize: normalizedPageSize,
			Total:    total,
		},
	})
}

// ListMy godoc
// @Summary List current user bookings
// @Description Returns future bookings of the current user. User role required.
// @Tags Bookings
// @Produce json
// @Security BearerAuth
// @Success 200 {object} dto.BookingsResponse
// @Failure 401 {object} dto.ErrorResponse
// @Failure 403 {object} dto.ErrorResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /bookings/my [get]
func (h *BookingHandler) ListMy(c *gin.Context) {
	claims, ok := middleware.GetClaims(c)
	if !ok {
		handleError(c, h.logger, domainerrors.Unauthorized("authentication is required"))
		return
	}

	bookings, err := h.service.ListMy(c.Request.Context(), claims.UserID, claims.Role)
	if err != nil {
		handleError(c, h.logger, err)
		return
	}

	c.JSON(nethttp.StatusOK, dto.BookingsResponse{
		Bookings: mappers.BookingsToDTO(bookings),
	})
}

// Cancel godoc
// @Summary Cancel booking
// @Description Cancels the current user's booking. Operation is idempotent.
// @Tags Bookings
// @Produce json
// @Security BearerAuth
// @Param bookingId path string true "Booking ID" format(uuid)
// @Success 200 {object} dto.BookingResponse
// @Failure 400 {object} dto.ErrorResponse
// @Failure 401 {object} dto.ErrorResponse
// @Failure 403 {object} dto.ErrorResponse
// @Failure 404 {object} dto.ErrorResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /bookings/{bookingId}/cancel [post]
func (h *BookingHandler) Cancel(c *gin.Context) {
	claims, ok := middleware.GetClaims(c)
	if !ok {
		handleError(c, h.logger, domainerrors.Unauthorized("authentication is required"))
		return
	}

	bookingID := strings.TrimSpace(c.Param("bookingId"))
	if _, err := uuid.Parse(bookingID); err != nil {
		handleError(c, h.logger, domainerrors.InvalidRequest("bookingId must be a valid UUID"))
		return
	}

	booking, err := h.service.Cancel(c.Request.Context(), bookingID, claims.UserID, claims.Role)
	if err != nil {
		handleError(c, h.logger, err)
		return
	}

	c.JSON(nethttp.StatusOK, dto.BookingResponse{
		Booking: mappers.BookingToDTO(booking),
	})
}

func parseQueryInt(value string) (int, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return 0, nil
	}

	return strconv.Atoi(value)
}
