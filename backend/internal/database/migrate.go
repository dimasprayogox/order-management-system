package database

import (
	"context"
	"database/sql"
	"fmt"
	"io/fs"
	"sort"
	"strings"

	"gorm.io/gorm"
)

const createSchemaMigrationsSQL = `
CREATE TABLE IF NOT EXISTS schema_migrations (
	version VARCHAR(255) PRIMARY KEY,
	applied_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);`

// MigrationPair groups the up and down SQL file paths for a single migration version.
type MigrationPair struct {
	Version  string
	UpFile   string
	DownFile string
}

// MigrationStatus describes whether a migration version has been applied.
type MigrationStatus struct {
	Version string
	Applied bool
}

// MigrateUp applies all pending *.up.sql migrations in ascending version order.
func MigrateUp(ctx context.Context, db *gorm.DB, fsys fs.FS) ([]string, error) {
	sqlDB, err := prepareMigrations(ctx, db)
	if err != nil {
		return nil, err
	}

	pairs, err := collectMigrations(fsys)
	if err != nil {
		return nil, err
	}

	applied, err := appliedVersions(ctx, sqlDB)
	if err != nil {
		return nil, err
	}

	var executed []string
	for _, pair := range pairs {
		if applied[pair.Version] {
			continue
		}
		if pair.UpFile == "" {
			return executed, fmt.Errorf("missing up migration file for version %s", pair.Version)
		}

		if err := applyMigrationStep(ctx, sqlDB, fsys, pair.UpFile, func(tx *sql.Tx) error {
			_, err := tx.ExecContext(ctx, `INSERT INTO schema_migrations (version) VALUES ($1)`, pair.Version)
			return err
		}); err != nil {
			return executed, fmt.Errorf("apply migration %s: %w", pair.Version, err)
		}

		executed = append(executed, pair.Version)
	}

	return executed, nil
}

// MigrateDown rolls back the most recently applied migration using its *.down.sql file.
func MigrateDown(ctx context.Context, db *gorm.DB, fsys fs.FS) (string, error) {
	sqlDB, err := prepareMigrations(ctx, db)
	if err != nil {
		return "", err
	}

	pairs, err := collectMigrations(fsys)
	if err != nil {
		return "", err
	}

	applied, err := appliedVersions(ctx, sqlDB)
	if err != nil {
		return "", err
	}

	for i := len(pairs) - 1; i >= 0; i-- {
		pair := pairs[i]
		if !applied[pair.Version] {
			continue
		}
		if pair.DownFile == "" {
			return "", fmt.Errorf("missing down migration file for version %s", pair.Version)
		}

		if err := applyMigrationStep(ctx, sqlDB, fsys, pair.DownFile, func(tx *sql.Tx) error {
			_, err := tx.ExecContext(ctx, `DELETE FROM schema_migrations WHERE version = $1`, pair.Version)
			return err
		}); err != nil {
			return "", fmt.Errorf("rollback migration %s: %w", pair.Version, err)
		}

		return pair.Version, nil
	}

	return "", nil
}

// Status lists all discovered migrations and whether each has been applied.
func Status(ctx context.Context, db *gorm.DB, fsys fs.FS) ([]MigrationStatus, error) {
	sqlDB, err := prepareMigrations(ctx, db)
	if err != nil {
		return nil, err
	}

	pairs, err := collectMigrations(fsys)
	if err != nil {
		return nil, err
	}

	applied, err := appliedVersions(ctx, sqlDB)
	if err != nil {
		return nil, err
	}

	statuses := make([]MigrationStatus, 0, len(pairs))
	for _, pair := range pairs {
		statuses = append(statuses, MigrationStatus{
			Version: pair.Version,
			Applied: applied[pair.Version],
		})
	}

	return statuses, nil
}

func prepareMigrations(ctx context.Context, db *gorm.DB) (*sql.DB, error) {
	sqlDB, err := sqlDBFromGORM(db)
	if err != nil {
		return nil, err
	}
	if _, err := sqlDB.ExecContext(ctx, createSchemaMigrationsSQL); err != nil {
		return nil, fmt.Errorf("ensure schema_migrations table: %w", err)
	}
	return sqlDB, nil
}

func appliedVersions(ctx context.Context, db *sql.DB) (map[string]bool, error) {
	rows, err := db.QueryContext(ctx, `SELECT version FROM schema_migrations`)
	if err != nil {
		return nil, fmt.Errorf("query applied migrations: %w", err)
	}
	defer rows.Close()

	applied := make(map[string]bool)
	for rows.Next() {
		var version string
		if err := rows.Scan(&version); err != nil {
			return nil, fmt.Errorf("scan migration version: %w", err)
		}
		applied[version] = true
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate migration versions: %w", err)
	}

	return applied, nil
}

func collectMigrations(fsys fs.FS) ([]MigrationPair, error) {
	entries, err := fs.ReadDir(fsys, ".")
	if err != nil {
		return nil, fmt.Errorf("read migrations directory: %w", err)
	}

	byVersion := make(map[string]*MigrationPair)
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		switch {
		case strings.HasSuffix(name, ".up.sql"):
			version := strings.TrimSuffix(name, ".up.sql")
			pair := getOrCreatePair(byVersion, version)
			pair.UpFile = name
		case strings.HasSuffix(name, ".down.sql"):
			version := strings.TrimSuffix(name, ".down.sql")
			pair := getOrCreatePair(byVersion, version)
			pair.DownFile = name
		}
	}

	versions := make([]string, 0, len(byVersion))
	for v := range byVersion {
		versions = append(versions, v)
	}
	sort.Strings(versions)

	pairs := make([]MigrationPair, 0, len(versions))
	for _, v := range versions {
		pairs = append(pairs, *byVersion[v])
	}

	return pairs, nil
}

func getOrCreatePair(byVersion map[string]*MigrationPair, version string) *MigrationPair {
	if pair, ok := byVersion[version]; ok {
		return pair
	}
	pair := &MigrationPair{Version: version}
	byVersion[version] = pair
	return pair
}

func applyMigrationStep(ctx context.Context, db *sql.DB, fsys fs.FS, filename string, recordFn func(*sql.Tx) error) error {
	sqlBytes, err := fs.ReadFile(fsys, filename)
	if err != nil {
		return fmt.Errorf("read %s: %w", filename, err)
	}

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}
	defer func() {
		_ = tx.Rollback()
	}()

	if query := strings.TrimSpace(string(sqlBytes)); query != "" {
		if _, err := tx.ExecContext(ctx, query); err != nil {
			return fmt.Errorf("execute %s: %w", filename, err)
		}
	}

	if err := recordFn(tx); err != nil {
		return fmt.Errorf("update schema_migrations: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit transaction: %w", err)
	}

	return nil
}
