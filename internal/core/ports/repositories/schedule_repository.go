package repositories

import (
	"context"

	"test-backend-1-kevlon-pixel/internal/core/domain/entities"
)

type ScheduleRepository interface {
	Create(ctx context.Context, schedule *entities.Schedule) error
	List(ctx context.Context) ([]*entities.Schedule, error)
	GetByRoomID(ctx context.Context, roomID string) (*entities.Schedule, error)
}
