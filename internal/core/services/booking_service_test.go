package services_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"test-backend-1-kevlon-pixel/internal/core/domain/entities"
	domainerrors "test-backend-1-kevlon-pixel/internal/core/domain/errors"
	domaintypes "test-backend-1-kevlon-pixel/internal/core/domain/types"
	serviceports "test-backend-1-kevlon-pixel/internal/core/ports/services"
	coreservices "test-backend-1-kevlon-pixel/internal/core/services"
)

func TestBookingServiceCreateAllowsOnlyUser(t *testing.T) {
	t.Parallel()

	service := coreservices.NewBookingService(&stubBookingRepository{}, &stubSlotRepository{}, nil, fixedClock{now: time.Now().UTC()}, nil)

	booking, err := service.Create(context.Background(), serviceports.CreateBookingInput{SlotID: "slot-1"}, "user-1", domaintypes.RoleAdmin)
	if err == nil {
		t.Fatal("expected forbidden error")
	}
	if booking != nil {
		t.Fatal("expected nil booking")
	}

	assertDomainErrorCode(t, err, domainerrors.ErrorCodeForbidden)
}

func TestBookingServiceCreateRejectsEmptySlotID(t *testing.T) {
	t.Parallel()

	slotRepo := &stubSlotRepository{}
	bookingRepo := &stubBookingRepository{}
	service := coreservices.NewBookingService(bookingRepo, slotRepo, nil, fixedClock{now: time.Now().UTC()}, nil)

	booking, err := service.Create(context.Background(), serviceports.CreateBookingInput{SlotID: "   "}, "user-1", domaintypes.RoleUser)
	if err == nil {
		t.Fatal("expected invalid request error")
	}
	if booking != nil {
		t.Fatal("expected nil booking")
	}
	if bookingRepo.createCalls != 0 {
		t.Fatalf("booking should not be persisted, got %d create calls", bookingRepo.createCalls)
	}

	assertDomainErrorCode(t, err, domainerrors.ErrorCodeInvalidRequest)
}

func TestBookingServiceCreateRejectsPastSlot(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 3, 24, 12, 0, 0, 0, time.UTC)
	slotRepo := &stubSlotRepository{
		getByIDFn: func(_ context.Context, slotID string) (*entities.Slot, error) {
			return &entities.Slot{
				ID:      slotID,
				StartAt: now.Add(-time.Minute),
				EndAt:   now.Add(29 * time.Minute),
			}, nil
		},
	}
	bookingRepo := &stubBookingRepository{}
	service := coreservices.NewBookingService(bookingRepo, slotRepo, nil, fixedClock{now: now}, nil)

	booking, err := service.Create(context.Background(), serviceports.CreateBookingInput{SlotID: "slot-1"}, "user-1", domaintypes.RoleUser)
	if err == nil {
		t.Fatal("expected invalid request error")
	}
	if booking != nil {
		t.Fatal("expected nil booking")
	}
	if bookingRepo.createCalls != 0 {
		t.Fatalf("booking should not be persisted, got %d create calls", bookingRepo.createCalls)
	}

	assertDomainErrorCode(t, err, domainerrors.ErrorCodeInvalidRequest)
}

func TestBookingServiceCreatePropagatesSlotNotFound(t *testing.T) {
	t.Parallel()

	slotRepo := &stubSlotRepository{
		getByIDFn: func(_ context.Context, slotID string) (*entities.Slot, error) {
			return nil, domainerrors.SlotNotFound(slotID)
		},
	}
	service := coreservices.NewBookingService(&stubBookingRepository{}, slotRepo, nil, fixedClock{now: time.Now().UTC()}, nil)

	booking, err := service.Create(context.Background(), serviceports.CreateBookingInput{SlotID: "slot-404"}, "user-1", domaintypes.RoleUser)
	if err == nil {
		t.Fatal("expected slot not found error")
	}
	if booking != nil {
		t.Fatal("expected nil booking")
	}

	assertDomainErrorCode(t, err, domainerrors.ErrorCodeSlotNotFound)
}

