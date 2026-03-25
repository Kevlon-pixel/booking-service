package services_test

import (
	"context"
	"time"

	"test-backend-1-kevlon-pixel/internal/core/domain/entities"
	domaintypes "test-backend-1-kevlon-pixel/internal/core/domain/types"
	externalports "test-backend-1-kevlon-pixel/internal/core/ports/external"
	repoports "test-backend-1-kevlon-pixel/internal/core/ports/repositories"
	serviceports "test-backend-1-kevlon-pixel/internal/core/ports/services"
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
	listFn           func(ctx context.Context) ([]*entities.Schedule, error)
	getByRoomIDFn    func(ctx context.Context, roomID string) (*entities.Schedule, error)
	createdSchedule  *entities.Schedule
	createCalls      int
	listCalls        int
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

func (r *stubScheduleRepository) List(ctx context.Context) ([]*entities.Schedule, error) {
	r.listCalls++
	if r.listFn != nil {
		return r.listFn(ctx)
	}

	return nil, nil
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

type stubBookingRepository struct {
	createFn         func(ctx context.Context, booking *entities.Booking) error
	getByIDFn        func(ctx context.Context, bookingID string) (*entities.Booking, error)
	cancelFn         func(ctx context.Context, bookingID string, cancelledAt *time.Time) (*entities.Booking, error)
	listFn           func(ctx context.Context, page, pageSize int) ([]*entities.Booking, int, error)
	listUserFutureFn func(ctx context.Context, userID string, now time.Time) ([]*entities.Booking, error)

	createdBooking  *entities.Booking
	createCalls     int
	getByIDCalls    int
	cancelCalls     int
	listCalls       int
	listUserCalls   int
	lastPage        int
	lastPageSize    int
	lastListUserID  string
	lastListUserNow time.Time
	lastCancelID    string
	lastCancelledAt *time.Time
}

func (r *stubBookingRepository) Create(ctx context.Context, booking *entities.Booking) error {
	r.createCalls++
	r.createdBooking = booking
	if r.createFn != nil {
		return r.createFn(ctx, booking)
	}

	return nil
}

func (r *stubBookingRepository) GetByID(ctx context.Context, bookingID string) (*entities.Booking, error) {
	r.getByIDCalls++
	if r.getByIDFn != nil {
		return r.getByIDFn(ctx, bookingID)
	}

	return nil, nil
}

func (r *stubBookingRepository) Cancel(ctx context.Context, bookingID string, cancelledAt *time.Time) (*entities.Booking, error) {
	r.cancelCalls++
	r.lastCancelID = bookingID
	if cancelledAt != nil {
		value := *cancelledAt
		r.lastCancelledAt = &value
	}
	if r.cancelFn != nil {
		return r.cancelFn(ctx, bookingID, cancelledAt)
	}

	return nil, nil
}

func (r *stubBookingRepository) List(ctx context.Context, page, pageSize int) ([]*entities.Booking, int, error) {
	r.listCalls++
	r.lastPage = page
	r.lastPageSize = pageSize
	if r.listFn != nil {
		return r.listFn(ctx, page, pageSize)
	}

	return nil, 0, nil
}

func (r *stubBookingRepository) ListUserFuture(ctx context.Context, userID string, now time.Time) ([]*entities.Booking, error) {
	r.listUserCalls++
	r.lastListUserID = userID
	r.lastListUserNow = now
	if r.listUserFutureFn != nil {
		return r.listUserFutureFn(ctx, userID, now)
	}

	return nil, nil
}

type stubScheduleService struct {
	createFn func(ctx context.Context, input serviceports.CreateScheduleInput, actorRole domaintypes.Role) (*entities.Schedule, error)
}

func (s *stubScheduleService) Create(ctx context.Context, input serviceports.CreateScheduleInput, actorRole domaintypes.Role) (*entities.Schedule, error) {
	if s.createFn != nil {
		return s.createFn(ctx, input, actorRole)
	}

	return nil, nil
}

type stubSlotMaterializationService struct {
	buildSlotsForHorizonFn func(schedule *entities.Schedule) []*entities.Slot
	ensureFn               func(ctx context.Context, roomID string, date time.Time) error
	ensureCalls            int
	lastRoomID             string
	lastDate               time.Time
}

func (s *stubSlotMaterializationService) BuildSlotsForHorizon(schedule *entities.Schedule) []*entities.Slot {
	if s.buildSlotsForHorizonFn != nil {
		return s.buildSlotsForHorizonFn(schedule)
	}

	return nil
}

func (s *stubSlotMaterializationService) EnsureSlotsForDate(ctx context.Context, roomID string, date time.Time) error {
	s.ensureCalls++
	s.lastRoomID = roomID
	s.lastDate = date
	if s.ensureFn != nil {
		return s.ensureFn(ctx, roomID, date)
	}

	return nil
}

type stubConferenceClient struct {
	createFn func(ctx context.Context, bookingID string) (string, error)
	deleteFn func(ctx context.Context, bookingID string) error

	createCalls       int
	deleteCalls       int
	lastCreateBooking string
	lastDeleteBooking string
}

func (c *stubConferenceClient) CreateConferenceLink(ctx context.Context, bookingID string) (string, error) {
	c.createCalls++
	c.lastCreateBooking = bookingID
	if c.createFn != nil {
		return c.createFn(ctx, bookingID)
	}

	return "", nil
}

func (c *stubConferenceClient) DeleteConferenceLink(ctx context.Context, bookingID string) error {
	c.deleteCalls++
	c.lastDeleteBooking = bookingID
	if c.deleteFn != nil {
		return c.deleteFn(ctx, bookingID)
	}

	return nil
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

var _ serviceports.ScheduleService = (*stubScheduleService)(nil)
var _ serviceports.SlotMaterializationService = (*stubSlotMaterializationService)(nil)
var _ externalports.ConferenceClient = (*stubConferenceClient)(nil)
var _ repoports.BookingRepository = (*stubBookingRepository)(nil)
