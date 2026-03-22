package database

import (
	"errors"

	domainerrors "test-backend-1-kevlon-pixel/internal/core/domain/errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type RowScanner interface {
	Scan(dest ...any) error
}

func IsNotFound(err error) bool {
	return errors.Is(err, pgx.ErrNoRows)
}

func IsUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}

func MapScheduleCreateError(err error, roomID string) error {
	if IsUniqueViolation(err) {
		return domainerrors.ScheduleExists(roomID)
	}

	return err
}

func MapBookingCreateError(err error, slotID string) error {
	if IsUniqueViolation(err) {
		return domainerrors.SlotAlreadyBooked(slotID)
	}

	return err
}
