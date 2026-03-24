package unit

import (
	"context"
	"time"

	"test-backend-1-kevlon-pixel/internal/core/domain/entities"
	repoports "test-backend-1-kevlon-pixel/internal/core/ports/repositories"
	"test-backend-1-kevlon-pixel/internal/core/ports/transactions"
)

type stubRoomRepository struct {
	createFn  func(ctx context.Context, room *entities.Room) error
	listFn    func(ctx context.Context) ([]*entities.Room, error)
	getByIDFn func(ctx context.Context, roomID string) (*entities.Room, error)

	createdRoom  *entities.Room
	createCalls  int
	listCalls    int
	getByIDCalls int
}

func (r *stubRoomRepository) Create(ctx context.Context, room *entities.Room) error {
	r.createCalls++
	r.createdRoom = room
	if r.createFn != nil {
		return r.createFn(ctx, room)
	}

	return nil
}

func (r *stubRoomRepository) List(ctx context.Context) ([]*entities.Room, error) {
	r.listCalls++
	if r.listFn != nil {
		return r.listFn(ctx)
	}

	return nil, nil
}

func (r *stubRoomRepository) GetByID(ctx context.Context, roomID string) (*entities.Room, error) {
	r.getByIDCalls++
	if r.getByIDFn != nil {
		return r.getByIDFn(ctx, roomID)
	}

	return nil, nil
}

type stubScheduleRepository struct {
	createFn         func(ctx context.Context, schedule *entities.Schedule) error
	getByRoomIDFn    func(ctx context.Context, roomID string) (*entities.Schedule, error)
	createdSchedule  *entities.Schedule
	createCalls      int
	getByRoomIDCalls int
}

func (r *stubScheduleRepository) Create(ctx context.Context, schedule *entities.Schedule) error {
	r.createCalls++
	r.createdSchedule = schedule
	if r.createFn != nil {
		return r.createFn(ctx, schedule)
	}

	return nil
}

func (r *stubScheduleRepository) GetByRoomID(ctx context.Context, roomID string) (*entities.Schedule, error) {
	r.getByRoomIDCalls++
	if r.getByRoomIDFn != nil {
		return r.getByRoomIDFn(ctx, roomID)
	}

	return nil, nil
}

type stubSlotRepository struct {
	createBatchFn                func(ctx context.Context, slots []*entities.Slot) error
	getByIDFn                    func(ctx context.Context, slotID string) (*entities.Slot, error)
	listAvailableByRoomAndDateFn func(ctx context.Context, roomID string, date time.Time) ([]*entities.Slot, error)

	createBatchCalls int
	createdBatches   [][]*entities.Slot
}

func (r *stubSlotRepository) CreateBatch(ctx context.Context, slots []*entities.Slot) error {
	r.createBatchCalls++
	r.createdBatches = append(r.createdBatches, cloneSlots(slots))
	if r.createBatchFn != nil {
		return r.createBatchFn(ctx, slots)
	}

	return nil
}

func (r *stubSlotRepository) GetByID(ctx context.Context, slotID string) (*entities.Slot, error) {
	if r.getByIDFn != nil {
		return r.getByIDFn(ctx, slotID)
	}

	return nil, nil
}

func (r *stubSlotRepository) ListAvailableByRoomAndDate(ctx context.Context, roomID string, date time.Time) ([]*entities.Slot, error) {
	if r.listAvailableByRoomAndDateFn != nil {
		return r.listAvailableByRoomAndDateFn(ctx, roomID, date)
	}

	return nil, nil
}

type stubRepositoryRegistry struct {
	users     repoports.UserRepository
	rooms     repoports.RoomRepository
	schedules repoports.ScheduleRepository
	slots     repoports.SlotRepository
	bookings  repoports.BookingRepository
}

func (r *stubRepositoryRegistry) Users() repoports.UserRepository {
	return r.users
}

func (r *stubRepositoryRegistry) Rooms() repoports.RoomRepository {
	return r.rooms
}

func (r *stubRepositoryRegistry) Schedules() repoports.ScheduleRepository {
	return r.schedules
}

func (r *stubRepositoryRegistry) Slots() repoports.SlotRepository {
	return r.slots
}

func (r *stubRepositoryRegistry) Bookings() repoports.BookingRepository {
	return r.bookings
}

type stubUnitOfWork struct {
	registry   transactions.RepositoryRegistry
	calls      int
	lastCtx    context.Context
	withinTxFn func(ctx context.Context, fn func(ctx context.Context, repos transactions.RepositoryRegistry) error) error
}

func (u *stubUnitOfWork) WithinTransaction(ctx context.Context, fn func(ctx context.Context, repos transactions.RepositoryRegistry) error) error {
	u.calls++
	u.lastCtx = ctx
	if u.withinTxFn != nil {
		return u.withinTxFn(ctx, fn)
	}

	registry := u.registry
	if registry == nil {
		registry = &stubRepositoryRegistry{}
	}

	return fn(ctx, registry)
}

func cloneSlots(slots []*entities.Slot) []*entities.Slot {
	if len(slots) == 0 {
		return nil
	}

	cloned := make([]*entities.Slot, 0, len(slots))
	for _, slot := range slots {
		if slot == nil {
			cloned = append(cloned, nil)
			continue
		}

		copied := *slot
		cloned = append(cloned, &copied)
	}

	return cloned
}
