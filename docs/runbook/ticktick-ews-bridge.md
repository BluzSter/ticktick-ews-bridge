# TickTick EWS Bridge Runbook

This runbook is for operators who already know the project basics. Start with `README.md` for installation, scope, and contributor-facing links.

## Purpose

`ticktick-ews-bridge` synchronizes scheduled TickTick tasks into Exchange on-prem calendar events through EWS.

Direction:
- source: TickTick
- target: Exchange Calendar through EWS

Behavior:
- new scheduled TickTick task -> create EWS calendar event
- changed title, description, start, or due time -> update the same EWS event
- scheduled task without an active mapping and one strong Exchange candidate -> relink and update that existing EWS event
- scheduled task without an active mapping and multiple strong Exchange candidates -> report `ambiguous` and skip mutation for that task
- removed or unscheduled TickTick task -> delete the mapped EWS event
- repeated unchanged sync -> verify the mapped EWS event still exists, then skip without duplicates
- unchanged mapped task with a missing EWS event -> repair through relink-or-create instead of blindly skipping

For shared product and architecture context, see `docs/general/index.md`.

## Configuration

Required in all modes:
- `BRIDGE_SQLITE_PATH`: local SQLite file used for mappings and sync lock
- `BRIDGE_TICKTICK_ACCESS_TOKEN`: OAuth access token for TickTick OpenAPI

Optional runtime settings:
- `BRIDGE_APP_ENV`: default `development`
- `BRIDGE_LOG_LEVEL`: default `info`
- `BRIDGE_SYNC_INTERVAL`: default `5m`
- `BRIDGE_TICKTICK_BASE_URL`: default `https://api.ticktick.com/open/v1`

Required for EWS bridge mode:
- `BRIDGE_EWS_BASE_URL`
- `BRIDGE_EWS_USERNAME`
- `BRIDGE_EWS_PASSWORD`
- `BRIDGE_EWS_MAILBOX`

Optional for EWS bridge mode:
- `BRIDGE_EWS_DOMAIN`: only when Exchange requires `DOMAIN\username`

## Operating Modes

Read-only dry-run:
- configure only TickTick variables
- run `bridge sync once`
- verify that scheduled tasks are printed to stdout

Bridge mode:
- configure both TickTick and EWS variables
- run `bridge sync once`
- verify created, updated, deduplicated, deleted, skipped, and ambiguous summary lines
- note that an unchanged mapped task may still produce `created` or `deduplicated` if its mapped EWS event was removed outside the bridge

Worker mode:
- run `bridge worker`
- the process executes one sync cycle immediately, then repeats every `BRIDGE_SYNC_INTERVAL`
- partial failures are logged and the next cycle continues
- worker uses the same sync semantics as `sync once`

## Local Start

```bash
cp .env.example .env.local
set -a
source .env.local
set +a
go run ./cmd/bridge healthcheck
go run ./cmd/bridge sync once
```

Expected dry-run output:
- `sync completed`
- one line per scheduled TickTick task
- `summary created=0 updated=0 deduplicated=0 deleted=0 skipped=0 ambiguous=0`

Expected bridge-mode output:
- `sync completed`
- task lines
- created, updated, deduplicated, deleted, or ambiguous event lines
- summary line with non-zero counters as appropriate

## Docker Deployment

Build image:

```bash
docker build -t ticktick-ews-bridge:local .
```

Docker env file:
- create `.env.docker.local` from `.env.example`
- fill in the same required TickTick and EWS values as for local execution
- set `BRIDGE_SQLITE_PATH=/data/bridge.db`

Run one healthcheck:

```bash
docker run --rm \
  --env-file .env.docker.local \
  ticktick-ews-bridge:local healthcheck
```

Expected result:
- stdout: `ok`
- exit code `0` only when both TickTick and EWS are configured and reachable

