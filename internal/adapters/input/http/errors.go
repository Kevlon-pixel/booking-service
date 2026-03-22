package http

import (
	stderrors "errors"
	nethttp "net/http"

	domainerrors "test-backend-1-kevlon-pixel/internal/core/domain/errors"
	"test-backend-1-kevlon-pixel/internal/dto"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type codedError interface {
	Code() domainerrors.ErrorCode
	Message() string
}

func handleError(c *gin.Context, logger *zap.Logger, err error) {
	if err == nil {
		return
	}

	var domainErr codedError
	if stderrors.As(err, &domainErr) {
		status := nethttp.StatusInternalServerError

		switch domainErr.Code() {
		case domainerrors.ErrorCodeInvalidRequest:
			status = nethttp.StatusBadRequest
		case domainerrors.ErrorCodeUnauthorized:
			status = nethttp.StatusUnauthorized
		case domainerrors.ErrorCodeForbidden:
			status = nethttp.StatusForbidden
		case domainerrors.ErrorCodeRoomNotFound, domainerrors.ErrorCodeSlotNotFound, domainerrors.ErrorCodeBookingNotFound:
			status = nethttp.StatusNotFound
		case domainerrors.ErrorCodeScheduleExists, domainerrors.ErrorCodeSlotAlreadyBooked:
			status = nethttp.StatusConflict
		}

		c.AbortWithStatusJSON(status, dto.NewErrorResponse(string(domainErr.Code()), domainErr.Message()))
		return
	}

	if logger != nil {
		logger.Error("internal server error", zap.Error(err))
	}
	c.AbortWithStatusJSON(nethttp.StatusInternalServerError, dto.NewErrorResponse("INTERNAL_ERROR", "internal server error"))
}
