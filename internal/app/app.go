package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/simple-seacher/service/internal/config"
	"github.com/simple-seacher/service/internal/storage/postgres"

	"github.com/jmoiron/sqlx"
)

type App struct {
	log *slog.Logger
	db  *sqlx.DB
}

func NewApp(ctx context.Context, cfg *config.Config, log *slog.Logger) (*App, error) {
	db, err := postgres.NewConnection(ctx, &cfg.DB, log)
	if err != nil {
		return nil, fmt.Errorf("init postgres: %w", err)
	}

	a := &App{
		log: log,
		db:  db,
	}
	return a, nil
}

func (a *App) Run(ctx context.Context) error {
	<-ctx.Done()
	return nil
}

func (a *App) Shutdown(ctx context.Context) error {
	dbErr := a.db.Close()
	return errors.Join(dbErr)
}
