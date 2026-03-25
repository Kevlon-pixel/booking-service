package services

import (
	"time"

	"test-backend-1-kevlon-pixel/internal/core/domain/entities"
	domaintypes "test-backend-1-kevlon-pixel/internal/core/domain/types"
	serviceports "test-backend-1-kevlon-pixel/internal/core/ports/services"
)

type SlotMaterializationService struct {
	clock       domaintypes.Clock
	horizonDays int
}

func NewSlotMaterializationService(
	clock domaintypes.Clock,
	horizonDays int,
) *SlotMaterializationService {
	if clock == nil {
		clock = domaintypes.SystemClock{}
	}
	if horizonDays <= 0 {
		horizonDays = 14
	}

	return &SlotMaterializationService{
		clock:       clock,
		horizonDays: horizonDays,
	}
}

func (s *SlotMaterializationService) BuildSlotsForHorizon(schedule *entities.Schedule) []*entities.Slot {
	return s.buildSlotsForHorizon(schedule, s.todayUTC())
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
	return buildSlotsForDate(schedule, date, s.clock.Now())
}

func (s *SlotMaterializationService) todayUTC() time.Time {
	now := s.clock.Now().UTC()
	return normalizeDate(now)
}

var _ serviceports.SlotMaterializationService = (*SlotMaterializationService)(nil)