func TestBookingServiceCreatePropagatesSlotAlreadyBooked(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 3, 24, 12, 0, 0, 0, time.UTC)
	slotRepo := &stubSlotRepository{
		getByIDFn: func(_ context.Context, slotID string) (*entities.Slot, error) {
			return &entities.Slot{
				ID:      slotID,
				StartAt: now.Add(time.Hour),
				EndAt:   now.Add(90 * time.Minute),
			}, nil
		},
	}
	bookingRepo := &stubBookingRepository{
		createFn: func(_ context.Context, _ *entities.Booking) error {
			return domainerrors.SlotAlreadyBooked("slot-1")
		},
	}
	service := coreservices.NewBookingService(bookingRepo, slotRepo, nil, fixedClock{now: now}, nil)

	booking, err := service.Create(context.Background(), serviceports.CreateBookingInput{SlotID: "slot-1"}, "user-1", domaintypes.RoleUser)
	if err == nil {
		t.Fatal("expected slot already booked error")
	}
	if booking != nil {
		t.Fatal("expected nil booking")
	}

	assertDomainErrorCode(t, err, domainerrors.ErrorCodeSlotAlreadyBooked)
}

func TestBookingServiceCreateWithConferenceLink(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 3, 24, 12, 0, 0, 0, time.UTC)
	slotRepo := &stubSlotRepository{
		getByIDFn: func(_ context.Context, slotID string) (*entities.Slot, error) {
			return &entities.Slot{
				ID:      slotID,
				StartAt: now.Add(time.Hour),
				EndAt:   now.Add(90 * time.Minute),
			}, nil
		},
	}
	conferenceClient := &stubConferenceClient{
		createFn: func(_ context.Context, bookingID string) (string, error) {
			return "https://conference.local/bookings/" + bookingID, nil
		},
	}
	bookingRepo := &stubBookingRepository{}
	service := coreservices.NewBookingService(bookingRepo, slotRepo, conferenceClient, fixedClock{now: now}, nil)

	booking, err := service.Create(context.Background(), serviceports.CreateBookingInput{
		SlotID:               "slot-1",
		CreateConferenceLink: true,
	}, "user-1", domaintypes.RoleUser)
	if err != nil {
		t.Fatalf("Create returned error: %v", err)
	}

	if booking == nil {
		t.Fatal("expected created booking")
	}
	if bookingRepo.createCalls != 1 {
		t.Fatalf("unexpected booking Create call count: got %d want 1", bookingRepo.createCalls)
	}
	if conferenceClient.createCalls != 1 {
		t.Fatalf("unexpected conference create call count: got %d want 1", conferenceClient.createCalls)
	}
	if conferenceClient.deleteCalls != 0 {
		t.Fatalf("unexpected conference delete call count: got %d want 0", conferenceClient.deleteCalls)
	}
	if booking.ID == "" {
		t.Fatal("expected generated booking ID")
	}
	if booking.SlotID != "slot-1" || booking.UserID != "user-1" {
		t.Fatalf("unexpected booking identity: %#v", booking)
	}
	if booking.Status != domaintypes.BookingStatusActive {
		t.Fatalf("unexpected booking status: %q", booking.Status)
	}
	if booking.ConferenceLink == nil || *booking.ConferenceLink != "https://conference.local/bookings/"+booking.ID {
		t.Fatalf("unexpected conference link: %#v", booking.ConferenceLink)
	}
	if bookingRepo.createdBooking == nil || bookingRepo.createdBooking.ConferenceLink == nil {
		t.Fatal("expected persisted booking to contain conference link")
	}
}

