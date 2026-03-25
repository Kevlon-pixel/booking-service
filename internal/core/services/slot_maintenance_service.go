package services

import (
	"context"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"test-backend-1-kevlon-pixel/internal/core/domain/entities"
	domaintypes "test-backend-1-kevlon-pixel/internal/core/domain/types"
	repoports "test-backend-1-kevlon-pixel/internal/core/ports/repositories"
)

type SlotMaintenanceService struct {
	schedules   repoports.ScheduleRepository
	slots       repoports.SlotRepository
	clock       domaintypes.Clock
	horizonDays int
	logger      *zap.Logger
}

func NewSlotMaintenanceService(
	schedules repoports.ScheduleRepository,
	slots repoports.SlotRepository,
	clock domaintypes.Clock,
	horizonDays int,
	logger *zap.Logger,
) *SlotMaintenanceService {
	if clock == nil {
		clock = domaintypes.SystemClock{}
	}
	if horizonDays <= 0 {
		horizonDays = 14
	}
	if logger == nil {
		logger = zap.NewNop()
	}

	return &SlotMaintenanceService{
		schedules:   schedules,
		slots:       slots,
		clock:       clock,
		horizonDays: horizonDays,
		logger:      logger,
	}
}

func (s *SlotMaintenanceService) FillHorizonEdge(ctx context.Context) error {
	if s.horizonDays <= 0 {
		return nil
	}

	targetDate := s.todayUTC().AddDate(0, 0, s.horizonDays-1)
	schedules, err := s.schedules.List(ctx)
	if err != nil {
		return err
	}

	totalSlots := 0
	processedSchedules := 0

	for _, schedule := range schedules {
		if schedule == nil {
			continue
		}

		slots := buildSlotsForDate(schedule, targetDate, s.clock.Now())
		if len(slots) == 0 {
			continue
		}

		if err := s.slots.CreateBatch(ctx, slots); err != nil {
			return err
		}

		processedSchedules++
		totalSlots += len(slots)
	}

	s.logger.Debug(
		"slot maintenance completed",
		zap.Time("target_date", targetDate),
		zap.Int("processed_schedules", processedSchedules),
		zap.Int("attempted_slots", totalSlots),
	)

	return nil
}

func (s *SlotMaintenanceService) todayUTC() time.Time {
	now := s.clock.Now().UTC()
	return normalizeDate(now)
}

func buildSlotsForDate(schedule *entities.Schedule, date time.Time, createdAt time.Time) []*entities.Slot {
	if schedule == nil {
		return nil
	}

	date = normalizeDate(date)
	if date.IsZero() || !containsDayOfWeek(schedule.DaysOfWeek, isoWeekday(date)) {
		return nil
	}

	startAt := mergeDateAndTime(date, schedule.StartTime)
	endAt := mergeDateAndTime(date, schedule.EndTime)

	var slots []*entities.Slot
	for current := startAt; current.Before(endAt); current = current.Add(slotDuration) {
		slotEnd := current.Add(slotDuration)
		if slotEnd.After(endAt) {
			break
		}

		slots = append(slots, entities.NewSlot(
			uuid.NewString(),
			schedule.RoomID,
			schedule.ID,
			current,
			slotEnd,
			createdAt,
		))
	}

	return slots
}
