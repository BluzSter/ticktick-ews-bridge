# Architecture

The runtime follows `Domain <- Application <- Adapters`.

- `internal/domain/sync` owns business language: planned tasks, mappings, event references, and checksums.
- `internal/application/usecase/healthcheck` and `internal/application/usecase/syncplannedtasks` orchestrate behavior through ports.
- `internal/adapters/ticktick`, `internal/adapters/ews`, `internal/adapters/store`, `internal/adapters/runtime`, and `internal/adapters/observability` implement integration and infrastructure details.
- `internal/bootstrap` and `cmd/bridge` assemble the CLI application from environment config and concrete adapters.

## Runtime Modes

- `healthcheck` builds both TickTick and EWS connectivity checkers and fails fast when either integration is unavailable.
- `sync once` always loads planned tasks. Without EWS configuration it stays in dry-run mode; with EWS configuration it persists mappings and mutates Exchange.
- `worker` wraps the sync runner, executes one cycle immediately, then repeats on an interval with metrics and structured logs.

### L3

```mermaid
flowchart LR
    CLI["CLI: cmd/bridge"]
    Bootstrap["Bootstrap + Config"]
    Healthcheck["Healthcheck Use Case"]
    Sync["Sync Planned Tasks Use Case"]
    Worker["Worker Runner"]
    TickTick["TickTick Adapter"]
    EWS["EWS Adapter"]
    Store["SQLite Store + Sync Lock"]
    Logs["Structured Logs + Retry Wrappers"]

    CLI --> Bootstrap
    Bootstrap --> Healthcheck
    Bootstrap --> Sync
    Bootstrap --> Worker
    Healthcheck --> TickTick
    Healthcheck --> EWS
    Sync --> TickTick
    Sync --> EWS
    Sync --> Store
    Worker --> Sync
    Worker --> Logs
```

### L4

```mermaid
flowchart LR
    Main["cmd/bridge/main.go"]
    Bootstrap["internal/bootstrap/bootstrap.go"]
    Config["internal/bootstrap/config/*.go"]
    HealthcheckUC["internal/application/usecase/healthcheck/service.go"]
    SyncUC["internal/application/usecase/syncplannedtasks/service.go"]
    Inbound["internal/application/ports/inbound/*.go"]
    TickTickPorts["internal/application/ports/outbound/ticktick/*.go"]
    EWSPorts["internal/application/ports/outbound/ews/*.go"]
    StatePorts["internal/application/ports/outbound/state/*.go"]
    TickTickAdapter["internal/adapters/ticktick/*.go"]
    EWSAdapter["internal/adapters/ews/*.go"]
    StoreAdapter["internal/adapters/store/*.go"]
    RuntimeAdapter["internal/adapters/runtime/worker.go"]
    Observability["internal/adapters/observability/*.go"]
    Domain["internal/domain/sync/*.go"]

    Main --> Bootstrap
    Bootstrap --> Config
    Bootstrap --> Inbound
    Bootstrap --> HealthcheckUC
    Bootstrap --> SyncUC
    Bootstrap --> RuntimeAdapter
    HealthcheckUC --> TickTickPorts
    HealthcheckUC --> EWSPorts
    SyncUC --> TickTickPorts
    SyncUC --> EWSPorts
    SyncUC --> StatePorts
    SyncUC --> Domain
    TickTickPorts --> TickTickAdapter
    EWSPorts --> EWSAdapter
    StatePorts --> StoreAdapter
    RuntimeAdapter --> Observability
```

## Documentation Layout

- `README.md` is the minimal start point.
- `docs/general/*.md` documents implemented runtime behavior.
- `docs/runbook/ticktick-ews-bridge.md` documents operations.
- `docs/specs/*.md` and `docs/plans/*.md` document planned bootstrap-dedup work that is not yet in the runtime.
