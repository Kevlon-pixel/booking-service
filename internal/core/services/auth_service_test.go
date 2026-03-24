package services_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"

	"test-backend-1-kevlon-pixel/internal/core/domain/entities"
	domainerrors "test-backend-1-kevlon-pixel/internal/core/domain/errors"
	domaintypes "test-backend-1-kevlon-pixel/internal/core/domain/types"
	coreservices "test-backend-1-kevlon-pixel/internal/core/services"
)

const (
	testJWTSecret      = "test-secret"
	otherTestJWTSecret = "other-test-secret"
)

type fixedClock struct {
	now time.Time
}

func (c fixedClock) Now() time.Time {
	return c.now
}

type stubUserRepository struct {
	createFn     func(ctx context.Context, user *entities.User) error
	getByIDFn    func(ctx context.Context, userID string) (*entities.User, error)
	getByEmailFn func(ctx context.Context, email string) (*entities.User, error)

	createdUser     *entities.User
	getByEmailInput string
}

func (r *stubUserRepository) Create(ctx context.Context, user *entities.User) error {
	r.createdUser = user
	if r.createFn != nil {
		return r.createFn(ctx, user)
	}

	return nil
}

func (r *stubUserRepository) GetByID(ctx context.Context, userID string) (*entities.User, error) {
	if r.getByIDFn != nil {
		return r.getByIDFn(ctx, userID)
	}

	return nil, nil
}

func (r *stubUserRepository) GetByEmail(ctx context.Context, email string) (*entities.User, error) {
	r.getByEmailInput = email
	if r.getByEmailFn != nil {
		return r.getByEmailFn(ctx, email)
	}

	return nil, nil
}

type domainCodedError interface {
	Code() domainerrors.ErrorCode
	Message() string
}

func TestAuthServiceRegisterSuccess(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 3, 24, 12, 0, 0, 0, time.UTC)
	repo := &stubUserRepository{}
	service := coreservices.NewAuthService(repo, testJWTSecret, fixedClock{now: now}, nil)

	user, err := service.Register(context.Background(), "  USER@Example.COM  ", "  pass123  ", domaintypes.RoleUser)
	if err != nil {
		t.Fatalf("Register returned error: %v", err)
	}

	if user == nil {
		t.Fatal("Register returned nil user")
	}
	if repo.createdUser == nil {
		t.Fatal("repository Create was not called")
	}
	if user.ID == "" {
		t.Fatal("expected generated user ID")
	}
	if user.Email != "user@example.com" {
		t.Fatalf("unexpected normalized email: %q", user.Email)
	}
	if user.Role != domaintypes.RoleUser {
		t.Fatalf("unexpected role: %q", user.Role)
	}
	if !user.CreatedAt.Equal(now) {
		t.Fatalf("unexpected createdAt: got %v want %v", user.CreatedAt, now)
	}
	if user.PasswordHash == nil {
		t.Fatal("expected password hash to be set")
	}
	if *user.PasswordHash == "pass123" {
		t.Fatal("password hash must not equal plaintext password")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(*user.PasswordHash), []byte("pass123")); err != nil {
		t.Fatalf("password hash does not match plaintext: %v", err)
	}
	if repo.createdUser != user {
		t.Fatal("expected same user instance to be passed to repository")
	}
}

func TestAuthServiceRegisterRejectsInvalidRole(t *testing.T) {
	t.Parallel()

	service := coreservices.NewAuthService(&stubUserRepository{}, testJWTSecret, fixedClock{now: time.Now().UTC()}, nil)

	user, err := service.Register(context.Background(), "user@example.com", "pass123", domaintypes.Role("manager"))
	if err == nil {
		t.Fatal("expected error for invalid role")
	}
	if user != nil {
		t.Fatal("expected nil user on invalid role")
	}

	assertDomainErrorCode(t, err, domainerrors.ErrorCodeInvalidRequest)
}

func TestAuthServiceRegisterPropagatesRepositoryError(t *testing.T) {
	t.Parallel()

	expectedErr := domainerrors.InvalidRequest("email is already in use")
	repo := &stubUserRepository{
		createFn: func(_ context.Context, _ *entities.User) error {
			return expectedErr
		},
	}
	service := coreservices.NewAuthService(repo, testJWTSecret, fixedClock{now: time.Now().UTC()}, nil)

	_, err := service.Register(context.Background(), "user@example.com", "pass123", domaintypes.RoleUser)
	if !errors.Is(err, domainerrors.ErrInvalidRequest) {
		t.Fatalf("expected invalid request error, got %v", err)
	}
}

