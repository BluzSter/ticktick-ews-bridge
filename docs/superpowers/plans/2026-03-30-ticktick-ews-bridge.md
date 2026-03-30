# TickTick EWS Bridge Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Build a Go service that synchronizes scheduled TickTick tasks into Exchange on-prem calendar events via EWS.

**Architecture:** The service is a one-way `TickTick -> EWS` sync worker built with hexagonal boundaries. TickTick, EWS, state persistence, and observability are isolated behind outbound ports; the application layer owns sync orchestration only.

**Tech Stack:** Go, TickTick official OpenAPI over `net/http` with `golang.org/x/oauth2`, EWS SOAP over NTLM using `github.com/Azure/go-ntlmssp` plus `net/http` and `encoding/xml`, SQLite state store via `database/sql` and `modernc.org/sqlite`, structured logging, metrics.

---

## C4

### L3

```text
[Scheduler/CLI]
    -> [Sync Application]
    -> [TickTick Adapter]
    -> [EWS Adapter]
    -> [State Store]
    -> [Metrics/Logs]
```

### L4

```text
cmd/bridge
internal/domain/sync
internal/application/usecase/sync-planned-tasks
internal/application/ports/inbound
internal/application/ports/outbound/ticktick
internal/application/ports/outbound/ews
internal/application/ports/outbound/state
internal/adapters/runtime
internal/adapters/ticktick
internal/adapters/ews
internal/adapters/store
internal/adapters/observability
```

## Summary

v1 scope:
- one-way sync from TickTick into Exchange on-prem
- target object in Exchange: calendar events
- only tasks scheduled on a date in TickTick calendar are eligible
- synced fields: title, description, date+time
- sync cadence: every 5 minutes
- updates are applied in place; removed/unscheduled source tasks cancel or delete the EWS event

Key assumptions:
- EWS auth is NTLM
- timezone is configurable and normalized before entering application layer
- idempotency is guaranteed by a persisted task-to-event mapping store
- each completed task is merged back into `main` immediately after verification, before work starts on the next task

Implementation libraries fixed for v1:
- TickTick adapter: `net/http` + `golang.org/x/oauth2`, with request/response models owned inside `internal/adapters/ticktick`
- EWS adapter: `github.com/Azure/go-ntlmssp` + `net/http` + `encoding/xml`, with SOAP envelopes owned inside `internal/adapters/ews`
- State store: `database/sql` + `modernc.org/sqlite`, with schema owned inside `internal/adapters/store`
- Logging/metrics: standard structured logger and Prometheus-compatible metrics library chosen during bootstrap, without changing core port contracts

## Planned File Structure

Core service:
- Create: `cmd/bridge/main.go`
- Create: `internal/bootstrap/bootstrap.go`
- Create: `internal/bootstrap/config/config.go`
- Create: `internal/bootstrap/config/validate.go`

Domain:
- Create: `internal/domain/sync/planned_task.go`
- Create: `internal/domain/sync/calendar_event.go`
- Create: `internal/domain/sync/mapping.go`
- Create: `internal/domain/sync/checksum.go`

Application:
- Create: `internal/application/ports/inbound/sync_runner.go`
- Create: `internal/application/ports/outbound/ticktick/load_planned_tasks.go`
- Create: `internal/application/ports/outbound/ews/upsert_calendar_event.go`
- Create: `internal/application/ports/outbound/ews/cancel_calendar_event.go`
- Create: `internal/application/ports/outbound/state/mapping_store.go`
- Create: `internal/application/ports/outbound/state/sync_lock.go`
- Create: `internal/application/usecase/sync-planned-tasks/service.go`

Adapters:
- Create: `internal/adapters/ticktick/client.go`
- Create: `internal/adapters/ticktick/load_planned_tasks.go`
- Create: `internal/adapters/ews/client.go`
- Create: `internal/adapters/ews/upsert_calendar_event.go`
- Create: `internal/adapters/ews/cancel_calendar_event.go`
- Create: `internal/adapters/store/sqlite_mapping_store.go`
- Create: `internal/adapters/store/sqlite_sync_lock.go`
- Create: `internal/adapters/observability/logger.go`
- Create: `internal/adapters/observability/metrics.go`

