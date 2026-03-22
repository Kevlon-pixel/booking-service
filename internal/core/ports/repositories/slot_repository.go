package repositories

import (
	"context"
	"time"

	"test-backend-1-kevlon-pixel/internal/core/domain/entities"
)

type SlotRepository interface {
	CreateBatch(ctx context.Context, slots []*entities.Slot) error
	GetByID(ctx context.Context, slotID string) (*entities.Slot, error)
	ListAvailableByRoomAndDate(ctx context.Context, roomID string, date time.Time) ([]*entities.Slot, error)
}
