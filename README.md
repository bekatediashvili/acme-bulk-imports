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

## In plain English

Imports is the platform's bulk data-loading service. Operators upload
large spreadsheets — new books, customer lists, daily orders, inventory
adjustments — and the imports service turns each row into the right kind
of record in the platform, in the background, without anyone having to
click through admin screens.

The service checks the file before it processes anything, runs each row
independently so a single bad row never blocks the rest of the upload,
and produces a clear report of what worked and what failed. Everything
is also retry-safe, so an operator can re-upload the same file without
double-charging or duplicating records.

In short: it is the way operators get large amounts of data into the
platform reliably, quickly, and visibly.

## TL;DR

- **What it is.** A bulk-import service for catalog, customer, order and
  inventory data.
- **Why it exists.** The old admin-screen workflow does not scale and
  hides errors when something goes wrong.
- **What you get.** Header validation up front, per-row processing,
  per-row retry, automatic stuck-row recovery, and a Slack notification
  with the success / failure summary at the end.

---

## How to upload a file

Step-by-step for an operator running an import from the Acme Console:

1. Open the **Imports** tab and click **Start a new import**.
2. Choose the import type — **Books**, **Customers**, **Orders** or
   **Inventory** — so the right column rules are applied to your file.
3. Download the matching CSV template using the **Download template**
   button. The template has the exact header row the import service
   accepts; do not rename or reorder columns.
4. Fill in the template in your spreadsheet tool, save as **CSV (UTF-8)**,
   and keep each file under **50,000 rows / 25 MB**. Split larger
   exports into multiple files.
5. Drag the file into the upload area, or click **Browse** to pick it.
   The console shows a checksum next to the filename — uploading the
   same file twice is safe, the second upload is skipped automatically.
6. Click **Validate**. The service checks the header row and a sample of
   the data; any errors are shown inline so you can fix the file before
   processing begins.
7. Click **Start import**. The progress bar updates as rows complete.
   You can close the tab — the import keeps running on the server.
8. When the import finishes you receive a Slack notification in
   **#imports-status** with the success and failure counts and a link
   back to the run. Failed rows can be downloaded as a CSV from the
   **Failures** tab and re-uploaded after fixing.

If a row gets stuck for more than 15 minutes the janitor sweeper
automatically retries it; you do not need to do anything.

## How to add a new import type

Step-by-step for an engineer adding a new import type to the service:

1. Add the new value to the `FileType` enum in `domain/file.go` and add
   the matching SNS topic name to `config/topics.yaml`.
2. Create a new strategy package under `interfaces/strategies/<your-type>/`
   that implements the `EntryStrategy` interface (`Validate`, `Apply`,
   `OnFailure`). Copy `book_import` as the starting template.
3. Wire the strategy into `cmd/consumer/main.go` so the generic consumer
   knows which strategy to dispatch for the new type.
4. Add a CSV header schema to `domain/schemas/<your-type>.go` — this is
   what the validator uses before processing starts.
5. Add a `*_test.go` next to your strategy with at least one happy-path
   test and one validation-failure test.
6. Run `make test && make lint`. Open a PR titled
   `feat(imports): add <your-type>`.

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
