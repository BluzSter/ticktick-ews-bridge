# Phase 1 Task 2 Spec: TickTick Planned-Tasks Reader Slice

**Phase:** 1
**Task:** 2
**Status:** Implemented

## Goal

Load scheduled tasks from TickTick, normalize them into domain objects, and expose dry-run output through `sync once`.

## Delivered Behavior

- TickTick adapter uses the official OpenAPI over HTTP
- only scheduled tasks are returned into the domain
- task times are normalized during adapter mapping
- dry-run `sync once` prints normalized planned tasks to stdout

## Main Files

- `internal/domain/sync/planned_task.go`
- `internal/application/ports/outbound/ticktick/load_planned_tasks.go`
- `internal/adapters/ticktick/client.go`
- `internal/adapters/ticktick/load_planned_tasks.go`
- `tests/unit/sync/task_mapping_test.go`
- `tests/integration/ticktick/load_planned_tasks_test.go`
- `tests/component/cli_sync_once_test.go`

## Acceptance

- only scheduled TickTick tasks are loaded
- domain tasks contain normalized title, description, start, and due data
- dry-run output shows planned tasks without requiring EWS
