package services

import (
	"context"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"test-backend-1-kevlon-pixel/internal/core/domain/entities"
	domainerrors "test-backend-1-kevlon-pixel/internal/core/domain/errors"
	domaintypes "test-backend-1-kevlon-pixel/internal/core/domain/types"
	serviceports "test-backend-1-kevlon-pixel/internal/core/ports/services"
	"test-backend-1-kevlon-pixel/internal/core/ports/transactions"
)

const slotDuration = 30 * time.Minute

type ScheduleService struct {
	uow              transactions.UnitOfWork
	slotMaterializer serviceports.SlotMaterializationService
	clock            domaintypes.Clock
	logger           *zap.Logger
}

func NewScheduleService(
	uow transactions.UnitOfWork,
	slotMaterializer serviceports.SlotMaterializationService,
	clock domaintypes.Clock,
	logger *zap.Logger,
) *ScheduleService {
	if clock == nil {
		clock = domaintypes.SystemClock{}
	}
	if logger == nil {
		logger = zap.NewNop()
	}

	return &ScheduleService{
		uow:              uow,
		slotMaterializer: slotMaterializer,
		clock:            clock,
		logger:           logger,
	}
}

func (s *ScheduleService) Create(ctx context.Context, input serviceports.CreateScheduleInput, actorRole domaintypes.Role) (*entities.Schedule, error) {
	if actorRole != domaintypes.RoleAdmin {
		return nil, domainerrors.Forbidden("only admin can create schedules")
	}

	roomID := strings.TrimSpace(input.RoomID)
	if roomID == "" {
		return nil, domainerrors.InvalidRequest("roomId is required")
	}

	daysOfWeek, err := normalizeDaysOfWeek(input.DaysOfWeek)
	if err != nil {
		return nil, err
	}

	startTime, endTime, err := parseScheduleTimeRange(input.StartTime, input.EndTime)
	if err != nil {
		return nil, err
	}

	schedule := entities.NewSchedule(uuid.NewString(), roomID, daysOfWeek, startTime, endTime, s.clock.Now())
	slots := s.slotMaterializer.BuildSlotsForHorizon(schedule)

	err = s.uow.WithinTransaction(ctx, func(txCtx context.Context, repos transactions.RepositoryRegistry) error {
		if _, getErr := repos.Rooms().GetByID(txCtx, roomID); getErr != nil {
			return getErr
		}

		existingSchedule, getErr := repos.Schedules().GetByRoomID(txCtx, roomID)
		if getErr != nil {
			return getErr
		}
		if existingSchedule != nil {
			return domainerrors.ScheduleExists(roomID)
		}

		if createErr := repos.Schedules().Create(txCtx, schedule); createErr != nil {
			return createErr
		}

		if createErr := repos.Slots().CreateBatch(txCtx, slots); createErr != nil {
			return createErr
		}

		return nil
	})
	if err != nil {
		s.logger.Error("failed to create schedule", zap.Error(err), zap.String("room_id", roomID))
		return nil, err
	}

	return schedule, nil
}

func normalizeDaysOfWeek(values []int) ([]int, error) {
	if len(values) == 0 {
		return nil, domainerrors.InvalidRequest("daysOfWeek must not be empty")
	}

	seen := make(map[int]struct{}, len(values))
	normalized := make([]int, 0, len(values))

	for _, value := range values {
		if value < 1 || value > 7 {
			return nil, domainerrors.InvalidRequest("daysOfWeek must contain values from 1 to 7")
		}
		if _, exists := seen[value]; exists {
			return nil, domainerrors.InvalidRequest("daysOfWeek must not contain duplicates")
		}
		seen[value] = struct{}{}
		normalized = append(normalized, value)
	}

	slices.Sort(normalized)
	return normalized, nil
}

func parseScheduleTimeRange(startValue, endValue string) (time.Time, time.Time, error) {
	startTime, err := parseTimeOfDay(startValue)
	if err != nil {
		return time.Time{}, time.Time{}, err
	}

	endTime, err := parseTimeOfDay(endValue)
	if err != nil {
		return time.Time{}, time.Time{}, err
	}

	if !startTime.Before(endTime) {
		return time.Time{}, time.Time{}, domainerrors.InvalidRequest("startTime must be before endTime")
	}

	if endTime.Sub(startTime)%slotDuration != 0 {
		return time.Time{}, time.Time{}, domainerrors.InvalidRequest("time range must be divisible by 30 minutes")
	}

	return startTime, endTime, nil
}

func parseTimeOfDay(value string) (time.Time, error) {
	parsed, err := time.Parse("15:04", strings.TrimSpace(value))
	if err != nil {
		return time.Time{}, domainerrors.InvalidRequest("time must have HH:MM format")
	}

	if parsed.Minute()%30 != 0 {
		return time.Time{}, domainerrors.InvalidRequest("time must be aligned to 30 minutes")
	}

	return time.Date(2000, 1, 1, parsed.Hour(), parsed.Minute(), 0, 0, time.UTC), nil
}

func normalizeDate(value time.Time) time.Time {
	if value.IsZero() {
		return time.Time{}
	}

	value = value.UTC()
	return time.Date(value.Year(), value.Month(), value.Day(), 0, 0, 0, 0, time.UTC)
}

func mergeDateAndTime(date time.Time, timeOfDay time.Time) time.Time {
	date = normalizeDate(date)
	return time.Date(date.Year(), date.Month(), date.Day(), timeOfDay.Hour(), timeOfDay.Minute(), 0, 0, time.UTC)
}

func isoWeekday(value time.Time) int {
	weekday := int(value.Weekday())
	if weekday == 0 {
		return 7
	}

	return weekday
}

func containsDayOfWeek(days []int, target int) bool {
	for _, day := range days {
		if day == target {
			return true
		}
	}

	return false
}

var _ serviceports.ScheduleService = (*ScheduleService)(nil)
