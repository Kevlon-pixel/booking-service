package services

import (
	"context"
	"fmt"
	"time"

	domainerrors "test-backend-1-kevlon-pixel/internal/core/domain/errors"
	domaintypes "test-backend-1-kevlon-pixel/internal/core/domain/types"
	serviceports "test-backend-1-kevlon-pixel/internal/core/ports/services"

	"github.com/golang-jwt/jwt/v5"
	"go.uber.org/zap"
)

const (
	adminDummyUserID   = "00000000-0000-0000-0000-000000000001"
	regularDummyUserID = "00000000-0000-0000-0000-000000000002"
	defaultTokenTTL    = 24 * time.Hour
)

type AuthService struct {
	jwtSecret []byte
	logger    *zap.Logger
}

type jwtClaims struct {
	UserID string `json:"user_id"`
	Role   string `json:"role"`
	jwt.RegisteredClaims
}

func NewAuthService(secret string, logger *zap.Logger) *AuthService {
	if logger == nil {
		logger = zap.NewNop()
	}

	return &AuthService{
		jwtSecret: []byte(secret),
		logger:    logger,
	}
}

func (s *AuthService) DummyLogin(_ context.Context, role domaintypes.Role) (string, error) {
	if !role.IsValid() {
		return "", domainerrors.InvalidRequest("role must be admin or user")
	}

	userID := regularDummyUserID
	if role == domaintypes.RoleAdmin {
		userID = adminDummyUserID
	}

	now := time.Now().UTC()
	claims := jwtClaims{
		UserID: userID,
		Role:   role.String(),
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(defaultTokenTTL)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signedToken, err := token.SignedString(s.jwtSecret)
	if err != nil {
		return "", fmt.Errorf("sign jwt: %w", err)
	}

	return signedToken, nil
}

func (s *AuthService) ParseToken(token string) (*serviceports.AuthClaims, error) {
	if token == "" {
		return nil, domainerrors.Unauthorized("missing bearer token")
	}

	parsedToken, err := jwt.ParseWithClaims(token, &jwtClaims{}, func(parsedToken *jwt.Token) (any, error) {
		if parsedToken.Method != jwt.SigningMethodHS256 {
			return nil, domainerrors.Unauthorized("unexpected jwt signing method")
		}

		return s.jwtSecret, nil
	})
	if err != nil {
		s.logger.Warn("failed to parse jwt", zap.Error(err))
		return nil, domainerrors.Unauthorized("invalid token")
	}

	claims, ok := parsedToken.Claims.(*jwtClaims)
	if !ok || !parsedToken.Valid {
		return nil, domainerrors.Unauthorized("invalid token claims")
	}

	role, ok := domaintypes.ParseRole(claims.Role)
	if !ok {
		return nil, domainerrors.Unauthorized("invalid role in token")
	}

	return &serviceports.AuthClaims{
		UserID: claims.UserID,
		Role:   role,
	}, nil
}

var _ serviceports.AuthService = (*AuthService)(nil)
