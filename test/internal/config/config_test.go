package config_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/simple-seacher/service/internal/config"
)

const (
	configPath   = "../../../configs/config.yaml"
	testPassword = "config-test-password"
)

func TestLoadConfigFromYAML(t *testing.T) {
	resetConfigEnv(t)
	t.Setenv("DB_PASSWORD", testPassword)

	got, err := config.LoadConfig(configPath)
	if err != nil {
		t.Fatalf("load config: %v", err)
	}
	if got.Env != config.LocalEnv {
		t.Errorf("ENV = %q, want %q", got.Env, config.LocalEnv)
	}
	wantServer := config.Server{
		Addr:            "127.0.0.1:8080",
		ReadTimeout:     5 * time.Second,
		WriteTimeout:    10 * time.Second,
		ShutdownTimeout: 15 * time.Second,
	}
	if got.Server != wantServer {
		t.Errorf("server config = %+v, want %+v", got.Server, wantServer)
	}
	if got.DB.Host != "postgres" || got.DB.Port != 5432 || got.DB.Name != "search" || got.DB.User != "search" {
		t.Error("database connection settings differ from configs/config.yaml")
	}
	if got.DB.Password != testPassword {
		t.Error("DB_PASSWORD was not loaded from the environment")
	}
	if got.DB.SSLMode != "disable" || got.DB.MaxRequestTime != 5*time.Second {
		t.Error("database connection options differ from configs/config.yaml")
	}
	wantPool := config.DBPool{MaxOpenConns: 10, MaxIdleConns: 5, ConnMaxLifetime: 30 * time.Minute}
	if got.DB.Pool != wantPool {
		t.Errorf("database pool = %+v, want %+v", got.DB.Pool, wantPool)
	}
	wantRetry := config.DBRetry{MaxAttempts: 10, Delay: 2 * time.Second}
	if got.DB.Retry != wantRetry {
		t.Errorf("database retry settings = %+v, want %+v", got.DB.Retry, wantRetry)
	}
}

func TestLoadConfigEnvironmentOverridesYAML(t *testing.T) {
	resetConfigEnv(t)
	t.Setenv("ENV", "dev")
	t.Setenv("HTTP_ADDR", "[::1]:8081")
	t.Setenv("DB_HOST", "db.example.test")
	t.Setenv("DB_PORT", "5433")
	t.Setenv("DB_NAME", "override_db")
	t.Setenv("DB_USER", "override_user")
	t.Setenv("DB_PASSWORD", testPassword)
	t.Setenv("DB_SSLMode", "enable")

	got, err := config.LoadConfig(configPath)
	if err != nil {
		t.Fatalf("load config: %v", err)
	}
	if got.Env != config.DevEnv || got.Server.Addr != "[::1]:8081" {
		t.Errorf("ENV = %q, HTTP_ADDR = %q", got.Env, got.Server.Addr)
	}
	if got.DB.Host != "db.example.test" || got.DB.Port != 5433 || got.DB.Name != "override_db" ||
		got.DB.User != "override_user" || got.DB.Password != testPassword || got.DB.SSLMode != "enable" {
		t.Error("database settings did not use the environment overrides")
	}
}

