package store_test

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	storeadapter "github.com/lmboltenkov/ticktick-ews-bridge/internal/adapters/store"
	domainsync "github.com/lmboltenkov/ticktick-ews-bridge/internal/domain/sync"
)

func TestSQLiteMappingStoreSavesAndLoadsMapping(t *testing.T) {
	t.Parallel()

	store, err := storeadapter.NewSQLiteMappingStore(filepath.Join(t.TempDir(), "bridge.db"))
	if err != nil {
		t.Fatalf("expected sqlite mapping store to be created, got %v", err)
	}

	mapping := domainsync.Mapping{
		TickTickTaskID: "ticktick-1",
		EWSEventID:     "ews-event-1",
		ProjectID:      "project-1",
	}

	if err := store.SaveMapping(context.Background(), mapping); err != nil {
		t.Fatalf("expected mapping save to succeed, got %v", err)
	}

	loaded, found, err := store.FindByTickTickTaskID(context.Background(), "ticktick-1")
	if err != nil {
		t.Fatalf("expected mapping load to succeed, got %v", err)
	}

	if !found {
		t.Fatal("expected saved mapping to be found")
	}

	if loaded.EWSEventID != "ews-event-1" {
		t.Fatalf("expected event id ews-event-1, got %q", loaded.EWSEventID)
	}
}

func TestSQLiteMappingStoreUpdatesChecksumAndDeletedAt(t *testing.T) {
	t.Parallel()

	store, err := storeadapter.NewSQLiteMappingStore(filepath.Join(t.TempDir(), "bridge.db"))
	if err != nil {
		t.Fatalf("expected sqlite mapping store to be created, got %v", err)
	}

	now := time.Date(2026, 3, 31, 9, 0, 0, 0, time.UTC)
	mapping := domainsync.Mapping{
		TickTickTaskID: "ticktick-1",
		EWSEventID:     "ews-event-1",
		EWSChangeKey:   "change-key-1",
		ProjectID:      "project-1",
		Checksum:       "checksum-1",
		LastSeenAt:     now,
		CreatedAt:      now,
		UpdatedAt:      now,
	}

	if err := store.SaveMapping(context.Background(), mapping); err != nil {
		t.Fatalf("expected initial mapping save to succeed, got %v", err)
	}

	deletedAt := now.Add(2 * time.Hour)
	mapping.Checksum = "checksum-2"
	mapping.EWSChangeKey = "change-key-2"
	mapping.UpdatedAt = deletedAt
	mapping.DeletedAt = &deletedAt

	if err := store.SaveMapping(context.Background(), mapping); err != nil {
		t.Fatalf("expected updated mapping save to succeed, got %v", err)
	}

	loaded, found, err := store.FindByTickTickTaskID(context.Background(), "ticktick-1")
	if err != nil {
		t.Fatalf("expected mapping load to succeed, got %v", err)
	}

	if !found {
		t.Fatal("expected updated mapping to be found")
	}

	if loaded.Checksum != "checksum-2" {
		t.Fatalf("expected updated checksum checksum-2, got %q", loaded.Checksum)
	}

	if loaded.EWSChangeKey != "change-key-2" {
		t.Fatalf("expected updated change key change-key-2, got %q", loaded.EWSChangeKey)
	}

	if loaded.DeletedAt == nil || !loaded.DeletedAt.Equal(deletedAt) {
		t.Fatalf("expected deleted_at to be persisted, got %#v", loaded.DeletedAt)
	}
}
