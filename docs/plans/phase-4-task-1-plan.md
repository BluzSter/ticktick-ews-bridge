# Phase 4 Task 1 Plan: Deterministic Relink And Immediate Event Reconciliation

**Phase:** 4
**Task:** 1
**Related Spec:** `docs/specs/phase-4-task-1-spec.md`
**Depends on:** `docs/plans/phase-3-task-2-plan.md`
**Context:** Shared repo context lives in `docs/general/*.md`

**Files:**
- Create: `internal/application/ports/outbound/ews/find_calendar_event_candidates.go`
- Create: `internal/adapters/ews/find_calendar_event_candidates.go`
- Create: `internal/application/usecase/reconcileplannedtask/match_existing_event.go`
- Create: `tests/integration/ews/find_calendar_event_candidates_test.go`
- Modify: `internal/domain/sync/calendar_event.go`
- Modify: `internal/application/usecase/reconcileplannedtask/service.go`
- Modify: `internal/adapters/ews/client.go`
- Modify: `internal/adapters/observability/retry.go`
- Modify: `internal/bootstrap/bootstrap.go`
- Modify: `tests/unit/application/reconcile_planned_task_test.go`
- Modify: `tests/component/cli_sync_once_test.go`
- Modify: `tests/integration/observability/retry_test.go`

- [x] **Step 1: Write the failing component test for relinking one unmapped task in a partially populated SQLite store**
- [x] **Step 2: Write the failing unit tests for deterministic candidate selection**
- [x] **Step 3: Add the domain and outbound contracts for candidate lookup**
- [x] **Step 4: Write the failing integration tests for the EWS candidate lookup adapter and retry wrapper**
- [x] **Step 5: Implement the EWS candidate lookup adapter**
- [x] **Step 6: Implement deterministic tier matching in the reconcile use case**
- [x] **Step 7: Implement relink plus immediate update in `reconcileplannedtask`**
- [x] **Step 8: Wire the new capability in bootstrap**
- [x] **Step 9: Run focused verification**
- [ ] **Step 10: Commit**

**Acceptance:**
- unique strong matches relink without creating duplicates
- the same sync cycle aligns Exchange data with the TickTick payload
- partially populated SQLite state only relinks tasks that lack active mappings
