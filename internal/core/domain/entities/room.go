package entities

import "time"

type Room struct {
	ID          string
	Name        string
	Description *string
	Capacity    *int
	CreatedAt   time.Time
}

func NewRoom(id, name string, createdAt time.Time) *Room {
	return &Room{
		ID:        id,
		Name:      name,
		CreatedAt: createdAt,
	}
}
