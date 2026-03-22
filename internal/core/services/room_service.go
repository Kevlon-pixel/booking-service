package services

import (
	"context"
	"strings"

	"github.com/google/uuid"
	"go.uber.org/zap"
	"test-backend-1-kevlon-pixel/internal/core/domain/entities"
	domainerrors "test-backend-1-kevlon-pixel/internal/core/domain/errors"
	domaintypes "test-backend-1-kevlon-pixel/internal/core/domain/types"
	repoports "test-backend-1-kevlon-pixel/internal/core/ports/repositories"
	serviceports "test-backend-1-kevlon-pixel/internal/core/ports/services"
)

type RoomService struct {
	rooms  repoports.RoomRepository
	clock  domaintypes.Clock
	logger *zap.Logger
}

func NewRoomService(rooms repoports.RoomRepository, clock domaintypes.Clock, logger *zap.Logger) *RoomService {
	if clock == nil {
		clock = domaintypes.SystemClock{}
	}
	if logger == nil {
		logger = zap.NewNop()
	}

	return &RoomService{
		rooms:  rooms,
		clock:  clock,
		logger: logger,
	}
}

func (s *RoomService) List(ctx context.Context, actorRole domaintypes.Role) ([]*entities.Room, error) {
	if actorRole != domaintypes.RoleAdmin && actorRole != domaintypes.RoleUser {
		return nil, domainerrors.Forbidden("operation is forbidden")
	}

	rooms, err := s.rooms.List(ctx)
	if err != nil {
		if s.logger != nil {
			s.logger.Error("failed to list rooms", zap.Error(err))
		}
		return nil, err
	}

	return rooms, nil
}

func (s *RoomService) Create(ctx context.Context, input serviceports.CreateRoomInput, actorRole domaintypes.Role) (*entities.Room, error) {
	if actorRole != domaintypes.RoleAdmin {
		return nil, domainerrors.Forbidden("only admin can create rooms")
	}

	name := strings.TrimSpace(input.Name)
	if name == "" {
		return nil, domainerrors.InvalidRequest("name is required")
	}

	var description *string
	if input.Description != nil {
		trimmedDescription := strings.TrimSpace(*input.Description)
		description = &trimmedDescription
	}

	var capacity *int
	if input.Capacity != nil {
		if *input.Capacity <= 0 {
			return nil, domainerrors.InvalidRequest("capacity must be greater than 0")
		}
		capacityValue := *input.Capacity
		capacity = &capacityValue
	}

	room := entities.NewRoom(uuid.NewString(), name, s.clock.Now())
	room.Description = description
	room.Capacity = capacity

	if err := s.rooms.Create(ctx, room); err != nil {
		if s.logger != nil {
			s.logger.Error("failed to create room", zap.Error(err))
		}
		return nil, err
	}

	return room, nil
}

var _ serviceports.RoomService = (*RoomService)(nil)
