# Changelog

## v0.1.0

Planned initial public release of `ticktick-ews-bridge`.

Highlights:

- one-way sync from scheduled TickTick tasks into Exchange calendar events over EWS
- dry-run mode without EWS configuration
- bridge mode with create, update, delete, deterministic relink, and repair behavior
- worker mode with periodic sync, retries, and structured logs
- Docker packaging and example `systemd` deployment unit

Environment matrix:

- required in all modes: `BRIDGE_SQLITE_PATH`, `BRIDGE_TICKTICK_ACCESS_TOKEN`
- optional runtime: `BRIDGE_APP_ENV`, `BRIDGE_LOG_LEVEL`, `BRIDGE_SYNC_INTERVAL`, `BRIDGE_TICKTICK_BASE_URL`
- required in bridge mode: `BRIDGE_EWS_BASE_URL`, `BRIDGE_EWS_USERNAME`, `BRIDGE_EWS_PASSWORD`, `BRIDGE_EWS_MAILBOX`
- optional in bridge mode: `BRIDGE_EWS_DOMAIN`

Known limitations:

- only scheduled tasks are synchronized
- synchronization direction is fixed to `TickTick -> EWS`
- ambiguous pre-existing Exchange matches are reported and skipped
- the project is pre-`1.0` and does not yet promise stable integration contracts
