# Constraints

## Product Constraints

- Sync direction is fixed to `TickTick -> EWS`.
- Only scheduled TickTick tasks are in scope.
- `healthcheck` requires full TickTick and EWS configuration even though dry-run sync does not.
- The service depends on local SQLite state for mappings and sync lock semantics.

## Runtime Constraints

- `BRIDGE_SQLITE_PATH` is required in all modes.
- Startup clears any persisted `sync_lock` rows, so one `BRIDGE_SQLITE_PATH` must belong to only one bridge instance.
- `BRIDGE_SYNC_INTERVAL` must be greater than zero and defaults to `5m`.
- Partial EWS configuration is invalid.
- `BRIDGE_EWS_DOMAIN` is optional and should be supplied only when Exchange requires domain-qualified credentials.
- Dry-run and bridge mode share the same TickTick loading path; only outbound EWS and persistence behavior differs.
- Supported baseline is self-hosted operation with Go `1.26.1`, local SQLite state, and Docker or direct binary execution.
- The project is pre-`1.0` and does not yet promise stable integration contracts between early releases.

## Architecture Constraints

- Runtime code must respect `Domain <- Application <- Adapters`.
- Application-layer ports should expose capabilities, not transport DTOs.
- TickTick, EWS, SQLite, retries, and worker scheduling belong in adapters, not in domain or use-case packages.

## Documentation Constraints

- `README.md` should remain short and link outward.
- `docs/general/*.md` should document implemented behavior only.
- `docs/specs/*.md` and `docs/plans/*.md` may describe planned behavior that is not yet implemented.
- Old paths are preserved only as compatibility pointers into the new structure.
- `docs/specs/*.md` and `docs/plans/*.md` are archival engineering context, not the primary public onboarding path.