Tests and fixtures:
- Create: `tests/unit/config_validate_test.go`
- Create: `tests/unit/sync/checksum_test.go`
- Create: `tests/unit/sync/task_mapping_test.go`
- Create: `tests/integration/ticktick/load_planned_tasks_test.go`
- Create: `tests/integration/ews/upsert_calendar_event_test.go`
- Create: `tests/integration/store/sqlite_mapping_store_test.go`
- Create: `tests/component/cli_bootstrap_test.go`
- Create: `tests/component/cli_sync_once_test.go`
- Create: `tests/component/worker_healthcheck_test.go`
- Create: `tests/fixtures/ticktick/*.json`
- Create: `tests/fixtures/ews/*.xml`

Ops/docs:
- Create: `docs/runbook/ticktick-ews-bridge.md`
- Create: `.env.example`
- Create: `Dockerfile`

## Phase 1: Foundation

### Task 1: Bootstrap runnable service skeleton

**Files:**
- Create: `cmd/bridge/main.go`
- Create: `internal/bootstrap/bootstrap.go`
- Create: `internal/bootstrap/config/config.go`
- Create: `internal/bootstrap/config/validate.go`
- Create: `internal/application/ports/inbound/sync_runner.go`
- Test: `tests/unit/config_validate_test.go`
- Test: `tests/component/cli_bootstrap_test.go`

- [x] **Step 1: Write failing unit tests for config validation**
- [x] **Step 2: Run unit tests to verify missing required settings fail**
- [x] **Step 3: Implement config schema and validation**
- [x] **Step 4: Write failing component smoke test for CLI bootstrap and `healthcheck`**
- [x] **Step 5: Add CLI commands `sync once`, `worker`, `healthcheck`**
- [x] **Step 6: Wire bootstrap and structured logger**
- [x] **Step 7: Run unit and component tests**
- [x] **Step 8: Commit `feat(bootstrap): add service skeleton and config`**

**Acceptance:**
- Service starts with valid config
- `healthcheck` returns success
- `sync once` can run with fake adapters without panicking

### Task 2: TickTick planned-tasks reader slice

**Files:**
- Create: `internal/domain/sync/planned_task.go`
- Create: `internal/application/ports/outbound/ticktick/load_planned_tasks.go`
- Create: `internal/adapters/ticktick/client.go`
- Create: `internal/adapters/ticktick/load_planned_tasks.go`
- Test: `tests/unit/sync/task_mapping_test.go`
- Test: `tests/integration/ticktick/load_planned_tasks_test.go`
- Test: `tests/component/cli_sync_once_test.go`
- Test: `tests/fixtures/ticktick/planned_tasks.json`

- [x] **Step 1: Write failing unit tests for TickTick payload to domain mapping and scheduled-task filtering**
- [x] **Step 2: Add domain model `PlannedTask` with normalized date-time fields**
- [x] **Step 3: Implement TickTick client auth/session flow**
- [x] **Step 3a: Build TickTick HTTP client on `net/http` + `golang.org/x/oauth2` against official OpenAPI endpoints**
- [x] **Step 4: Implement adapter filtering only scheduled calendar tasks**
- [x] **Step 5: Write failing integration test for TickTick adapter against fixture-backed HTTP boundary**
- [x] **Step 6: Normalize timezone and map external payloads inside adapter**
- [x] **Step 7: Write failing component test for `sync once` dry-run through the CLI**
- [x] **Step 8: Expose dry-run output from `sync once`**
- [x] **Step 9: Run unit, integration, and component tests**
- [x] **Step 10: Commit `feat(ticktick): load planned tasks for sync`**

**Acceptance:**
- Only scheduled TickTick tasks are returned
- Domain task contains title, description, start/end date-time
- Dry-run prints normalized tasks

## Phase 2: End-to-End Sync

### Task 3: Initial EWS event creation slice

**Files:**
- Create: `internal/domain/sync/calendar_event.go`
- Create: `internal/domain/sync/mapping.go`
- Create: `internal/application/ports/outbound/ews/upsert_calendar_event.go`
- Create: `internal/application/ports/outbound/state/mapping_store.go`
- Create: `internal/application/usecase/sync-planned-tasks/service.go`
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
- New scheduled task creates one EWS calendar event
- Mapping is stored after successful sync
- Re-running with same state does not create duplicates

### Task 4: Upsert and delete/cancel slice

