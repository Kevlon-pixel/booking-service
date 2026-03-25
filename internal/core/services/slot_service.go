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
	slots            repoports.SlotRepository
	slotMaterializer serviceports.SlotMaterializationService
	clock            domaintypes.Clock
	logger           *zap.Logger
}

func NewSlotService(
	slots repoports.SlotRepository,
	slotMaterializer serviceports.SlotMaterializationService,
	clock domaintypes.Clock,
	logger *zap.Logger,
) *SlotService {
	if clock == nil {
		clock = domaintypes.SystemClock{}
	}
	if logger == nil {
		logger = zap.NewNop()
	}

	return &SlotService{
		slots:            slots,
		slotMaterializer: slotMaterializer,
		clock:            clock,
		logger:           logger,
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

	if err := s.slotMaterializer.EnsureSlotsForDate(ctx, roomID, date); err != nil {
		s.logger.Error("failed to ensure slots for date", zap.Error(err), zap.String("room_id", roomID), zap.Time("date", date))
		return nil, err
	}

	slots, err := s.slots.ListAvailableByRoomAndDate(ctx, roomID, date)
	if err != nil {
		s.logger.Error("failed to list available slots", zap.Error(err), zap.String("room_id", roomID), zap.Time("date", date))
		return nil, err
	}

	return s.excludePastSlots(date, slots), nil
}

func (s *SlotService) excludePastSlots(date time.Time, slots []*entities.Slot) []*entities.Slot {
	if len(slots) == 0 {
		return slots
	}

	now := s.clock.Now().UTC()
	if !normalizeDate(date).Equal(normalizeDate(now)) {
		return slots
	}

	filtered := make([]*entities.Slot, 0, len(slots))
	for _, slot := range slots {
		if slot == nil || !slot.StartAt.Before(now) {
			filtered = append(filtered, slot)
		}
	}

	return filtered
}

var _ serviceports.SlotService = (*SlotService)(nil)
