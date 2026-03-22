package entities

import "time"

type Schedule struct {
	ID         string
	RoomID     string
	DaysOfWeek []int
	StartTime  time.Time
	EndTime    time.Time
	CreatedAt  time.Time
}

func NewSchedule(id, roomID string, daysOfWeek []int, startTime, endTime, createdAt time.Time) *Schedule {
	return &Schedule{
		ID:         id,
		RoomID:     roomID,
		DaysOfWeek: cloneInts(daysOfWeek),
		StartTime:  startTime,
		EndTime:    endTime,
		CreatedAt:  createdAt,
	}
}

func cloneInts(values []int) []int {
	if len(values) == 0 {
		return nil
	}

	cloned := make([]int, len(values))
	copy(cloned, values)
	return cloned
}
