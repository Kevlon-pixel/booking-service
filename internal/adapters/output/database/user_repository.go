package database

import (
	"context"

	"test-backend-1-kevlon-pixel/internal/core/domain/entities"
	domainerrors "test-backend-1-kevlon-pixel/internal/core/domain/errors"
	domaintypes "test-backend-1-kevlon-pixel/internal/core/domain/types"
	coreports "test-backend-1-kevlon-pixel/internal/core/ports/repositories"

	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"
)

type UserRepository struct {
	pool   *pgxpool.Pool
	logger *zap.Logger
}

func NewUserRepository(pool *pgxpool.Pool, logger *zap.Logger) *UserRepository {
	return &UserRepository{pool: pool, logger: logger}
}

func (r *UserRepository) Create(ctx context.Context, user *entities.User) error {
	db := ResolveDB(DBFromContext(ctx), r.pool)
	const query = `
INSERT INTO users (id, email, password_hash, role, created_at)
VALUES ($1, $2, $3, $4, $5);
`

	var passwordHash any
	if user.PasswordHash != nil {
		passwordHash = *user.PasswordHash
	}

	_, err := db.Exec(ctx, query, user.ID, user.Email, passwordHash, user.Role.String(), user.CreatedAt.UTC())
	return err
}

func (r *UserRepository) GetByID(ctx context.Context, userID string) (*entities.User, error) {
	return r.getOne(ctx, `SELECT id, email, password_hash, role, created_at FROM users WHERE id = $1`, userID)
}

func (r *UserRepository) GetByEmail(ctx context.Context, email string) (*entities.User, error) {
	return r.getOne(ctx, `SELECT id, email, password_hash, role, created_at FROM users WHERE email = $1`, email)
}

func (r *UserRepository) getOne(ctx context.Context, query string, arg any) (*entities.User, error) {
	db := ResolveDB(DBFromContext(ctx), r.pool)

	var (
		user         entities.User
		passwordHash *string
		roleValue    string
	)

	err := db.QueryRow(ctx, query, arg).Scan(
		&user.ID,
		&user.Email,
		&passwordHash,
		&roleValue,
		&user.CreatedAt,
	)
	if err != nil {
		if IsNotFound(err) {
			return nil, domainerrors.InvalidRequest("user not found")
		}
		return nil, err
	}

	role, ok := domaintypes.ParseRole(roleValue)
	if !ok {
		return nil, domainerrors.InvalidRequest("invalid user role in storage")
	}

	user.PasswordHash = passwordHash
	user.Role = role
	user.CreatedAt = user.CreatedAt.UTC()
	return &user, nil
}

var _ coreports.UserRepository = (*UserRepository)(nil)