func TestAuthServiceLoginSuccess(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 3, 24, 12, 0, 0, 0, time.UTC)
	passwordHash, err := bcrypt.GenerateFromPassword([]byte("pass123"), bcrypt.DefaultCost)
	if err != nil {
		t.Fatalf("GenerateFromPassword returned error: %v", err)
	}

	repo := &stubUserRepository{
		getByEmailFn: func(_ context.Context, email string) (*entities.User, error) {
			return &entities.User{
				ID:           "user-1",
				Email:        email,
				PasswordHash: ptr(string(passwordHash)),
				Role:         domaintypes.RoleAdmin,
				CreatedAt:    now,
			}, nil
		},
	}
	service := coreservices.NewAuthService(repo, testJWTSecret, fixedClock{now: now}, nil)

	token, err := service.Login(context.Background(), " USER@example.com ", " pass123 ")
	if err != nil {
		t.Fatalf("Login returned error: %v", err)
	}
	if token == "" {
		t.Fatal("expected non-empty token")
	}
	if repo.getByEmailInput != "user@example.com" {
		t.Fatalf("unexpected normalized email passed to repository: %q", repo.getByEmailInput)
	}

	claims, err := service.ParseToken(token)
	if err != nil {
		t.Fatalf("ParseToken returned error for issued token: %v", err)
	}
	if claims.UserID != "user-1" {
		t.Fatalf("unexpected user ID in token: %q", claims.UserID)
	}
	if claims.Role != domaintypes.RoleAdmin {
		t.Fatalf("unexpected role in token: %q", claims.Role)
	}
}

func TestAuthServiceLoginRejectsUnknownUser(t *testing.T) {
	t.Parallel()

	repo := &stubUserRepository{
		getByEmailFn: func(_ context.Context, _ string) (*entities.User, error) {
			return nil, domainerrors.InvalidRequest("user not found")
		},
	}
	service := coreservices.NewAuthService(repo, testJWTSecret, fixedClock{now: time.Now().UTC()}, nil)

	token, err := service.Login(context.Background(), "user@example.com", "pass123")
	if err == nil {
		t.Fatal("expected unauthorized error")
	}
	if token != "" {
		t.Fatalf("expected empty token, got %q", token)
	}

	assertDomainErrorCode(t, err, domainerrors.ErrorCodeUnauthorized)
}

func TestAuthServiceLoginRejectsInvalidPassword(t *testing.T) {
	t.Parallel()

	passwordHash, err := bcrypt.GenerateFromPassword([]byte("correct-password"), bcrypt.DefaultCost)
	if err != nil {
		t.Fatalf("GenerateFromPassword returned error: %v", err)
	}

	repo := &stubUserRepository{
		getByEmailFn: func(_ context.Context, _ string) (*entities.User, error) {
			return &entities.User{
				ID:           "user-1",
				Email:        "user@example.com",
				PasswordHash: ptr(string(passwordHash)),
				Role:         domaintypes.RoleUser,
			}, nil
		},
	}
	service := coreservices.NewAuthService(repo, testJWTSecret, fixedClock{now: time.Now().UTC()}, nil)

	_, err = service.Login(context.Background(), "user@example.com", "wrong-password")
	if err == nil {
		t.Fatal("expected unauthorized error")
	}

	assertDomainErrorCode(t, err, domainerrors.ErrorCodeUnauthorized)
}

func TestAuthServiceDummyLoginUsesFixedUserIDs(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 3, 24, 12, 0, 0, 0, time.UTC)
	service := coreservices.NewAuthService(&stubUserRepository{}, testJWTSecret, fixedClock{now: now}, nil)

	adminToken, err := service.DummyLogin(context.Background(), domaintypes.RoleAdmin)
	if err != nil {
		t.Fatalf("DummyLogin(admin) returned error: %v", err)
	}
	userToken, err := service.DummyLogin(context.Background(), domaintypes.RoleUser)
	if err != nil {
		t.Fatalf("DummyLogin(user) returned error: %v", err)
	}

	adminClaims, err := service.ParseToken(adminToken)
	if err != nil {
		t.Fatalf("ParseToken(admin token) returned error: %v", err)
	}
	userClaims, err := service.ParseToken(userToken)
	if err != nil {
		t.Fatalf("ParseToken(user token) returned error: %v", err)
	}

	if adminClaims.UserID != "00000000-0000-0000-0000-000000000001" {
		t.Fatalf("unexpected admin user ID: %q", adminClaims.UserID)
	}
	if adminClaims.Role != domaintypes.RoleAdmin {
		t.Fatalf("unexpected admin role: %q", adminClaims.Role)
	}
	if userClaims.UserID != "00000000-0000-0000-0000-000000000002" {
		t.Fatalf("unexpected user user ID: %q", userClaims.UserID)
	}
	if userClaims.Role != domaintypes.RoleUser {
		t.Fatalf("unexpected user role: %q", userClaims.Role)
	}
}

