package database

import (
	"context"
	"time"

	"test-backend-1-kevlon-pixel/internal/core/domain/entities"
	domainerrors "test-backend-1-kevlon-pixel/internal/core/domain/errors"
	domaintypes "test-backend-1-kevlon-pixel/internal/core/domain/types"
	coreports "test-backend-1-kevlon-pixel/internal/core/ports/repositories"

	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"
)

type BookingRepository struct {
	pool   *pgxpool.Pool
	logger *zap.Logger
}

func NewBookingRepository(pool *pgxpool.Pool, logger *zap.Logger) *BookingRepository {
	return &BookingRepository{pool: pool, logger: logger}
}

func (r *BookingRepository) Create(ctx context.Context, booking *entities.Booking) error {
	db := ResolveDB(DBFromContext(ctx), r.pool)
	const query = `
INSERT INTO bookings (id, slot_id, user_id, status, conference_link, created_at, cancelled_at)
VALUES ($1, $2, $3, $4, $5, $6, $7);
`

	var (
		conferenceLink any
		cancelledAt    any
	)

	if booking.ConferenceLink != nil {
		conferenceLink = *booking.ConferenceLink
	}
	if booking.CancelledAt != nil {
		cancelledAt = booking.CancelledAt.UTC()
	}

	_, err := db.Exec(
		ctx,
		query,
		booking.ID,
		booking.SlotID,
		booking.UserID,
		booking.Status.String(),
		conferenceLink,
		booking.CreatedAt.UTC(),
		cancelledAt,
	)
	if err != nil {
		return MapBookingCreateError(err, booking.SlotID)
	}

	return nil
}

func (r *BookingRepository) GetByID(ctx context.Context, bookingID string) (*entities.Booking, error) {
	db := ResolveDB(DBFromContext(ctx), r.pool)
	const query = `
SELECT id, slot_id, user_id, status, conference_link, created_at, cancelled_at
FROM bookings
WHERE id = $1;
`

	booking, err := scanBooking(db.QueryRow(ctx, query, bookingID))
	if err != nil {
		if IsNotFound(err) {
			return nil, domainerrors.BookingNotFound(bookingID)
		}
		return nil, err
	}

	return booking, nil
}

func (r *BookingRepository) Cancel(ctx context.Context, bookingID string, cancelledAt *time.Time) (*entities.Booking, error) {
	db := ResolveDB(DBFromContext(ctx), r.pool)
	const query = `
UPDATE bookings
SET status = 'cancelled',
    cancelled_at = COALESCE(cancelled_at, $2)
WHERE id = $1
RETURNING id, slot_id, user_id, status, conference_link, created_at, cancelled_at;
`

	booking, err := scanBooking(db.QueryRow(ctx, query, bookingID, cancelledAt))
	if err != nil {
		if IsNotFound(err) {
			return nil, domainerrors.BookingNotFound(bookingID)
		}
		return nil, err
	}

	return booking, nil
}

func (r *BookingRepository) List(ctx context.Context, page, pageSize int) ([]*entities.Booking, int, error) {
	db := ResolveDB(DBFromContext(ctx), r.pool)

	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 20
	}

	offset := (page - 1) * pageSize

	var total int
	if err := db.QueryRow(ctx, `SELECT COUNT(*) FROM bookings`).Scan(&total); err != nil {
		return nil, 0, err
	}

	const query = `
SELECT id, slot_id, user_id, status, conference_link, created_at, cancelled_at
FROM bookings
ORDER BY created_at DESC, id DESC
LIMIT $1 OFFSET $2;
`

	rows, err := db.Query(ctx, query, pageSize, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var bookings []*entities.Booking
	for rows.Next() {
		booking, scanErr := scanBooking(rows)
		if scanErr != nil {
			return nil, 0, scanErr
		}
		bookings = append(bookings, booking)
	}

	return bookings, total, rows.Err()
}

func (r *BookingRepository) ListUserFuture(ctx context.Context, userID string, now time.Time) ([]*entities.Booking, error) {
	db := ResolveDB(DBFromContext(ctx), r.pool)
	const query = `
SELECT b.id, b.slot_id, b.user_id, b.status, b.conference_link, b.created_at, b.cancelled_at
FROM bookings b
JOIN slots s ON s.id = b.slot_id
WHERE b.user_id = $1
  AND s.start_at >= $2
ORDER BY s.start_at ASC, b.id ASC;
`

	rows, err := db.Query(ctx, query, userID, now.UTC())
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var bookings []*entities.Booking
	for rows.Next() {
		booking, scanErr := scanBooking(rows)
		if scanErr != nil {
			return nil, scanErr
		}
		bookings = append(bookings, booking)
	}

	return bookings, rows.Err()
}

func scanBooking(scanner interface{ Scan(dest ...any) error }) (*entities.Booking, error) {
	var (
		booking     entities.Booking
		statusValue string
	)

	err := scanner.Scan(
		&booking.ID,
		&booking.SlotID,
		&booking.UserID,
		&statusValue,
		&booking.ConferenceLink,
		&booking.CreatedAt,
		&booking.CancelledAt,
	)
	if err != nil {
		return nil, err
	}

	status, ok := domaintypes.ParseBookingStatus(statusValue)
	if !ok {
		return nil, domainerrors.InvalidRequest("invalid booking status in storage")
	}

	booking.Status = status
	booking.CreatedAt = booking.CreatedAt.UTC()
	if booking.CancelledAt != nil {
		cancelledAt := booking.CancelledAt.UTC()
		booking.CancelledAt = &cancelledAt
	}
	return &booking, nil
}

var _ coreports.BookingRepository = (*BookingRepository)(nil)
