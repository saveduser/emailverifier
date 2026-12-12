# v1.2.0 — Faster batch verification

Batch verification no longer does one DNS lookup per email. It now resolves each
unique domain once and applies the result to every address on that domain, so
batches with repeated domains (e.g. thousands of @gmail.com addresses) complete
dramatically faster.

## Highlights

- **Domain deduplication in `VerifyBatch`** — MX records are resolved once per
  unique domain instead of once per email.
- **Bounded concurrency** — a 20-worker pool processes unique domains in parallel.
- **Resilient DNS lookups** — failed lookups are retried up to 4 times with
  exponential backoff (1s, 2s, 4s) and a 3s timeout per attempt.
- **New `FreeResult` C export** — lets FFI consumers release memory returned by
  the native library with the correct allocator.
- **Python:** new `verify_email_batch(emails)` binding.
- **Node.js:** `verifyEmailsBatch` now frees its native result buffer instead of
  leaking it on every call.
- **Benchmarks:** added Go and Python throughput tests.

## Behavior changes

- `VerifyBatch` is domain-level: it reports whether a domain has valid MX
  records. Malformed input (missing `@`, empty local/domain) returns `false`.
  Address syntax/local-part validation is not part of the batch path.
- Failed DNS lookups are retried and logged instead of silently returning `false`.

## API

```c
extern int   Verify(char* cEmail);            /* 1 valid, 0 invalid, -1 network error */
extern char* VerifyBatch(char* cJsonEmails);  /* JSON array in, JSON bool array out */
extern void  FreeResult(void* ptr);           /* free strings returned above */
```

## Upgrade notes

- Rebuild the shared library; the generated header now exports `FreeResult`.
- FFI callers must free strings returned by `VerifyBatch` with `FreeResult`.
- Python `verify_email` now returns `False` for network/timeout errors (`-1`)
  instead of treating the non-zero code as valid.

## Tests

- Go tests moved from `go/_tests` to `go/tests` so `go test ./...` runs them.
- Added Go and Python throughput benchmarks.
