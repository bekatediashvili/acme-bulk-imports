# AGENTS.md

This repository is a worked example of a bulk-import platform. It is
written to be read by AI agents and new humans alike.

## Conventions

- Status transitions go through helpers in `usecases/entries` and
  `usecases/files`. Do not call `repo.UpdateStatus` directly from a
  consumer or strategy.
- `interfaces/strategies/<thing>_import.go` is the only place per-type
  business decoding lives. Strategies must not touch the repository or
  the SQS layer; they take a typed input from `domain/entrycontent` and
  call an upstream client.
- Per-type consumer factories at the repo root (`*_consumer.go`) only
  *wire* dependencies. They do not contain processing logic.
- `ShouldIgnoreRetries()` returns `true` for insert-only strategies and
  `false` for mutating strategies (see ADR-0003).

## When proposing changes

1. Read [`README.md`](./README.md) — especially "Adding a new import
   type" — before suggesting a new strategy.
2. Check [`adr/`](./adr/) for the relevant decision record before
   suggesting an architectural change.
3. Keep new code in the matching layer:
   - models / lifecycle → `domain/`
   - orchestration → `usecases/`
   - contracts → `interfaces/`
   - storage → `repository/`
   - per-runtime wiring → repo root
4. Add a migration whenever you change the schema; both `*.up.sql` and
   `*.down.sql` are required.

## License

MIT. Use it however you like.
