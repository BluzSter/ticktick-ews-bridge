package store

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"time"

	_ "modernc.org/sqlite"
)

const syncLockName = "sync_once"

type SQLiteSyncLock struct {
	db *sql.DB
}

func NewSQLiteSyncLock(path string) (*SQLiteSyncLock, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}

	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}

	lock := &SQLiteSyncLock{db: db}
	if err := lock.initSchema(); err != nil {
		_ = db.Close()
		return nil, err
	}
	if err := lock.clearStartupLocks(); err != nil {
		_ = db.Close()
		return nil, err
	}

	return lock, nil
}

func (l *SQLiteSyncLock) Acquire(ctx context.Context) (func() error, error) {
	result, err := l.db.ExecContext(ctx, `
INSERT OR IGNORE INTO sync_lock (lock_name, acquired_at)
VALUES (?, ?)`,
		syncLockName,
		time.Now().UTC().Format(time.RFC3339Nano),
	)
	if err != nil {
		return nil, err
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return nil, err
	}

	if affected == 0 {
		return nil, fmt.Errorf("sync lock is already held")
	}

	return func() error {
		_, err := l.db.ExecContext(ctx, `DELETE FROM sync_lock WHERE lock_name = ?`, syncLockName)
		return err
	}, nil
}

func (l *SQLiteSyncLock) initSchema() error {
	_, err := l.db.Exec(`
CREATE TABLE IF NOT EXISTS sync_lock (
  lock_name TEXT PRIMARY KEY,
  acquired_at TEXT NOT NULL
)`)
	if err != nil {
		return fmt.Errorf("init sync_lock schema: %w", err)
	}

	return nil
}

func (l *SQLiteSyncLock) clearStartupLocks() error {
	_, err := l.db.Exec(`DELETE FROM sync_lock`)
	if err != nil {
		return fmt.Errorf("clear startup sync locks: %w", err)
	}

	return nil
}
