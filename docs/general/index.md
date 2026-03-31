# TickTick EWS Bridge General Information

**Project:** One-way bridge that synchronizes scheduled TickTick tasks into Exchange calendar events through EWS.

**Current Scope:** CLI commands for `healthcheck`, `sync once`, and `worker`; TickTick task loading; EWS create/update/delete sync; deterministic relink of unmapped tasks to pre-existing EWS events; SQLite mappings and sync lock; operator runbook.

**Tech Stack:** Go 1.26.1, hexagonal architecture, TickTick OpenAPI, Exchange EWS SOAP, SQLite, Docker, systemd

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
- `docs/runbook/ticktick-ews-bridge.md` owns advanced operator workflows, deployment, recovery, and troubleshooting.
- `CHANGELOG.md` owns public release notes.
- `docs/specs/*.md` and `docs/plans/*.md` are archival engineering records, not primary onboarding material.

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

## Support Baseline

- Supported runtime baseline: Go `1.26.1`, local SQLite state, Docker-first packaging, and self-hosted Linux deployment.
- Bridge mode requires working credentials for both TickTick OpenAPI and Exchange EWS.
- The project is pre-`1.0`; compatibility between early releases may change when operational feedback requires it.
- This repository is an unofficial integration and is not vendor-supported by TickTick or Microsoft.

## Historical Records

- `docs/specs/` contains historical design notes for delivered work.
- `docs/plans/` contains historical execution plans.
- These files remain public for maintainers and contributors who want extra implementation context, but they are not required to use or operate the project.