func TestLoadConfigRejectsInvalidSettings(t *testing.T) {
	resetConfigEnv(t)
	t.Setenv("DB_PASSWORD", testPassword)

	tests := []struct {
		name  string
		key   string
		value string
		want  string
	}{
		{name: "unknown environment", key: "ENV", value: "invalid", want: "wrong environment"},
		{name: "missing HTTP port", key: "HTTP_ADDR", value: "localhost", want: "HTTP_ADDR"},
		{name: "nonnumeric HTTP port", key: "HTTP_ADDR", value: "localhost:bad", want: "HTTP_ADDR port"},
		{name: "zero HTTP port", key: "HTTP_ADDR", value: "localhost:0", want: "HTTP_ADDR port"},
		{name: "HTTP port too large", key: "HTTP_ADDR", value: "localhost:65536", want: "HTTP_ADDR port"},
		{name: "zero read timeout", key: "SERVER_READ_TIMEOUT", value: "0s", want: "read timeout"},
		{name: "zero write timeout", key: "SERVER_WRITE_TIMEOUT", value: "0s", want: "write timeout"},
		{name: "zero shutdown timeout", key: "SERVER_SHUTDOWN_TIMEOUT", value: "0s", want: "shutdown timeout"},
		{name: "empty database host", key: "DB_HOST", want: "DB host"},
		{name: "nonnumeric database port", key: "DB_PORT", value: "bad", want: "DB_PORT"},
		{name: "zero database port", key: "DB_PORT", value: "0", want: "DB port"},
		{name: "database port too large", key: "DB_PORT", value: "65536", want: "DB port"},
		{name: "empty database name", key: "DB_NAME", want: "DB name"},
		{name: "empty database user", key: "DB_USER", want: "DB user"},
		{name: "zero database request timeout", key: "DB_POOL_MAX_REQUEST_TIME", value: "0s", want: "max_request_time"},
		{name: "unknown SSL mode", key: "DB_SSLMode", value: "invalid", want: "ssl_mode"},
		{name: "zero pool open limit", key: "DB_POOL_MAX_OPEN_CONNS", value: "0", want: "max_open_conns"},
		{name: "zero pool idle limit", key: "DB_POOL_MAX_IDLE_CONNS", value: "0", want: "max_idle_conns"},
		{name: "zero connection lifetime", key: "DB_POOL_CONN_MAX_LIFETIME", value: "0s", want: "conn_max_lifetime"},
		{name: "zero retry attempts", key: "DB_RETRY_MAX_ATTEMPTS", value: "0", want: "max_attempts"},
		{name: "zero retry delay", key: "DB_RETRY_DELAY", value: "0s", want: "DB delay"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv(tt.key, tt.value)
			requireConfigError(t, configPath, tt.want)
		})
	}
}

func TestLoadConfigRequiresPasswordFromEnvironment(t *testing.T) {
	resetConfigEnv(t)
	content, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatalf("read config fixture: %v", err)
	}
	content = append(content, []byte("\n  password: "+testPassword+"\n")...)
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, content, 0600); err != nil {
		t.Fatalf("write config fixture: %v", err)
	}
	requireConfigError(t, path, "DB password")
}

func TestLoadConfigRejectsInvalidFile(t *testing.T) {
	resetConfigEnv(t)
	t.Setenv("DB_PASSWORD", testPassword)

	missingPath := filepath.Join(t.TempDir(), "missing.yaml")
	t.Run("empty path", func(t *testing.T) {
		requireConfigError(t, "", "file is not set")
	})
	t.Run("missing file", func(t *testing.T) {
		requireConfigError(t, missingPath, "does not exist")
	})
	t.Run("malformed YAML", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "invalid.yaml")
		if err := os.WriteFile(path, []byte("server: [\n"), 0600); err != nil {
			t.Fatalf("write config fixture: %v", err)
		}
		requireConfigError(t, path, "yaml:")
	})
}

func requireConfigError(t *testing.T, path, want string) {
	t.Helper()
	_, err := config.LoadConfig(path)
	if err == nil {
		t.Fatalf("expected an error containing %q", want)
	}
	if strings.Contains(err.Error(), testPassword) {
		t.Fatal("config error contains the database password")
	}
	if !strings.Contains(err.Error(), want) {
		t.Errorf("error = %q, want it to contain %q", err, want)
	}
}

func resetConfigEnv(t *testing.T) {
	t.Helper()
	keys := []string{
		"ENV", "HTTP_ADDR", "SERVER_READ_TIMEOUT", "SERVER_WRITE_TIMEOUT", "SERVER_SHUTDOWN_TIMEOUT",
		"DB_HOST", "DB_PORT", "DB_NAME", "DB_USER", "DB_PASSWORD", "DB_POOL_MAX_REQUEST_TIME", "DB_SSLMode",
		"DB_POOL_MAX_OPEN_CONNS", "DB_POOL_MAX_IDLE_CONNS", "DB_POOL_CONN_MAX_LIFETIME",
		"DB_RETRY_MAX_ATTEMPTS", "DB_RETRY_DELAY",
	}
	for _, key := range keys {
		// Setenv registers cleanup for the original value before the temporary unset.
		t.Setenv(key, "")
		if err := os.Unsetenv(key); err != nil {
			t.Fatalf("unset %s: %v", key, err)
		}
	}
}
