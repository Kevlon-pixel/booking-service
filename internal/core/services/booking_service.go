package services

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"test-backend-1-kevlon-pixel/internal/core/domain/entities"
	domainerrors "test-backend-1-kevlon-pixel/internal/core/domain/errors"
	domaintypes "test-backend-1-kevlon-pixel/internal/core/domain/types"
	externalports "test-backend-1-kevlon-pixel/internal/core/ports/external"
	repoports "test-backend-1-kevlon-pixel/internal/core/ports/repositories"
	serviceports "test-backend-1-kevlon-pixel/internal/core/ports/services"
)

const (
	defaultBookingsPageSize = 20
	maxBookingsPageSize     = 100
)

type BookingService struct {
	bookings         repoports.BookingRepository
	slots            repoports.SlotRepository
	conferenceClient externalports.ConferenceClient
	clock            domaintypes.Clock
	logger           *zap.Logger
}

func NewBookingService(
	bookings repoports.BookingRepository,
	slots repoports.SlotRepository,
	conferenceClient externalports.ConferenceClient,
	clock domaintypes.Clock,
	logger *zap.Logger,
) *BookingService {
	if clock == nil {
		clock = domaintypes.SystemClock{}
	}
	if logger == nil {
		logger = zap.NewNop()
	}

	return &BookingService{
		bookings:         bookings,
		slots:            slots,
		conferenceClient: conferenceClient,
		clock:            clock,
		logger:           logger,
	}
}

func (s *BookingService) Create(ctx context.Context, input serviceports.CreateBookingInput, actorUserID string, actorRole domaintypes.Role) (*entities.Booking, error) {
	if actorRole != domaintypes.RoleUser {
		return nil, domainerrors.Forbidden("only user can create bookings")
	}

	slotID := strings.TrimSpace(input.SlotID)
	if slotID == "" {
		return nil, domainerrors.InvalidRequest("slotId is required")
	}

	slot, err := s.slots.GetByID(ctx, slotID)
	if err != nil {
		return nil, err
	}

	now := s.clock.Now().UTC()
	if slot.StartAt.Before(now) {
		return nil, domainerrors.InvalidRequest("cannot book a slot in the past")
	}

	booking := entities.NewBooking(uuid.NewString(), slotID, actorUserID, domaintypes.BookingStatusActive, now)
	if input.CreateConferenceLink {
		if s.conferenceClient == nil {
			return nil, fmt.Errorf("conference client is not configured")
		}

		link, err := s.conferenceClient.CreateConferenceLink(ctx, booking.ID)
		if err != nil {
			s.logger.Error("failed to create conference link", zap.Error(err), zap.String("booking_id", booking.ID))
			return nil, fmt.Errorf("create conference link: %w", err)
		}
		booking.ConferenceLink = &link
	}

	if err := s.bookings.Create(ctx, booking); err != nil {
		if input.CreateConferenceLink {
			if deleteErr := s.conferenceClient.DeleteConferenceLink(ctx, booking.ID); deleteErr != nil {
				s.logger.Error(
					"failed to compensate conference link after booking persistence error",
					zap.Error(deleteErr),
					zap.String("booking_id", booking.ID),
				)
			}

			s.logger.Error(
				"failed to persist booking after conference link creation",
				zap.Error(err),
				zap.String("slot_id", slotID),
				zap.String("user_id", actorUserID),
			)
			return nil, fmt.Errorf("persist booking with conference link: %w", err)
		}

		s.logger.Error("failed to create booking", zap.Error(err), zap.String("slot_id", slotID), zap.String("user_id", actorUserID))
		return nil, err
	}

	return booking, nil
}

func (s *BookingService) List(ctx context.Context, page, pageSize int, actorRole domaintypes.Role) ([]*entities.Booking, int, int, int, error) {
	if actorRole != domaintypes.RoleAdmin {
		return nil, 0, 0, 0, domainerrors.Forbidden("only admin can list all bookings")
	}

	page, pageSize, err := normalizePagination(page, pageSize)
	if err != nil {
		return nil, 0, 0, 0, err
	}

	bookings, total, err := s.bookings.List(ctx, page, pageSize)
	if err != nil {
		s.logger.Error("failed to list bookings", zap.Error(err), zap.Int("page", page), zap.Int("page_size", pageSize))
		return nil, 0, 0, 0, err
	}

	return bookings, page, pageSize, total, nil
}

func (s *BookingService) ListMy(ctx context.Context, actorUserID string, actorRole domaintypes.Role) ([]*entities.Booking, error) {
	if actorRole != domaintypes.RoleUser {
		return nil, domainerrors.Forbidden("only user can view personal bookings")
	}

	bookings, err := s.bookings.ListUserFuture(ctx, actorUserID, s.clock.Now())
	if err != nil {
		s.logger.Error("failed to list personal bookings", zap.Error(err), zap.String("user_id", actorUserID))
		return nil, err
	}

	return bookings, nil
}

func (s *BookingService) Cancel(ctx context.Context, bookingID, actorUserID string, actorRole domaintypes.Role) (*entities.Booking, error) {
	if actorRole != domaintypes.RoleUser {
		return nil, domainerrors.Forbidden("only user can cancel bookings")
	}

	bookingID = strings.TrimSpace(bookingID)
	if bookingID == "" {
		return nil, domainerrors.InvalidRequest("bookingId is required")
	}

	booking, err := s.bookings.GetByID(ctx, bookingID)
	if err != nil {
		return nil, err
	}

	if booking.UserID != actorUserID {
		return nil, domainerrors.Forbidden("cannot cancel another user's booking")
	}

	if booking.IsCancelled() {
		s.cleanupConferenceLink(ctx, booking)
		return booking, nil
	}

	cancelledAt := s.clock.Now().UTC()
	updatedBooking, err := s.bookings.Cancel(ctx, bookingID, &cancelledAt)
	if err != nil {
		s.logger.Error("failed to cancel booking", zap.Error(err), zap.String("booking_id", bookingID), zap.String("user_id", actorUserID))
		return nil, err
	}

	s.cleanupConferenceLink(ctx, updatedBooking)

	return updatedBooking, nil
}

func (s *BookingService) cleanupConferenceLink(ctx context.Context, booking *entities.Booking) {
	if booking == nil || booking.ConferenceLink == nil {
		return
	}
	if s.conferenceClient == nil {
		s.logger.Warn("conference client is not configured for cleanup", zap.String("booking_id", booking.ID))
		return
	}

	if err := s.conferenceClient.DeleteConferenceLink(ctx, booking.ID); err != nil {
		s.logger.Error("failed to delete conference link on booking cancellation", zap.Error(err), zap.String("booking_id", booking.ID))
	}
}

func normalizePagination(page, pageSize int) (int, int, error) {
	if page == 0 {
		page = 1
	}
	if pageSize == 0 {
		pageSize = defaultBookingsPageSize
	}
	if page < 1 {
		return 0, 0, domainerrors.InvalidRequest("page must be greater than 0")
	}
	if pageSize < 1 || pageSize > maxBookingsPageSize {
		return 0, 0, domainerrors.InvalidRequest(fmt.Sprintf("pageSize must be between 1 and %d", maxBookingsPageSize))
	}

	return page, pageSize, nil
}

var _ serviceports.BookingService = (*BookingService)(nil)
