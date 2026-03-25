package services_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"test-backend-1-kevlon-pixel/internal/core/domain/entities"
	domainerrors "test-backend-1-kevlon-pixel/internal/core/domain/errors"
	domaintypes "test-backend-1-kevlon-pixel/internal/core/domain/types"
	coreservices "test-backend-1-kevlon-pixel/internal/core/services"
)

func TestSlotServiceListAvailableAllowsAdminAndUser(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		role domaintypes.Role
	}{
		{name: "admin", role: domaintypes.RoleAdmin},
		{name: "user", role: domaintypes.RoleUser},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			date := time.Date(2026, 3, 24, 14, 45, 0, 0, time.UTC)
			expectedDate := time.Date(2026, 3, 24, 0, 0, 0, 0, time.UTC)
			expectedSlots := []*entities.Slot{
				{ID: "slot-1", RoomID: "room-1"},
				{ID: "slot-2", RoomID: "room-1"},
			}
			roomRepo := &stubRoomRepository{
				getByIDFn: func(_ context.Context, roomID string) (*entities.Room, error) {
					if roomID != "room-1" {
						t.Fatalf("unexpected roomID in room lookup: %q", roomID)
					}
					return &entities.Room{ID: roomID, Name: "Alpha"}, nil
				},
			}
			slotRepo := &stubSlotRepository{
				listAvailableByRoomAndDateFn: func(_ context.Context, roomID string, gotDate time.Time) ([]*entities.Slot, error) {
					if roomID != "room-1" {
						t.Fatalf("unexpected roomID: %q", roomID)
					}
					if !gotDate.Equal(expectedDate) {
						t.Fatalf("unexpected date in repository call: got %v want %v", gotDate, expectedDate)
					}

					return expectedSlots, nil
				},
			}
			service := coreservices.NewSlotService(roomRepo, slotRepo, fixedClock{now: expectedDate.AddDate(0, 0, 1)}, nil)

			slots, err := service.ListAvailableByRoomAndDate(context.Background(), " room-1 ", date, tt.role)
			if err != nil {
				t.Fatalf("ListAvailableByRoomAndDate returned error: %v", err)
			}
			if len(slots) != 2 || slots[0].ID != "slot-1" || slots[1].ID != "slot-2" {
				t.Fatalf("unexpected slots returned: %#v", slots)
			}
		})
	}
}

func TestSlotServiceListAvailableRejectsUnknownRole(t *testing.T) {
	t.Parallel()

	service := coreservices.NewSlotService(&stubRoomRepository{}, &stubSlotRepository{}, fixedClock{now: time.Now().UTC()}, nil)

	slots, err := service.ListAvailableByRoomAndDate(context.Background(), "room-1", time.Now(), domaintypes.Role("guest"))
	if err == nil {
		t.Fatal("expected forbidden error")
	}
	if slots != nil {
		t.Fatal("expected nil slots")
	}

	assertDomainErrorCode(t, err, domainerrors.ErrorCodeForbidden)
}

func TestSlotServiceListAvailableValidatesInput(t *testing.T) {
	t.Parallel()

	service := coreservices.NewSlotService(&stubRoomRepository{}, &stubSlotRepository{}, fixedClock{now: time.Now().UTC()}, nil)

	slots, err := service.ListAvailableByRoomAndDate(context.Background(), "   ", time.Now(), domaintypes.RoleAdmin)
	if err == nil {
		t.Fatal("expected invalid roomId error")
	}
	if slots != nil {
		t.Fatal("expected nil slots")
	}
	assertDomainErrorCode(t, err, domainerrors.ErrorCodeInvalidRequest)

	slots, err = service.ListAvailableByRoomAndDate(context.Background(), "room-1", time.Time{}, domaintypes.RoleAdmin)
	if err == nil {
		t.Fatal("expected invalid date error")
	}
	if slots != nil {
		t.Fatal("expected nil slots")
	}
	assertDomainErrorCode(t, err, domainerrors.ErrorCodeInvalidRequest)
}

