package services

import (
	"context"

	"test-backend-1-kevlon-pixel/internal/core/domain/entities"
	domaintypes "test-backend-1-kevlon-pixel/internal/core/domain/types"
)

type CreateBookingInput struct {
	SlotID               string
	CreateConferenceLink bool
}

type BookingService interface {
	Create(ctx context.Context, input CreateBookingInput, actorUserID string, actorRole domaintypes.Role) (*entities.Booking, error)
	List(ctx context.Context, page, pageSize int, actorRole domaintypes.Role) ([]*entities.Booking, int, int, int, error)
	ListMy(ctx context.Context, actorUserID string, actorRole domaintypes.Role) ([]*entities.Booking, error)
	Cancel(ctx context.Context, bookingID, actorUserID string, actorRole domaintypes.Role) (*entities.Booking, error)
}
