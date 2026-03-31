# TickTick EWS Bridge General Information

**Project:** One-way bridge that synchronizes scheduled TickTick tasks into Exchange calendar events through EWS.

**Current Scope:** CLI commands for `healthcheck`, `sync once`, and `worker`; TickTick task loading; EWS create/update/delete sync; deterministic relink of unmapped tasks to pre-existing EWS events; SQLite mappings and sync lock; operator runbook.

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
- `sync once`: runs one sync cycle and prints normalized task output plus create/update/deduplicated/delete/skip/ambiguity summary
- `worker`: runs `sync once` immediately, then repeats on `BRIDGE_SYNC_INTERVAL`

## Current Runtime Status

Implemented behavior:

- TickTick planned-task loading and schedule filtering
- dry-run output when EWS is not configured
- EWS event create, update, and delete behavior
- deterministic relink for tasks without active mappings when Exchange contains one strong candidate
- ambiguity handling for multiple strong candidates without mutating EWS
- checksum-based skip behavior for unchanged mapped tasks
- SQLite-backed mapping persistence and sync lock
- retry wrappers plus worker logs and metrics for `created`, `updated`, `deduplicated`, `deleted`, `skipped`, and `ambiguous`

## Phase History

Implemented historical breakdown:

- `Phase 1 Task 1` to `Phase 1 Task 2`: bootstrap and TickTick reader foundation
- `Phase 2 Task 3` to `Phase 2 Task 4`: EWS create, update, delete, and sync lock
- `Phase 3 Task 5` to `Phase 3 Task 6`: worker hardening, packaging, and runbook
- `Phase 4 Task 1` to `Phase 4 Task 2`: deterministic relink, fallback handling, and shared visibility for pre-existing Exchange events