func TestSlotServiceListAvailablePropagatesRepositoryError(t *testing.T) {
	t.Parallel()

	roomRepo := &stubRoomRepository{
		getByIDFn: func(_ context.Context, roomID string) (*entities.Room, error) {
			return &entities.Room{ID: roomID, Name: "Alpha"}, nil
		},
	}
	expectedErr := errors.New("list failed")
	slotRepo := &stubSlotRepository{
		listAvailableByRoomAndDateFn: func(_ context.Context, _ string, _ time.Time) ([]*entities.Slot, error) {
			return nil, expectedErr
		},
	}
	service := coreservices.NewSlotService(roomRepo, slotRepo, fixedClock{now: time.Now().UTC()}, nil)

	slots, err := service.ListAvailableByRoomAndDate(context.Background(), "room-1", time.Now(), domaintypes.RoleAdmin)
	if !errors.Is(err, expectedErr) {
		t.Fatalf("expected repository error, got %v", err)
	}
	if slots != nil {
		t.Fatal("expected nil slots")
	}
}

func TestSlotServiceListAvailablePropagatesRoomNotFound(t *testing.T) {
	t.Parallel()

	roomRepo := &stubRoomRepository{
		getByIDFn: func(_ context.Context, roomID string) (*entities.Room, error) {
			return nil, domainerrors.RoomNotFound(roomID)
		},
	}
	slotRepo := &stubSlotRepository{
		listAvailableByRoomAndDateFn: func(_ context.Context, _ string, _ time.Time) ([]*entities.Slot, error) {
			t.Fatal("slot repository must not be called when room is missing")
			return nil, nil
		},
	}
	service := coreservices.NewSlotService(roomRepo, slotRepo, fixedClock{now: time.Now().UTC()}, nil)

	slots, err := service.ListAvailableByRoomAndDate(context.Background(), "room-404", time.Now(), domaintypes.RoleAdmin)
	if err == nil {
		t.Fatal("expected room not found error")
	}
	if slots != nil {
		t.Fatal("expected nil slots")
	}

	assertDomainErrorCode(t, err, domainerrors.ErrorCodeRoomNotFound)
}

func TestSlotServiceListAvailableExcludesPastSlotsForToday(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 3, 24, 14, 45, 0, 0, time.UTC)
	today := time.Date(2026, 3, 24, 0, 0, 0, 0, time.UTC)
	roomRepo := &stubRoomRepository{
		getByIDFn: func(_ context.Context, roomID string) (*entities.Room, error) {
			if roomID != "room-1" {
				t.Fatalf("unexpected roomID in room lookup: %q", roomID)
			}
			return &entities.Room{ID: roomID, Name: "Alpha"}, nil
		},
	}
	slotRepo := &stubSlotRepository{
		listAvailableByRoomAndDateFn: func(_ context.Context, roomID string, gotDate time.Time) ([]*entities.Slot, error) {
			if roomID != "room-1" {
				t.Fatalf("unexpected roomID: %q", roomID)
			}
			if !gotDate.Equal(today) {
				t.Fatalf("unexpected date in repository call: got %v want %v", gotDate, today)
			}

			return []*entities.Slot{
				{ID: "slot-past", RoomID: "room-1", StartAt: time.Date(2026, 3, 24, 14, 0, 0, 0, time.UTC)},
				{ID: "slot-now", RoomID: "room-1", StartAt: now},
				{ID: "slot-future", RoomID: "room-1", StartAt: time.Date(2026, 3, 24, 15, 0, 0, 0, time.UTC)},
			}, nil
		},
	}
	service := coreservices.NewSlotService(roomRepo, slotRepo, fixedClock{now: now}, nil)

	slots, err := service.ListAvailableByRoomAndDate(context.Background(), "room-1", now, domaintypes.RoleUser)
	if err != nil {
		t.Fatalf("ListAvailableByRoomAndDate returned error: %v", err)
	}
	if len(slots) != 2 {
		t.Fatalf("unexpected slots count: got %d want 2", len(slots))
	}
	if slots[0].ID != "slot-now" || slots[1].ID != "slot-future" {
		t.Fatalf("unexpected slots returned: %#v", slots)
	}
}
