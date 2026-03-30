# Phase 1 Task 1 Plan: Bootstrap Runnable Service Skeleton

**Phase:** 1
**Task:** 1
**Related Spec:** `docs/specs/phase-1-task-1-spec.md`
**Depends on:** None
**Context:** Shared repo context lives in `docs/general/*.md`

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
- service starts with valid config
- `healthcheck` returns success
- `sync once` can run with fake adapters without panicking
