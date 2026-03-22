package database

import (
	coreports "test-backend-1-kevlon-pixel/internal/core/ports/repositories"
	"test-backend-1-kevlon-pixel/internal/core/ports/transactions"

	"go.uber.org/zap"
)

type RepositoryRegistry struct {
	users     coreports.UserRepository
	rooms     coreports.RoomRepository
	schedules coreports.ScheduleRepository
	slots     coreports.SlotRepository
	bookings  coreports.BookingRepository
}

func NewRepositoryRegistry(db DB, logger *zap.Logger) *RepositoryRegistry {
	return &RepositoryRegistry{
		users:     NewUserRepository(db, logger),
		rooms:     NewRoomRepository(db, logger),
		schedules: NewScheduleRepository(db, logger),
		slots:     NewSlotRepository(db, logger),
		bookings:  NewBookingRepository(db, logger),
	}
}

func (r *RepositoryRegistry) Users() coreports.UserRepository {
	return r.users
}

func (r *RepositoryRegistry) Rooms() coreports.RoomRepository {
	return r.rooms
}

func (r *RepositoryRegistry) Schedules() coreports.ScheduleRepository {
	return r.schedules
}

func (r *RepositoryRegistry) Slots() coreports.SlotRepository {
	return r.slots
}

func (r *RepositoryRegistry) Bookings() coreports.BookingRepository {
	return r.bookings
}

var _ transactions.RepositoryRegistry = (*RepositoryRegistry)(nil)
