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

func TestScheduleServiceCreateRejectsNonAdmin(t *testing.T) {
	t.Parallel()

	uow := &stubUnitOfWork{}
	service := coreservices.NewScheduleService(uow, &stubSlotMaterializationService{}, fixedClock{now: time.Now().UTC()}, nil)

	schedule, err := service.Create(context.Background(), serviceports.CreateScheduleInput{
		RoomID:     "room-1",
		DaysOfWeek: []int{1},
		StartTime:  "09:00",
		EndTime:    "10:00",
	}, domaintypes.RoleUser)
	if err == nil {
		t.Fatal("expected forbidden error")
	}
	if schedule != nil {
		t.Fatal("expected nil schedule on forbidden create")
	}
	if uow.calls != 0 {
		t.Fatalf("transaction should not start, got %d calls", uow.calls)
	}

	assertDomainErrorCode(t, err, domainerrors.ErrorCodeForbidden)
}

func TestScheduleServiceCreateValidatesDaysOfWeek(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		daysOfWeek []int
	}{
		{name: "empty", daysOfWeek: nil},
		{name: "out of range", daysOfWeek: []int{0, 2}},
		{name: "duplicates", daysOfWeek: []int{1, 1}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			uow := &stubUnitOfWork{}
			service := coreservices.NewScheduleService(uow, &stubSlotMaterializationService{}, fixedClock{now: time.Now().UTC()}, nil)

			schedule, err := service.Create(context.Background(), serviceports.CreateScheduleInput{
				RoomID:     "room-1",
				DaysOfWeek: tt.daysOfWeek,
				StartTime:  "09:00",
				EndTime:    "10:00",
			}, domaintypes.RoleAdmin)
			if err == nil {
				t.Fatal("expected validation error")
			}
			if schedule != nil {
				t.Fatal("expected nil schedule")
			}
			if uow.calls != 0 {
				t.Fatalf("transaction should not start, got %d calls", uow.calls)
			}

			assertDomainErrorCode(t, err, domainerrors.ErrorCodeInvalidRequest)
		})
	}
}

func TestScheduleServiceCreateValidatesTimeRange(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		startTime string
		endTime   string
	}{
		{name: "invalid start format", startTime: "9am", endTime: "10:00"},
		{name: "invalid end format", startTime: "09:00", endTime: "10am"},
		{name: "unaligned start", startTime: "09:15", endTime: "10:00"},
		{name: "unaligned end", startTime: "09:00", endTime: "10:15"},
		{name: "start after end", startTime: "11:00", endTime: "10:00"},
		{name: "start equals end", startTime: "10:00", endTime: "10:00"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			uow := &stubUnitOfWork{}
			service := coreservices.NewScheduleService(uow, &stubSlotMaterializationService{}, fixedClock{now: time.Now().UTC()}, nil)

			schedule, err := service.Create(context.Background(), serviceports.CreateScheduleInput{
				RoomID:     "room-1",
				DaysOfWeek: []int{1},
				StartTime:  tt.startTime,
				EndTime:    tt.endTime,
			}, domaintypes.RoleAdmin)
			if err == nil {
				t.Fatal("expected validation error")
			}
			if schedule != nil {
				t.Fatal("expected nil schedule")
			}
			if uow.calls != 0 {
				t.Fatalf("transaction should not start, got %d calls", uow.calls)
			}

			assertDomainErrorCode(t, err, domainerrors.ErrorCodeInvalidRequest)
		})
	}
}

func TestScheduleServiceCreateReturnsRoomNotFound(t *testing.T) {
	t.Parallel()

	roomRepo := &stubRoomRepository{
		getByIDFn: func(_ context.Context, roomID string) (*entities.Room, error) {
			return nil, domainerrors.RoomNotFound(roomID)
		},
	}
	registry := &stubRepositoryRegistry{
		rooms:     roomRepo,
		schedules: &stubScheduleRepository{},
		slots:     &stubSlotRepository{},
	}
	uow := &stubUnitOfWork{registry: registry}
	slotMaterializer := coreservices.NewSlotMaterializationService(roomRepo, registry.schedules, registry.slots, uow, fixedClock{now: time.Now().UTC()}, 7, nil)
	service := coreservices.NewScheduleService(uow, slotMaterializer, fixedClock{now: time.Now().UTC()}, nil)

	schedule, err := service.Create(context.Background(), serviceports.CreateScheduleInput{
		RoomID:     "room-404",
		DaysOfWeek: []int{1},
		StartTime:  "09:00",
		EndTime:    "10:00",
	}, domaintypes.RoleAdmin)
	if err == nil {
		t.Fatal("expected room not found error")
	}
	if schedule != nil {
		t.Fatal("expected nil schedule")
	}
	if uow.calls != 1 {
		t.Fatalf("unexpected transaction count: got %d want 1", uow.calls)
	}

	assertDomainErrorCode(t, err, domainerrors.ErrorCodeRoomNotFound)
}

