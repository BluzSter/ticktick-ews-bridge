package store_test

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"

	storeadapter "github.com/bluzter/ticktick-ews-bridge/internal/adapters/store"
	_ "modernc.org/sqlite"
)

func TestSQLiteSyncLockPreventsConcurrentAcquisition(t *testing.T) {
	t.Parallel()

	lock, err := storeadapter.NewSQLiteSyncLock(filepath.Join(t.TempDir(), "bridge.db"))
	if err != nil {
		t.Fatalf("expected sqlite sync lock to be created, got %v", err)
	}

	release, err := lock.Acquire(context.Background())
	if err != nil {
		t.Fatalf("expected first lock acquisition to succeed, got %v", err)
	}

	if _, err := lock.Acquire(context.Background()); err == nil {
		t.Fatal("expected second lock acquisition to fail while the first lock is held")
	}

	if err := release(); err != nil {
		t.Fatalf("expected lock release to succeed, got %v", err)
	}

	releaseAgain, err := lock.Acquire(context.Background())
	if err != nil {
		t.Fatalf("expected lock reacquisition after release to succeed, got %v", err)
	}

	if err := releaseAgain(); err != nil {
		t.Fatalf("expected second release to succeed, got %v", err)
	}
}

func TestSQLiteSyncLockClearsStaleLockOnStartup(t *testing.T) {
	t.Parallel()

	dbPath := filepath.Join(t.TempDir(), "bridge.db")
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatalf("expected sqlite db to open, got %v", err)
	}
	defer db.Close()

	_, err = db.Exec(`
CREATE TABLE IF NOT EXISTS sync_lock (
  lock_name TEXT PRIMARY KEY,
  acquired_at TEXT NOT NULL
)`)
	if err != nil {
		t.Fatalf("expected sync_lock schema to be created, got %v", err)
	}

	_, err = db.Exec(`
INSERT INTO sync_lock (lock_name, acquired_at)
VALUES (?, ?)`,
		"sync_once",
		"2026-04-02T07:01:48.259745002Z",
	)
	if err != nil {
		t.Fatalf("expected stale lock row to be inserted, got %v", err)
	}

	lock, err := storeadapter.NewSQLiteSyncLock(dbPath)
	if err != nil {
		t.Fatalf("expected sqlite sync lock to be created, got %v", err)
	}

	release, err := lock.Acquire(context.Background())
	if err != nil {
		t.Fatalf("expected acquisition after startup cleanup to succeed, got %v", err)
	}

	if err := release(); err != nil {
		t.Fatalf("expected lock release to succeed, got %v", err)
	}
}
