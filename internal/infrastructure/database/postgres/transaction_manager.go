package postgres

import (
	"context"

	adapterdb "test-backend-1-kevlon-pixel/internal/adapters/output/database"
	"test-backend-1-kevlon-pixel/internal/core/ports/transactions"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"
)

type UnitOfWork struct {
	pool   *pgxpool.Pool
	logger *zap.Logger
}

func NewUnitOfWork(pool *pgxpool.Pool, logger *zap.Logger) *UnitOfWork {
	if logger == nil {
		logger = zap.NewNop()
	}

	return &UnitOfWork{pool: pool, logger: logger}
}

func (u *UnitOfWork) WithinTransaction(ctx context.Context, fn func(ctx context.Context, repos transactions.RepositoryRegistry) error) error {
	if fn == nil {
		return nil
	}

	tx, err := u.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		u.logger.Error("failed to begin transaction", zap.Error(err))
		return err
	}

	registry := adapterdb.NewRepositoryRegistry(tx, u.logger)
	if err := fn(ctx, registry); err != nil {
		if rbErr := tx.Rollback(ctx); rbErr != nil {
			u.logger.Error("transaction rollback failed", zap.Error(rbErr))
		}
		return err
	}

	if err := tx.Commit(ctx); err != nil {
		u.logger.Error("failed to commit transaction", zap.Error(err))
		return err
	}

	return nil
}

var _ transactions.UnitOfWork = (*UnitOfWork)(nil)