func TestScheduleServiceCreateReturnsScheduleExists(t *testing.T) {
	t.Parallel()

	roomRepo := &stubRoomRepository{
		getByIDFn: func(_ context.Context, roomID string) (*entities.Room, error) {
			return &entities.Room{ID: roomID, Name: "Alpha"}, nil
		},
	}
	scheduleRepo := &stubScheduleRepository{
		getByRoomIDFn: func(_ context.Context, roomID string) (*entities.Schedule, error) {
			return &entities.Schedule{ID: "schedule-1", RoomID: roomID}, nil
		},
	}
	slotRepo := &stubSlotRepository{}
	uow := &stubUnitOfWork{
		registry: &stubRepositoryRegistry{
			rooms:     roomRepo,
			schedules: scheduleRepo,
			slots:     slotRepo,
		},
	}
	slotMaterializer := coreservices.NewSlotMaterializationService(roomRepo, scheduleRepo, slotRepo, uow, fixedClock{now: time.Now().UTC()}, 7, nil)
	service := coreservices.NewScheduleService(uow, slotMaterializer, fixedClock{now: time.Now().UTC()}, nil)

	schedule, err := service.Create(context.Background(), serviceports.CreateScheduleInput{
		RoomID:     "room-1",
		DaysOfWeek: []int{1},
		StartTime:  "09:00",
		EndTime:    "10:00",
	}, domaintypes.RoleAdmin)
	if err == nil {
		t.Fatal("expected schedule exists error")
	}
	if schedule != nil {
		t.Fatal("expected nil schedule")
	}
	if scheduleRepo.createCalls != 0 {
		t.Fatalf("schedule should not be created, got %d calls", scheduleRepo.createCalls)
	}
	if slotRepo.createBatchCalls != 0 {
		t.Fatalf("slots should not be created, got %d calls", slotRepo.createBatchCalls)
	}

	assertDomainErrorCode(t, err, domainerrors.ErrorCodeScheduleExists)
}

func TestScheduleServiceCreateGeneratesSlotsForHorizon(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 3, 24, 15, 4, 0, 0, time.UTC)
	roomRepo := &stubRoomRepository{
		getByIDFn: func(_ context.Context, roomID string) (*entities.Room, error) {
			return &entities.Room{ID: roomID, Name: "Alpha"}, nil
		},
	}
	scheduleRepo := &stubScheduleRepository{
		getByRoomIDFn: func(_ context.Context, _ string) (*entities.Schedule, error) {
			return nil, nil
		},
	}
	slotRepo := &stubSlotRepository{}
	uow := &stubUnitOfWork{
		registry: &stubRepositoryRegistry{
			rooms:     roomRepo,
			schedules: scheduleRepo,
			slots:     slotRepo,
		},
	}
	slotMaterializer := coreservices.NewSlotMaterializationService(roomRepo, scheduleRepo, slotRepo, uow, fixedClock{now: now}, 2, nil)
	service := coreservices.NewScheduleService(uow, slotMaterializer, fixedClock{now: now}, nil)

	schedule, err := service.Create(context.Background(), serviceports.CreateScheduleInput{
		RoomID:     "room-1",
		DaysOfWeek: []int{1, 2, 3, 4, 5, 6, 7},
		StartTime:  "09:00",
		EndTime:    "10:00",
	}, domaintypes.RoleAdmin)
	if err != nil {
		t.Fatalf("Create returned error: %v", err)
	}

	if uow.calls != 1 {
		t.Fatalf("unexpected transaction count: got %d want 1", uow.calls)
	}
	if scheduleRepo.createCalls != 1 {
		t.Fatalf("unexpected schedule Create call count: got %d want 1", scheduleRepo.createCalls)
	}
	if slotRepo.createBatchCalls != 1 {
		t.Fatalf("unexpected slot CreateBatch call count: got %d want 1", slotRepo.createBatchCalls)
	}
	if schedule == nil {
		t.Fatal("expected created schedule")
	}
	if schedule.RoomID != "room-1" {
		t.Fatalf("unexpected room ID: %q", schedule.RoomID)
	}
	if len(schedule.DaysOfWeek) != 7 || schedule.DaysOfWeek[0] != 1 || schedule.DaysOfWeek[6] != 7 {
		t.Fatalf("unexpected normalized daysOfWeek: %#v", schedule.DaysOfWeek)
	}

	if len(slotRepo.createdBatches) != 1 {
		t.Fatalf("unexpected created batches: %d", len(slotRepo.createdBatches))
	}
	slots := slotRepo.createdBatches[0]
	if len(slots) != 4 {
		t.Fatalf("unexpected slots count: got %d want 4", len(slots))
	}

	expectSlotTime(t, slots[0], "room-1", schedule.ID, time.Date(2026, 3, 24, 9, 0, 0, 0, time.UTC), time.Date(2026, 3, 24, 9, 30, 0, 0, time.UTC), now)
	expectSlotTime(t, slots[1], "room-1", schedule.ID, time.Date(2026, 3, 24, 9, 30, 0, 0, time.UTC), time.Date(2026, 3, 24, 10, 0, 0, 0, time.UTC), now)
	expectSlotTime(t, slots[2], "room-1", schedule.ID, time.Date(2026, 3, 25, 9, 0, 0, 0, time.UTC), time.Date(2026, 3, 25, 9, 30, 0, 0, time.UTC), now)
	expectSlotTime(t, slots[3], "room-1", schedule.ID, time.Date(2026, 3, 25, 9, 30, 0, 0, time.UTC), time.Date(2026, 3, 25, 10, 0, 0, 0, time.UTC), now)
}

