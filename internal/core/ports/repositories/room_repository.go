package repositories

import (
	"context"

	"test-backend-1-kevlon-pixel/internal/core/domain/entities"
)

type RoomRepository interface {
	Create(ctx context.Context, room *entities.Room) error
	List(ctx context.Context) ([]*entities.Room, error)
	GetByID(ctx context.Context, roomID string) (*entities.Room, error)
}
