package mappers

import (
	"test-backend-1-kevlon-pixel/internal/core/domain/entities"
	"test-backend-1-kevlon-pixel/internal/dto"
)

func BookingToDTO(booking *entities.Booking) *dto.Booking {
	if booking == nil {
		return nil
	}

	dtoBooking := &dto.Booking{
		ID:             booking.ID,
		SlotID:         booking.SlotID,
		UserID:         booking.UserID,
		Status:         booking.Status.String(),
		ConferenceLink: booking.ConferenceLink,
	}

	if !booking.CreatedAt.IsZero() {
		createdAt := booking.CreatedAt.UTC()
		dtoBooking.CreatedAt = &createdAt
	}

	return dtoBooking
}

func BookingsToDTO(bookings []*entities.Booking) []*dto.Booking {
	if len(bookings) == 0 {
		return make([]*dto.Booking, 0)
	}

	result := make([]*dto.Booking, 0, len(bookings))
	for _, booking := range bookings {
		result = append(result, BookingToDTO(booking))
	}

	return result
}
