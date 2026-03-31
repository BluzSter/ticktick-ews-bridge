# Phase 4 Task 2 Spec: Fallback, Ambiguity, And Shared Outcome Visibility

**Phase:** 4
**Task:** 2
**Status:** Implemented

## Goal

Finish the relink flow with safe fallback behavior and shared visibility for `deduplicated` and `ambiguous` outcomes across CLI and worker mode.

## Delivered Behavior

- `0 strong matches` falls back to the normal create path
- `1 strong match` uses the relink-and-update path and records the result as `deduplicated`
- `>1 strong matches` records the task as `ambiguous`, skips create and update for that task, and continues the sync cycle
- `SyncOnceResult`, CLI summary, worker logs, and worker metrics all expose `deduplicated` and `ambiguous`
- README and runbook describe partial-state relink behavior and operator handling for ambiguous matches

## Main Files

- `internal/application/ports/inbound/sync_runner.go`
- `internal/application/usecase/synconce/service.go`
- `internal/application/usecase/reconcileplannedtask/service.go`
- `internal/adapters/observability/logger.go`
- `internal/adapters/observability/metrics.go`
- `internal/bootstrap/bootstrap.go`
- `README.md`
- `docs/runbook/ticktick-ews-bridge.md`
- `tests/unit/application/synconce_test.go`
- `tests/component/worker_healthcheck_test.go`

## Acceptance

- zero strong matches still create events
- multiple strong matches never mutate EWS and remain visible to operators
- `deduplicated` and `ambiguous` are available in CLI output, worker logs, and worker metrics