`healthcheck` is strict:
- it requires `BRIDGE_TICKTICK_ACCESS_TOKEN`
- it requires `BRIDGE_EWS_BASE_URL`, `BRIDGE_EWS_USERNAME`, `BRIDGE_EWS_PASSWORD`, and `BRIDGE_EWS_MAILBOX`
- it performs a read-only connectivity check against TickTick and EWS
- it exits non-zero if config is incomplete or either dependency is unavailable

Run one sync:

```bash
docker run --rm \
  --env-file .env.docker.local \
  -v "$(pwd)/.data:/data" \
  ticktick-ews-bridge:local sync once
```

Run worker:

```bash
docker run -d \
  --name ticktick-ews-bridge \
  --restart unless-stopped \
  --env-file .env.docker.local \
  -v "$(pwd)/.data:/data" \
  ticktick-ews-bridge:local worker
```

## systemd Deployment

Use the example unit file [ticktick-ews-bridge.service](../../deploy/systemd/ticktick-ews-bridge.service) and store env vars in `/etc/ticktick-ews-bridge.env`.

Install:

```bash
sudo cp deploy/systemd/ticktick-ews-bridge.service /etc/systemd/system/
sudo systemctl daemon-reload
sudo systemctl enable --now ticktick-ews-bridge.service
```

Inspect:

```bash
systemctl status ticktick-ews-bridge.service
journalctl -u ticktick-ews-bridge.service -f
```

## First-Run Validation

1. Run `healthcheck`.
2. Run `sync once` in dry-run mode and confirm scheduled tasks are visible.
3. Enable EWS variables and run `sync once` again.
4. Confirm one expected event appears in the target Exchange calendar, or the summary reports `deduplicated=1` if the meeting already existed.
5. Run `sync once` a second time and confirm no duplicate event is created.
6. Change the TickTick task title or time and rerun `sync once`.
7. Confirm the same EWS event is updated.
8. Remove the task schedule or delete the task in TickTick and rerun `sync once`.
9. Confirm the mapped EWS event is removed.

## Failure Recovery

TickTick auth failure:
- regenerate the OAuth access token
- update `BRIDGE_TICKTICK_ACCESS_TOKEN`
- rerun `sync once`

EWS auth failure:
- verify `BRIDGE_EWS_BASE_URL`, `BRIDGE_EWS_USERNAME`, `BRIDGE_EWS_PASSWORD`, and `BRIDGE_EWS_MAILBOX`
- add `BRIDGE_EWS_DOMAIN` only if Exchange requires it

Update request fails after the first successful create:
- verify that the service is running the latest build with the fixed `UpdateItem` request shape
- rerun `sync once`

SQLite lock errors:
- ensure only one worker process uses the same `BRIDGE_SQLITE_PATH`
- stop duplicate workers

Unexpected duplicate events:
- check whether the SQLite database was deleted or replaced
- check whether the pre-existing Exchange meeting still matches TickTick strongly enough on `title + start + due` or `title + start + description`
- if the meeting was edited manually so that no strong match exists, manual cleanup or manual alignment may still be required before rerunning

Mapped task is skipped but no longer exists in EWS:
- this should no longer happen on the current implementation because unchanged mappings are verified against EWS before skip
- if it still happens, verify the service is running the latest build and rerun `sync once`
- if the problem persists, inspect the mapping row in SQLite and the EWS event id used by that row

Ambiguous relink result:
- inspect the printed `ambiguous task_id=...` line and the final `ambiguous=<n>` summary counter
- locate the competing meetings in Exchange and keep only the correct one, or edit them so that only one strong candidate remains
- rerun `sync once` after the conflict is resolved

## Troubleshooting

Useful commands:

```bash
go test ./...
go run ./cmd/bridge healthcheck
go run ./cmd/bridge sync once
```

Log signals to look for:
- `worker cycle completed`
- `worker cycle failed`
- `retrying outbound operation`

Important local state:
- SQLite mappings and sync lock live at `BRIDGE_SQLITE_PATH`
