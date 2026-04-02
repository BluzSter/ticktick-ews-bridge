# ticktick-ews-bridge

`ticktick-ews-bridge` is a small Go service that mirrors scheduled TickTick tasks into Microsoft Exchange calendar events over EWS.

It supports:

- strict `healthcheck` against both TickTick and EWS
- `sync once` dry-run when only TickTick is configured
- create, update, delete, deterministic relink, and repair behavior in bridge mode
- SQLite-backed mapping persistence and sync locking
- `worker` mode with periodic sync, retries, and structured logs

This repository is an unofficial integration. It is not affiliated with, endorsed by, or supported by TickTick or Microsoft.

## Scope

In scope:

- one-way `TickTick -> EWS` synchronization
- scheduled TickTick tasks only
- local CLI and worker runtime
- SQLite local state for mappings and sync locking

Out of scope:

- bidirectional sync
- unscheduled tasks
- fuzzy auto-resolution for ambiguous existing Exchange meetings
- hosted control plane or web UI

## Quick Start

1. Copy the environment template.

```bash
cp .env.example .env.local
cp .env.example .env.docker.local
```

2. Fill in the required values.

- use `.env.local` for direct local `go run` commands
- use `.env.docker.local` for Docker commands
- set `BRIDGE_SQLITE_PATH=.data/bridge.db` in `.env.local`
- set `BRIDGE_SQLITE_PATH=/data/bridge.db` in `.env.docker.local`

Dry-run requires:

- `BRIDGE_SQLITE_PATH`
- `BRIDGE_TICKTICK_ACCESS_TOKEN`

Bridge mode additionally requires:

- `BRIDGE_EWS_BASE_URL`
- `BRIDGE_EWS_USERNAME`
- `BRIDGE_EWS_PASSWORD`
- `BRIDGE_EWS_MAILBOX`
- `BRIDGE_EWS_DOMAIN` only when Exchange requires `DOMAIN\\username`

3. Run one sync cycle.

```bash
./scripts/run-local-sync-once.sh
```

Expected dry-run output:

- `sync completed`
- one line per scheduled TickTick task
- `summary created=0 updated=0 deduplicated=0 deleted=0 skipped=0 ambiguous=0`

Expected bridge-mode output:

- the same planned-task lines
- `created`, `updated`, `deduplicated`, `deleted`, or `ambiguous` event lines when EWS is configured
- a summary line with the final counters

## Commands

`healthcheck`:

```bash
set -a
source .env.local
set +a
go run ./cmd/bridge healthcheck
```

- requires full TickTick and EWS configuration
- performs read-only connectivity checks
- prints `ok` on success

`sync once`:

```bash
set -a
source .env.local
set +a
go run ./cmd/bridge sync once
```

- with TickTick only: prints normalized dry-run output
- with TickTick and EWS: mutates Exchange and persists mappings in `BRIDGE_SQLITE_PATH`

`worker`:

```bash
set -a
source .env.local
set +a
go run ./cmd/bridge worker
```

- runs one sync cycle immediately
- repeats every `BRIDGE_SYNC_INTERVAL` (default `5m`)
- emits structured logs for completed and failed cycles

## Development

Requirements:

- Go `1.26.1`
- Linux or macOS development environment
- TickTick OpenAPI credentials
- Exchange/EWS access for bridge mode verification

Run the full test suite:

```bash
go test ./...
```

## Deployment

- `Dockerfile` is the primary container packaging path.
- `deploy/systemd/ticktick-ews-bridge.service` is an example `systemd` unit for self-hosted Linux deployments.
- `docs/runbook/ticktick-ews-bridge.md` is the advanced operator runbook for deployment, troubleshooting, and recovery.

## Documentation

- [docs/general/index.md](docs/general/index.md): architecture, domain, constraints, and project background
- [docs/runbook/ticktick-ews-bridge.md](docs/runbook/ticktick-ews-bridge.md): operator and deployment procedures
- [CHANGELOG.md](CHANGELOG.md): release notes and initial OSS release scope
- [CONTRIBUTING.md](CONTRIBUTING.md): contribution workflow
- [SECURITY.md](SECURITY.md): security reporting process

Historical engineering records remain under `docs/specs/` and `docs/plans/`, but they are not required for onboarding or day-to-day use.

## Known Limitations

- The service depends on local SQLite state for idempotent update and delete behavior.
- `healthcheck` is intentionally stricter than dry-run sync and requires full EWS configuration.
- Ambiguous pre-existing Exchange matches are reported and skipped; the bridge does not auto-resolve them.
- The project is pre-`1.0` and does not yet promise stable integration contracts.
