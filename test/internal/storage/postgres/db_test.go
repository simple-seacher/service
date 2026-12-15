package postgres_test

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/simple-seacher/service/internal/config"
	"github.com/simple-seacher/service/internal/storage/postgres"
)

func TestNewConnectionRejectsInvalidSettings(t *testing.T) {
	const password = "test-password@:/"
	cfg := config.DB{
		Host:           "localhost",
		Port:           65536,
		Name:           "test",
		User:           "test",
		Password:       password,
		SSLMode:        "enable",
		MaxRequestTime: time.Second,
		Retry:          config.DBRetry{MaxAttempts: 1},
	}
	var logs bytes.Buffer
	log := slog.New(slog.NewTextHandler(&logs, nil))

	db, err := postgres.NewConnection(t.Context(), &cfg, log)
	if db != nil {
		_ = db.Close()
		t.Fatal("expected no pool for invalid settings")
	}
	if err == nil || err.Error() != "invalid PostgreSQL connection settings" {
		t.Fatalf("expected a safe connection settings error, got %v", err)
	}
	if strings.Contains(logs.String(), password) {
		t.Fatal("password appeared in startup logs")
	}
}

func TestNewConnectionReturnsCanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	log := slog.New(slog.DiscardHandler)

	db, err := postgres.NewConnection(ctx, &config.DB{}, log)
	if db != nil {
		_ = db.Close()
		t.Fatal("expected no pool for a canceled context")
	}
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}
