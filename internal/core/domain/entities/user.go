package entities

import (
	"time"

	domaintypes "test-backend-1-kevlon-pixel/internal/core/domain/types"
)

type User struct {
	ID           string
	Email        string
	PasswordHash *string
	Role         domaintypes.Role
	CreatedAt    time.Time
}

func NewUser(id, email string, role domaintypes.Role, createdAt time.Time) *User {
	return &User{
		ID:        id,
		Email:     email,
		Role:      role,
		CreatedAt: createdAt,
	}
}