func TestBookingServiceCreateFailsWithoutConferenceClient(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 3, 24, 12, 0, 0, 0, time.UTC)
	slotRepo := &stubSlotRepository{
		getByIDFn: func(_ context.Context, slotID string) (*entities.Slot, error) {
			return &entities.Slot{
				ID:      slotID,
				StartAt: now.Add(time.Hour),
				EndAt:   now.Add(90 * time.Minute),
			}, nil
		},
	}
	bookingRepo := &stubBookingRepository{}
	service := coreservices.NewBookingService(bookingRepo, slotRepo, nil, fixedClock{now: now}, nil)

	booking, err := service.Create(context.Background(), serviceports.CreateBookingInput{
		SlotID:               "slot-1",
		CreateConferenceLink: true,
	}, "user-1", domaintypes.RoleUser)
	if err == nil {
		t.Fatal("expected conference client error")
	}
	if booking != nil {
		t.Fatal("expected nil booking")
	}
	if bookingRepo.createCalls != 0 {
		t.Fatalf("booking should not be persisted, got %d create calls", bookingRepo.createCalls)
	}
}

func TestBookingServiceCreatePropagatesConferenceCreateError(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 3, 24, 12, 0, 0, 0, time.UTC)
	expectedErr := errors.New("conference create failed")
	slotRepo := &stubSlotRepository{
		getByIDFn: func(_ context.Context, slotID string) (*entities.Slot, error) {
			return &entities.Slot{
				ID:      slotID,
				StartAt: now.Add(time.Hour),
				EndAt:   now.Add(90 * time.Minute),
			}, nil
		},
	}
	conferenceClient := &stubConferenceClient{
		createFn: func(_ context.Context, _ string) (string, error) {
			return "", expectedErr
		},
	}
	bookingRepo := &stubBookingRepository{}
	service := coreservices.NewBookingService(bookingRepo, slotRepo, conferenceClient, fixedClock{now: now}, nil)

	booking, err := service.Create(context.Background(), serviceports.CreateBookingInput{
		SlotID:               "slot-1",
		CreateConferenceLink: true,
	}, "user-1", domaintypes.RoleUser)
	if err == nil {
		t.Fatal("expected conference create error")
	}
	if booking != nil {
		t.Fatal("expected nil booking")
	}
	if !errors.Is(err, expectedErr) {
		t.Fatalf("expected wrapped conference create error, got %v", err)
	}
	if bookingRepo.createCalls != 0 {
		t.Fatalf("booking should not be persisted, got %d create calls", bookingRepo.createCalls)
	}
}

func TestBookingServiceCreateCompensatesConferenceLinkOnPersistenceError(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 3, 24, 12, 0, 0, 0, time.UTC)
	expectedErr := errors.New("insert booking failed")
	slotRepo := &stubSlotRepository{
		getByIDFn: func(_ context.Context, slotID string) (*entities.Slot, error) {
			return &entities.Slot{
				ID:      slotID,
				StartAt: now.Add(time.Hour),
				EndAt:   now.Add(90 * time.Minute),
			}, nil
		},
	}
	conferenceClient := &stubConferenceClient{
		createFn: func(_ context.Context, bookingID string) (string, error) {
			return "https://conference.local/bookings/" + bookingID, nil
		},
	}
	bookingRepo := &stubBookingRepository{
		createFn: func(_ context.Context, _ *entities.Booking) error {
			return expectedErr
		},
	}
	service := coreservices.NewBookingService(bookingRepo, slotRepo, conferenceClient, fixedClock{now: now}, nil)

	booking, err := service.Create(context.Background(), serviceports.CreateBookingInput{
		SlotID:               "slot-1",
		CreateConferenceLink: true,
	}, "user-1", domaintypes.RoleUser)
	if err == nil {
		t.Fatal("expected persistence error")
	}
	if booking != nil {
		t.Fatal("expected nil booking")
	}
	if !errors.Is(err, expectedErr) {
		t.Fatalf("expected wrapped persistence error, got %v", err)
	}
	if conferenceClient.createCalls != 1 {
		t.Fatalf("unexpected conference create call count: got %d want 1", conferenceClient.createCalls)
	}
	if conferenceClient.deleteCalls != 1 {
		t.Fatalf("unexpected conference delete call count: got %d want 1", conferenceClient.deleteCalls)
	}
	if conferenceClient.lastDeleteBooking != conferenceClient.lastCreateBooking {
		t.Fatalf("expected compensation for same booking id, got create=%q delete=%q", conferenceClient.lastCreateBooking, conferenceClient.lastDeleteBooking)
	}
}