**Files:**
- Create: `internal/domain/sync/checksum.go`
- Create: `internal/application/ports/outbound/ews/cancel_calendar_event.go`
- Create: `internal/application/ports/outbound/state/sync_lock.go`
- Create: `internal/adapters/ews/cancel_calendar_event.go`
- Create: `internal/adapters/store/sqlite_sync_lock.go`
- Modify: `internal/application/usecase/sync-planned-tasks/service.go`
- Modify: `internal/adapters/store/sqlite_mapping_store.go`
- Test: `tests/unit/sync/checksum_test.go`
- Test: `tests/integration/store/sqlite_mapping_store_test.go`
- Test: `tests/integration/ews/upsert_calendar_event_test.go`
- Test: `tests/component/cli_sync_once_test.go`

- [x] **Step 1: Write failing unit tests for checksum and change detection rules**
- [x] **Step 2: Write failing component tests for update, unchanged idempotent re-run, and delete/cancel through `sync once`**
- [x] **Step 3: Add checksum comparison to detect meaningful TickTick changes**
- [x] **Step 4: Update existing EWS event when mapped task changed**
- [x] **Step 5: Mark unseen mappings and cancel/delete orphaned EWS events**
- [x] **Step 6: Write failing integration tests for SQLite lock and mapping state transitions**
- [x] **Step 7: Add sync lock to prevent overlapping runs**
- [x] **Step 8: Run unit, integration, and component tests**
- [x] **Step 9: Commit `feat(sync): upsert and cancel removed events`**

**Acceptance:**
- Title/description/time changes update the same EWS event
- Missing or unscheduled source task cancels/deletes mapped EWS event
- Concurrent sync runs do not overlap

## Phase 3: Production Hardening

### Task 5: Worker mode, observability, and failure handling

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
- Worker runs periodic sync every 5 minutes
- Partial failures are logged and surfaced in metrics
- Successful and failed cycles are distinguishable operationally

### Task 6: Packaging and runbook

**Files:**
- Create: `Dockerfile`
- Create: `.env.example`
- Create: `docs/runbook/ticktick-ews-bridge.md`
- Optionally create: `deploy/systemd/ticktick-ews-bridge.service`
- Test: startup smoke via container command

- [x] **Step 1: Add deployment packaging for local/prod-like environments**
- [x] **Step 2: Document required secrets and config variables**
- [x] **Step 3: Document first-run validation and troubleshooting**
- [x] **Step 4: Validate container/service startup with example config**
- [x] **Step 5: Commit `docs(runbook): add deployment and operations guide`**

**Acceptance:**
- Operator can configure TickTick and EWS credentials
- Operator can run first sync and verify expected EWS event creation
- Runbook covers failure recovery and troubleshooting basics

## Test Plan

Unit:
- config validation
- TickTick payload-to-domain mapping and scheduled-task filtering
- checksum/idempotency logic
- update/delete change detection rules

Integration:
- TickTick HTTP client against fixture-backed HTTP boundary
- EWS SOAP request/response handling via XML fixtures and NTLM transport wiring
- SQLite mapping store and sync lock behavior with real SQLite
- outbound retry behavior at adapter boundaries

Component:
- `healthcheck` succeeds through the public CLI entrypoint
- `sync once --dry-run` returns only scheduled TickTick tasks
- `sync once` creates an EWS event for a new scheduled task
- repeated unchanged `sync once` run creates no duplicate events
- changed title/description/time updates the same EWS event
- unschedule or delete source task cancels/deletes the mapped EWS event
- `worker` runs periodic sync and surfaces health correctly

## Defaults and Assumptions

- Direction is one-way from TickTick into EWS
- Exchange target is calendar events, not Exchange Tasks
- v1 ignores subtasks, attachments, tags, recurrence metadata, and reminders
- Only tasks visible as scheduled in TickTick calendar are in scope
- Sync cadence is every 5 minutes
- Exchange auth uses NTLM
- TickTick integration uses the official HTTP API via `net/http` + `golang.org/x/oauth2`; no third-party TickTick SDK is planned
- EWS integration uses `github.com/Azure/go-ntlmssp` with SOAP marshaling in the adapter; no third-party EWS SDK is planned for v1
- Local mapping store is SQLite for v1 and is not abstracted behind alternative storage implementations beyond the application port boundary
- Each completed task is verified, merged into `main`, and only then implementation stops for explicit user confirmation before continuing to the next task
