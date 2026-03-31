# Contributing

Thanks for considering a contribution to `ticktick-ews-bridge`.

## Before You Start

- Read [README.md](README.md) for project scope and local setup.
- Check [docs/general/index.md](docs/general/index.md) for architecture and domain context.
- Treat this repository as a self-hosted integration project first: keep proposals small, explicit, and operationally safe.

## Development Loop

1. Create a branch for your change.
2. Make the smallest change that proves the behavior.
3. Run the local verification commands:

```bash
go test ./...
go vet ./...
```

4. Update documentation when behavior, configuration, or operator workflows change.
5. Open a pull request with the problem statement, approach, and validation output.

## Change Guidelines

- Keep the sync direction one-way: `TickTick -> EWS`.
- Preserve dry-run behavior when EWS is not configured.
- Keep ambiguous existing Exchange matches non-destructive unless there is an explicit design change.
- Prefer targeted changes over broad refactors.
- Do not commit secrets, access tokens, local databases, logs, or personal configuration files.

## Pull Requests

Please include:

- a short summary of the problem
- the chosen approach and any tradeoffs
- test and verification output
- doc updates when relevant

If your change affects runtime behavior, include the expected operator-visible result.

## Security

Do not open public issues for credential leaks or security-sensitive findings. Use the process in [SECURITY.md](SECURITY.md).
