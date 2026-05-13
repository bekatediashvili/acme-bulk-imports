# ADR-0001 — Acme bulk-imports platform

## Context

The Acme Books platform needs to ingest large volumes of operator-supplied
data on a regular basis: catalog updates from publishers, customer rosters
from acquired stores, daily order replays from the legacy order system, and
periodic inventory adjustments from the warehouses. The existing path —
operators clicking through admin screens — does not scale, hides errors,
and produces pages of half-applied state when something goes wrong.

The architectural drivers we care about:

- **Throttle the load on downstream services.** Catalog/Orders/Customers
  must not be overwhelmed by a 200k-row CSV.
- **Fail fast on simple errors.** Header typos, missing required columns
  and obviously malformed rows should be rejected at file level so we don't
  waste hours discovering them row-by-row.
- **Keep each domain's logic in its owning service.** The imports platform
  orchestrates; it never owns business rules.
- **Distributed processing with in-place scaling.** Adding a new import
  type must be cheap and let us scale the relevant consumer independently.
- **Visibility.** Migrations operators want to see "what failed and why"
  without grepping logs.

## Decision

A messaging-driven pipeline with these components:

- **file-breaker** — receives the upload, runs cheap header/triage
  validation, persists one `Entry` per row and dispatches an
  `EntryImportEvent` onto the per-type SNS topic.
- **<type>-consumer** — one runtime per import type (books, customers,
  orders, …). Each is a thin wrapper around the shared
  `GenericEntryConsumer` that pulls from SQS, hydrates the Entry from the
  database and hands it to a `FileProcessor` strategy.
- **janitor** — sweeps `Entry` and `File` rows that have been stuck in a
  non-terminal state past their TTL and force-transitions them to
  `failed-unknown`. This is the "every process that starts must end"
  guarantee: dashboards never lie about an in-flight import.
- **outputs-consumer** — consumes file-level success/failure events and
  forwards them to Slack and S3 (success summary, failure CSV).

The persistence model is intentionally generic:

- `File` — one row per upload, with a status lifecycle and TTL.
- `Entry` — one row per CSV row, with a JSON `Content` blob, a status
  lifecycle, a checksum and a retry counter.

## Key functionalities

- **Header triage** in the file-breaker before any row is dispatched.
- **Idempotency** via `<file_type>[sha256(content)]` checksums.
- **Slack notifications** for file-level outcomes via outputs-consumer.

## Trade-offs

The generic persistence model means strategies do their own
`json.Unmarshal` per row. This is a deliberate trade for not having to
migrate the schema every time a new import type ships. Hot strategies that
need richer querying are free to add their own side tables.
