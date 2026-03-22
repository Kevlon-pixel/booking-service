package postgres

import (
	"context"
	"fmt"
	"strings"
	"time"

	"test-backend-1-kevlon-pixel/internal/config"

	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"
)

const (
	connectTimeout = 30 * time.Second
	retryInterval  = 2 * time.Second
)

func NewConnection(cfg *config.DatabaseConfig, logger *zap.Logger) (*pgxpool.Pool, error) {
	if cfg == nil {
		return nil, fmt.Errorf("database config is required")
	}

	if logger == nil {
		logger = zap.NewNop()
	}

	dsn := cfg.GetDSN()
	poolConfig, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		logger.Error("Failed to parse DSN", zap.Error(err))
		return nil, err
	}

	poolConfig.MaxConns = 25
	poolConfig.MinConns = 5
	poolConfig.MaxConnLifetime = time.Hour
	poolConfig.MaxConnIdleTime = 30 * time.Minute
	poolConfig.HealthCheckPeriod = time.Minute

	deadline := time.Now().Add(connectTimeout)
	safeDSN := redactDSNPassword(dsn, cfg.Password)

	for attempt := 1; ; attempt++ {
		logger.Debug(
			"Connecting to PostgreSQL",
			zap.Int("attempt", attempt),
			zap.String("host", cfg.Host),
			zap.Int("port", cfg.Port),
			zap.Int32("max_conns", poolConfig.MaxConns),
		)

		pool, err := pgxpool.NewWithConfig(context.Background(), poolConfig)
		if err != nil {
			logger.Warn("Failed to connect to Postgres", zap.Int("attempt", attempt), zap.Error(err))
		} else {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			pingErr := pool.Ping(ctx)
			cancel()

			if pingErr == nil {
				logger.Info(
					"PostgreSQL connection established",
					zap.String("dsn", safeDSN),
					zap.Int32("pool_max_conns", poolConfig.MaxConns),
				)
				return pool, nil
			}

			pool.Close()
			err = pingErr
			logger.Warn("Failed to ping Postgres", zap.Int("attempt", attempt), zap.Error(err))
		}

		if time.Now().After(deadline) {
			return nil, fmt.Errorf("connect to postgres: %w", err)
		}

		logger.Warn("Postgres is not ready yet", zap.Duration("retry_in", retryInterval))

		time.Sleep(retryInterval)
	}
}

func redactDSNPassword(dsn, password string) string {
	if password == "" {
		return dsn
	}

	return strings.Replace(dsn, "password="+password, "password=**hidden**", 1)
}
