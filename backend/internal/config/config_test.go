package config

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestConfigDSNFromFields(t *testing.T) {
	cfg := Config{
		AppPort:           "8080",
		DBHost:            "localhost",
		DBPort:            "5432",
		DBUser:            "postgres",
		DBPassword:        "p@ss:word/123",
		DBName:            "order_management",
		DBSSLMode:         "disable",
		DBMaxOpenConns:    25,
		DBMaxIdleConns:    10,
		DBConnMaxLifetime: 30 * time.Minute,
		RateLimitMax:      100,
		RateLimitWindow:   time.Minute,
	}

	if err := cfg.Validate(); err != nil {
		t.Fatalf("expected valid config, got error: %v", err)
	}

	want := "postgres://postgres:p%40ss%3Aword%2F123@localhost:5432/order_management?sslmode=disable"
	if got := cfg.DSN(); got != want {
		t.Fatalf("DSN() = %q, want %q", got, want)
	}
}

func TestConfigDSNUsesDatabaseURLOverride(t *testing.T) {
	const directURL = "postgres://custom:secret@db.internal:5432/app?sslmode=require"
	cfg := Config{
		AppPort:         "8080",
		DatabaseURL:     directURL,
		DBMaxOpenConns:  10,
		RateLimitMax:    100,
		RateLimitWindow: time.Minute,
	}

	if err := cfg.Validate(); err != nil {
		t.Fatalf("expected valid config with DATABASE_URL, got error: %v", err)
	}

	if got := cfg.DSN(); got != directURL {
		t.Fatalf("DSN() = %q, want %q", got, directURL)
	}
}

func TestLoadFromEnv(t *testing.T) {
	t.Setenv("APP_PORT", "9090")
	t.Setenv("DB_HOST", "127.0.0.1")
	t.Setenv("DB_PORT", "5433")
	t.Setenv("DB_USER", "tester")
	t.Setenv("DB_PASSWORD", "secret")
	t.Setenv("DB_NAME", "test_db")
	t.Setenv("DB_SSLMODE", "disable")
	t.Setenv("RATE_LIMIT_MAX", "50")
	t.Setenv("RATE_LIMIT_WINDOW", "30s")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() unexpected error: %v", err)
	}

	if cfg.AppPort != "9090" {
		t.Errorf("AppPort = %q, want 9090", cfg.AppPort)
	}
	if cfg.DBName != "test_db" {
		t.Errorf("DBName = %q, want test_db", cfg.DBName)
	}
	if cfg.RateLimitMax != 50 {
		t.Errorf("RateLimitMax = %d, want 50", cfg.RateLimitMax)
	}
	if cfg.RateLimitWindow != 30*time.Second {
		t.Errorf("RateLimitWindow = %v, want 30s", cfg.RateLimitWindow)
	}
	wantDSN := "postgres://tester:secret@127.0.0.1:5433/test_db?sslmode=disable"
	if got := cfg.DSN(); got != wantDSN {
		t.Errorf("DSN() = %q, want %q", got, wantDSN)
	}
}

func TestLoadFromDotEnvFile(t *testing.T) {
	tmpDir := t.TempDir()
	envPath := filepath.Join(tmpDir, ".env")
	content := "APP_PORT=8081\nDB_HOST=localhost\nDB_PORT=5432\nDB_USER=postgres\nDB_NAME=order_management\nRATE_LIMIT_MAX=30\nRATE_LIMIT_WINDOW=2m\n"
	if err := os.WriteFile(envPath, []byte(content), 0o600); err != nil {
		t.Fatalf("write temp .env: %v", err)
	}

	origDir, err := os.Getwd()
	if err != nil {
		t.Fatalf("Getwd: %v", err)
	}
	if err := os.Chdir(tmpDir); err != nil {
		t.Fatalf("Chdir: %v", err)
	}
	t.Cleanup(func() {
		_ = os.Chdir(origDir)
	})

	for _, key := range []string{"APP_PORT", "DB_HOST", "DB_PORT", "DB_USER", "DB_NAME", "RATE_LIMIT_MAX", "RATE_LIMIT_WINDOW"} {
		t.Setenv(key, "")
		_ = os.Unsetenv(key)
	}

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() from .env error: %v", err)
	}
	if cfg.RateLimitMax != 30 {
		t.Errorf("RateLimitMax = %d, want 30", cfg.RateLimitMax)
	}
	if cfg.RateLimitWindow != 2*time.Minute {
		t.Errorf("RateLimitWindow = %v, want 2m", cfg.RateLimitWindow)
	}
}
