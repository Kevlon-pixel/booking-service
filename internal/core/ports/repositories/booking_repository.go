package repositories

import (
	"context"
	"time"

	"test-backend-1-kevlon-pixel/internal/core/domain/entities"
)

type BookingRepository interface {
	Create(ctx context.Context, booking *entities.Booking) error
	GetByID(ctx context.Context, bookingID string) (*entities.Booking, error)
	Cancel(ctx context.Context, bookingID string, cancelledAt *time.Time) (*entities.Booking, error)
	List(ctx context.Context, page, pageSize int) ([]*entities.Booking, int, error)
	ListUserFuture(ctx context.Context, userID string, now time.Time) ([]*entities.Booking, error)
}
