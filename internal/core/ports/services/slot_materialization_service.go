package services

import "test-backend-1-kevlon-pixel/internal/core/domain/entities"

type SlotMaterializationService interface {
	BuildSlotsForHorizon(schedule *entities.Schedule) []*entities.Slot
}
