package mappers

import (
	"test-backend-1-kevlon-pixel/internal/core/domain/entities"
	"test-backend-1-kevlon-pixel/internal/dto"
)

func SlotToDTO(slot *entities.Slot) *dto.Slot {
	if slot == nil {
		return nil
	}

	return &dto.Slot{
		ID:     slot.ID,
		RoomID: slot.RoomID,
		Start:  slot.StartAt.UTC(),
		End:    slot.EndAt.UTC(),
	}
}

func SlotsToDTO(slots []*entities.Slot) []*dto.Slot {
	if len(slots) == 0 {
		return make([]*dto.Slot, 0)
	}

	result := make([]*dto.Slot, 0, len(slots))
	for _, slot := range slots {
		result = append(result, SlotToDTO(slot))
	}

	return result
}
