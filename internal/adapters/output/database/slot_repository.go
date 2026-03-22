package database

import (
	"context"
	"time"

	"test-backend-1-kevlon-pixel/internal/core/domain/entities"
	domainerrors "test-backend-1-kevlon-pixel/internal/core/domain/errors"
	coreports "test-backend-1-kevlon-pixel/internal/core/ports/repositories"

	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"
)

type SlotRepository struct {
	pool   *pgxpool.Pool
	logger *zap.Logger
}

func NewSlotRepository(pool *pgxpool.Pool, logger *zap.Logger) *SlotRepository {
	return &SlotRepository{pool: pool, logger: logger}
}

func (r *SlotRepository) CreateBatch(ctx context.Context, slots []*entities.Slot) error {
	if len(slots) == 0 {
		return nil
	}

	db := ResolveDB(DBFromContext(ctx), r.pool)
	const query = `
INSERT INTO slots (id, room_id, schedule_id, start_at, end_at, created_at)
VALUES ($1, $2, $3, $4, $5, $6)
ON CONFLICT (room_id, start_at) DO NOTHING;
`

	for _, slot := range slots {
		if slot == nil {
			continue
		}

		if _, err := db.Exec(
			ctx,
			query,
			slot.ID,
			slot.RoomID,
			slot.ScheduleID,
			slot.StartAt.UTC(),
			slot.EndAt.UTC(),
			slot.CreatedAt.UTC(),
		); err != nil {
			return err
		}
	}

	return nil
}

func (r *SlotRepository) GetByID(ctx context.Context, slotID string) (*entities.Slot, error) {
	db := ResolveDB(DBFromContext(ctx), r.pool)
	const query = `
SELECT id, room_id, schedule_id, start_at, end_at, created_at
FROM slots
WHERE id = $1;
`

	slot, err := scanSlot(db.QueryRow(ctx, query, slotID))
	if err != nil {
		if IsNotFound(err) {
			return nil, domainerrors.SlotNotFound(slotID)
		}
		return nil, err
	}

	return slot, nil
}

func (r *SlotRepository) ListAvailableByRoomAndDate(ctx context.Context, roomID string, date time.Time) ([]*entities.Slot, error) {
	db := ResolveDB(DBFromContext(ctx), r.pool)
	dayStart := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, time.UTC)
	dayEnd := dayStart.Add(24 * time.Hour)

	const query = `
SELECT s.id, s.room_id, s.schedule_id, s.start_at, s.end_at, s.created_at
FROM slots s
LEFT JOIN bookings b ON b.slot_id = s.id AND b.status = 'active'
WHERE s.room_id = $1
  AND s.start_at >= $2
  AND s.start_at < $3
  AND b.id IS NULL
ORDER BY s.start_at ASC, s.id ASC;
`

	rows, err := db.Query(ctx, query, roomID, dayStart, dayEnd)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var slots []*entities.Slot
	for rows.Next() {
		slot, scanErr := scanSlot(rows)
		if scanErr != nil {
			return nil, scanErr
		}
		slots = append(slots, slot)
	}

	return slots, rows.Err()
}

func scanSlot(scanner interface{ Scan(dest ...any) error }) (*entities.Slot, error) {
	var slot entities.Slot
	err := scanner.Scan(&slot.ID, &slot.RoomID, &slot.ScheduleID, &slot.StartAt, &slot.EndAt, &slot.CreatedAt)
	if err != nil {
		return nil, err
	}
	slot.StartAt = slot.StartAt.UTC()
	slot.EndAt = slot.EndAt.UTC()
	slot.CreatedAt = slot.CreatedAt.UTC()
	return &slot, nil
}

var _ coreports.SlotRepository = (*SlotRepository)(nil)
