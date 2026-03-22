package mappers

import (
	"test-backend-1-kevlon-pixel/internal/core/domain/entities"
	"test-backend-1-kevlon-pixel/internal/dto"
)

func ScheduleToDTO(schedule *entities.Schedule) *dto.Schedule {
	if schedule == nil {
		return nil
	}

	return &dto.Schedule{
		ID:         schedule.ID,
		RoomID:     schedule.RoomID,
		DaysOfWeek: append([]int(nil), schedule.DaysOfWeek...),
		StartTime:  schedule.StartTime.UTC().Format("15:04"),
		EndTime:    schedule.EndTime.UTC().Format("15:04"),
	}
}
