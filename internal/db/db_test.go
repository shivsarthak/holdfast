package db

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/shivsarthak/holdfast/internal/config"
)

func TestOpenConfiguresWALAndRunsMigrationsIdempotently(t *testing.T) {
	ctx := context.Background()
	dataDir := t.TempDir()
	cfg := config.Config{
		Port:    "0",
		DataDir: dataDir,
		DBPath:  filepath.Join(dataDir, config.DBFileName),
	}

	database, err := Open(ctx, cfg)
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	defer database.Close()

	var journalMode string
	if err := database.QueryRowContext(ctx, "PRAGMA journal_mode").Scan(&journalMode); err != nil {
		t.Fatalf("query journal_mode: %v", err)
	}
	if journalMode != "wal" {
		t.Fatalf("journal_mode = %q, want wal", journalMode)
	}

	var migrationCount int
	if err := database.QueryRowContext(ctx, "SELECT COUNT(*) FROM schema_migrations").Scan(&migrationCount); err != nil {
		t.Fatalf("query schema_migrations: %v", err)
	}
	if migrationCount != 13 {
		t.Fatalf("migration count = %d, want 13", migrationCount)
	}

	if err := Migrate(ctx, database); err != nil {
		t.Fatalf("second Migrate() error = %v", err)
	}
	var migrationCountAfter int
	if err := database.QueryRowContext(ctx, "SELECT COUNT(*) FROM schema_migrations").Scan(&migrationCountAfter); err != nil {
		t.Fatalf("query schema_migrations after migrate: %v", err)
	}
	if migrationCountAfter != migrationCount {
		t.Fatalf("migration count after second migrate = %d, want %d", migrationCountAfter, migrationCount)
	}

	if cfg.DBPath != filepath.Join(dataDir, config.DBFileName) {
		t.Fatalf("DBPath = %q", cfg.DBPath)
	}
	if _, err := os.Stat(cfg.DBPath); err != nil {
		t.Fatalf("stat sqlite file under data dir: %v", err)
	}
}
