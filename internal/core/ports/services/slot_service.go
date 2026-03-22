package services

import (
	"context"
	"time"

	"test-backend-1-kevlon-pixel/internal/core/domain/entities"
	domaintypes "test-backend-1-kevlon-pixel/internal/core/domain/types"
)

type SlotService interface {
	ListAvailableByRoomAndDate(ctx context.Context, roomID string, date time.Time, actorRole domaintypes.Role) ([]*entities.Slot, error)
}
