package sync_test

import (
	"testing"
	"time"

	domainsync "github.com/lmboltenkov/ticktick-ews-bridge/internal/domain/sync"
)

func TestPlannedTaskChecksumMatchesForSameTaskShape(t *testing.T) {
	t.Parallel()

	task := domainsync.PlannedTask{
		ID:          "task-1",
		ProjectID:   "project-1",
		Title:       "Prepare roadmap",
		Description: "Draft Q2 milestones",
		TimeZone:    "Europe/Moscow",
		StartAt:     time.Date(2026, 3, 31, 9, 0, 0, 0, time.FixedZone("MSK", 3*60*60)),
		DueAt:       time.Date(2026, 3, 31, 10, 0, 0, 0, time.FixedZone("MSK", 3*60*60)),
	}

	first := domainsync.PlannedTaskChecksum(task)
	second := domainsync.PlannedTaskChecksum(task)

	if first != second {
		t.Fatalf("expected stable checksum for identical task, got %q and %q", first, second)
	}
}

func TestPlannedTaskChecksumChangesWhenRelevantFieldsChange(t *testing.T) {
	t.Parallel()

	base := domainsync.PlannedTask{
		ID:          "task-1",
		ProjectID:   "project-1",
		Title:       "Prepare roadmap",
		Description: "Draft Q2 milestones",
		TimeZone:    "Europe/Moscow",
		StartAt:     time.Date(2026, 3, 31, 9, 0, 0, 0, time.FixedZone("MSK", 3*60*60)),
		DueAt:       time.Date(2026, 3, 31, 10, 0, 0, 0, time.FixedZone("MSK", 3*60*60)),
	}

	changed := base
	changed.Title = "Prepare updated roadmap"

	if domainsync.PlannedTaskChecksum(base) == domainsync.PlannedTaskChecksum(changed) {
		t.Fatal("expected checksum to change when planned task fields change")
	}
}
