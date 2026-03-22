package services

import (
	"context"

	"test-backend-1-kevlon-pixel/internal/core/domain/entities"
	domaintypes "test-backend-1-kevlon-pixel/internal/core/domain/types"
)

type CreateRoomInput struct {
	Name        string
	Description *string
	Capacity    *int
}

type RoomService interface {
	List(ctx context.Context, actorRole domaintypes.Role) ([]*entities.Room, error)
	Create(ctx context.Context, input CreateRoomInput, actorRole domaintypes.Role) (*entities.Room, error)
}
