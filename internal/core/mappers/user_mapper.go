package mappers

import (
	"test-backend-1-kevlon-pixel/internal/core/domain/entities"
	"test-backend-1-kevlon-pixel/internal/dto"
)

func UserToDTO(user *entities.User) *dto.User {
	if user == nil {
		return nil
	}

	dtoUser := &dto.User{
		ID:    user.ID,
		Email: user.Email,
		Role:  user.Role.String(),
	}

	if !user.CreatedAt.IsZero() {
		createdAt := user.CreatedAt.UTC()
		dtoUser.CreatedAt = &createdAt
	}

	return dtoUser
}
