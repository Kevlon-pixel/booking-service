package transactions

import (
	"context"

	repoports "test-backend-1-kevlon-pixel/internal/core/ports/repositories"
)

type RepositoryRegistry interface {
	Users() repoports.UserRepository
	Rooms() repoports.RoomRepository
	Schedules() repoports.ScheduleRepository
	Slots() repoports.SlotRepository
	Bookings() repoports.BookingRepository
}

type UnitOfWork interface {
	WithinTransaction(ctx context.Context, fn func(ctx context.Context, repos RepositoryRegistry) error) error
}
