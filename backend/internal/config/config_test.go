package config

import (
	"fmt"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"github.com/joho/godotenv"
)

var configEnvKeys = []string{
	"APP_ENV",
	"APP_PORT",
	"FRONTEND_ORIGIN",
	"DATABASE_URL",
	"DB_HOST",
	"DB_PORT",
	"DB_USER",
	"DB_PASSWORD",
	"DB_NAME",
	"DB_SSLMODE",
	"DB_MAX_OPEN_CONNS",
	"DB_MAX_IDLE_CONNS",
	"DB_CONN_MAX_LIFETIME",
	"RATE_LIMIT_MAX",
	"RATE_LIMIT_WINDOW",
}

func readExampleEnv(t *testing.T) map[string]string {
	t.Helper()

	envMap, err := godotenv.Read(filepath.Join("..", "..", ".env.example"))
	if err != nil {
		t.Fatalf("read .env.example: %v", err)
	}
	return envMap
}

func clearConfigEnv(t *testing.T) {
	t.Helper()

	for _, key := range configEnvKeys {
		t.Setenv(key, "")
		_ = os.Unsetenv(key)
	}
}

func withTempWorkingDir(t *testing.T) string {
	t.Helper()

	tmpDir := t.TempDir()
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
	return tmpDir
}

func configFromMap(t *testing.T, envMap map[string]string) Config {
	t.Helper()

	rateMax, err := strconv.Atoi(envMap["RATE_LIMIT_MAX"])
	if err != nil {
		t.Fatalf("parse RATE_LIMIT_MAX: %v", err)
	}
	rateWindow, err := time.ParseDuration(envMap["RATE_LIMIT_WINDOW"])
	if err != nil {
		t.Fatalf("parse RATE_LIMIT_WINDOW: %v", err)
	}

	return Config{
		AppEnv:            envMap["APP_ENV"],
		AppPort:           envMap["APP_PORT"],
		FrontendOrigin:    envMap["FRONTEND_ORIGIN"],
		DBHost:            envMap["DB_HOST"],
		DBPort:            envMap["DB_PORT"],
		DBUser:            envMap["DB_USER"],
		DBPassword:        envMap["DB_PASSWORD"],
		DBName:            envMap["DB_NAME"],
		DBSSLMode:         envMap["DB_SSLMODE"],
		DBMaxOpenConns:    defaultMaxOpenConns,
		DBMaxIdleConns:    defaultMaxIdleConns,
		DBConnMaxLifetime: defaultConnMaxLifetime,
		RateLimitMax:      rateMax,
		RateLimitWindow:   rateWindow,
	}
}

func TestConfigDSNFromFields(t *testing.T) {
	envMap := readExampleEnv(t)
	cfg := configFromMap(t, envMap)
	cfg.DBPassword = "p@ss:word/123"

	if err := cfg.Validate(); err != nil {
		t.Fatalf("expected valid config, got error: %v", err)
	}

	want := fmt.Sprintf(
		"postgres://%s:p%%40ss%%3Aword%%2F123@%s/%s?sslmode=%s",
		url.PathEscape(cfg.DBUser),
		net.JoinHostPort(cfg.DBHost, cfg.DBPort),
		cfg.DBName,
		url.QueryEscape(cfg.DBSSLMode),
	)
	if got := cfg.DSN(); got != want {
		t.Fatalf("DSN() = %q, want %q", got, want)
	}
}

func TestConfigDSNUsesDatabaseURLOverride(t *testing.T) {
	envMap := readExampleEnv(t)
	cfg := configFromMap(t, envMap)
	directURL := cfg.DSN()

	cfg.DatabaseURL = directURL
	cfg.DBHost = ""
	cfg.DBPort = ""
	cfg.DBUser = ""
	cfg.DBPassword = ""
	cfg.DBName = ""
	cfg.DBSSLMode = ""

	if err := cfg.Validate(); err != nil {
		t.Fatalf("expected valid config with DATABASE_URL, got error: %v", err)
	}

	if got := cfg.DSN(); got != directURL {
		t.Fatalf("DSN() = %q, want %q", got, directURL)
	}
}

func TestLoadFromEnv(t *testing.T) {
	envMap := readExampleEnv(t)
	clearConfigEnv(t)
	for key, val := range envMap {
		t.Setenv(key, val)
	}

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() unexpected error: %v", err)
	}

	if cfg.AppEnv != envMap["APP_ENV"] {
		t.Errorf("AppEnv = %q, want %q", cfg.AppEnv, envMap["APP_ENV"])
	}
	if cfg.AppPort != envMap["APP_PORT"] {
		t.Errorf("AppPort = %q, want %q", cfg.AppPort, envMap["APP_PORT"])
	}
	if cfg.DBName != envMap["DB_NAME"] {
		t.Errorf("DBName = %q, want %q", cfg.DBName, envMap["DB_NAME"])
	}
	if cfg.DSN() != configFromMap(t, envMap).DSN() {
		t.Errorf("DSN() = %q, want %q", cfg.DSN(), configFromMap(t, envMap).DSN())
	}
}

func TestLoadFromDotEnvFile(t *testing.T) {
	envMap := readExampleEnv(t)
	exampleBytes, err := os.ReadFile(filepath.Join("..", "..", ".env.example"))
	if err != nil {
		t.Fatalf("read .env.example: %v", err)
	}

	tmpDir := withTempWorkingDir(t)
	if err := os.WriteFile(filepath.Join(tmpDir, ".env"), exampleBytes, 0o600); err != nil {
		t.Fatalf("write temp .env: %v", err)
	}

	clearConfigEnv(t)

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() from .env error: %v", err)
	}
	if cfg.DBName != envMap["DB_NAME"] {
		t.Errorf("DBName = %q, want %q", cfg.DBName, envMap["DB_NAME"])
	}
	if cfg.AppPort != envMap["APP_PORT"] {
		t.Errorf("AppPort = %q, want %q", cfg.AppPort, envMap["APP_PORT"])
	}
}

func TestLoadFailsWhenRequiredEnvMissing(t *testing.T) {
	withTempWorkingDir(t)
	clearConfigEnv(t)

	if _, err := Load(); err == nil {
		t.Fatal("expected error when required env variables are missing")
	}
}
