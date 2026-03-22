package entities

import (
	"time"

	domaintypes "test-backend-1-kevlon-pixel/internal/core/domain/types"
)

type Booking struct {
	ID             string
	SlotID         string
	UserID         string
	Status         domaintypes.BookingStatus
	ConferenceLink *string
	CreatedAt      time.Time
	CancelledAt    *time.Time
}

func NewBooking(id, slotID, userID string, status domaintypes.BookingStatus, createdAt time.Time) *Booking {
	return &Booking{
		ID:        id,
		SlotID:    slotID,
		UserID:    userID,
		Status:    status,
		CreatedAt: createdAt,
	}
}

func (b *Booking) IsActive() bool {
	return b != nil && b.Status == domaintypes.BookingStatusActive
}

func (b *Booking) IsCancelled() bool {
	return b != nil && b.Status == domaintypes.BookingStatusCancelled
}
