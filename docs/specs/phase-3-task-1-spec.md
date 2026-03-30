# Phase 3 Task 1 Spec: Worker Mode, Observability, And Failure Handling

**Phase:** 3
**Task:** 1
**Status:** Implemented

## Goal

Wrap the sync use case in a periodic worker with retries, metrics, and structured operational logs.

## Delivered Behavior

- `worker` runs one sync cycle immediately, then repeats every configured interval
- outbound integrations are wrapped with bounded retry behavior
- sync cycle success and failure are logged with structured fields
- worker metrics count runs, failures, and mutation totals

## Main Files

- `internal/adapters/runtime/worker.go`
- `internal/adapters/observability/logger.go`
- `internal/adapters/observability/metrics.go`
- `internal/adapters/observability/retry.go`
- `internal/bootstrap/bootstrap.go`
- `tests/component/worker_healthcheck_test.go`
- `tests/integration/observability/retry_test.go`

## Acceptance

- worker runs periodic sync every five minutes by default
- failed cycles are visible without crashing the process loop
- successful and failed cycles are distinguishable in logs and metrics
