# ticktick-ews-bridge

Local verification flow now covers both:
- TickTick read-only dry-run
- end-to-end TickTick to EWS event sync with SQLite state

## What Works

- `healthcheck`
- `sync once` dry-run
- loading planned tasks from TickTick
- filtering only scheduled tasks
- printing normalized task summary to stdout
- creating EWS calendar events for new scheduled tasks
- updating the same EWS event when the TickTick task changes
- deleting the mapped EWS event when the TickTick task disappears from the TickTick schedule
- preventing overlapping sync cycles with a SQLite-backed sync lock
- `worker` mode with periodic sync, retries, and structured cycle logs

## Local Run

1. Copy the env template:

```bash
cp .env.example .env.local
```

2. Edit `.env.local`.

For read-only dry-run, only `BRIDGE_TICKTICK_ACCESS_TOKEN` is required.

For end-to-end bridge mode, set the full EWS block as well:
- `BRIDGE_EWS_BASE_URL`
- `BRIDGE_EWS_USERNAME`
- `BRIDGE_EWS_PASSWORD`
- `BRIDGE_EWS_DOMAIN`
- `BRIDGE_EWS_MAILBOX`

3. Run the bridge:

```bash
./scripts/run-local-sync-once.sh
```

Expected result in dry-run mode:
- first line: `sync completed`
- next lines: one line per scheduled TickTick task in the format `<task-id> | <title> | start=<time-or-> | due=<time-or-> | <description>`
- summary line: `summary created=0 updated=0 deleted=0 skipped=0`

Expected result in EWS bridge mode:
- the same planned-task lines
- one line per created, updated, or deleted EWS event
- summary line such as `summary created=1 updated=0 deleted=0 skipped=0`

## Direct Commands

Healthcheck:

```bash
BRIDGE_SQLITE_PATH=.data/bridge.db go run ./cmd/bridge healthcheck
```

Direct `sync once` run:

```bash
set -a
source .env.local
set +a
go run ./cmd/bridge sync once
```

When EWS variables are absent, this stays in read-only dry-run mode.
When EWS variables are present, it performs the create/update/delete sync against Exchange EWS and persists mappings in `BRIDGE_SQLITE_PATH`.

Worker mode:

```bash
set -a
source .env.local
set +a
go run ./cmd/bridge worker
```

Container and service deployment details are in [docs/runbook/ticktick-ews-bridge.md](/Users/lmboltenkov/Documents/startup/ticktick-ews-bridge/.worktrees/phase3-production-hardening/docs/runbook/ticktick-ews-bridge.md).
