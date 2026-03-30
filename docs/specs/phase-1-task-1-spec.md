# Phase 1 Task 1 Spec: Bootstrap Runnable Service Skeleton

**Phase:** 1
**Task:** 1
**Status:** Implemented

## Goal

Create the initial runnable CLI service with validated config, public commands, and bootstrap wiring.

## Delivered Behavior

- `cmd/bridge` exposes `healthcheck`, `sync once`, and `worker`
- environment config is loaded and validated from `BRIDGE_*`
- the application can be started with injected dependencies for tests
- `sync once` can complete with noop dependencies without panicking
- strict `healthcheck` configuration validation exists before integration wiring

## Main Files

- `cmd/bridge/main.go`
- `internal/bootstrap/bootstrap.go`
- `internal/bootstrap/config/config.go`
- `internal/bootstrap/config/validate.go`
- `internal/application/ports/inbound/sync_runner.go`
- `tests/unit/config_validate_test.go`
- `tests/component/cli_bootstrap_test.go`

## Acceptance

- service starts with valid config
- `healthcheck` returns success when both integrations are reachable
- `sync once` remains callable through the public CLI entrypoint