func TestScheduleServiceCreatePropagatesSlotCreationError(t *testing.T) {
	t.Parallel()

	expectedErr := errors.New("insert slots failed")
	roomRepo := &stubRoomRepository{
		getByIDFn: func(_ context.Context, roomID string) (*entities.Room, error) {
			return &entities.Room{ID: roomID, Name: "Alpha"}, nil
		},
	}
	scheduleRepo := &stubScheduleRepository{
		getByRoomIDFn: func(_ context.Context, _ string) (*entities.Schedule, error) {
			return nil, nil
		},
	}
	slotRepo := &stubSlotRepository{
		createBatchFn: func(_ context.Context, _ []*entities.Slot) error {
			return expectedErr
		},
	}
	uow := &stubUnitOfWork{
		registry: &stubRepositoryRegistry{
			rooms:     roomRepo,
			schedules: scheduleRepo,
			slots:     slotRepo,
		},
	}
	slotMaterializer := coreservices.NewSlotMaterializationService(roomRepo, scheduleRepo, slotRepo, uow, fixedClock{now: time.Now().UTC()}, 2, nil)
	service := coreservices.NewScheduleService(uow, slotMaterializer, fixedClock{now: time.Now().UTC()}, nil)

	schedule, err := service.Create(context.Background(), serviceports.CreateScheduleInput{
		RoomID:     "room-1",
		DaysOfWeek: []int{1, 2, 3, 4, 5, 6, 7},
		StartTime:  "09:00",
		EndTime:    "10:00",
	}, domaintypes.RoleAdmin)
	if !errors.Is(err, expectedErr) {
		t.Fatalf("expected slot creation error, got %v", err)
	}
	if schedule != nil {
		t.Fatal("expected nil schedule")
	}
}

