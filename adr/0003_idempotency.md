# ADR-0003 — Idempotency via content checksums

## Context

Operators frequently re-upload the same CSV after a partial failure. Without
idempotency every retry would create duplicate books, double-charge orders
and confuse downstream reconciliation.

## Decision

Every `Entry` carries a checksum:

```
checksum = "<file_type>[" + sha256(content) + "]"
```

When the `GenericEntryConsumer` picks an Entry up it asks the repository
`IsAlreadyProcessed(entryID, checksum)`. If a *different* Entry with the
same checksum has already reached `succeeded`, the new Entry is short-
circuited to `ignored`.

The check is gated on `FileProcessor.ShouldIgnoreRetries()`. *Insert-only*
strategies (books, customers, orders) return `true`. *Mutating* strategies
(customer-transfer, price-update) return `false` because the same input
might legitimately need to run twice.

## Trade-offs

- Whitespace differences in the source CSV produce a different checksum.
  We accept this — the storage cost of an extra "ignored" row is
  negligible and we'd rather err on the side of running the import.
- Strategies that mutate state cannot rely on this safety net; they must
  be written to be safe under retries (or to detect their own duplicates
  upstream).
