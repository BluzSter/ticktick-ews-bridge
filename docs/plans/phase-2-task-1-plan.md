# Phase 2 Task 1 Plan: Initial EWS Event Creation Slice

**Phase:** 2
**Task:** 1
**Related Spec:** `docs/specs/phase-2-task-1-spec.md`
**Depends on:** `docs/plans/phase-1-task-2-plan.md`
**Context:** Shared repo context lives in `docs/general/*.md`

**Files:**
- Create: `internal/domain/sync/calendar_event.go`
- Create: `internal/domain/sync/mapping.go`
- Create: `internal/application/ports/outbound/ews/upsert_calendar_event.go`
- Create: `internal/application/ports/outbound/state/mapping_store.go`
- Create: `internal/application/usecase/synconce/service.go`
- Create: `internal/application/usecase/reconcileplannedtask/service.go`
- Create: `internal/adapters/ews/client.go`
- Create: `internal/adapters/ews/upsert_calendar_event.go`
- Create: `internal/adapters/store/sqlite_mapping_store.go`
- Test: `tests/integration/ews/upsert_calendar_event_test.go`
- Test: `tests/integration/store/sqlite_mapping_store_test.go`
- Test: `tests/component/cli_sync_once_test.go`

- [x] **Step 1: Write failing component test for creating a new EWS event from a new scheduled TickTick task through `sync once`**
- [x] **Step 2: Add outbound ports for EWS upsert and mapping persistence**
- [x] **Step 3: Implement sync use case create path**
- [x] **Step 4: Implement EWS NTLM client with `github.com/Azure/go-ntlmssp` and SOAP envelopes on `encoding/xml`**
- [x] **Step 4a: Implement event create adapter without introducing a third-party EWS SDK**
- [x] **Step 5: Write failing integration tests for EWS adapter and SQLite mapping store**
- [x] **Step 6: Persist TickTick-to-EWS mapping after successful create**
- [x] **Step 7: Return operator-visible sync summary**
- [x] **Step 8: Run component and integration tests**
- [x] **Step 9: Commit `feat(sync): create EWS events for new planned tasks`**

**Acceptance:**
- new scheduled task creates one EWS calendar event
- mapping is stored after successful sync
- re-running with same state does not create duplicates
