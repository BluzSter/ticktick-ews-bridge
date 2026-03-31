# Phase 2 Task 1 Spec: Initial EWS Event Creation Slice

**Phase:** 2
**Task:** 1
**Status:** Implemented

## Goal

Create Exchange calendar events for new scheduled TickTick tasks and persist task-to-event mappings.

## Delivered Behavior

- sync use case creates a new EWS calendar event for unmapped scheduled tasks
- EWS adapter uses NTLM plus SOAP XML envelopes without a third-party EWS SDK
- SQLite mapping store persists EWS event identifiers and checksums
- CLI output exposes create results in the sync summary

## Main Files

- `internal/domain/sync/calendar_event.go`
- `internal/domain/sync/mapping.go`
- `internal/application/ports/outbound/ews/upsert_calendar_event.go`
- `internal/application/ports/outbound/state/mapping_store.go`
- `internal/application/usecase/synconce/service.go`
- `internal/application/usecase/reconcileplannedtask/service.go`
- `internal/adapters/ews/client.go`
- `internal/adapters/store/sqlite_mapping_store.go`
- `tests/integration/ews/upsert_calendar_event_test.go`
- `tests/integration/store/sqlite_mapping_store_test.go`

## Acceptance

- a new scheduled task creates one EWS calendar event
- a mapping is stored after successful create
- rerunning the same unchanged state does not create a duplicate
