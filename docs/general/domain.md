# Domain

## Core Entities

- `PlannedTask`: normalized scheduled TickTick task with title, description, start time, due time, and project identity.
- `CalendarEventRef`: EWS event identifier and change key returned by Exchange.
- `CalendarEventCandidate`: EWS event snapshot used for deterministic relink matching before a mapping exists.
- `Mapping`: persistent relation between one TickTick task ID and one EWS event identity, plus checksum and lifecycle timestamps.
- `Checksum`: deterministic fingerprint of sync-relevant TickTick fields used to detect whether an existing mapping can be skipped.

## Sync Lifecycle

1. Load projects and project task data from TickTick.
2. Keep only scheduled tasks and normalize their timestamps.
3. For each task:
   - if there is no EWS configuration, print dry-run output only
   - if there is an active mapping with the same checksum, verify that the mapped EWS event still exists
   - if the unchanged mapped event still exists, mark it as seen, refresh the stored change key if needed, and skip mutation
   - if the unchanged mapped event no longer exists, fall back to deterministic relink or create repair flow
   - if there is an active mapping and the checksum changed, update the mapped EWS event
   - if there is no active mapping, or the mapped event is missing, find Exchange candidates and apply deterministic match tiers
   - if there is exactly one strong candidate, update that EWS event, save the mapping, and record `deduplicated`
   - if there are no strong candidates, create a new EWS event
   - if there is more than one strong candidate, record `ambiguous` and skip mutation for that task
4. After processing current tasks, delete or cancel mapped EWS events that are no longer scheduled in TickTick.
5. Persist mapping timestamps and emit a summary.

## Domain Rules

- The bridge is one-way only: TickTick is the source of truth.
- Only scheduled tasks are sync candidates.
- A persisted mapping controls idempotency for update and delete behavior, but unchanged mappings are still checked against live EWS existence before they are skipped.
- Tasks without active mappings may be relinked to existing Exchange meetings only through deterministic matching; there is no fuzzy auto-resolution.
- Missing EWS configuration downgrades sync to read-only dry-run, but `healthcheck` still requires full EWS configuration.
- The worker repeatedly executes the same domain behavior as `sync once`; it adds scheduling, logging, and failure metrics around it.
