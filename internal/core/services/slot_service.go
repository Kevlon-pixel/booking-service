package services

import (
	"context"
	"strings"
	"time"

	"go.uber.org/zap"

	"test-backend-1-kevlon-pixel/internal/core/domain/entities"
	domainerrors "test-backend-1-kevlon-pixel/internal/core/domain/errors"
	domaintypes "test-backend-1-kevlon-pixel/internal/core/domain/types"
	repoports "test-backend-1-kevlon-pixel/internal/core/ports/repositories"
	serviceports "test-backend-1-kevlon-pixel/internal/core/ports/services"
)

type SlotService struct {
	slots           repoports.SlotRepository
	scheduleService serviceports.ScheduleService
	logger          *zap.Logger
}

func NewSlotService(slots repoports.SlotRepository, scheduleService serviceports.ScheduleService, logger *zap.Logger) *SlotService {
	if logger == nil {
		logger = zap.NewNop()
	}

	return &SlotService{
		slots:           slots,
		scheduleService: scheduleService,
		logger:          logger,
	}
}

func (s *SlotService) ListAvailableByRoomAndDate(ctx context.Context, roomID string, date time.Time, actorRole domaintypes.Role) ([]*entities.Slot, error) {
	if actorRole != domaintypes.RoleAdmin && actorRole != domaintypes.RoleUser {
		return nil, domainerrors.Forbidden("operation is forbidden")
	}

	roomID = strings.TrimSpace(roomID)
	if roomID == "" {
		return nil, domainerrors.InvalidRequest("roomId is required")
	}

	date = normalizeDate(date)
	if date.IsZero() {
		return nil, domainerrors.InvalidRequest("date is required")
	}

	if err := s.scheduleService.EnsureSlotsForDate(ctx, roomID, date); err != nil {
		s.logger.Error("failed to ensure slots for date", zap.Error(err), zap.String("room_id", roomID), zap.Time("date", date))
		return nil, err
	}

	slots, err := s.slots.ListAvailableByRoomAndDate(ctx, roomID, date)
	if err != nil {
		s.logger.Error("failed to list available slots", zap.Error(err), zap.String("room_id", roomID), zap.Time("date", date))
		return nil, err
	}

	return slots, nil
}

var _ serviceports.SlotService = (*SlotService)(nil)
