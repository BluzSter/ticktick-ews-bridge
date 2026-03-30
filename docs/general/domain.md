# Domain

## Core Entities

- `PlannedTask`: normalized scheduled TickTick task with title, description, start time, due time, and project identity.
- `CalendarEventRef`: EWS event identifier and change key returned by Exchange.
- `Mapping`: persistent relation between one TickTick task ID and one EWS event identity, plus checksum and lifecycle timestamps.
- `Checksum`: deterministic fingerprint of sync-relevant TickTick fields used to detect whether an existing mapping can be skipped.

## Sync Lifecycle

1. Load projects and project task data from TickTick.
2. Keep only scheduled tasks and normalize their timestamps.
3. For each task:
   - if there is no EWS configuration, print dry-run output only
   - if there is a mapping with the same checksum, mark it as seen and skip mutation
   - if there is no usable mapping or the checksum changed, create or update the EWS event
4. After processing current tasks, delete or cancel mapped EWS events that are no longer scheduled in TickTick.
5. Persist mapping timestamps and emit a summary.

## Domain Rules

- The bridge is one-way only: TickTick is the source of truth.
- Only scheduled tasks are sync candidates.
- A persisted mapping controls idempotency for update and delete behavior.
- Missing EWS configuration downgrades sync to read-only dry-run, but `healthcheck` still requires full EWS configuration.
- The worker repeatedly executes the same domain behavior as `sync once`; it adds scheduling, logging, and failure metrics around it.

## Planned Extension

Planned documents under `docs/specs/*.md` and `docs/plans/*.md` describe a future bootstrap dedup mode for relinking tasks to pre-existing Exchange events when the mapping store is empty. That behavior is not part of the current runtime.
