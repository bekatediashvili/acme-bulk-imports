# ADR-0002 — Generic consumer & FileProcessor pattern

## Context

Each per-type consumer (books, customers, orders, …) does the same thing:
parse the SNS envelope, load the Entry, transition its status to
`processing`, call the upstream service, and transition the status to
`succeeded` or `failed-unknown`. Duplicating that loop in every consumer
package is brittle: status transitions drift, retry semantics drift,
observability drifts.

We also want a way to import a CSV from a local CLI without going through
SNS/SQS at all (faster developer feedback, dry-run support).

## Decision

Introduce a **single** `usecases.GenericEntryConsumer` that owns the
SQS handler. It depends on a `FileProcessor` interface:

```go
type FileProcessor interface {
    Process(ctx context.Context, e *domain.Entry) (string, error)
    ShouldIgnoreRetries() bool
}
```

Implementations live in `interfaces/strategies/` — one per `FileType`.
Their only job is to decode the row payload and call the right upstream
client. Status transitions, retry accounting, idempotency short-circuits
and error logging stay inside `GenericEntryConsumer`.

## Consequences

- Adding a new import type now means: add a `FileType` constant, write a
  `<thing>_import.go` strategy, add a consumer factory at the repo root,
  and register it in `main.go`. No new consumer loop needs to be
  hand-written.
- The same strategy can be invoked from a CLI tool (`acme-imports
  process-file --type=books-import file.csv`) by skipping the SQS layer
  and calling `processor.Process` directly.

## Trade-offs

Existing per-type consumers were not refactored in one go; they were
migrated as we touched them. The codebase therefore contains a small
amount of vestigial duplication that we accept until the next sweep.
