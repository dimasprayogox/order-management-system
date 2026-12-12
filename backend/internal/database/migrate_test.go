package database

import (
	"testing"
	"testing/fstest"

	"order-management/migrations"
)

func TestCollectMigrationsFromEmbeddedFiles(t *testing.T) {
	pairs, err := collectMigrations(migrations.Files)
	if err != nil {
		t.Fatalf("collectMigrations() error: %v", err)
	}

	if len(pairs) != 4 {
		t.Fatalf("expected 4 migration pairs, got %d", len(pairs))
	}

	expected := []MigrationPair{
		{
			Version:  "000001_init_schema",
			UpFile:   "000001_init_schema.up.sql",
			DownFile: "000001_init_schema.down.sql",
		},
		{
			Version:  "000002_seed_data",
			UpFile:   "000002_seed_data.up.sql",
			DownFile: "000002_seed_data.down.sql",
		},
		{
			Version:  "000003_add_user_role",
			UpFile:   "000003_add_user_role.up.sql",
			DownFile: "000003_add_user_role.down.sql",
		},
		{
			Version:  "000004_seed_customer2",
			UpFile:   "000004_seed_customer2.up.sql",
			DownFile: "000004_seed_customer2.down.sql",
		},
	}

	for i, want := range expected {
		if pairs[i] != want {
			t.Errorf("pair[%d] = %+v, want %+v", i, pairs[i], want)
		}
	}
}

func TestCollectMigrationsIgnoresNonSQLFilesAndSorts(t *testing.T) {
	fsys := fstest.MapFS{
		"embed.go":              {Data: []byte("package migrations")},
		"000002_b.up.sql":       {Data: []byte("SELECT 2;")},
		"000001_a.down.sql":     {Data: []byte("SELECT 0;")},
		"000001_a.up.sql":       {Data: []byte("SELECT 1;")},
		"000002_b.down.sql":     {Data: []byte("SELECT 0;")},
		"notes.txt":             {Data: []byte("ignore me")},
	}

	pairs, err := collectMigrations(fsys)
	if err != nil {
		t.Fatalf("collectMigrations() error: %v", err)
	}

	if len(pairs) != 2 {
		t.Fatalf("expected 2 migration pairs, got %d", len(pairs))
	}
	if pairs[0].Version != "000001_a" || pairs[1].Version != "000002_b" {
		t.Fatalf("unexpected migration order: %+v", pairs)
	}
}
