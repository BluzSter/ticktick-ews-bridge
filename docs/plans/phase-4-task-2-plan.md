# Phase 4 Task 2 Plan: Ambiguity Handling And Operator Visibility

**Phase:** 4
**Task:** 2
**Related Spec:** `docs/specs/phase-4-task-2-spec.md`
**Depends on:** `docs/plans/phase-4-task-1-plan.md`
**Context:** Shared repo context lives in `docs/general/*.md`

**Files:**
- Modify: `internal/application/ports/inbound/sync_runner.go`
- Modify: `internal/application/usecase/syncplannedtasks/service.go`
- Modify: `internal/bootstrap/bootstrap.go`
- Modify: `tests/unit/sync/bootstrap_dedup_test.go`
- Modify: `tests/integration/ews/upsert_calendar_event_test.go`
- Modify: `tests/component/cli_sync_once_test.go`
- Modify: `README.md`
- Modify: `docs/runbook/ticktick-ews-bridge.md`

- [ ] **Step 1: Write the failing unit tests for zero and many matches**
- [ ] **Step 2: Write the failing component test for ambiguity**
- [ ] **Step 3: Extend the EWS lookup integration test for multi-match parsing**
- [ ] **Step 4: Implement ambiguity and fallback rules in the use case**
- [ ] **Step 5: Finish operator-visible output**
- [ ] **Step 6: Update docs for first-run behavior**
- [ ] **Step 7: Run full verification**
- [ ] **Step 8: Commit `feat(sync): handle ambiguous bootstrap title matches`**
