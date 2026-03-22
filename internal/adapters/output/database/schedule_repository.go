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

type ScheduleRepository struct {
	pool   *pgxpool.Pool
	logger *zap.Logger
}

func NewScheduleRepository(pool *pgxpool.Pool, logger *zap.Logger) *ScheduleRepository {
	return &ScheduleRepository{pool: pool, logger: logger}
}

func (r *ScheduleRepository) Create(ctx context.Context, schedule *entities.Schedule) error {
	db := ResolveDB(DBFromContext(ctx), r.pool)
	const query = `
INSERT INTO schedules (id, room_id, days_of_week, start_time, end_time, created_at)
VALUES ($1, $2, $3, $4, $5, $6);
`

	_, err := db.Exec(
		ctx,
		query,
		schedule.ID,
		schedule.RoomID,
		schedule.DaysOfWeek,
		schedule.StartTime.UTC().Format("15:04:05"),
		schedule.EndTime.UTC().Format("15:04:05"),
		schedule.CreatedAt.UTC(),
	)
	if err != nil {
		return MapScheduleCreateError(err, schedule.RoomID)
	}

	return nil
}

func (r *ScheduleRepository) GetByRoomID(ctx context.Context, roomID string) (*entities.Schedule, error) {
	db := ResolveDB(DBFromContext(ctx), r.pool)
	const query = `
SELECT id, room_id, days_of_week, start_time, end_time, created_at
FROM schedules
WHERE room_id = $1;
`

	var (
		schedule       entities.Schedule
		startTimeValue time.Time
		endTimeValue   time.Time
	)

	err := db.QueryRow(ctx, query, roomID).Scan(
		&schedule.ID,
		&schedule.RoomID,
		&schedule.DaysOfWeek,
		&startTimeValue,
		&endTimeValue,
		&schedule.CreatedAt,
	)
	if err != nil {
		if IsNotFound(err) {
			return nil, domainerrors.InvalidRequest("schedule not found")
		}
		return nil, err
	}

	schedule.StartTime = normalizeTimeOfDay(startTimeValue)
	schedule.EndTime = normalizeTimeOfDay(endTimeValue)
	schedule.CreatedAt = schedule.CreatedAt.UTC()
	return &schedule, nil
}

func normalizeTimeOfDay(value time.Time) time.Time {
	return time.Date(2000, 1, 1, value.Hour(), value.Minute(), value.Second(), value.Nanosecond(), time.UTC)
}

var _ coreports.ScheduleRepository = (*ScheduleRepository)(nil)