func TestScheduleServiceCreatePropagatesScheduleCreateError(t *testing.T) {
	t.Parallel()

	expectedErr := errors.New("insert schedule failed")
	roomRepo := &stubRoomRepository{
		getByIDFn: func(_ context.Context, roomID string) (*entities.Room, error) {
			return &entities.Room{ID: roomID, Name: "Alpha"}, nil
		},
	}
	scheduleRepo := &stubScheduleRepository{
		getByRoomIDFn: func(_ context.Context, _ string) (*entities.Schedule, error) {
			return nil, nil
		},
		createFn: func(_ context.Context, _ *entities.Schedule) error {
			return expectedErr
		},
	}
	slotRepo := &stubSlotRepository{}
	uow := &stubUnitOfWork{
		registry: &stubRepositoryRegistry{
			rooms:     roomRepo,
			schedules: scheduleRepo,
			slots:     slotRepo,
		},
	}
	slotMaterializer := coreservices.NewSlotMaterializationService(roomRepo, scheduleRepo, slotRepo, uow, fixedClock{now: time.Now().UTC()}, 2, nil)
	service := coreservices.NewScheduleService(uow, slotMaterializer, fixedClock{now: time.Now().UTC()}, nil)

	schedule, err := service.Create(context.Background(), serviceports.CreateScheduleInput{
		RoomID:     "room-1",
		DaysOfWeek: []int{1, 2, 3, 4, 5, 6, 7},
		StartTime:  "09:00",
		EndTime:    "10:00",
	}, domaintypes.RoleAdmin)
	if !errors.Is(err, expectedErr) {
		t.Fatalf("expected schedule creation error, got %v", err)
	}
	if schedule != nil {
		t.Fatal("expected nil schedule")
	}
	if slotRepo.createBatchCalls != 0 {
		t.Fatalf("slots should not be created after schedule create error, got %d calls", slotRepo.createBatchCalls)
	}
}

func TestSlotMaterializationServiceEnsureSlotsForDateRejectsInvalidInput(t *testing.T) {
	t.Parallel()

	service := coreservices.NewSlotMaterializationService(nil, nil, nil, &stubUnitOfWork{}, fixedClock{now: time.Now().UTC()}, 7, nil)

	err := service.EnsureSlotsForDate(context.Background(), "   ", time.Now())
	if err == nil {
		t.Fatal("expected invalid roomId error")
	}
	assertDomainErrorCode(t, err, domainerrors.ErrorCodeInvalidRequest)

	err = service.EnsureSlotsForDate(context.Background(), "room-1", time.Time{})
	if err == nil {
		t.Fatal("expected invalid date error")
	}
	assertDomainErrorCode(t, err, domainerrors.ErrorCodeInvalidRequest)
}

func TestSlotMaterializationServiceEnsureSlotsForDateSkipsDatesOutsideHorizon(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 3, 24, 15, 4, 0, 0, time.UTC)
	roomRepo := &stubRoomRepository{
		getByIDFn: func(_ context.Context, roomID string) (*entities.Room, error) {
			return &entities.Room{ID: roomID, Name: "Alpha"}, nil
		},
	}
	uow := &stubUnitOfWork{}
	service := coreservices.NewSlotMaterializationService(roomRepo, nil, nil, uow, fixedClock{now: now}, 3, nil)

	if err := service.EnsureSlotsForDate(context.Background(), "room-1", now.AddDate(0, 0, -1)); err != nil {
		t.Fatalf("EnsureSlotsForDate returned error for past date: %v", err)
	}
	if err := service.EnsureSlotsForDate(context.Background(), "room-1", now.AddDate(0, 0, 3)); err != nil {
		t.Fatalf("EnsureSlotsForDate returned error for out-of-horizon date: %v", err)
	}
	if uow.calls != 0 {
		t.Fatalf("transaction should not start, got %d calls", uow.calls)
	}
}

func TestSlotMaterializationServiceEnsureSlotsForDateReturnsRoomNotFoundOutsideHorizon(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 3, 24, 15, 4, 0, 0, time.UTC)
	expectedErr := domainerrors.RoomNotFound("room-404")
	roomRepo := &stubRoomRepository{
		getByIDFn: func(_ context.Context, roomID string) (*entities.Room, error) {
			return nil, expectedErr
		},
	}
	uow := &stubUnitOfWork{}
	service := coreservices.NewSlotMaterializationService(roomRepo, nil, nil, uow, fixedClock{now: now}, 3, nil)

	err := service.EnsureSlotsForDate(context.Background(), "room-404", now.AddDate(0, 0, 3))
	if !errors.Is(err, domainerrors.ErrRoomNotFound) {
		t.Fatalf("expected room lookup error, got %v", err)
	}
	if uow.calls != 0 {
		t.Fatalf("transaction should not start, got %d calls", uow.calls)
	}
}

