package store

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"time"

	_ "modernc.org/sqlite"

	domainsync "github.com/lmboltenkov/ticktick-ews-bridge/internal/domain/sync"
)

type SQLiteMappingStore struct {
	db *sql.DB
}

func NewSQLiteMappingStore(path string) (*SQLiteMappingStore, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}

	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}

	store := &SQLiteMappingStore{db: db}
	if err := store.initSchema(); err != nil {
		_ = db.Close()
		return nil, err
	}

	return store, nil
}

func (s *SQLiteMappingStore) FindByTickTickTaskID(ctx context.Context, taskID string) (domainsync.Mapping, bool, error) {
	row := s.db.QueryRowContext(ctx, `
SELECT ticktick_task_id, ews_event_id, ews_change_key, project_id, checksum, last_seen_at, created_at, updated_at, deleted_at
FROM task_mappings
WHERE ticktick_task_id = ?`,
		taskID,
	)

	var (
		mapping           domainsync.Mapping
		lastSeenAt        string
		createdAt         string
		updatedAt         string
		deletedAtNullable sql.NullString
	)

	if err := row.Scan(
		&mapping.TickTickTaskID,
		&mapping.EWSEventID,
		&mapping.EWSChangeKey,
		&mapping.ProjectID,
		&mapping.Checksum,
		&lastSeenAt,
		&createdAt,
		&updatedAt,
		&deletedAtNullable,
	); err != nil {
		if err == sql.ErrNoRows {
			return domainsync.Mapping{}, false, nil
		}
		return domainsync.Mapping{}, false, err
	}

	var err error
	if mapping.LastSeenAt, err = time.Parse(time.RFC3339Nano, lastSeenAt); err != nil {
		return domainsync.Mapping{}, false, err
	}
	if mapping.CreatedAt, err = time.Parse(time.RFC3339Nano, createdAt); err != nil {
		return domainsync.Mapping{}, false, err
	}
	if mapping.UpdatedAt, err = time.Parse(time.RFC3339Nano, updatedAt); err != nil {
		return domainsync.Mapping{}, false, err
	}
	if deletedAtNullable.Valid {
		deletedAt, err := time.Parse(time.RFC3339Nano, deletedAtNullable.String)
		if err != nil {
			return domainsync.Mapping{}, false, err
		}
		mapping.DeletedAt = &deletedAt
	}

	return mapping, true, nil
}

func (s *SQLiteMappingStore) SaveMapping(ctx context.Context, mapping domainsync.Mapping) error {
	var deletedAt any
	if mapping.DeletedAt != nil {
		deletedAt = mapping.DeletedAt.UTC().Format(time.RFC3339Nano)
	}

	_, err := s.db.ExecContext(ctx, `
INSERT INTO task_mappings (
  ticktick_task_id, ews_event_id, ews_change_key, project_id, checksum, last_seen_at, created_at, updated_at, deleted_at
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
ON CONFLICT(ticktick_task_id) DO UPDATE SET
  ews_event_id = excluded.ews_event_id,
  ews_change_key = excluded.ews_change_key,
  project_id = excluded.project_id,
  checksum = excluded.checksum,
  last_seen_at = excluded.last_seen_at,
  updated_at = excluded.updated_at,
  deleted_at = excluded.deleted_at`,
		mapping.TickTickTaskID,
		mapping.EWSEventID,
		mapping.EWSChangeKey,
		mapping.ProjectID,
		mapping.Checksum,
		mapping.LastSeenAt.UTC().Format(time.RFC3339Nano),
		mapping.CreatedAt.UTC().Format(time.RFC3339Nano),
		mapping.UpdatedAt.UTC().Format(time.RFC3339Nano),
		deletedAt,
	)
	return err
}

func (s *SQLiteMappingStore) ListMappings(ctx context.Context) ([]domainsync.Mapping, error) {
	rows, err := s.db.QueryContext(ctx, `
SELECT ticktick_task_id, ews_event_id, ews_change_key, project_id, checksum, last_seen_at, created_at, updated_at, deleted_at
FROM task_mappings`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var mappings []domainsync.Mapping
	for rows.Next() {
		var (
			mapping           domainsync.Mapping
			lastSeenAt        string
			createdAt         string
			updatedAt         string
			deletedAtNullable sql.NullString
		)

		if err := rows.Scan(
			&mapping.TickTickTaskID,
			&mapping.EWSEventID,
			&mapping.EWSChangeKey,
			&mapping.ProjectID,
			&mapping.Checksum,
			&lastSeenAt,
			&createdAt,
			&updatedAt,
			&deletedAtNullable,
		); err != nil {
			return nil, err
		}

		var err error
		if mapping.LastSeenAt, err = time.Parse(time.RFC3339Nano, lastSeenAt); err != nil {
			return nil, err
		}
		if mapping.CreatedAt, err = time.Parse(time.RFC3339Nano, createdAt); err != nil {
			return nil, err
		}
		if mapping.UpdatedAt, err = time.Parse(time.RFC3339Nano, updatedAt); err != nil {
			return nil, err
		}
		if deletedAtNullable.Valid {
			deletedAt, err := time.Parse(time.RFC3339Nano, deletedAtNullable.String)
			if err != nil {
				return nil, err
			}
			mapping.DeletedAt = &deletedAt
		}

		mappings = append(mappings, mapping)
	}

	return mappings, rows.Err()
}

func (s *SQLiteMappingStore) initSchema() error {
	_, err := s.db.Exec(`
CREATE TABLE IF NOT EXISTS task_mappings (
  ticktick_task_id TEXT PRIMARY KEY,
  ews_event_id TEXT NOT NULL,
  ews_change_key TEXT NOT NULL,
  project_id TEXT NOT NULL,
  checksum TEXT NOT NULL,
  last_seen_at TEXT NOT NULL,
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL,
  deleted_at TEXT
)`)
	if err != nil {
		return fmt.Errorf("init task_mappings schema: %w", err)
	}

	return nil
}
