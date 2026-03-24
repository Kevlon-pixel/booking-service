package services_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"test-backend-1-kevlon-pixel/internal/core/domain/entities"
	domainerrors "test-backend-1-kevlon-pixel/internal/core/domain/errors"
	domaintypes "test-backend-1-kevlon-pixel/internal/core/domain/types"
	serviceports "test-backend-1-kevlon-pixel/internal/core/ports/services"
	coreservices "test-backend-1-kevlon-pixel/internal/core/services"
)

func TestRoomServiceListAllowsAdminAndUser(t *testing.T) {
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

			expectedRooms := []*entities.Room{
				{ID: "room-1", Name: "Alpha"},
				{ID: "room-2", Name: "Beta"},
			}
			repo := &stubRoomRepository{
				listFn: func(_ context.Context) ([]*entities.Room, error) {
					return expectedRooms, nil
				},
			}
			service := coreservices.NewRoomService(repo, fixedClock{now: time.Now().UTC()}, nil)

			rooms, err := service.List(context.Background(), tt.role)
			if err != nil {
				t.Fatalf("List returned error: %v", err)
			}
			if repo.listCalls != 1 {
				t.Fatalf("unexpected List call count: got %d want 1", repo.listCalls)
			}
			if len(rooms) != len(expectedRooms) {
				t.Fatalf("unexpected rooms count: got %d want %d", len(rooms), len(expectedRooms))
			}
			if rooms[0].ID != "room-1" || rooms[1].ID != "room-2" {
				t.Fatalf("unexpected rooms returned: %#v", rooms)
			}
		})
	}
}

func TestRoomServiceListRejectsUnknownRole(t *testing.T) {
	t.Parallel()

	repo := &stubRoomRepository{}
	service := coreservices.NewRoomService(repo, fixedClock{now: time.Now().UTC()}, nil)

	rooms, err := service.List(context.Background(), domaintypes.Role("guest"))
	if err == nil {
		t.Fatal("expected forbidden error")
	}
	if rooms != nil {
		t.Fatal("expected nil rooms on forbidden access")
	}
	if repo.listCalls != 0 {
		t.Fatalf("repository List should not be called, got %d", repo.listCalls)
	}

	assertDomainErrorCode(t, err, domainerrors.ErrorCodeForbidden)
}

func TestRoomServiceListPropagatesRepositoryError(t *testing.T) {
	t.Parallel()

	expectedErr := errors.New("database is unavailable")
	repo := &stubRoomRepository{
		listFn: func(_ context.Context) ([]*entities.Room, error) {
			return nil, expectedErr
		},
	}
	service := coreservices.NewRoomService(repo, fixedClock{now: time.Now().UTC()}, nil)

	rooms, err := service.List(context.Background(), domaintypes.RoleAdmin)
	if !errors.Is(err, expectedErr) {
		t.Fatalf("expected repository error, got %v", err)
	}
	if rooms != nil {
		t.Fatal("expected nil rooms on repository error")
	}
}

func TestRoomServiceCreateSuccess(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 3, 24, 12, 0, 0, 0, time.UTC)
	description := "  Spacious room  "
	capacity := 8
	repo := &stubRoomRepository{}
	service := coreservices.NewRoomService(repo, fixedClock{now: now}, nil)

	room, err := service.Create(context.Background(), serviceports.CreateRoomInput{
		Name:        "  Focus Room  ",
		Description: &description,
		Capacity:    &capacity,
	}, domaintypes.RoleAdmin)
	if err != nil {
		t.Fatalf("Create returned error: %v", err)
	}

	if repo.createCalls != 1 {
		t.Fatalf("unexpected Create call count: got %d want 1", repo.createCalls)
	}
	if repo.createdRoom == nil {
		t.Fatal("repository Create was not called with room")
	}
	if room == nil {
		t.Fatal("expected created room")
	}
	if room != repo.createdRoom {
		t.Fatal("expected same room instance to be persisted")
	}
	if room.ID == "" {
		t.Fatal("expected generated room ID")
	}
	if room.Name != "Focus Room" {
		t.Fatalf("unexpected room name: %q", room.Name)
	}
	if room.Description == nil || *room.Description != "Spacious room" {
		t.Fatalf("unexpected room description: %#v", room.Description)
	}
	if room.Capacity == nil || *room.Capacity != 8 {
		t.Fatalf("unexpected room capacity: %#v", room.Capacity)
	}
	if !room.CreatedAt.Equal(now) {
		t.Fatalf("unexpected createdAt: got %v want %v", room.CreatedAt, now)
	}
}

