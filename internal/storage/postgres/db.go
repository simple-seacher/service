package postgres

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/url"
	"strconv"

	"github.com/avast/retry-go"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/jmoiron/sqlx"
	"github.com/simple-seacher/service/internal/config"
)

func NewConnection(ctx context.Context, cfg *config.DB, log *slog.Logger) (*sqlx.DB, error) {
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("connect to PostgreSQL: %w", err)
	}
	if cfg.Retry.MaxAttempts < 1 {
		return nil, errors.New("DB_RETRY_MAX_ATTEMPTS must be positive")
	}

	sslMode := cfg.SSLMode
	switch sslMode {
	case "enable":
		sslMode = "require"
	case "disable":
	default:
		return nil, errors.New("DB_SSLMode must be enable or disable")
	}

	dsn := url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(cfg.User, cfg.Password),
		Host:     net.JoinHostPort(cfg.Host, strconv.Itoa(cfg.Port)),
		Path:     "/" + cfg.Name,
		RawQuery: url.Values{"sslmode": {sslMode}}.Encode(),
	}
	connConfig, err := pgx.ParseConfig(dsn.String())
	if err != nil {
		return nil, errors.New("invalid PostgreSQL connection settings")
	}

	db := sqlx.NewDb(stdlib.OpenDB(*connConfig), "pgx")
	db.SetMaxOpenConns(cfg.Pool.MaxOpenConns)
	db.SetMaxIdleConns(cfg.Pool.MaxIdleConns)
	db.SetConnMaxLifetime(cfg.Pool.ConnMaxLifetime)

	err = retry.Do(
		func() error {
			if err := ctx.Err(); err != nil {
				return err
			}
			pingCtx, cancel := context.WithTimeout(ctx, cfg.MaxRequestTime)
			defer cancel()

			err := db.PingContext(pingCtx)
			if err != nil && pingCtx.Err() != nil {
				return pingCtx.Err()
			}
			return err
		},
		retry.Attempts(uint(cfg.Retry.MaxAttempts)),
		retry.Delay(cfg.Retry.Delay),
		retry.DelayType(retry.FixedDelay),
		retry.Context(ctx),
		retry.LastErrorOnly(true),
		retry.RetryIf(func(err error) bool {
			return ctx.Err() == nil
		}),
		retry.OnRetry(func(n uint, _ error) {
			log.Warn("PostgreSQL ping failed", "attempt", n+1, "max_attempts", cfg.Retry.MaxAttempts)
		}),
	)
	if err != nil {
		_ = db.Close()

		if err := ctx.Err(); err != nil {
			return nil, fmt.Errorf("connect to PostgreSQL: %w", err)
		}
		if errors.Is(err, context.DeadlineExceeded) {
			return nil, fmt.Errorf("ping PostgreSQL: %w", context.DeadlineExceeded)
		}
		return nil, errors.New("could not connect to PostgreSQL")
	}

	log.Info("PostgreSQL connection established")
	return db, nil
}
