package services_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"test-backend-1-kevlon-pixel/internal/core/domain/entities"
	coreservices "test-backend-1-kevlon-pixel/internal/core/services"
)

func TestSlotMaintenanceServiceFillHorizonEdgeCreatesSlotsForTargetDate(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 3, 24, 8, 0, 0, 0, time.UTC)
	schedule := entities.NewSchedule(
		"schedule-1",
		"room-1",
		[]int{1, 2, 3, 4, 5, 6, 7},
		time.Date(2000, 1, 1, 9, 0, 0, 0, time.UTC),
		time.Date(2000, 1, 1, 10, 0, 0, 0, time.UTC),
		now,
	)

	scheduleRepo := &stubScheduleRepository{
		listFn: func(context.Context) ([]*entities.Schedule, error) {
			return []*entities.Schedule{schedule}, nil
		},
	}
	slotRepo := &stubSlotRepository{}
	service := coreservices.NewSlotMaintenanceService(scheduleRepo, slotRepo, fixedClock{now: now}, 3, nil)

	if err := service.FillHorizonEdge(context.Background()); err != nil {
		t.Fatalf("FillHorizonEdge returned error: %v", err)
	}

	if scheduleRepo.listCalls != 1 {
		t.Fatalf("unexpected schedule list calls: got %d want 1", scheduleRepo.listCalls)
	}
	if slotRepo.createBatchCalls != 1 {
		t.Fatalf("unexpected create batch calls: got %d want 1", slotRepo.createBatchCalls)
	}
	if len(slotRepo.createdBatches) != 1 {
		t.Fatalf("unexpected batch count: got %d want 1", len(slotRepo.createdBatches))
	}

	slots := slotRepo.createdBatches[0]
	if len(slots) != 2 {
		t.Fatalf("unexpected slots count: got %d want 2", len(slots))
	}

	expectSlotTime(t, slots[0], "room-1", "schedule-1", time.Date(2026, 3, 26, 9, 0, 0, 0, time.UTC), time.Date(2026, 3, 26, 9, 30, 0, 0, time.UTC), now)
	expectSlotTime(t, slots[1], "room-1", "schedule-1", time.Date(2026, 3, 26, 9, 30, 0, 0, time.UTC), time.Date(2026, 3, 26, 10, 0, 0, 0, time.UTC), now)
}

func TestSlotMaintenanceServiceFillHorizonEdgePropagatesErrors(t *testing.T) {
	t.Parallel()

	expectedErr := errors.New("list schedules failed")
	scheduleRepo := &stubScheduleRepository{
		listFn: func(context.Context) ([]*entities.Schedule, error) {
			return nil, expectedErr
		},
	}

	service := coreservices.NewSlotMaintenanceService(scheduleRepo, &stubSlotRepository{}, fixedClock{now: time.Now().UTC()}, 14, nil)

	err := service.FillHorizonEdge(context.Background())
	if !errors.Is(err, expectedErr) {
		t.Fatalf("expected list error, got %v", err)
	}
}
