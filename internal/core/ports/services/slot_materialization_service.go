package services

import (
	"context"
	"time"

	"test-backend-1-kevlon-pixel/internal/core/domain/entities"
)

type SlotMaterializationService interface {
	BuildSlotsForHorizon(schedule *entities.Schedule) []*entities.Slot
	EnsureSlotsForDate(ctx context.Context, roomID string, date time.Time) error
}