func TestRoomServiceCreateRejectsNonAdmin(t *testing.T) {
	t.Parallel()

	repo := &stubRoomRepository{}
	service := coreservices.NewRoomService(repo, fixedClock{now: time.Now().UTC()}, nil)

	room, err := service.Create(context.Background(), serviceports.CreateRoomInput{Name: "Alpha"}, domaintypes.RoleUser)
	if err == nil {
		t.Fatal("expected forbidden error")
	}
	if room == nil {
	} else {
		t.Fatal("expected nil room on forbidden create")
	}
	if repo.createCalls != 0 {
		t.Fatalf("repository Create should not be called, got %d", repo.createCalls)
	}

	assertDomainErrorCode(t, err, domainerrors.ErrorCodeForbidden)
}

func TestRoomServiceCreateRejectsInvalidName(t *testing.T) {
	t.Parallel()

	repo := &stubRoomRepository{}
	service := coreservices.NewRoomService(repo, fixedClock{now: time.Now().UTC()}, nil)

	room, err := service.Create(context.Background(), serviceports.CreateRoomInput{Name: "   "}, domaintypes.RoleAdmin)
	if err == nil {
		t.Fatal("expected invalid request error")
	}
	if room != nil {
		t.Fatal("expected nil room on validation error")
	}
	if repo.createCalls != 0 {
		t.Fatalf("repository Create should not be called, got %d", repo.createCalls)
	}

	assertDomainErrorCode(t, err, domainerrors.ErrorCodeInvalidRequest)
}

func TestRoomServiceCreateRejectsInvalidCapacity(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		capacity int
	}{
		{name: "zero", capacity: 0},
		{name: "negative", capacity: -1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			repo := &stubRoomRepository{}
			service := coreservices.NewRoomService(repo, fixedClock{now: time.Now().UTC()}, nil)

			room, err := service.Create(context.Background(), serviceports.CreateRoomInput{
				Name:     "Alpha",
				Capacity: &tt.capacity,
			}, domaintypes.RoleAdmin)
			if err == nil {
				t.Fatal("expected invalid request error")
			}
			if room != nil {
				t.Fatal("expected nil room on validation error")
			}
			if repo.createCalls != 0 {
				t.Fatalf("repository Create should not be called, got %d", repo.createCalls)
			}

			assertDomainErrorCode(t, err, domainerrors.ErrorCodeInvalidRequest)
		})
	}
}

func TestRoomServiceCreatePropagatesRepositoryError(t *testing.T) {
	t.Parallel()

	expectedErr := errors.New("insert failed")
	repo := &stubRoomRepository{
		createFn: func(_ context.Context, _ *entities.Room) error {
			return expectedErr
		},
	}
	service := coreservices.NewRoomService(repo, fixedClock{now: time.Now().UTC()}, nil)

	room, err := service.Create(context.Background(), serviceports.CreateRoomInput{Name: "Alpha"}, domaintypes.RoleAdmin)
	if !errors.Is(err, expectedErr) {
		t.Fatalf("expected repository error, got %v", err)
	}
	if room != nil {
		t.Fatal("expected nil room on repository error")
	}
	if repo.createCalls != 1 {
		t.Fatalf("unexpected Create call count: got %d want 1", repo.createCalls)
	}
}
