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

func TestSlotHandlerListRequiresClaims(t *testing.T) {
	t.Parallel()

	handler := NewSlotHandler(&stubSlotService{}, &stubAuthService{}, nil)
	router := newHandlerRouter(nil)
	router.GET("/rooms/:roomId/slots/list", handler.List)

	w := performJSONRequest(t, router, stdhttp.MethodGet, "/rooms/00000000-0000-0000-0000-000000000001/slots/list?date=2026-03-24", nil)

	assertStatus(t, w, stdhttp.StatusUnauthorized)
}

func TestSlotHandlerListValidatesInput(t *testing.T) {
	t.Parallel()

	handler := NewSlotHandler(&stubSlotService{}, &stubAuthService{}, nil)
	router := newHandlerRouter(&serviceports.AuthClaims{UserID: "user-1", Role: domaintypes.RoleUser})
	router.GET("/rooms/:roomId/slots/list", handler.List)

	w := performJSONRequest(t, router, stdhttp.MethodGet, "/rooms/not-a-uuid/slots/list?date=2026-03-24", nil)
	assertStatus(t, w, stdhttp.StatusBadRequest)

	w = performJSONRequest(t, router, stdhttp.MethodGet, "/rooms/00000000-0000-0000-0000-000000000001/slots/list", nil)
	assertStatus(t, w, stdhttp.StatusBadRequest)

	w = performJSONRequest(t, router, stdhttp.MethodGet, "/rooms/00000000-0000-0000-0000-000000000001/slots/list?date=24-03-2026", nil)
	assertStatus(t, w, stdhttp.StatusBadRequest)
}

func TestSlotHandlerListSuccess(t *testing.T) {
	t.Parallel()

	roomID := "00000000-0000-0000-0000-000000000001"
	targetDate := time.Date(2026, 3, 24, 0, 0, 0, 0, time.UTC)
	service := &stubSlotService{
		listFn: func(_ context.Context, gotRoomID string, gotDate time.Time, actorRole domaintypes.Role) ([]*entities.Slot, error) {
			if gotRoomID != roomID || !gotDate.Equal(targetDate) || actorRole != domaintypes.RoleUser {
				t.Fatalf("unexpected args: roomID=%q date=%v role=%q", gotRoomID, gotDate, actorRole)
			}
			return []*entities.Slot{
				{ID: "slot-1", RoomID: roomID, StartAt: targetDate.Add(9 * time.Hour), EndAt: targetDate.Add(9*time.Hour + 30*time.Minute)},
			}, nil
		},
	}
	handler := NewSlotHandler(service, &stubAuthService{}, nil)
	router := newHandlerRouter(&serviceports.AuthClaims{UserID: "user-1", Role: domaintypes.RoleUser})
	router.GET("/rooms/:roomId/slots/list", handler.List)

	w := performJSONRequest(t, router, stdhttp.MethodGet, "/rooms/"+roomID+"/slots/list?date=2026-03-24", nil)

	assertStatus(t, w, stdhttp.StatusOK)
	response := decodeJSONResponse[dto.SlotsResponse](t, w)
	if len(response.Slots) != 1 || response.Slots[0].ID != "slot-1" {
		t.Fatalf("unexpected response: %#v", response)
	}
}

func TestSlotHandlerListMapsServiceError(t *testing.T) {
	t.Parallel()

	handler := NewSlotHandler(&stubSlotService{
		listFn: func(_ context.Context, _ string, _ time.Time, _ domaintypes.Role) ([]*entities.Slot, error) {
			return nil, domainerrors.RoomNotFound("room-1")
		},
	}, &stubAuthService{}, nil)
	router := newHandlerRouter(&serviceports.AuthClaims{UserID: "user-1", Role: domaintypes.RoleUser})
	router.GET("/rooms/:roomId/slots/list", handler.List)

	w := performJSONRequest(t, router, stdhttp.MethodGet, "/rooms/00000000-0000-0000-0000-000000000001/slots/list?date=2026-03-24", nil)

	assertStatus(t, w, stdhttp.StatusNotFound)
}
