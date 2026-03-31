# Phase 2 Task 2 Spec: Upsert And Delete-Cancel Slice

**Phase:** 2
**Task:** 2
**Status:** Implemented

## Goal

Keep mapped Exchange events in sync with TickTick changes and prevent overlapping sync cycles.

## Delivered Behavior

- checksum-based change detection distinguishes updates from no-op reruns
- mapped events are updated in place when title, description, or schedule changes
- mapped events are deleted or canceled when the TickTick task disappears or becomes unscheduled
- SQLite sync lock prevents concurrent runs against the same state DB

## Main Files

- `internal/domain/sync/checksum.go`
- `internal/application/ports/outbound/ews/cancel_calendar_event.go`
- `internal/application/ports/outbound/state/sync_lock.go`
- `internal/adapters/ews/cancel_calendar_event.go`
- `internal/adapters/store/sqlite_sync_lock.go`
- `internal/application/usecase/synconce/service.go`
- `internal/application/usecase/reconcileplannedtask/service.go`
- `tests/unit/sync/checksum_test.go`
- `tests/integration/store/sqlite_sync_lock_test.go`
- `tests/component/cli_sync_once_test.go`

## Acceptance

- changed mapped tasks update the same EWS event
- deleted or unscheduled tasks remove the mapped EWS event
- concurrent sync cycles do not overlap
