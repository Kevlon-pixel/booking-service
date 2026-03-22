package services

import (
	"context"
	"time"

	"test-backend-1-kevlon-pixel/internal/core/domain/entities"
	domaintypes "test-backend-1-kevlon-pixel/internal/core/domain/types"
)

type CreateScheduleInput struct {
	RoomID     string
	DaysOfWeek []int
	StartTime  string
	EndTime    string
}

type ScheduleService interface {
	Create(ctx context.Context, input CreateScheduleInput, actorRole domaintypes.Role) (*entities.Schedule, error)
	EnsureSlotsForDate(ctx context.Context, roomID string, date time.Time) error
}
