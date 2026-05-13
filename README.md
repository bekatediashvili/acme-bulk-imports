# acme-bulk-imports

> A small, self-contained bulk-import platform for the fictional **Acme
> Books** company. CSV uploads → SNS/SQS → per-domain consumers →
> upstream services. Every architectural pattern in here — file-breaker
> + generic consumer + janitor + strategies — is a worked example you can
> learn from, refactor, or extend.

The repo is **fully synthetic**. There is no real customer in here.
Everything is invented for the purpose of demonstrating a clean
implementation of the pattern.

---

## Architecture in one picture

```
┌────────────┐   upload    ┌──────────────┐   SNS    ┌──────────────────┐
│  CSV file  │────────────▶│ file-breaker │─────────▶│ <type>-consumer  │
└────────────┘             │  (triage +   │   SQS    │ (one per import  │
                           │   chunking)  │          │  type, e.g.      │
                           └──────────────┘          │  books, orders)  │
                                  │                  └────────┬─────────┘
                                  │                           │ HTTP
                                  ▼                           ▼
                           ┌──────────────┐          ┌──────────────────┐
                           │   janitor    │          │  acme catalog /  │
                           │ (force-close │          │  customers /     │
                           │  stragglers) │          │  orders /        │
                           └──────────────┘          │  inventory       │
                                                     └──────────────────┘
                                                              │
                                                              ▼
                                                     ┌──────────────────┐
                                                     │ outputs-consumer │
                                                     │ (Slack, S3)      │
                                                     └──────────────────┘
```

---

## Repository layout

```
acme-bulk-imports/
├── main.go                          ← maps cfg.Runtime → one service
├── common.go                        ← shared deps + in-memory wiring
├── book_consumer.go                 ← per-type consumer factories
├── customer_consumer.go
├── order_consumer.go
├── customer_transfer_consumer.go    ← bulk-edit example (ShouldIgnoreRetries=false)
├── file_breaker.go
├── janitor.go
├── outputs_consumer.go
│
├── domain/                          ← models + lifecycle
│   ├── file.go                      ← File, FileStatus, FileType (enum)
│   ├── entry.go                     ← Entry, EntryStatus, checksum
│   ├── event.go                     ← SQS/SNS message contracts
│   ├── config.go                    ← config struct + context keys
│   ├── entrycontent/                ← typed payloads per import type
│   └── validator/                   ← cheap header-level validation
│
├── usecases/                        ← orchestration
│   ├── consumer.go                  ← GenericEntryConsumer + FileProcessor
│   ├── file_breaker.go              ← chunking + dispatching
│   ├── row_codec.go                 ← header+row → JSON content
│   ├── janitor.go                   ← TTL sweeper
│   ├── entries/transitions.go       ← Entry status transitions
│   └── files/transitions.go         ← File status transitions
│
├── interfaces/                      ← contracts
│   ├── entry_repository.go
│   ├── file_repository.go
│   ├── sqs_consumer.go
│   └── strategies/                  ← FileProcessor implementations
│       ├── book_import.go
│       ├── customer_import.go
│       ├── order_import.go
│       └── customer_transfer_import.go
│
├── repository/inmemory/             ← in-memory backends used by the demo
│   ├── entry_repository.go
│   └── file_repository.go
│
├── required/
│   ├── config/config.yaml           ← env-var-driven, no real secrets
│   └── migration/*.sql              ← schema (file, entry, file_status_history)
│
├── adr/                             ← architecture decision records
│   ├── 0001_general_goal.md
│   ├── 0002_generic_consumer.md
│   └── 0003_idempotency.md
│
└── docker/                          ← Dockerfile + per-runtime env stubs
    ├── Dockerfile
    └── env/*.env
```

---

## Lifecycles

### File status

| Status | Meaning |
|---|---|
| `files.status.created` | Uploaded, not yet picked up |
| `files.status.processing` | file-breaker has chunked it |
| `files.status.processing-waiting-for-entries` | All rows dispatched, waiting on consumers |
| `files.status.failed-unknown` | Triage or downstream failure |
| `files.status.succeeded` | All entries succeeded or were ignored |
| `files.status.ignored` | File-level triage rejected it |

### Entry status

| Status | Meaning |
|---|---|
| `entries.status.created` | Row produced by file-breaker |
| `entries.status.processing` | Picked up by a consumer |
| `entries.status.failed-unknown` | Consumer failed (terminal after retries) |
| `entries.status.succeeded` | Processed successfully |
| `entries.status.ignored` | Idempotency hit (checksum already processed) |
| `entries.status.waiting` | Async dependency pending |

---

## Adding a new import type

Follow this 7-step recipe — same one used by every existing strategy:

1. Add a new constant to `domain/file.go::FileType`.
2. Add the typed payload to `domain/entrycontent/<thing>.go`.
3. Implement `usecases.FileProcessor` in
   `interfaces/strategies/<thing>_import.go`. Decide whether
   `ShouldIgnoreRetries()` should be `true` (insert-only) or `false`
   (mutating).
4. Add a consumer factory at the repo root: `<thing>_consumer.go`
   following the shape of `book_consumer.go`.
5. Register the new runtime in the `services` map in `main.go`.
6. Add the SNS topic to `domain/config.go::SNSTopics` and the matching
   key to `required/config/config.yaml`.
7. If the row payload is large enough to want indexed querying, add a
   migration under `required/migration/`.

That's it — the `GenericEntryConsumer` handles status transitions,
idempotency, retries and observability for you.

---

## Common questions & where to look

| Question | Start here |
|---|---|
| How do I add a new import type? | `adr/0002_generic_consumer.md` + `book_consumer.go` + `interfaces/strategies/book_import.go` |
| How are bulk *updates* done? | `customer_transfer_consumer.go` + `interfaces/strategies/customer_transfer_import.go` |
| What happens when a row fails? | `usecases/consumer.go::Handle` → `entries.TransitionStatusToFailure` |
| How is idempotency enforced? | `domain/entry.go::CalculateChecksum`, `interfaces/entry_repository.go::IsAlreadyProcessed`, `adr/0003_idempotency.md` |
| How does a file get split? | `usecases/file_breaker.go` + `file_breaker.go` (root) |
| What runtimes can I deploy? | `main.go` `services` map |
| Where is the schema? | `required/migration/*.sql` |
| How do stuck imports get force-closed? | `usecases/janitor.go` |

---

## Building and running

```bash
# build the single binary
go build -o acme-imports .

# run the janitor runtime locally
ACME_IMPORTS_RUNTIME=acme-imports-janitor ./acme-imports

# or run a per-type consumer
ACME_IMPORTS_RUNTIME=acme-imports-book-consumer ./acme-imports
```

The demo binary uses in-memory repositories and a no-op SQS loop so it
boots without any external dependencies. Production wires the same
interfaces to real MySQL + AWS SDK clients.

---

## License

Synthetic example code, MIT-licensed. Use it however you like.