func TestAuthServiceDummyLoginRejectsInvalidRole(t *testing.T) {
	t.Parallel()

	service := coreservices.NewAuthService(&stubUserRepository{}, testJWTSecret, fixedClock{now: time.Now().UTC()}, nil)

	token, err := service.DummyLogin(context.Background(), domaintypes.Role("guest"))
	if err == nil {
		t.Fatal("expected invalid request error")
	}
	if token != "" {
		t.Fatalf("expected empty token, got %q", token)
	}

	assertDomainErrorCode(t, err, domainerrors.ErrorCodeInvalidRequest)
}

func TestAuthServiceParseTokenRejectsEmptyToken(t *testing.T) {
	t.Parallel()

	service := coreservices.NewAuthService(&stubUserRepository{}, testJWTSecret, fixedClock{now: time.Now().UTC()}, nil)

	claims, err := service.ParseToken("")
	if err == nil {
		t.Fatal("expected unauthorized error")
	}
	if claims != nil {
		t.Fatal("expected nil claims for empty token")
	}

	assertDomainErrorCode(t, err, domainerrors.ErrorCodeUnauthorized)
}

func TestAuthServiceParseTokenRejectsWrongSecret(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 3, 24, 12, 0, 0, 0, time.UTC)
	issuer := coreservices.NewAuthService(&stubUserRepository{}, otherTestJWTSecret, fixedClock{now: now}, nil)
	parser := coreservices.NewAuthService(&stubUserRepository{}, testJWTSecret, fixedClock{now: now}, nil)

	token, err := issuer.DummyLogin(context.Background(), domaintypes.RoleUser)
	if err != nil {
		t.Fatalf("DummyLogin returned error: %v", err)
	}

	claims, err := parser.ParseToken(token)
	if err == nil {
		t.Fatal("expected invalid token error")
	}
	if claims != nil {
		t.Fatal("expected nil claims for token with wrong secret")
	}

	assertDomainErrorCode(t, err, domainerrors.ErrorCodeUnauthorized)
}

func TestAuthServiceParseTokenRejectsUnexpectedSigningMethod(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 3, 24, 12, 0, 0, 0, time.UTC)
	service := coreservices.NewAuthService(&stubUserRepository{}, testJWTSecret, fixedClock{now: now}, nil)

	token := signedTokenWithMethod(t, jwt.SigningMethodHS384, testJWTSecret, jwt.MapClaims{
		"user_id": "user-1",
		"role":    "user",
		"exp":     now.Add(time.Hour).Unix(),
		"iat":     now.Unix(),
	})

	claims, err := service.ParseToken(token)
	if err == nil {
		t.Fatal("expected invalid token error")
	}
	if claims != nil {
		t.Fatal("expected nil claims for unexpected signing method")
	}

	assertDomainErrorCode(t, err, domainerrors.ErrorCodeUnauthorized)
}

func TestAuthServiceParseTokenRejectsExpiredToken(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 3, 24, 12, 0, 0, 0, time.UTC)
	service := coreservices.NewAuthService(&stubUserRepository{}, testJWTSecret, fixedClock{now: now}, nil)

	token := signedToken(t, testJWTSecret, jwt.MapClaims{
		"user_id": "user-1",
		"role":    "user",
		"exp":     now.Add(-time.Minute).Unix(),
		"iat":     now.Add(-2 * time.Minute).Unix(),
	})

	claims, err := service.ParseToken(token)
	if err == nil {
		t.Fatal("expected expired token error")
	}
	if claims != nil {
		t.Fatal("expected nil claims for expired token")
	}

	assertDomainErrorCode(t, err, domainerrors.ErrorCodeUnauthorized)
}

func TestAuthServiceParseTokenRejectsInvalidRole(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 3, 24, 12, 0, 0, 0, time.UTC)
	service := coreservices.NewAuthService(&stubUserRepository{}, testJWTSecret, fixedClock{now: now}, nil)

	token := signedToken(t, testJWTSecret, jwt.MapClaims{
		"user_id": "user-1",
		"role":    "manager",
		"exp":     now.Add(time.Hour).Unix(),
		"iat":     now.Unix(),
	})

	claims, err := service.ParseToken(token)
	if err == nil {
		t.Fatal("expected invalid role error")
	}
	if claims != nil {
		t.Fatal("expected nil claims for invalid role token")
	}

	assertDomainErrorCode(t, err, domainerrors.ErrorCodeUnauthorized)
}

