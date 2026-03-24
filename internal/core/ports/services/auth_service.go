package services

import (
	"context"

	"test-backend-1-kevlon-pixel/internal/core/domain/entities"
	domaintypes "test-backend-1-kevlon-pixel/internal/core/domain/types"
)

type AuthClaims struct {
	UserID string
	Role   domaintypes.Role
}

type AuthService interface {
	Register(ctx context.Context, email, password string, role domaintypes.Role) (*entities.User, error)
	Login(ctx context.Context, email, password string) (string, error)
	DummyLogin(ctx context.Context, role domaintypes.Role) (string, error)
	ParseToken(token string) (*AuthClaims, error)
}
