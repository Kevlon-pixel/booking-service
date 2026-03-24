package services

import (
	"context"
	"fmt"
	"net/mail"
	"strings"
	"time"

	domainerrors "test-backend-1-kevlon-pixel/internal/core/domain/errors"
	domaintypes "test-backend-1-kevlon-pixel/internal/core/domain/types"
	repoports "test-backend-1-kevlon-pixel/internal/core/ports/repositories"
	serviceports "test-backend-1-kevlon-pixel/internal/core/ports/services"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"

	"test-backend-1-kevlon-pixel/internal/core/domain/entities"
)

const (
	adminDummyUserID   = "00000000-0000-0000-0000-000000000001"
	regularDummyUserID = "00000000-0000-0000-0000-000000000002"
	defaultTokenTTL    = 24 * time.Hour
)

type AuthService struct {
	users     repoports.UserRepository
	jwtSecret []byte
	clock     domaintypes.Clock
	logger    *zap.Logger
}

type jwtClaims struct {
	UserID string `json:"user_id"`
	Role   string `json:"role"`
	jwt.RegisteredClaims
}

func NewAuthService(users repoports.UserRepository, secret string, clock domaintypes.Clock, logger *zap.Logger) *AuthService {
	if clock == nil {
		clock = domaintypes.SystemClock{}
	}
	if logger == nil {
		logger = zap.NewNop()
	}

	return &AuthService{
		users:     users,
		jwtSecret: []byte(secret),
		clock:     clock,
		logger:    logger,
	}
}

func (s *AuthService) Register(ctx context.Context, email, password string, role domaintypes.Role) (*entities.User, error) {
	email, password, err := normalizeCredentials(email, password)
	if err != nil {
		return nil, err
	}
	if !role.IsValid() {
		return nil, domainerrors.InvalidRequest("role must be admin or user")
	}

	passwordHash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("hash password: %w", err)
	}

	user := entities.NewUser(uuid.NewString(), email, role, s.clock.Now())
	hashValue := string(passwordHash)
	user.PasswordHash = &hashValue

	if err := s.users.Create(ctx, user); err != nil {
		return nil, err
	}

	return user, nil
}

func (s *AuthService) Login(ctx context.Context, email, password string) (string, error) {
	email, password, err := normalizeCredentials(email, password)
	if err != nil {
		return "", domainerrors.Unauthorized("invalid email or password")
	}

	user, err := s.users.GetByEmail(ctx, email)
	if err != nil {
		return "", domainerrors.Unauthorized("invalid email or password")
	}
	if user == nil || user.PasswordHash == nil {
		return "", domainerrors.Unauthorized("invalid email or password")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(*user.PasswordHash), []byte(password)); err != nil {
		return "", domainerrors.Unauthorized("invalid email or password")
	}

	return s.issueToken(user.ID, user.Role)
}

func (s *AuthService) DummyLogin(_ context.Context, role domaintypes.Role) (string, error) {
	if !role.IsValid() {
		return "", domainerrors.InvalidRequest("role must be admin or user")
	}

	userID := regularDummyUserID
	if role == domaintypes.RoleAdmin {
		userID = adminDummyUserID
	}

	return s.issueToken(userID, role)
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
	now := s.clock.Now().UTC()
	if claims.ExpiresAt != nil && !claims.ExpiresAt.After(now) {
		return nil, domainerrors.Unauthorized("token is expired")
	}

	role, ok := domaintypes.ParseRole(claims.Role)
	if !ok {
		return nil, domainerrors.Unauthorized("invalid role in token")
	}
	userID := strings.TrimSpace(claims.UserID)
	if userID == "" {
		return nil, domainerrors.Unauthorized("invalid user_id in token")
	}

	return &serviceports.AuthClaims{
		UserID: userID,
		Role:   role,
	}, nil
}

func (s *AuthService) issueToken(userID string, role domaintypes.Role) (string, error) {
	now := s.clock.Now().UTC()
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

func normalizeCredentials(email, password string) (string, string, error) {
	email = strings.TrimSpace(strings.ToLower(email))
	password = strings.TrimSpace(password)

	if email == "" || password == "" {
		return "", "", domainerrors.InvalidRequest("email and password are required")
	}
	if _, err := mail.ParseAddress(email); err != nil {
		return "", "", domainerrors.InvalidRequest("email must be valid")
	}

	return email, password, nil
}

var _ serviceports.AuthService = (*AuthService)(nil)
