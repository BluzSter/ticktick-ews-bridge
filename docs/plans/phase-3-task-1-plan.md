# Phase 3 Task 1 Plan: Worker Mode, Observability, And Failure Handling

**Phase:** 3
**Task:** 1
**Related Spec:** `docs/specs/phase-3-task-1-spec.md`
**Depends on:** `docs/plans/phase-2-task-2-plan.md`
**Context:** Shared repo context lives in `docs/general/*.md`

**Files:**
- Modify: `cmd/bridge/main.go`
- Create: `internal/adapters/observability/logger.go`
- Create: `internal/adapters/observability/metrics.go`
- Modify: `internal/bootstrap/bootstrap.go`
- Test: `tests/integration/ews/upsert_calendar_event_test.go`
- Test: `tests/component/worker_healthcheck_test.go`

- [x] **Step 1: Write failing component test for periodic worker loop and `healthcheck`**
- [x] **Step 2: Implement 5-minute scheduler loop**
- [x] **Step 3: Add structured sync-cycle summaries and error taxonomy**
- [x] **Step 4: Add metrics for runs, created, updated, deleted, failed**
- [x] **Step 5: Write failing integration tests for retry behavior at outbound adapter boundaries**
- [x] **Step 6: Add bounded retries around outbound adapters**
- [x] **Step 7: Run integration and component tests**
- [x] **Step 8: Commit `feat(worker): add scheduled sync and observability`**

**Acceptance:**
- worker runs periodic sync every five minutes
- partial failures are logged and surfaced in metrics
- successful and failed cycles are distinguishable operationally
