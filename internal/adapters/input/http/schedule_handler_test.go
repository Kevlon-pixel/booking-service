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

func TestScheduleHandlerCreateRequiresClaims(t *testing.T) {
	t.Parallel()

	handler := NewScheduleHandler(&stubScheduleService{}, &stubAuthService{}, nil)
	router := newHandlerRouter(nil)
	router.POST("/rooms/:roomId/schedule/create", handler.Create)

	w := performJSONRequest(t, router, stdhttp.MethodPost, "/rooms/00000000-0000-0000-0000-000000000001/schedule/create", dto.CreateScheduleRequest{})

	assertStatus(t, w, stdhttp.StatusUnauthorized)
}

func TestScheduleHandlerCreateRejectsInvalidRoomID(t *testing.T) {
	t.Parallel()

	handler := NewScheduleHandler(&stubScheduleService{}, &stubAuthService{}, nil)
	router := newHandlerRouter(&serviceports.AuthClaims{UserID: "admin-1", Role: domaintypes.RoleAdmin})
	router.POST("/rooms/:roomId/schedule/create", handler.Create)

	w := performJSONRequest(t, router, stdhttp.MethodPost, "/rooms/not-a-uuid/schedule/create", dto.CreateScheduleRequest{})

	assertStatus(t, w, stdhttp.StatusBadRequest)
}

func TestScheduleHandlerCreateRejectsInvalidBody(t *testing.T) {
	t.Parallel()

	handler := NewScheduleHandler(&stubScheduleService{}, &stubAuthService{}, nil)
	router := newHandlerRouter(&serviceports.AuthClaims{UserID: "admin-1", Role: domaintypes.RoleAdmin})
	router.POST("/rooms/:roomId/schedule/create", handler.Create)

	req := performRawRequest(router, newJSONRequest(t, stdhttp.MethodPost, "/rooms/00000000-0000-0000-0000-000000000001/schedule/create", `{"daysOfWeek":[1],"startTime":"09:00","endTime":"10:00","extra":1}`))

	assertStatus(t, req, stdhttp.StatusBadRequest)
}

func TestScheduleHandlerCreateSuccess(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 3, 24, 12, 0, 0, 0, time.UTC)
	roomID := "00000000-0000-0000-0000-000000000001"
	service := &stubScheduleService{
		createFn: func(_ context.Context, input serviceports.CreateScheduleInput, actorRole domaintypes.Role) (*entities.Schedule, error) {
			if actorRole != domaintypes.RoleAdmin {
				t.Fatalf("unexpected role: %q", actorRole)
			}
			if input.RoomID != roomID || input.StartTime != "09:00" || input.EndTime != "10:00" || len(input.DaysOfWeek) != 2 {
				t.Fatalf("unexpected input: %#v", input)
			}
			return &entities.Schedule{
				ID:         "schedule-1",
				RoomID:     roomID,
				DaysOfWeek: []int{1, 3},
				StartTime:  time.Date(2000, 1, 1, 9, 0, 0, 0, time.UTC),
				EndTime:    time.Date(2000, 1, 1, 10, 0, 0, 0, time.UTC),
				CreatedAt:  now,
			}, nil
		},
	}
	handler := NewScheduleHandler(service, &stubAuthService{}, nil)
	router := newHandlerRouter(&serviceports.AuthClaims{UserID: "admin-1", Role: domaintypes.RoleAdmin})
	router.POST("/rooms/:roomId/schedule/create", handler.Create)

	w := performJSONRequest(t, router, stdhttp.MethodPost, "/rooms/"+roomID+"/schedule/create", dto.CreateScheduleRequest{
		DaysOfWeek: []int{1, 3},
		StartTime:  "09:00",
		EndTime:    "10:00",
	})

	assertStatus(t, w, stdhttp.StatusCreated)
	response := decodeJSONResponse[dto.ScheduleResponse](t, w)
	if response.Schedule == nil || response.Schedule.ID != "schedule-1" || response.Schedule.RoomID != roomID {
		t.Fatalf("unexpected response: %#v", response)
	}
}

func TestScheduleHandlerCreateMapsConflictError(t *testing.T) {
	t.Parallel()

	handler := NewScheduleHandler(&stubScheduleService{
		createFn: func(_ context.Context, _ serviceports.CreateScheduleInput, _ domaintypes.Role) (*entities.Schedule, error) {
			return nil, domainerrors.ScheduleExists("room-1")
		},
	}, &stubAuthService{}, nil)
	router := newHandlerRouter(&serviceports.AuthClaims{UserID: "admin-1", Role: domaintypes.RoleAdmin})
	router.POST("/rooms/:roomId/schedule/create", handler.Create)

	w := performJSONRequest(t, router, stdhttp.MethodPost, "/rooms/00000000-0000-0000-0000-000000000001/schedule/create", dto.CreateScheduleRequest{
		DaysOfWeek: []int{1},
		StartTime:  "09:00",
		EndTime:    "10:00",
	})

	assertStatus(t, w, stdhttp.StatusConflict)
}
