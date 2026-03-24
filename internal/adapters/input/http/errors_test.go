package http

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	domainerrors "test-backend-1-kevlon-pixel/internal/core/domain/errors"
	"test-backend-1-kevlon-pixel/internal/dto"

	"github.com/gin-gonic/gin"
)

func TestHandleErrorMapsDomainErrorsToStatusCodes(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		err        error
		wantStatus int
		wantCode   string
	}{
		{name: "invalid request", err: domainerrors.InvalidRequest("bad request"), wantStatus: http.StatusBadRequest, wantCode: "INVALID_REQUEST"},
		{name: "unauthorized", err: domainerrors.Unauthorized("unauthorized"), wantStatus: http.StatusUnauthorized, wantCode: "UNAUTHORIZED"},
		{name: "forbidden", err: domainerrors.Forbidden("forbidden"), wantStatus: http.StatusForbidden, wantCode: "FORBIDDEN"},
		{name: "room not found", err: domainerrors.RoomNotFound("room-1"), wantStatus: http.StatusNotFound, wantCode: "ROOM_NOT_FOUND"},
		{name: "slot not found", err: domainerrors.SlotNotFound("slot-1"), wantStatus: http.StatusNotFound, wantCode: "SLOT_NOT_FOUND"},
		{name: "booking not found", err: domainerrors.BookingNotFound("booking-1"), wantStatus: http.StatusNotFound, wantCode: "BOOKING_NOT_FOUND"},
		{name: "schedule exists", err: domainerrors.ScheduleExists("room-1"), wantStatus: http.StatusConflict, wantCode: "SCHEDULE_EXISTS"},
		{name: "slot already booked", err: domainerrors.SlotAlreadyBooked("slot-1"), wantStatus: http.StatusConflict, wantCode: "SLOT_ALREADY_BOOKED"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)

			handleError(c, nil, tt.err)

			if w.Code != tt.wantStatus {
				t.Fatalf("unexpected status code: got %d want %d", w.Code, tt.wantStatus)
			}

			var response dto.ErrorResponse
			if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
				t.Fatalf("failed to decode response: %v", err)
			}
			if response.Error.Code != tt.wantCode {
				t.Fatalf("unexpected error code: got %q want %q", response.Error.Code, tt.wantCode)
			}
		})
	}
}

func TestHandleErrorFallsBackToInternalServerError(t *testing.T) {
	t.Parallel()

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	handleError(c, nil, errors.New("boom"))

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("unexpected status code: got %d want %d", w.Code, http.StatusInternalServerError)
	}

	var response dto.ErrorResponse
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if response.Error.Code != "INTERNAL_ERROR" || response.Error.Message != "internal server error" {
		t.Fatalf("unexpected response: %#v", response)
	}
}