func TestBookingServiceListForAdmin(t *testing.T) {
	t.Parallel()

	expectedBookings := []*entities.Booking{
		{ID: "booking-1"},
		{ID: "booking-2"},
	}
	bookingRepo := &stubBookingRepository{
		listFn: func(_ context.Context, page, pageSize int) ([]*entities.Booking, int, error) {
			if page != 1 || pageSize != 20 {
				t.Fatalf("unexpected pagination: page=%d pageSize=%d", page, pageSize)
			}
			return expectedBookings, 42, nil
		},
	}
	service := coreservices.NewBookingService(bookingRepo, &stubSlotRepository{}, nil, fixedClock{now: time.Now().UTC()}, nil)

	bookings, page, pageSize, total, err := service.List(context.Background(), 0, 0, domaintypes.RoleAdmin)
	if err != nil {
		t.Fatalf("List returned error: %v", err)
	}
	if bookingRepo.listCalls != 1 {
		t.Fatalf("unexpected List call count: got %d want 1", bookingRepo.listCalls)
	}
	if len(bookings) != 2 || bookings[0].ID != "booking-1" || bookings[1].ID != "booking-2" {
		t.Fatalf("unexpected bookings returned: %#v", bookings)
	}
	if page != 1 || pageSize != 20 || total != 42 {
		t.Fatalf("unexpected pagination result: page=%d pageSize=%d total=%d", page, pageSize, total)
	}
}

func TestBookingServiceListRejectsNonAdmin(t *testing.T) {
	t.Parallel()

	service := coreservices.NewBookingService(&stubBookingRepository{}, &stubSlotRepository{}, nil, fixedClock{now: time.Now().UTC()}, nil)

	bookings, page, pageSize, total, err := service.List(context.Background(), 1, 20, domaintypes.RoleUser)
	if err == nil {
		t.Fatal("expected forbidden error")
	}
	if bookings != nil || page != 0 || pageSize != 0 || total != 0 {
		t.Fatal("expected zero values on forbidden access")
	}

	assertDomainErrorCode(t, err, domainerrors.ErrorCodeForbidden)
}

func TestBookingServiceListRejectsInvalidPagination(t *testing.T) {
	t.Parallel()

	bookingRepo := &stubBookingRepository{}
	service := coreservices.NewBookingService(bookingRepo, &stubSlotRepository{}, nil, fixedClock{now: time.Now().UTC()}, nil)

	tests := []struct {
		name     string
		page     int
		pageSize int
	}{
		{name: "page below one", page: -1, pageSize: 20},
		{name: "pageSize below one", page: 1, pageSize: -1},
		{name: "pageSize above max", page: 1, pageSize: 101},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			bookings, page, pageSize, total, err := service.List(context.Background(), tt.page, tt.pageSize, domaintypes.RoleAdmin)
			if err == nil {
				t.Fatal("expected invalid request error")
			}
			if bookings != nil || page != 0 || pageSize != 0 || total != 0 {
				t.Fatal("expected zero values on invalid pagination")
			}
			assertDomainErrorCode(t, err, domainerrors.ErrorCodeInvalidRequest)
		})
	}
	if bookingRepo.listCalls != 0 {
		t.Fatalf("repository List should not be called, got %d", bookingRepo.listCalls)
	}
}