func TestSlotMaterializationServiceEnsureSlotsForDateReturnsNilWhenScheduleMissing(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 3, 24, 15, 4, 0, 0, time.UTC)
	roomRepo := &stubRoomRepository{
		getByIDFn: func(_ context.Context, roomID string) (*entities.Room, error) {
			return &entities.Room{ID: roomID, Name: "Alpha"}, nil
		},
	}
	scheduleRepo := &stubScheduleRepository{
		getByRoomIDFn: func(_ context.Context, _ string) (*entities.Schedule, error) {
			return nil, nil
		},
	}
	slotRepo := &stubSlotRepository{}
	uow := &stubUnitOfWork{
		registry: &stubRepositoryRegistry{
			rooms:     roomRepo,
			schedules: scheduleRepo,
			slots:     slotRepo,
		},
	}
	service := coreservices.NewSlotMaterializationService(roomRepo, scheduleRepo, slotRepo, uow, fixedClock{now: now}, 3, nil)

	err := service.EnsureSlotsForDate(context.Background(), "room-1", now)
	if err != nil {
		t.Fatalf("EnsureSlotsForDate returned error: %v", err)
	}
	if uow.calls != 1 {
		t.Fatalf("unexpected transaction count: got %d want 1", uow.calls)
	}
	if slotRepo.createBatchCalls != 0 {
		t.Fatalf("slots should not be created, got %d calls", slotRepo.createBatchCalls)
	}
}

func TestSlotMaterializationServiceEnsureSlotsForDateGeneratesSlots(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 3, 24, 15, 4, 0, 0, time.UTC)
	targetDate := now.AddDate(0, 0, 1)
	roomRepo := &stubRoomRepository{
		getByIDFn: func(_ context.Context, roomID string) (*entities.Room, error) {
			return &entities.Room{ID: roomID, Name: "Alpha"}, nil
		},
	}
	scheduleRepo := &stubScheduleRepository{
		getByRoomIDFn: func(_ context.Context, roomID string) (*entities.Schedule, error) {
			return entities.NewSchedule(
				"schedule-1",
				roomID,
				[]int{1, 2, 3, 4, 5, 6, 7},
				time.Date(2000, 1, 1, 13, 0, 0, 0, time.UTC),
				time.Date(2000, 1, 1, 14, 0, 0, 0, time.UTC),
				now,
			), nil
		},
	}
	slotRepo := &stubSlotRepository{}
	uow := &stubUnitOfWork{
		registry: &stubRepositoryRegistry{
			rooms:     roomRepo,
			schedules: scheduleRepo,
			slots:     slotRepo,
		},
	}
	service := coreservices.NewSlotMaterializationService(roomRepo, scheduleRepo, slotRepo, uow, fixedClock{now: now}, 3, nil)

	err := service.EnsureSlotsForDate(context.Background(), "room-1", targetDate)
	if err != nil {
		t.Fatalf("EnsureSlotsForDate returned error: %v", err)
	}
	if uow.calls != 1 {
		t.Fatalf("unexpected transaction count: got %d want 1", uow.calls)
	}
	if slotRepo.createBatchCalls != 1 {
		t.Fatalf("unexpected slot CreateBatch count: got %d want 1", slotRepo.createBatchCalls)
	}

	slots := slotRepo.createdBatches[0]
	if len(slots) != 2 {
		t.Fatalf("unexpected slots count: got %d want 2", len(slots))
	}
	expectSlotTime(t, slots[0], "room-1", "schedule-1", time.Date(2026, 3, 25, 13, 0, 0, 0, time.UTC), time.Date(2026, 3, 25, 13, 30, 0, 0, time.UTC), now)
	expectSlotTime(t, slots[1], "room-1", "schedule-1", time.Date(2026, 3, 25, 13, 30, 0, 0, time.UTC), time.Date(2026, 3, 25, 14, 0, 0, 0, time.UTC), now)
}

func TestSlotMaterializationServiceEnsureSlotsForDatePropagatesRoomLookupError(t *testing.T) {
	t.Parallel()

	expectedErr := domainerrors.RoomNotFound("room-404")
	roomRepo := &stubRoomRepository{
		getByIDFn: func(_ context.Context, roomID string) (*entities.Room, error) {
			return nil, expectedErr
		},
	}
	uow := &stubUnitOfWork{
		registry: &stubRepositoryRegistry{
			rooms:     roomRepo,
			schedules: &stubScheduleRepository{},
			slots:     &stubSlotRepository{},
		},
	}
	service := coreservices.NewSlotMaterializationService(roomRepo, nil, nil, uow, fixedClock{now: time.Date(2026, 3, 24, 15, 4, 0, 0, time.UTC)}, 3, nil)

	err := service.EnsureSlotsForDate(context.Background(), "room-404", time.Date(2026, 3, 24, 0, 0, 0, 0, time.UTC))
	if !errors.Is(err, domainerrors.ErrRoomNotFound) {
		t.Fatalf("expected room lookup error, got %v", err)
	}
}

