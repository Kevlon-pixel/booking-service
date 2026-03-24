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

func TestRoomHandlerListRequiresClaims(t *testing.T) {
	t.Parallel()

	handler := NewRoomHandler(&stubRoomService{}, &stubAuthService{}, nil)
	router := newHandlerRouter(nil)
	router.GET("/rooms/list", handler.List)

	w := performJSONRequest(t, router, stdhttp.MethodGet, "/rooms/list", nil)

	assertStatus(t, w, stdhttp.StatusUnauthorized)
}

func TestRoomHandlerListSuccess(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 3, 24, 12, 0, 0, 0, time.UTC)
	service := &stubRoomService{
		listFn: func(_ context.Context, actorRole domaintypes.Role) ([]*entities.Room, error) {
			if actorRole != domaintypes.RoleUser {
				t.Fatalf("unexpected role: %q", actorRole)
			}
			return []*entities.Room{{ID: "room-1", Name: "Alpha", CreatedAt: now}}, nil
		},
	}
	handler := NewRoomHandler(service, &stubAuthService{}, nil)
	router := newHandlerRouter(&serviceports.AuthClaims{UserID: "user-1", Role: domaintypes.RoleUser})
	router.GET("/rooms/list", handler.List)

	w := performJSONRequest(t, router, stdhttp.MethodGet, "/rooms/list", nil)

	assertStatus(t, w, stdhttp.StatusOK)
	response := decodeJSONResponse[dto.RoomsResponse](t, w)
	if len(response.Rooms) != 1 || response.Rooms[0].ID != "room-1" {
		t.Fatalf("unexpected response: %#v", response)
	}
}

func TestRoomHandlerCreateRejectsInvalidBody(t *testing.T) {
	t.Parallel()

	handler := NewRoomHandler(&stubRoomService{}, &stubAuthService{}, nil)
	router := newHandlerRouter(&serviceports.AuthClaims{UserID: "admin-1", Role: domaintypes.RoleAdmin})
	router.POST("/rooms/create", handler.Create)

	req := performRawRequest(router, newJSONRequest(t, stdhttp.MethodPost, "/rooms/create", `{"name":"Alpha","extra":1}`))

	assertStatus(t, req, stdhttp.StatusBadRequest)
}

func TestRoomHandlerCreateSuccess(t *testing.T) {
	t.Parallel()

	description := "desc"
	capacity := 8
	service := &stubRoomService{
		createFn: func(_ context.Context, input serviceports.CreateRoomInput, actorRole domaintypes.Role) (*entities.Room, error) {
			if actorRole != domaintypes.RoleAdmin {
				t.Fatalf("unexpected role: %q", actorRole)
			}
			if input.Name != "Alpha" || input.Description == nil || *input.Description != description || input.Capacity == nil || *input.Capacity != capacity {
				t.Fatalf("unexpected input: %#v", input)
			}
			return &entities.Room{ID: "room-1", Name: input.Name, Description: input.Description, Capacity: input.Capacity}, nil
		},
	}
	handler := NewRoomHandler(service, &stubAuthService{}, nil)
	router := newHandlerRouter(&serviceports.AuthClaims{UserID: "admin-1", Role: domaintypes.RoleAdmin})
	router.POST("/rooms/create", handler.Create)

	w := performJSONRequest(t, router, stdhttp.MethodPost, "/rooms/create", dto.CreateRoomRequest{
		Name:        "Alpha",
		Description: &description,
		Capacity:    &capacity,
	})

	assertStatus(t, w, stdhttp.StatusCreated)
	response := decodeJSONResponse[dto.RoomResponse](t, w)
	if response.Room == nil || response.Room.ID != "room-1" {
		t.Fatalf("unexpected response: %#v", response)
	}
}

func TestRoomHandlerCreateMapsServiceError(t *testing.T) {
	t.Parallel()

	service := &stubRoomService{
		createFn: func(_ context.Context, _ serviceports.CreateRoomInput, _ domaintypes.Role) (*entities.Room, error) {
			return nil, domainerrors.Forbidden("only admin can create rooms")
		},
	}
	handler := NewRoomHandler(service, &stubAuthService{}, nil)
	router := newHandlerRouter(&serviceports.AuthClaims{UserID: "admin-1", Role: domaintypes.RoleAdmin})
	router.POST("/rooms/create", handler.Create)

	w := performJSONRequest(t, router, stdhttp.MethodPost, "/rooms/create", dto.CreateRoomRequest{Name: "Alpha"})

	assertStatus(t, w, stdhttp.StatusForbidden)
}
