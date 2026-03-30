# ticktick-ews-bridge

Local verification flow currently covers the TickTick read side only.

## What Works

- `healthcheck`
- `sync once` dry-run
- loading planned tasks from TickTick
- filtering only scheduled tasks
- printing normalized task summary to stdout

EWS write support is not implemented yet.

## Local Run

1. Copy the env template:

```bash
cp .env.example .env.local
```

2. Edit `.env.local` and set a real value for `BRIDGE_TICKTICK_ACCESS_TOKEN`.

3. Run the dry-run reader:

```bash
./scripts/run-local-sync-once.sh
```

Expected result:
- first line: `sync completed`
- next lines: one line per scheduled TickTick task in the format `<task-id> | <title> | start=<time-or-> | due=<time-or-> | <description>`

## Direct Commands

Healthcheck:

```bash
BRIDGE_SQLITE_PATH=.data/bridge.db go run ./cmd/bridge healthcheck
```

Dry-run without the helper script:

```bash
set -a
source .env.local
set +a
go run ./cmd/bridge sync once
```