func TestBookingServiceListMyForUser(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 3, 24, 12, 0, 0, 0, time.UTC)
	expectedBookings := []*entities.Booking{{ID: "booking-1"}}
	bookingRepo := &stubBookingRepository{
		listUserFutureFn: func(_ context.Context, userID string, gotNow time.Time) ([]*entities.Booking, error) {
			if userID != "user-1" {
				t.Fatalf("unexpected userID: %q", userID)
			}
			if !gotNow.Equal(now) {
				t.Fatalf("unexpected now: got %v want %v", gotNow, now)
			}
			return expectedBookings, nil
		},
	}
	service := coreservices.NewBookingService(bookingRepo, &stubSlotRepository{}, nil, fixedClock{now: now}, nil)

	bookings, err := service.ListMy(context.Background(), "user-1", domaintypes.RoleUser)
	if err != nil {
		t.Fatalf("ListMy returned error: %v", err)
	}
	if bookingRepo.listUserCalls != 1 {
		t.Fatalf("unexpected ListUserFuture call count: got %d want 1", bookingRepo.listUserCalls)
	}
	if len(bookings) != 1 || bookings[0].ID != "booking-1" {
		t.Fatalf("unexpected bookings returned: %#v", bookings)
	}
}

func TestBookingServiceListMyRejectsNonUser(t *testing.T) {
	t.Parallel()

	service := coreservices.NewBookingService(&stubBookingRepository{}, &stubSlotRepository{}, nil, fixedClock{now: time.Now().UTC()}, nil)

	bookings, err := service.ListMy(context.Background(), "user-1", domaintypes.RoleAdmin)
	if err == nil {
		t.Fatal("expected forbidden error")
	}
	if bookings != nil {
		t.Fatal("expected nil bookings")
	}

	assertDomainErrorCode(t, err, domainerrors.ErrorCodeForbidden)
}

func TestBookingServiceListMyPropagatesRepositoryError(t *testing.T) {
	t.Parallel()

	expectedErr := errors.New("list my failed")
	bookingRepo := &stubBookingRepository{
		listUserFutureFn: func(_ context.Context, _ string, _ time.Time) ([]*entities.Booking, error) {
			return nil, expectedErr
		},
	}
	service := coreservices.NewBookingService(bookingRepo, &stubSlotRepository{}, nil, fixedClock{now: time.Now().UTC()}, nil)

	bookings, err := service.ListMy(context.Background(), "user-1", domaintypes.RoleUser)
	if !errors.Is(err, expectedErr) {
		t.Fatalf("expected repository error, got %v", err)
	}
	if bookings != nil {
		t.Fatal("expected nil bookings")
	}
}

func TestBookingServiceCancelRejectsNonUser(t *testing.T) {
	t.Parallel()

	service := coreservices.NewBookingService(&stubBookingRepository{}, &stubSlotRepository{}, nil, fixedClock{now: time.Now().UTC()}, nil)

	booking, err := service.Cancel(context.Background(), "booking-1", "user-1", domaintypes.RoleAdmin)
	if err == nil {
		t.Fatal("expected forbidden error")
	}
	if booking != nil {
		t.Fatal("expected nil booking")
	}

	assertDomainErrorCode(t, err, domainerrors.ErrorCodeForbidden)
}

func TestBookingServiceCancelRejectsEmptyBookingID(t *testing.T) {
	t.Parallel()

	bookingRepo := &stubBookingRepository{}
	service := coreservices.NewBookingService(bookingRepo, &stubSlotRepository{}, nil, fixedClock{now: time.Now().UTC()}, nil)

	booking, err := service.Cancel(context.Background(), "   ", "user-1", domaintypes.RoleUser)
	if err == nil {
		t.Fatal("expected invalid request error")
	}
	if booking != nil {
		t.Fatal("expected nil booking")
	}
	if bookingRepo.getByIDCalls != 0 {
		t.Fatalf("GetByID should not be called, got %d", bookingRepo.getByIDCalls)
	}

	assertDomainErrorCode(t, err, domainerrors.ErrorCodeInvalidRequest)
}

