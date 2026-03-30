package store_test

import (
	"context"
	"path/filepath"
	"testing"

	storeadapter "github.com/lmboltenkov/ticktick-ews-bridge/internal/adapters/store"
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
