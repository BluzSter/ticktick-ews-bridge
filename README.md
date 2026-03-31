# ticktick-ews-bridge

`ticktick-ews-bridge` is a one-way bridge from scheduled TickTick tasks to Exchange calendar events over EWS.

The current implementation supports:

- strict `healthcheck` against both TickTick and EWS
- `sync once` dry-run when only TickTick is configured
- end-to-end create, update, and delete sync when EWS is configured
- deterministic relink of tasks without active mappings to pre-existing EWS meetings when there is exactly one strong candidate
- explicit `ambiguous` handling when more than one strong candidate exists
- SQLite-backed task-to-event mappings and sync lock
- `worker` mode with periodic sync, retries, structured cycle logs, and in-memory outcome counters

## Documentation Map

- General project docs: [docs/general/index.md](docs/general/index.md)
- Operator procedures: [docs/runbook/ticktick-ews-bridge.md](docs/runbook/ticktick-ews-bridge.md)
- Delivery breakdown through phase 4: [docs/plans/phase-1-task-1-plan.md](docs/plans/phase-1-task-1-plan.md) through [docs/plans/phase-4-task-2-plan.md](docs/plans/phase-4-task-2-plan.md)
- Phase 4 implementation notes: [docs/specs/phase-4-task-1-spec.md](docs/specs/phase-4-task-1-spec.md), [docs/specs/phase-4-task-2-spec.md](docs/specs/phase-4-task-2-spec.md)

## Quick Start

1. Copy the env template.

```bash
cp .env.example .env.local
```

2. Edit `.env.local`.

Minimum for meaningful dry-run:

- `BRIDGE_SQLITE_PATH`
- `BRIDGE_TICKTICK_ACCESS_TOKEN`

Add the full EWS block for bridge mode:

- `BRIDGE_EWS_BASE_URL`
- `BRIDGE_EWS_USERNAME`
- `BRIDGE_EWS_PASSWORD`
- `BRIDGE_EWS_MAILBOX`
- `BRIDGE_EWS_DOMAIN` only if Exchange requires `DOMAIN\\username`

3. Run one sync cycle.

```bash
./scripts/run-local-sync-once.sh
```

Expected dry-run output:

- `sync completed`
- one line per scheduled TickTick task in the format `<task-id> | <title> | start=<time-or-> | due=<time-or-> | <description>`
- `summary created=0 updated=0 deduplicated=0 deleted=0 skipped=0 ambiguous=0`

Expected bridge-mode output:

- the same planned-task lines
- additional `created`, `updated`, `deduplicated`, `deleted`, or `ambiguous` lines for EWS decisions
- a summary line such as `summary created=0 updated=0 deduplicated=1 deleted=0 skipped=0 ambiguous=0`

## Direct Commands

`healthcheck`:

```bash
set -a
source .env.local
set +a
go run ./cmd/bridge healthcheck
```

Behavior:

- requires `BRIDGE_TICKTICK_ACCESS_TOKEN`
- requires `BRIDGE_EWS_BASE_URL`, `BRIDGE_EWS_USERNAME`, `BRIDGE_EWS_PASSWORD`, and `BRIDGE_EWS_MAILBOX`
- performs real read-only connectivity checks against TickTick and EWS
- prints `ok` on success

`sync once`:

```bash
set -a
source .env.local
set +a
go run ./cmd/bridge sync once
```

Behavior:

- with TickTick only: reads planned tasks and prints normalized dry-run output
- with TickTick + EWS: creates, updates, relinks, repairs missing mapped events, or skips Exchange events and persists mappings in `BRIDGE_SQLITE_PATH`

`worker`:

```bash
set -a
source .env.local
set +a
go run ./cmd/bridge worker
```

Behavior:

- runs one sync cycle immediately
- repeats every `BRIDGE_SYNC_INTERVAL`, which defaults to `5m`
- emits structured logs for completed and failed cycles, including `deduplicated` and `ambiguous` counts

Deployment details, recovery steps, and troubleshooting commands are in [docs/runbook/ticktick-ews-bridge.md](docs/runbook/ticktick-ews-bridge.md).
