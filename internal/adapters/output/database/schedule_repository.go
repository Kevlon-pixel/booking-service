package database

import (
	"context"
	"time"

	"test-backend-1-kevlon-pixel/internal/core/domain/entities"
	coreports "test-backend-1-kevlon-pixel/internal/core/ports/repositories"

	"go.uber.org/zap"
)

type ScheduleRepository struct {
	db     DB
	logger *zap.Logger
}

func NewScheduleRepository(db DB, logger *zap.Logger) *ScheduleRepository {
	return &ScheduleRepository{db: db, logger: logger}
}

func (r *ScheduleRepository) Create(ctx context.Context, schedule *entities.Schedule) error {
	const query = `
INSERT INTO schedules (id, room_id, days_of_week, start_time, end_time, created_at)
VALUES ($1, $2, $3, $4, $5, $6);
`

	_, err := r.db.Exec(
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

func (r *ScheduleRepository) List(ctx context.Context) ([]*entities.Schedule, error) {
	const query = `
SELECT id, room_id, days_of_week, start_time, end_time, created_at
FROM schedules
ORDER BY created_at ASC, id ASC;
`

	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var schedules []*entities.Schedule
	for rows.Next() {
		var (
			schedule       entities.Schedule
			startTimeValue time.Time
			endTimeValue   time.Time
		)

		if err := rows.Scan(
			&schedule.ID,
			&schedule.RoomID,
			&schedule.DaysOfWeek,
			&startTimeValue,
			&endTimeValue,
			&schedule.CreatedAt,
		); err != nil {
			return nil, err
		}

		schedule.StartTime = normalizeTimeOfDay(startTimeValue)
		schedule.EndTime = normalizeTimeOfDay(endTimeValue)
		schedule.CreatedAt = schedule.CreatedAt.UTC()
		schedules = append(schedules, &schedule)
	}

	return schedules, rows.Err()
}

func (r *ScheduleRepository) GetByRoomID(ctx context.Context, roomID string) (*entities.Schedule, error) {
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

	err := r.db.QueryRow(ctx, query, roomID).Scan(
		&schedule.ID,
		&schedule.RoomID,
		&schedule.DaysOfWeek,
		&startTimeValue,
		&endTimeValue,
		&schedule.CreatedAt,
	)
	if err != nil {
		if IsNotFound(err) {
			return nil, nil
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
