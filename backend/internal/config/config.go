package config

import (
	"errors"
	"fmt"
	"net"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

const (
	defaultMaxOpenConns    = 25
	defaultMaxIdleConns    = 10
	defaultConnMaxLifetime = 30 * time.Minute
	minPort                = 1
	maxPort                = 65535
)

// Config holds application and database configuration loaded from environment variables.
type Config struct {
	AppEnv         string
	AppPort        string
	FrontendOrigin string

	DatabaseURL       string
	DBHost            string
	DBPort            string
	DBUser            string
	DBPassword        string
	DBName            string
	DBSSLMode         string
	DBMaxOpenConns    int
	DBMaxIdleConns    int
	DBConnMaxLifetime time.Duration

	RateLimitMax    int
	RateLimitWindow time.Duration
}

// Load reads configuration from .env and process environment variables without hardcoding sensitive defaults.
func Load() (Config, error) {
	if err := loadEnvFile(); err != nil {
		return Config{}, err
	}

	maxOpen, err := getOptionalEnvInt("DB_MAX_OPEN_CONNS", defaultMaxOpenConns)
	if err != nil {
		return Config{}, err
	}
	maxIdle, err := getOptionalEnvInt("DB_MAX_IDLE_CONNS", defaultMaxIdleConns)
	if err != nil {
		return Config{}, err
	}
	connLifetime, err := getOptionalEnvDuration("DB_CONN_MAX_LIFETIME", defaultConnMaxLifetime)
	if err != nil {
		return Config{}, err
	}
	rateLimitMax, err := requireEnvInt("RATE_LIMIT_MAX")
	if err != nil {
		return Config{}, err
	}
	rateLimitWindow, err := requireEnvDuration("RATE_LIMIT_WINDOW")
	if err != nil {
		return Config{}, err
	}

	cfg := Config{
		AppEnv:            getEnv("APP_ENV"),
		AppPort:           getEnv("APP_PORT"),
		FrontendOrigin:    getEnv("FRONTEND_ORIGIN"),
		DatabaseURL:       getEnv("DATABASE_URL"),
		DBHost:            getEnv("DB_HOST"),
		DBPort:            getEnv("DB_PORT"),
		DBUser:            getEnv("DB_USER"),
		DBPassword:        os.Getenv("DB_PASSWORD"),
		DBName:            getEnv("DB_NAME"),
		DBSSLMode:         getEnv("DB_SSLMODE"),
		DBMaxOpenConns:    maxOpen,
		DBMaxIdleConns:    maxIdle,
		DBConnMaxLifetime: connLifetime,
		RateLimitMax:      rateLimitMax,
		RateLimitWindow:   rateLimitWindow,
	}

	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}

	return cfg, nil
}

// Validate checks that required configuration values are present and well-formed.
func (c Config) Validate() error {
	if c.AppEnv == "" {
		return errors.New("APP_ENV is required")
	}
	if _, err := parsePort(c.AppPort); err != nil {
		return fmt.Errorf("invalid APP_PORT: %w", err)
	}
	if c.FrontendOrigin == "" {
		return errors.New("FRONTEND_ORIGIN is required")
	}

	if c.DatabaseURL == "" {
		if c.DBHost == "" {
			return errors.New("DB_HOST is required when DATABASE_URL is not set")
		}
		if _, err := parsePort(c.DBPort); err != nil {
			return fmt.Errorf("invalid DB_PORT: %w", err)
		}
		if c.DBUser == "" {
			return errors.New("DB_USER is required when DATABASE_URL is not set")
		}
		if c.DBName == "" {
			return errors.New("DB_NAME is required when DATABASE_URL is not set")
		}
		if c.DBSSLMode == "" {
			return errors.New("DB_SSLMODE is required when DATABASE_URL is not set")
		}
	}

	if c.DBMaxOpenConns < 1 {
		return errors.New("DB_MAX_OPEN_CONNS must be at least 1")
	}
	if c.DBMaxIdleConns < 0 {
		return errors.New("DB_MAX_IDLE_CONNS cannot be negative")
	}
	if c.DBConnMaxLifetime < 0 {
		return errors.New("DB_CONN_MAX_LIFETIME cannot be negative")
	}
	if c.RateLimitMax < 1 {
		return errors.New("RATE_LIMIT_MAX must be at least 1")
	}
	if c.RateLimitWindow <= 0 {
		return errors.New("RATE_LIMIT_WINDOW must be positive")
	}

	return nil
}

// DSN returns a PostgreSQL connection string built from DATABASE_URL or DB_* fields.
func (c Config) DSN() string {
	if c.DatabaseURL != "" {
		return c.DatabaseURL
	}

	query := url.Values{}
	if c.DBSSLMode != "" {
		query.Set("sslmode", c.DBSSLMode)
	}

	u := &url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(c.DBUser, c.DBPassword),
		Host:     net.JoinHostPort(c.DBHost, c.DBPort),
		Path:     "/" + c.DBName,
		RawQuery: query.Encode(),
	}

	return u.String()
}

func loadEnvFile() error {
	for _, path := range []string{".env", "backend/.env"} {
		err := godotenv.Load(path)
		if err == nil {
			return nil
		}
		if !errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("load %s file: %w", path, err)
		}
	}
	return nil
}

func getEnv(key string) string {
	return strings.TrimSpace(os.Getenv(key))
}

func requireEnvInt(key string) (int, error) {
	raw := getEnv(key)
	if raw == "" {
		return 0, fmt.Errorf("%s is required", key)
	}
	val, err := strconv.Atoi(raw)
	if err != nil {
		return 0, fmt.Errorf("%s must be an integer: %w", key, err)
	}
	return val, nil
}

func requireEnvDuration(key string) (time.Duration, error) {
	raw := getEnv(key)
	if raw == "" {
		return 0, fmt.Errorf("%s is required", key)
	}
	val, err := time.ParseDuration(raw)
	if err != nil {
		return 0, fmt.Errorf("%s must be a valid duration: %w", key, err)
	}
	return val, nil
}

func getOptionalEnvInt(key string, fallback int) (int, error) {
	if getEnv(key) == "" {
		return fallback, nil
	}
	return requireEnvInt(key)
}

func getOptionalEnvDuration(key string, fallback time.Duration) (time.Duration, error) {
	if getEnv(key) == "" {
		return fallback, nil
	}
	return requireEnvDuration(key)
}

func parsePort(raw string) (int, error) {
	port, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil || port < minPort || port > maxPort {
		return 0, fmt.Errorf("%q is not a valid port (%d-%d)", raw, minPort, maxPort)
	}
	return port, nil
}
