# Glossary

- `TickTick`: source system queried through the TickTick OpenAPI.
- `EWS`: Exchange Web Services SOAP endpoint used to create, update, and delete calendar events.
- `Dry-run`: `sync once` or `worker` execution with TickTick configured but without EWS configuration; tasks are printed but Exchange is not mutated.
- `Bridge mode`: sync execution with both TickTick and EWS configured; Exchange mutations and SQLite persistence are active.
- `Healthcheck`: strict command that verifies live connectivity to both integrations and prints `ok` on success.
- `Planned task`: TickTick task that has calendar schedule data and is eligible for sync.
- `Mapping store`: SQLite table that persists TickTick task IDs, EWS event IDs, change keys, checksum, and lifecycle timestamps.
- `Sync lock`: SQLite-backed lock that prevents concurrent sync cycles from using the same state DB.
- `Checksum`: normalized representation of sync-relevant task fields used to detect no-op reruns.
- `Worker`: runtime wrapper that schedules repeated sync cycles and records metrics and logs.
- `Spec`: design document for work that is planned but not yet implemented.
- `Plan`: executable checklist for implementing a spec.
