# PRD

## Objective

Synchronize scheduled TickTick tasks into Exchange calendar events with a small local service that can run either on demand or continuously.

## Primary Users

- Individual operator or developer running the bridge locally
- Small self-hosted deployment that wants scheduled TickTick tasks mirrored into Exchange
- Maintainer extending the sync logic or hardening operations

## User Jobs

- verify that TickTick and EWS credentials work before enabling sync
- inspect upcoming scheduled tasks without mutating Exchange
- create Exchange events for new scheduled tasks
- update the same Exchange event when the TickTick task changes
- remove the mapped Exchange event when the TickTick task disappears from the schedule
- run the bridge continuously without overlapping cycles

## Current Scope

In scope today:

- one-way `TickTick -> EWS` sync only
- scheduled tasks only
- CLI commands `healthcheck`, `sync once`, and `worker`
- SQLite mapping persistence and sync lock
- retries and structured logs in worker mode

Out of scope today:

- bi-directional sync
- syncing unscheduled tasks
- web UI or remote control plane
- fuzzy deduplication against pre-existing Exchange events

## Success Criteria

- dry-run shows normalized planned tasks without requiring EWS configuration
- bridge mode produces deterministic create/update/delete behavior
- repeated runs do not recreate unchanged mapped events
- worker mode continues running periodic cycles and surfaces failures via logs
- operator documentation matches the implemented command and config behavior