func TestBookingServiceCancelIsIdempotent(t *testing.T) {
	t.Parallel()

	cancelledAt := time.Date(2026, 3, 24, 11, 0, 0, 0, time.UTC)
	link := "https://conference.local/bookings/booking-1"
	bookingRepo := &stubBookingRepository{
		getByIDFn: func(_ context.Context, bookingID string) (*entities.Booking, error) {
			return &entities.Booking{
				ID:             bookingID,
				UserID:         "user-1",
				Status:         domaintypes.BookingStatusCancelled,
				ConferenceLink: &link,
				CancelledAt:    &cancelledAt,
			}, nil
		},
	}
	conferenceClient := &stubConferenceClient{}
	service := coreservices.NewBookingService(bookingRepo, &stubSlotRepository{}, conferenceClient, fixedClock{now: time.Now().UTC()}, nil)

	booking, err := service.Cancel(context.Background(), "booking-1", "user-1", domaintypes.RoleUser)
	if err != nil {
		t.Fatalf("Cancel returned error: %v", err)
	}
	if booking == nil || booking.Status != domaintypes.BookingStatusCancelled {
		t.Fatalf("unexpected booking returned: %#v", booking)
	}
	if bookingRepo.cancelCalls != 0 {
		t.Fatalf("Cancel should not hit repository update, got %d calls", bookingRepo.cancelCalls)
	}
	if conferenceClient.deleteCalls != 1 {
		t.Fatalf("expected conference link cleanup retry, got %d delete calls", conferenceClient.deleteCalls)
	}
}

func TestBookingServiceCancelRejectsOtherUsersBooking(t *testing.T) {
	t.Parallel()

	bookingRepo := &stubBookingRepository{
		getByIDFn: func(_ context.Context, bookingID string) (*entities.Booking, error) {
			return &entities.Booking{
				ID:     bookingID,
				UserID: "user-2",
				Status: domaintypes.BookingStatusActive,
			}, nil
		},
	}
	service := coreservices.NewBookingService(bookingRepo, &stubSlotRepository{}, nil, fixedClock{now: time.Now().UTC()}, nil)

	booking, err := service.Cancel(context.Background(), "booking-1", "user-1", domaintypes.RoleUser)
	if err == nil {
		t.Fatal("expected forbidden error")
	}
	if booking != nil {
		t.Fatal("expected nil booking")
	}
	if bookingRepo.cancelCalls != 0 {
		t.Fatalf("Cancel should not hit repository update, got %d calls", bookingRepo.cancelCalls)
	}

	assertDomainErrorCode(t, err, domainerrors.ErrorCodeForbidden)
}

func TestBookingServiceCancelPropagatesBookingNotFound(t *testing.T) {
	t.Parallel()

	bookingRepo := &stubBookingRepository{
		getByIDFn: func(_ context.Context, bookingID string) (*entities.Booking, error) {
			return nil, domainerrors.BookingNotFound(bookingID)
		},
	}
	service := coreservices.NewBookingService(bookingRepo, &stubSlotRepository{}, nil, fixedClock{now: time.Now().UTC()}, nil)

	booking, err := service.Cancel(context.Background(), "booking-404", "user-1", domaintypes.RoleUser)
	if err == nil {
		t.Fatal("expected booking not found error")
	}
	if booking != nil {
		t.Fatal("expected nil booking")
	}

	assertDomainErrorCode(t, err, domainerrors.ErrorCodeBookingNotFound)
}

func TestBookingServiceCancelUpdatesActiveBooking(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 3, 24, 12, 0, 0, 0, time.UTC)
	link := "https://conference.local/bookings/booking-1"
	bookingRepo := &stubBookingRepository{
		getByIDFn: func(_ context.Context, bookingID string) (*entities.Booking, error) {
			return &entities.Booking{
				ID:             bookingID,
				UserID:         "user-1",
				Status:         domaintypes.BookingStatusActive,
				ConferenceLink: &link,
			}, nil
		},
		cancelFn: func(_ context.Context, bookingID string, cancelledAt *time.Time) (*entities.Booking, error) {
			return &entities.Booking{
				ID:             bookingID,
				UserID:         "user-1",
				Status:         domaintypes.BookingStatusCancelled,
				ConferenceLink: &link,
				CancelledAt:    cancelledAt,
			}, nil
		},
	}
	conferenceClient := &stubConferenceClient{}
	service := coreservices.NewBookingService(bookingRepo, &stubSlotRepository{}, conferenceClient, fixedClock{now: now}, nil)

	booking, err := service.Cancel(context.Background(), "booking-1", "user-1", domaintypes.RoleUser)
	if err != nil {
		t.Fatalf("Cancel returned error: %v", err)
	}
	if bookingRepo.cancelCalls != 1 {
		t.Fatalf("unexpected repository Cancel call count: got %d want 1", bookingRepo.cancelCalls)
	}
	if bookingRepo.lastCancelledAt == nil || !bookingRepo.lastCancelledAt.Equal(now) {
		t.Fatalf("unexpected cancelledAt passed to repository: %#v", bookingRepo.lastCancelledAt)
	}
	if booking == nil || booking.Status != domaintypes.BookingStatusCancelled {
		t.Fatalf("unexpected booking returned: %#v", booking)
	}
	if conferenceClient.deleteCalls != 1 {
		t.Fatalf("expected conference link cleanup, got %d delete calls", conferenceClient.deleteCalls)
	}
	if conferenceClient.lastDeleteBooking != "booking-1" {
		t.Fatalf("unexpected booking id for conference cleanup: %q", conferenceClient.lastDeleteBooking)
	}
}

