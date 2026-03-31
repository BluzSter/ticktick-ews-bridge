# Phase 2 Task 2 Plan: Upsert And Delete-Cancel Slice

**Phase:** 2
**Task:** 2
**Related Spec:** `docs/specs/phase-2-task-2-spec.md`
**Depends on:** `docs/plans/phase-2-task-1-plan.md`
**Context:** Shared repo context lives in `docs/general/*.md`

**Files:**
- Create: `internal/domain/sync/checksum.go`
- Create: `internal/application/ports/outbound/ews/cancel_calendar_event.go`
- Create: `internal/application/ports/outbound/state/sync_lock.go`
- Create: `internal/adapters/ews/cancel_calendar_event.go`
- Create: `internal/adapters/store/sqlite_sync_lock.go`
- Modify: `internal/application/usecase/synconce/service.go`
- Modify: `internal/application/usecase/reconcileplannedtask/service.go`
- Modify: `internal/adapters/store/sqlite_mapping_store.go`
- Test: `tests/unit/sync/checksum_test.go`
- Test: `tests/integration/store/sqlite_mapping_store_test.go`
- Test: `tests/integration/ews/upsert_calendar_event_test.go`
- Test: `tests/component/cli_sync_once_test.go`

- [x] **Step 1: Write failing unit tests for checksum and change detection rules**
- [x] **Step 2: Write failing component tests for update, unchanged idempotent re-run, and delete/cancel through `sync once`**
- [x] **Step 3: Add checksum comparison to detect meaningful TickTick changes**
- [x] **Step 4: Update existing EWS event when mapped task changed**
- [x] **Step 5: Mark unseen mappings and cancel/delete orphaned EWS events**
- [x] **Step 6: Write failing integration tests for SQLite lock and mapping state transitions**
- [x] **Step 7: Add sync lock to prevent overlapping runs**
- [x] **Step 8: Run unit, integration, and component tests**
- [x] **Step 9: Commit `feat(sync): upsert and cancel removed events`**

**Acceptance:**
- title, description, or time changes update the same EWS event
- missing or unscheduled source task cancels or deletes the mapped EWS event
- concurrent sync runs do not overlap
