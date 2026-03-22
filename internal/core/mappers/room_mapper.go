package mappers

import (
	"test-backend-1-kevlon-pixel/internal/core/domain/entities"
	"test-backend-1-kevlon-pixel/internal/dto"
)

func RoomToDTO(room *entities.Room) *dto.Room {
	if room == nil {
		return nil
	}

	dtoRoom := &dto.Room{
		ID:          room.ID,
		Name:        room.Name,
		Description: room.Description,
		Capacity:    room.Capacity,
	}

	if !room.CreatedAt.IsZero() {
		createdAt := room.CreatedAt.UTC()
		dtoRoom.CreatedAt = &createdAt
	}

	return dtoRoom
}

func RoomsToDTO(rooms []*entities.Room) []*dto.Room {
	if len(rooms) == 0 {
		return make([]*dto.Room, 0)
	}

	result := make([]*dto.Room, 0, len(rooms))
	for _, room := range rooms {
		result = append(result, RoomToDTO(room))
	}

	return result
}
