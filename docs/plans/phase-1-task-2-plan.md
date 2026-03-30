# Phase 1 Task 2 Plan: TickTick Planned-Tasks Reader Slice

**Phase:** 1
**Task:** 2
**Related Spec:** `docs/specs/phase-1-task-2-spec.md`
**Depends on:** `docs/plans/phase-1-task-1-plan.md`
**Context:** Shared repo context lives in `docs/general/*.md`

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
- only scheduled TickTick tasks are returned
- domain task contains title, description, start, and due date-time
- dry-run prints normalized tasks
