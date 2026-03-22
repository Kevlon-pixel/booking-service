package entities

import "time"

type Slot struct {
	ID         string
	RoomID     string
	ScheduleID string
	StartAt    time.Time
	EndAt      time.Time
	CreatedAt  time.Time
}

func NewSlot(id, roomID, scheduleID string, startAt, endAt, createdAt time.Time) *Slot {
	return &Slot{
		ID:         id,
		RoomID:     roomID,
		ScheduleID: scheduleID,
		StartAt:    startAt,
		EndAt:      endAt,
		CreatedAt:  createdAt,
	}
}
