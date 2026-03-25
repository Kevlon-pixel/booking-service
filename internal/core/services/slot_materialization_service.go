package services

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"test-backend-1-kevlon-pixel/internal/core/domain/entities"
	domainerrors "test-backend-1-kevlon-pixel/internal/core/domain/errors"
	domaintypes "test-backend-1-kevlon-pixel/internal/core/domain/types"
	repoports "test-backend-1-kevlon-pixel/internal/core/ports/repositories"
	serviceports "test-backend-1-kevlon-pixel/internal/core/ports/services"
	"test-backend-1-kevlon-pixel/internal/core/ports/transactions"
)

type SlotMaterializationService struct {
	rooms       repoports.RoomRepository
	schedules   repoports.ScheduleRepository
	slots       repoports.SlotRepository
	uow         transactions.UnitOfWork
	clock       domaintypes.Clock
	horizonDays int
	logger      *zap.Logger
}

func NewSlotMaterializationService(
	rooms repoports.RoomRepository,
	schedules repoports.ScheduleRepository,
	slots repoports.SlotRepository,
	uow transactions.UnitOfWork,
	clock domaintypes.Clock,
	horizonDays int,
	logger *zap.Logger,
) *SlotMaterializationService {
	if clock == nil {
		clock = domaintypes.SystemClock{}
	}
	if horizonDays <= 0 {
		horizonDays = 14
	}
	if logger == nil {
		logger = zap.NewNop()
	}

	return &SlotMaterializationService{
		rooms:       rooms,
		schedules:   schedules,
		slots:       slots,
		uow:         uow,
		clock:       clock,
		horizonDays: horizonDays,
		logger:      logger,
	}
}

func (s *SlotMaterializationService) BuildSlotsForHorizon(schedule *entities.Schedule) []*entities.Slot {
	return s.buildSlotsForHorizon(schedule, s.todayUTC())
}

func (s *SlotMaterializationService) EnsureSlotsForDate(ctx context.Context, roomID string, date time.Time) error {
	roomID = strings.TrimSpace(roomID)
	if roomID == "" {
		return domainerrors.InvalidRequest("roomId is required")
	}

	targetDate := normalizeDate(date)
	if targetDate.IsZero() {
		return domainerrors.InvalidRequest("date is required")
	}

	if _, err := s.rooms.GetByID(ctx, roomID); err != nil {
		return err
	}

	today := s.todayUTC()
	horizonEnd := today.AddDate(0, 0, s.horizonDays)
	if targetDate.Before(today) || !targetDate.Before(horizonEnd) {
		return nil
	}

	return s.uow.WithinTransaction(ctx, func(txCtx context.Context, repos transactions.RepositoryRegistry) error {
		schedule, err := repos.Schedules().GetByRoomID(txCtx, roomID)
		if err != nil {
			return err
		}
		if schedule == nil {
			return nil
		}

		slots := s.buildSlotsForDate(schedule, targetDate)
		return repos.Slots().CreateBatch(txCtx, slots)
	})
}

func (s *SlotMaterializationService) buildSlotsForHorizon(schedule *entities.Schedule, startDate time.Time) []*entities.Slot {
	if schedule == nil || s.horizonDays <= 0 {
		return nil
	}

	var slots []*entities.Slot
	for day := 0; day < s.horizonDays; day++ {
		date := startDate.AddDate(0, 0, day)
		slots = append(slots, s.buildSlotsForDate(schedule, date)...)
	}

	return slots
}

func (s *SlotMaterializationService) buildSlotsForDate(schedule *entities.Schedule, date time.Time) []*entities.Slot {
	if schedule == nil {
		return nil
	}

	date = normalizeDate(date)
	if date.IsZero() || !containsDayOfWeek(schedule.DaysOfWeek, isoWeekday(date)) {
		return nil
	}

	startAt := mergeDateAndTime(date, schedule.StartTime)
	endAt := mergeDateAndTime(date, schedule.EndTime)
	createdAt := s.clock.Now()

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

func (s *SlotMaterializationService) todayUTC() time.Time {
	now := s.clock.Now().UTC()
	return normalizeDate(now)
}

var _ serviceports.SlotMaterializationService = (*SlotMaterializationService)(nil)
