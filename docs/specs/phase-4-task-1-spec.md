# Phase 4 Task 1 Spec: Deterministic Relink For Tasks Without Active Mapping

**Phase:** 4
**Task:** 1
**Status:** Implemented

## Goal

Relink scheduled TickTick tasks to pre-existing Exchange meetings whenever the task has no active SQLite mapping and Exchange contains exactly one strong deterministic match.

## Delivered Behavior

- tasks without an active mapping query Exchange for candidate calendar events
- candidate matching uses deterministic tiers:
  - `Tier 1`: normalized `title + start + due`
  - `Tier 2`: normalized `title + start + description`
- when there is exactly one strong match, the bridge updates that meeting immediately and saves the returned EWS `ItemId` and `ChangeKey`
- partially populated SQLite state relinks only the unmapped tasks and keeps active mappings on the normal checksum path

## Main Files

- `internal/domain/sync/calendar_event.go`
- `internal/application/ports/outbound/ews/find_calendar_event_candidates.go`
- `internal/application/usecase/reconcileplannedtask/match_existing_event.go`
- `internal/application/usecase/reconcileplannedtask/service.go`
- `internal/adapters/ews/find_calendar_event_candidates.go`
- `internal/adapters/observability/retry.go`
- `internal/bootstrap/bootstrap.go`
- `tests/integration/ews/find_calendar_event_candidates_test.go`
- `tests/unit/application/reconcile_planned_task_test.go`
- `tests/component/cli_sync_once_test.go`

## Acceptance

- unique strong matches relink without creating duplicates
- the same sync cycle aligns Exchange data with the TickTick payload
- partially populated SQLite state only relinks tasks that lack active mappings