func TestSlotMaterializationServiceEnsureSlotsForDatePropagatesScheduleLookupError(t *testing.T) {
	t.Parallel()

	expectedErr := errors.New("schedule lookup failed")
	now := time.Date(2026, 3, 24, 15, 4, 0, 0, time.UTC)
	roomRepo := &stubRoomRepository{
		getByIDFn: func(_ context.Context, roomID string) (*entities.Room, error) {
			return &entities.Room{ID: roomID, Name: "Alpha"}, nil
		},
	}
	scheduleRepo := &stubScheduleRepository{
		getByRoomIDFn: func(_ context.Context, _ string) (*entities.Schedule, error) {
			return nil, expectedErr
		},
	}
	uow := &stubUnitOfWork{
		registry: &stubRepositoryRegistry{
			rooms:     roomRepo,
			schedules: scheduleRepo,
			slots:     &stubSlotRepository{},
		},
	}
	service := coreservices.NewSlotMaterializationService(roomRepo, scheduleRepo, nil, uow, fixedClock{now: now}, 3, nil)

	err := service.EnsureSlotsForDate(context.Background(), "room-1", now)
	if !errors.Is(err, expectedErr) {
		t.Fatalf("expected schedule lookup error, got %v", err)
	}
}

func TestSlotMaterializationServiceEnsureSlotsForDatePropagatesSlotCreateError(t *testing.T) {
	t.Parallel()

	expectedErr := errors.New("slot create failed")
	now := time.Date(2026, 3, 24, 15, 4, 0, 0, time.UTC)
	roomRepo := &stubRoomRepository{
		getByIDFn: func(_ context.Context, roomID string) (*entities.Room, error) {
			return &entities.Room{ID: roomID, Name: "Alpha"}, nil
		},
	}
	scheduleRepo := &stubScheduleRepository{
		getByRoomIDFn: func(_ context.Context, roomID string) (*entities.Schedule, error) {
			return entities.NewSchedule(
				"schedule-1",
				roomID,
				[]int{1, 2, 3, 4, 5, 6, 7},
				time.Date(2000, 1, 1, 13, 0, 0, 0, time.UTC),
				time.Date(2000, 1, 1, 14, 0, 0, 0, time.UTC),
				now,
			), nil
		},
	}
	slotRepo := &stubSlotRepository{
		createBatchFn: func(_ context.Context, _ []*entities.Slot) error {
			return expectedErr
		},
	}
	uow := &stubUnitOfWork{
		registry: &stubRepositoryRegistry{
			rooms:     roomRepo,
			schedules: scheduleRepo,
			slots:     slotRepo,
		},
	}
	service := coreservices.NewSlotMaterializationService(roomRepo, scheduleRepo, slotRepo, uow, fixedClock{now: now}, 3, nil)

	err := service.EnsureSlotsForDate(context.Background(), "room-1", now.AddDate(0, 0, 1))
	if !errors.Is(err, expectedErr) {
		t.Fatalf("expected slot create error, got %v", err)
	}
}

func expectSlotTime(t *testing.T, slot *entities.Slot, wantRoomID, wantScheduleID string, wantStart, wantEnd, wantCreatedAt time.Time) {
	t.Helper()

	if slot == nil {
		t.Fatal("expected non-nil slot")
	}
	if slot.ID == "" {
		t.Fatal("expected generated slot ID")
	}
	if slot.RoomID != wantRoomID {
		t.Fatalf("unexpected slot room ID: got %q want %q", slot.RoomID, wantRoomID)
	}
	if slot.ScheduleID != wantScheduleID {
		t.Fatalf("unexpected slot schedule ID: got %q want %q", slot.ScheduleID, wantScheduleID)
	}
	if !slot.StartAt.Equal(wantStart) {
		t.Fatalf("unexpected slot start: got %v want %v", slot.StartAt, wantStart)
	}
	if !slot.EndAt.Equal(wantEnd) {
		t.Fatalf("unexpected slot end: got %v want %v", slot.EndAt, wantEnd)
	}
	if !slot.CreatedAt.Equal(wantCreatedAt) {
		t.Fatalf("unexpected slot createdAt: got %v want %v", slot.CreatedAt, wantCreatedAt)
	}
}
