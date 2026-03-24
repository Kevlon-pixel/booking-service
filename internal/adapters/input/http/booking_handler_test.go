package http

import (
	"context"
	stdhttp "net/http"
	"testing"
	"time"

	"test-backend-1-kevlon-pixel/internal/core/domain/entities"
	domainerrors "test-backend-1-kevlon-pixel/internal/core/domain/errors"
	domaintypes "test-backend-1-kevlon-pixel/internal/core/domain/types"
	serviceports "test-backend-1-kevlon-pixel/internal/core/ports/services"
	"test-backend-1-kevlon-pixel/internal/dto"
)

func TestBookingHandlerCreateValidatesBodyAndSlotID(t *testing.T) {
	t.Parallel()

	handler := NewBookingHandler(&stubBookingService{}, &stubAuthService{}, nil)
	router := newHandlerRouter(&serviceports.AuthClaims{UserID: "user-1", Role: domaintypes.RoleUser})
	router.POST("/bookings/create", handler.Create)

	req := performRawRequest(router, newJSONRequest(t, stdhttp.MethodPost, "/bookings/create", `{"slotId":"00000000-0000-0000-0000-000000000001","extra":1}`))
	assertStatus(t, req, stdhttp.StatusBadRequest)

	w := performJSONRequest(t, router, stdhttp.MethodPost, "/bookings/create", dto.CreateBookingRequest{SlotID: "not-a-uuid"})
	assertStatus(t, w, stdhttp.StatusBadRequest)
}

func TestBookingHandlerCreateSuccess(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 3, 24, 12, 0, 0, 0, time.UTC)
	service := &stubBookingService{
		createFn: func(_ context.Context, input serviceports.CreateBookingInput, actorUserID string, actorRole domaintypes.Role) (*entities.Booking, error) {
			if input.SlotID != "00000000-0000-0000-0000-000000000001" || !input.CreateConferenceLink || actorUserID != "user-1" || actorRole != domaintypes.RoleUser {
				t.Fatalf("unexpected args: input=%#v userID=%q role=%q", input, actorUserID, actorRole)
			}
			return &entities.Booking{
				ID:        "booking-1",
				SlotID:    input.SlotID,
				UserID:    actorUserID,
				Status:    domaintypes.BookingStatusActive,
				CreatedAt: now,
			}, nil
		},
	}
	handler := NewBookingHandler(service, &stubAuthService{}, nil)
	router := newHandlerRouter(&serviceports.AuthClaims{UserID: "user-1", Role: domaintypes.RoleUser})
	router.POST("/bookings/create", handler.Create)

	w := performJSONRequest(t, router, stdhttp.MethodPost, "/bookings/create", dto.CreateBookingRequest{
		SlotID:               "00000000-0000-0000-0000-000000000001",
		CreateConferenceLink: true,
	})

	assertStatus(t, w, stdhttp.StatusCreated)
	response := decodeJSONResponse[dto.BookingResponse](t, w)
	if response.Booking == nil || response.Booking.ID != "booking-1" {
		t.Fatalf("unexpected response: %#v", response)
	}
}

func TestBookingHandlerListValidatesQuery(t *testing.T) {
	t.Parallel()

	handler := NewBookingHandler(&stubBookingService{}, &stubAuthService{}, nil)
	router := newHandlerRouter(&serviceports.AuthClaims{UserID: "admin-1", Role: domaintypes.RoleAdmin})
	router.GET("/bookings/list", handler.List)

	w := performJSONRequest(t, router, stdhttp.MethodGet, "/bookings/list?page=bad", nil)
	assertStatus(t, w, stdhttp.StatusBadRequest)

	w = performJSONRequest(t, router, stdhttp.MethodGet, "/bookings/list?pageSize=bad", nil)
	assertStatus(t, w, stdhttp.StatusBadRequest)
}

func TestBookingHandlerListSuccess(t *testing.T) {
	t.Parallel()

	service := &stubBookingService{
		listFn: func(_ context.Context, page, pageSize int, actorRole domaintypes.Role) ([]*entities.Booking, int, int, int, error) {
			if page != 2 || pageSize != 5 || actorRole != domaintypes.RoleAdmin {
				t.Fatalf("unexpected args: page=%d pageSize=%d role=%q", page, pageSize, actorRole)
			}
			return []*entities.Booking{{ID: "booking-1"}}, page, pageSize, 9, nil
		},
	}
	handler := NewBookingHandler(service, &stubAuthService{}, nil)
	router := newHandlerRouter(&serviceports.AuthClaims{UserID: "admin-1", Role: domaintypes.RoleAdmin})
	router.GET("/bookings/list", handler.List)

	w := performJSONRequest(t, router, stdhttp.MethodGet, "/bookings/list?page=2&pageSize=5", nil)

	assertStatus(t, w, stdhttp.StatusOK)
	response := decodeJSONResponse[dto.BookingsResponse](t, w)
	if len(response.Bookings) != 1 || response.Pagination == nil || response.Pagination.Total != 9 {
		t.Fatalf("unexpected response: %#v", response)
	}
}

