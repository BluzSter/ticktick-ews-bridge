# Phase 4 Task 1 Plan: Bootstrap Relink Happy Path

**Phase:** 4
**Task:** 1
**Related Spec:** `docs/specs/phase-4-task-1-spec.md`
**Depends on:** `docs/plans/phase-3-task-2-plan.md`
**Context:** Shared repo context lives in `docs/general/*.md`

**Files:**
- Create: `internal/application/ports/outbound/ews/find_calendar_events_by_title.go`
- Create: `internal/adapters/ews/find_calendar_events_by_title.go`
- Create: `tests/unit/sync/bootstrap_dedup_test.go`
- Modify: `internal/application/ports/outbound/state/mapping_store.go`
- Modify: `internal/application/ports/inbound/sync_runner.go`
- Modify: `internal/application/usecase/syncplannedtasks/service.go`
- Modify: `internal/adapters/ews/client.go`
- Modify: `internal/adapters/store/sqlite_mapping_store.go`
- Modify: `internal/bootstrap/bootstrap.go`
- Modify: `tests/integration/ews/upsert_calendar_event_test.go`
- Modify: `tests/integration/store/sqlite_mapping_store_test.go`
- Modify: `tests/component/cli_sync_once_test.go`

- [ ] **Step 1: Write the failing component test for bootstrap relink**
- [ ] **Step 2: Write the failing unit test for application branching**
- [ ] **Step 3: Add the new outbound contracts**
- [ ] **Step 4: Write the failing integration tests for adapter capabilities**
- [ ] **Step 5: Implement adapter support**
- [ ] **Step 6: Implement bootstrap relink orchestration in the use case**
- [ ] **Step 7: Wire bootstrap and CLI output**
- [ ] **Step 8: Run focused verification**
- [ ] **Step 9: Commit `feat(sync): relink EWS events on empty mapping store`**
