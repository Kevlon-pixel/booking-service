package http

import (
	"encoding/json"
	nethttp "net/http"

	domainerrors "test-backend-1-kevlon-pixel/internal/core/domain/errors"
	domaintypes "test-backend-1-kevlon-pixel/internal/core/domain/types"
	serviceports "test-backend-1-kevlon-pixel/internal/core/ports/services"
	"test-backend-1-kevlon-pixel/internal/dto"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type AuthHandler struct {
	service serviceports.AuthService
	logger  *zap.Logger
}

func NewAuthHandler(service serviceports.AuthService, logger *zap.Logger) *AuthHandler {
	return &AuthHandler{service: service, logger: logger}
}

func (h *AuthHandler) Register(router *gin.Engine) {
	router.POST("/dummyLogin", h.DummyLogin)
}

func (h *AuthHandler) DummyLogin(c *gin.Context) {
	var request dto.DummyLoginRequest

	decoder := json.NewDecoder(c.Request.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&request); err != nil {
		handleError(c, h.logger, domainerrors.InvalidRequest("invalid request body"))
		return
	}

	role, ok := domaintypes.ParseRole(request.Role)
	if !ok {
		handleError(c, h.logger, domainerrors.InvalidRequest("role must be admin or user"))
		return
	}

	token, err := h.service.DummyLogin(c.Request.Context(), role)
	if err != nil {
		handleError(c, h.logger, err)
		return
	}

	c.JSON(nethttp.StatusOK, dto.TokenResponse{Token: token})
}