func TestBookingHandlerListMySuccess(t *testing.T) {
	t.Parallel()

	service := &stubBookingService{
		listMyFn: func(_ context.Context, actorUserID string, actorRole domaintypes.Role) ([]*entities.Booking, error) {
			if actorUserID != "user-1" || actorRole != domaintypes.RoleUser {
				t.Fatalf("unexpected args: userID=%q role=%q", actorUserID, actorRole)
			}
			return []*entities.Booking{{ID: "booking-1"}}, nil
		},
	}
	handler := NewBookingHandler(service, &stubAuthService{}, nil)
	router := newHandlerRouter(&serviceports.AuthClaims{UserID: "user-1", Role: domaintypes.RoleUser})
	router.GET("/bookings/my", handler.ListMy)

	w := performJSONRequest(t, router, stdhttp.MethodGet, "/bookings/my", nil)

	assertStatus(t, w, stdhttp.StatusOK)
	response := decodeJSONResponse[dto.BookingsResponse](t, w)
	if len(response.Bookings) != 1 || response.Bookings[0].ID != "booking-1" {
		t.Fatalf("unexpected response: %#v", response)
	}
}

func TestBookingHandlerCancelValidatesBookingID(t *testing.T) {
	t.Parallel()

	handler := NewBookingHandler(&stubBookingService{}, &stubAuthService{}, nil)
	router := newHandlerRouter(&serviceports.AuthClaims{UserID: "user-1", Role: domaintypes.RoleUser})
	router.POST("/bookings/:bookingId/cancel", handler.Cancel)

	w := performJSONRequest(t, router, stdhttp.MethodPost, "/bookings/not-a-uuid/cancel", nil)

	assertStatus(t, w, stdhttp.StatusBadRequest)
}

func TestBookingHandlerCancelSuccess(t *testing.T) {
	t.Parallel()

	bookingID := "00000000-0000-0000-0000-000000000001"
	service := &stubBookingService{
		cancelFn: func(_ context.Context, gotBookingID, actorUserID string, actorRole domaintypes.Role) (*entities.Booking, error) {
			if gotBookingID != bookingID || actorUserID != "user-1" || actorRole != domaintypes.RoleUser {
				t.Fatalf("unexpected args: bookingID=%q userID=%q role=%q", gotBookingID, actorUserID, actorRole)
			}
			return &entities.Booking{ID: bookingID, UserID: actorUserID, Status: domaintypes.BookingStatusCancelled}, nil
		},
	}
	handler := NewBookingHandler(service, &stubAuthService{}, nil)
	router := newHandlerRouter(&serviceports.AuthClaims{UserID: "user-1", Role: domaintypes.RoleUser})
	router.POST("/bookings/:bookingId/cancel", handler.Cancel)

	w := performJSONRequest(t, router, stdhttp.MethodPost, "/bookings/"+bookingID+"/cancel", nil)

	assertStatus(t, w, stdhttp.StatusOK)
	response := decodeJSONResponse[dto.BookingResponse](t, w)
	if response.Booking == nil || response.Booking.ID != bookingID || response.Booking.Status != "cancelled" {
		t.Fatalf("unexpected response: %#v", response)
	}
}

func TestBookingHandlerCreateMapsServiceError(t *testing.T) {
	t.Parallel()

	handler := NewBookingHandler(&stubBookingService{
		createFn: func(_ context.Context, _ serviceports.CreateBookingInput, _ string, _ domaintypes.Role) (*entities.Booking, error) {
			return nil, domainerrors.SlotAlreadyBooked("slot-1")
		},
	}, &stubAuthService{}, nil)
	router := newHandlerRouter(&serviceports.AuthClaims{UserID: "user-1", Role: domaintypes.RoleUser})
	router.POST("/bookings/create", handler.Create)

	w := performJSONRequest(t, router, stdhttp.MethodPost, "/bookings/create", dto.CreateBookingRequest{
		SlotID: "00000000-0000-0000-0000-000000000001",
	})

	assertStatus(t, w, stdhttp.StatusConflict)
}
