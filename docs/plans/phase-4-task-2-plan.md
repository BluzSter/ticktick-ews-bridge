# Phase 4 Task 2 Plan: Fallback Rules, Ambiguity, And Shared Visibility

**Phase:** 4
**Task:** 2
**Related Spec:** `docs/specs/phase-4-task-2-spec.md`
**Depends on:** `docs/plans/phase-4-task-1-plan.md`
**Context:** Shared repo context lives in `docs/general/*.md`

**Files:**
- Modify: `internal/application/ports/inbound/sync_runner.go`
- Modify: `internal/application/usecase/synconce/service.go`
- Modify: `internal/application/usecase/reconcileplannedtask/service.go`
- Modify: `internal/adapters/observability/logger.go`
- Modify: `internal/adapters/observability/metrics.go`
- Modify: `internal/bootstrap/bootstrap.go`
- Modify: `tests/unit/application/reconcile_planned_task_test.go`
- Modify: `tests/unit/application/synconce_test.go`
- Modify: `tests/integration/ews/find_calendar_event_candidates_test.go`
- Modify: `tests/component/cli_sync_once_test.go`
- Modify: `tests/component/worker_healthcheck_test.go`
- Modify: `README.md`
- Modify: `docs/runbook/ticktick-ews-bridge.md`

- [x] **Step 1: Write the failing unit tests for zero-match and many-match reconcile outcomes**
- [x] **Step 2: Write the failing unit test for `SyncOnceResult` aggregation**
- [x] **Step 3: Extend the failing integration test for multiple candidate parsing**
- [x] **Step 4: Write the failing component tests for shared visibility**
- [x] **Step 5: Extend the shared sync result model**
- [x] **Step 6: Implement fallback and ambiguity orchestration**
- [x] **Step 7: Propagate the new outcomes into shared observability**
- [x] **Step 8: Update operator documentation**
- [x] **Step 9: Run full verification**
- [ ] **Step 10: Commit**

**Acceptance:**
- zero strong matches still create events
- multiple strong matches never mutate EWS and remain visible to operators
- `deduplicated` and `ambiguous` are available in CLI output, worker logs, and worker metrics