func TestBookingServiceCancelPropagatesRepositoryError(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 3, 24, 12, 0, 0, 0, time.UTC)
	expectedErr := errors.New("cancel failed")
	bookingRepo := &stubBookingRepository{
		getByIDFn: func(_ context.Context, bookingID string) (*entities.Booking, error) {
			return &entities.Booking{
				ID:     bookingID,
				UserID: "user-1",
				Status: domaintypes.BookingStatusActive,
			}, nil
		},
		cancelFn: func(_ context.Context, _ string, _ *time.Time) (*entities.Booking, error) {
			return nil, expectedErr
		},
	}
	service := coreservices.NewBookingService(bookingRepo, &stubSlotRepository{}, nil, fixedClock{now: now}, nil)

	booking, err := service.Cancel(context.Background(), "booking-1", "user-1", domaintypes.RoleUser)
	if !errors.Is(err, expectedErr) {
		t.Fatalf("expected repository error, got %v", err)
	}
	if booking != nil {
		t.Fatal("expected nil booking")
	}
	if bookingRepo.cancelCalls != 1 {
		t.Fatalf("unexpected repository Cancel call count: got %d want 1", bookingRepo.cancelCalls)
	}
}

func TestBookingServiceCancelIgnoresConferenceCleanupError(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 3, 24, 12, 0, 0, 0, time.UTC)
	link := "https://conference.local/bookings/booking-1"
	expectedErr := errors.New("conference delete failed")
	bookingRepo := &stubBookingRepository{
		getByIDFn: func(_ context.Context, bookingID string) (*entities.Booking, error) {
			return &entities.Booking{
				ID:             bookingID,
				UserID:         "user-1",
				Status:         domaintypes.BookingStatusActive,
				ConferenceLink: &link,
			}, nil
		},
		cancelFn: func(_ context.Context, bookingID string, cancelledAt *time.Time) (*entities.Booking, error) {
			return &entities.Booking{
				ID:             bookingID,
				UserID:         "user-1",
				Status:         domaintypes.BookingStatusCancelled,
				ConferenceLink: &link,
				CancelledAt:    cancelledAt,
			}, nil
		},
	}
	conferenceClient := &stubConferenceClient{
		deleteFn: func(_ context.Context, _ string) error {
			return expectedErr
		},
	}
	service := coreservices.NewBookingService(bookingRepo, &stubSlotRepository{}, conferenceClient, fixedClock{now: now}, nil)

	booking, err := service.Cancel(context.Background(), "booking-1", "user-1", domaintypes.RoleUser)
	if err != nil {
		t.Fatalf("Cancel returned error: %v", err)
	}
	if booking == nil || booking.Status != domaintypes.BookingStatusCancelled {
		t.Fatalf("unexpected booking returned: %#v", booking)
	}
	if conferenceClient.deleteCalls != 1 {
		t.Fatalf("expected conference cleanup attempt, got %d delete calls", conferenceClient.deleteCalls)
	}
}
