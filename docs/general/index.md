# TickTick EWS Bridge General Information

**Project:** One-way bridge that synchronizes scheduled TickTick tasks into Exchange calendar events through EWS.

**Current Scope:** CLI commands for `healthcheck`, `sync once`, and `worker`; TickTick task loading; EWS create/update/delete sync; SQLite mappings and sync lock; operator runbook; planned bootstrap dedup follow-up.

**Tech Stack:** Go 1.26, hexagonal architecture, TickTick OpenAPI, Exchange EWS SOAP, SQLite, Docker, systemd

**Documents:**
- `prd.md`
- `architecture.md`
- `domain.md`
- `glossary.md`
- `constraints.md`

---

## Canonical Entry Points

- `README.md` is the shortest developer-facing entry point.
- `docs/general/*.md` owns stable shared context for implemented behavior.
- `docs/runbook/ticktick-ews-bridge.md` owns operator workflows, deployment, recovery, and troubleshooting.
- `docs/specs/*.md` stores both historical task specs and future feature designs.
- `docs/plans/*.md` stores both historical task execution records and future execution plans.

## Service Modes

- `healthcheck`: validates live connectivity to both TickTick and EWS and prints `ok` on success
- `sync once`: runs one sync cycle and prints normalized task output plus create/update/delete summary
- `worker`: runs `sync once` immediately, then repeats on `BRIDGE_SYNC_INTERVAL`

## Current Runtime Status

Implemented behavior:

- TickTick planned-task loading and schedule filtering
- dry-run output when EWS is not configured
- EWS event create, update, and delete behavior
- checksum-based skip behavior for unchanged mapped tasks
- SQLite-backed mapping persistence and sync lock
- retry wrappers and structured worker logs

Planned but not implemented yet:

- bootstrap deduplication when the mapping store is empty and Exchange already contains matching events

## Phase History

Implemented historical breakdown:

- `Phase 1 Task 1` to `Phase 1 Task 2`: bootstrap and TickTick reader foundation
- `Phase 2 Task 3` to `Phase 2 Task 4`: EWS create, update, delete, and sync lock
- `Phase 3 Task 5` to `Phase 3 Task 6`: worker hardening, packaging, and runbook

Next planned work:

- `Phase 4 Task 1` to `Phase 4 Task 2`: bootstrap dedup against pre-existing Exchange events