func TestAuthServiceParseTokenRejectsEmptyUserID(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 3, 24, 12, 0, 0, 0, time.UTC)
	service := coreservices.NewAuthService(&stubUserRepository{}, testJWTSecret, fixedClock{now: now}, nil)

	token := signedToken(t, testJWTSecret, jwt.MapClaims{
		"user_id": "   ",
		"role":    "user",
		"exp":     now.Add(time.Hour).Unix(),
		"iat":     now.Unix(),
	})

	claims, err := service.ParseToken(token)
	if err == nil {
		t.Fatal("expected invalid user_id error")
	}
	if claims != nil {
		t.Fatal("expected nil claims for empty user_id token")
	}

	assertDomainErrorCode(t, err, domainerrors.ErrorCodeUnauthorized)
}

func TestAuthServiceParseTokenRejectsMissingUserID(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 3, 24, 12, 0, 0, 0, time.UTC)
	service := coreservices.NewAuthService(&stubUserRepository{}, testJWTSecret, fixedClock{now: now}, nil)

	token := signedToken(t, testJWTSecret, jwt.MapClaims{
		"role": "user",
		"exp":  now.Add(time.Hour).Unix(),
		"iat":  now.Unix(),
	})

	claims, err := service.ParseToken(token)
	if err == nil {
		t.Fatal("expected invalid user_id error")
	}
	if claims != nil {
		t.Fatal("expected nil claims for token without user_id")
	}

	assertDomainErrorCode(t, err, domainerrors.ErrorCodeUnauthorized)
}

func TestAuthServiceParseTokenRejectsMissingRole(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 3, 24, 12, 0, 0, 0, time.UTC)
	service := coreservices.NewAuthService(&stubUserRepository{}, testJWTSecret, fixedClock{now: now}, nil)

	token := signedToken(t, testJWTSecret, jwt.MapClaims{
		"user_id": "user-1",
		"exp":     now.Add(time.Hour).Unix(),
		"iat":     now.Unix(),
	})

	claims, err := service.ParseToken(token)
	if err == nil {
		t.Fatal("expected invalid role error")
	}
	if claims != nil {
		t.Fatal("expected nil claims for token without role")
	}

	assertDomainErrorCode(t, err, domainerrors.ErrorCodeUnauthorized)
}

func TestAuthServiceParseTokenRejectsNonStringClaims(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 3, 24, 12, 0, 0, 0, time.UTC)
	service := coreservices.NewAuthService(&stubUserRepository{}, testJWTSecret, fixedClock{now: now}, nil)

	tests := []struct {
		name   string
		claims jwt.MapClaims
	}{
		{
			name: "numeric role",
			claims: jwt.MapClaims{
				"user_id": "user-1",
				"role":    123,
				"exp":     now.Add(time.Hour).Unix(),
				"iat":     now.Unix(),
			},
		},
		{
			name: "numeric user_id",
			claims: jwt.MapClaims{
				"user_id": 123,
				"role":    "user",
				"exp":     now.Add(time.Hour).Unix(),
				"iat":     now.Unix(),
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			token := signedToken(t, testJWTSecret, tt.claims)
			claims, err := service.ParseToken(token)
			if err == nil {
				t.Fatal("expected invalid token error")
			}
			if claims != nil {
				t.Fatal("expected nil claims")
			}

			assertDomainErrorCode(t, err, domainerrors.ErrorCodeUnauthorized)
		})
	}
}

func assertDomainErrorCode(t *testing.T, err error, want domainerrors.ErrorCode) {
	t.Helper()

	var codedErr domainCodedError
	if !errors.As(err, &codedErr) {
		t.Fatalf("expected domain coded error, got %T: %v", err, err)
	}
	if codedErr.Code() != want {
		t.Fatalf("unexpected error code: got %s want %s", codedErr.Code(), want)
	}
}

func signedToken(t *testing.T, secret string, claims jwt.MapClaims) string {
	t.Helper()

	return signedTokenWithMethod(t, jwt.SigningMethodHS256, secret, claims)
}

func signedTokenWithMethod(t *testing.T, method jwt.SigningMethod, secret string, claims jwt.MapClaims) string {
	t.Helper()

	token := jwt.NewWithClaims(method, claims)
	signed, err := token.SignedString([]byte(secret))
	if err != nil {
		t.Fatalf("SignedString returned error: %v", err)
	}

	return signed
}

func ptr[T any](value T) *T {
	return &value
}
