package services

import (
	"context"

	domaintypes "test-backend-1-kevlon-pixel/internal/core/domain/types"
)

type AuthClaims struct {
	UserID string
	Role   domaintypes.Role
}

type AuthService interface {
	DummyLogin(ctx context.Context, role domaintypes.Role) (string, error)
	ParseToken(token string) (*AuthClaims, error)
}
