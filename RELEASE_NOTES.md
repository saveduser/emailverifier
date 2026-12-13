# v1.4.0 — Disposable-domain checks, PyPI release & open-source polish

Adds opt-in disposable/temporary domain detection across Go and all FFI
bindings, introduces the PyPI release pipeline (`email-domain-verifier`), adds a
root ISC `LICENSE`, and polishes package ergonomics across Node.js, Python, and
PHP.

## Highlights

- **Disposable-domain checks (`checkDisposable` / `disposableDomains`):**
  - Added `CheckDisposable` and `SpamFilter` to Go `recordchecker.Options`, backed
    by an offline built-in disposable-domain list in `go/spamfilter` (evaluated
    once per unique domain in `VerifyBatchContext`).
  - Exposed `checkDisposable` and `disposableDomains` in `VerifyBatchWithOptions`
    and across Node.js, Python (`check_disposable` / `disposable_domains`), and
    PHP (`checkDisposable` / `check_disposable`).
- **Python (`email-domain-verifier` on PyPI):**
  - Added `email_domain_verifier` package alias alongside `verifier`, so both
    `import email_domain_verifier` and `import verifier` work out of the box.
  - Added `.github/workflows/publish-pypi.yml` + `upload-pypi` in `release.yml`
    using PyPI OIDC Trusted Publishing (`release.yml` also supports selective
    `workflow_dispatch` per language target).
- **Repository & Documentation Polish:**
  - Added root `LICENSE` (ISC) and included it in `publish-php.yml`.
  - Updated `README.md` with badges, 4-language quick-start snippets, and the
    10,000-email / 100-domain benchmark table.
  - Renamed `nodejs/throuput_test.js` to `nodejs/throughput_test.js`.

---

# v1.3.0 — Context-aware engine with structured results

This release turns the verifier into a configurable, cancellation-safe engine
that reports *why* a check failed instead of collapsing every failure into
"invalid". It also fixes DNS semantics, adds cancellation and retries, and
exposes structured batch results through the C ABI. `VerifyBatch` still returns
booleans from the Python and Node.js bindings, so existing JS/Python callers do
not need to change.

> Scope reminder: verification covers **domain-level DNS mail routing** — syntax,
> domain existence, MX records, and the SMTP implicit-MX A/AAAA fallback. It does
> **not** prove that an individual mailbox exists.

## Highlights

- **Context-aware APIs** — new `VerifyContext(ctx, email, opts)` and
  `VerifyBatchContext(ctx, emails, opts)` in Go. Timeouts and cancellation are
  caller-controlled and honored by every lookup, including retry delays.
- **Configurable `Options`** — `Workers`, `Timeout`, `MaxRetries`, `RetryDelay`,
  `BatchTimeout`, and an injectable `Resolver`. `DefaultOptions()` is the
  recommended starting point; zero/invalid values are normalized safely.
- **Typed statuses** — `valid`, `invalid_syntax`, `domain_not_found`, `no_mx`,
  `dns_failure`, `timeout`, and `cancelled`. `Result` now carries
  `DomainExists`, `HasMXRecords`, `HasAddressRecords`, and `Error`.
- **Correct DNS semantics** — NXDOMAIN, temporary resolver failure, and timeouts
  are now distinct. Only NXDOMAIN is treated as definitive; temporary failures
  and timeouts are reported as inconclusive.
- **A/AAAA implicit-MX fallback** — a domain with no MX but usable A/AAAA
  records is considered mail-capable, per SMTP.
- **Retries with jittered backoff** — only temporary/timeout errors retry, using
  exponential backoff with jitter capped at 5s. Backoff selects on `ctx.Done()`,
  so cancellation is prompt.
- **Safer batches** — domains are deduplicated and resolved once, a bounded
  worker pool preserves input order, and every input receives a `Result`. On
  cancellation, unresolved domains are marked `cancelled`/`timeout` and are
  never silently reported as invalid.
- **Internationalized domains** — domains are normalized with IDNA/punycode
  before DNS resolution.
- **Quieter core** — unconditional logging was removed; errors are returned in
  the result/error instead.

## C ABI

```c
extern int   Verify(char* cEmail);                                  /* 1 valid, 0 definitive failure, -1 inconclusive */
extern char* VerifyBatch(char* cJsonEmails);                        /* JSON array in -> structured JSON array out */
extern char* VerifyBatchWithOptions(char* cJsonEmails, char* cOpts); /* JSON array + options JSON -> structured JSON array out */
extern void  FreeCString(char* ptr);                                /* free strings returned by VerifyBatch* */
extern void  FreeResult(void* ptr);                                 /* deprecated alias for FreeCString */
```

- `VerifyBatch` and `VerifyBatchWithOptions` return a JSON array of **result
  objects** (email, flags, status, error) instead of a JSON array of booleans.
- `VerifyBatchWithOptions` accepts a JSON object with `workers`, `timeoutMs`,
  `maxRetries`, `retryDelayMs`, and `batchTimeoutMs` (passing `NULL` or `{}`
  uses defaults).
- `NULL` input and malformed JSON are handled safely: `Verify` returns `-1` and
  `VerifyBatch` / `VerifyBatchWithOptions` return the valid empty array `[]`.
- Strings returned by `VerifyBatch` and `VerifyBatchWithOptions` are
  `malloc`-allocated and must be freed with `FreeCString`. `FreeCString(NULL)`
  is a no-op.

## Bindings

- **Multi-arch binary resolution:** Node.js, Python, and PHP resolve
  `libverifier-<os>-<arch>.<ext>` (covering `linux-x64`, `linux-arm64`,
  `darwin-x64`, `darwin-arm64`, and `windows-x64`) before falling back to
  `libverifier.<ext>`.
- **PHP (`anclp/email-verifier`):**
  - New PHP 8.1+ FFI binding (`Anclp\EmailVerifier\EmailVerifier` plus
    namespaced procedural helpers in `src/functions.php`) and `composer.json`.
  - Exposes `verifyEmail`, `verifyEmailCode`, `verifyEmailsBatch`,
    `verifyEmailsBatchDetailed`, `verifyEmailsBatchSummary`, and
    `summarizeVerification`, with `camelCase` or `snake_case` batch options and
    `FreeCString`/`FreeResult` memory cleanup.
  - Added offline contract tests (`php/tests/ContractTest.php`) and a 10k-email
    throughput test (`php/tests/ThroughputTest.php`).
- **Python (`email-domain-verifier`):**
  - Added packaging metadata (`pyproject.toml`, `setup.cfg`, `MANIFEST.in`).
  - `verify_email_batch(emails, options=None)` still returns `list[bool]`;
    added `verify_email_batch_detailed(emails, options=None)`,
    `verify_email_batch_summary(emails, options=None)`,
    `summarize_verification(results)`, and `verify_email_code(email)`.
  - Options accept `snake_case` or `camelCase` keys (`workers`, `timeout_ms`,
    `max_retries`, `retry_delay_ms`, `batch_timeout_ms`).
  - Prefers `FreeCString`, falls back to `FreeResult`.
- **Node.js (`@anclp/email-verifier`):**
  - `verifyEmail(email)` now returns `boolean` (`Verify(email) === 1`),
    preventing inconclusive `-1` results from being treated as truthy; added
    `verifyEmailCode(email)` for the raw `1` / `0` / `-1` code.
  - Added non-blocking async methods (`verifyEmailAsync`,
    `verifyEmailCodeAsync`, `verifyEmailsBatchAsync`,
    `verifyEmailsBatchDetailedAsync`, `verifyEmailsBatchSummaryAsync`) backed by
    Koffi's worker pool.
  - Added `options` support (`VerificationOptions`) to batch functions,
    `verifyEmailsBatchDetailed`, `verifyEmailsBatchSummary`,
    `summarizeVerification`, TypeScript declarations (`index.d.ts`), and npm
    `"files"` filtering in `package.json`.

## CI & Packaging

- `.github/workflows/release.yml` now builds a 5-target matrix (`linux-x64`,
  `linux-arm64`, `windows-x64`, `darwin-x64`, `darwin-arm64`).
- `.github/workflows/publish-nodejs.yml` runs `node --test contract.test.js`
  against the downloaded native artifacts before staging the npm publish.
- `.github/workflows/publish-php.yml` runs `php tests/ContractTest.php` against
  the downloaded native artifacts and mirrors `php/` plus the 5 platform
  binaries and release tag to `saveduser/emailverifier-php` for Packagist.
- `.github/workflows/publish-pypi.yml` runs Python contract tests, builds and
  smoke-tests the wheel/sdist, sets the version from the release tag, and
  publishes `email-domain-verifier` to PyPI via OIDC Trusted Publishing
  (`release.yml` also supports selective `workflow_dispatch` per language).

## Behavior changes

- Batch verification now validates syntax before doing DNS, so malformed
  addresses are reported as `invalid_syntax` instead of consuming a lookup.
- `VerifyContext`/`VerifyBatchContext` return an error only for **inconclusive**
  outcomes (DNS failure, timeout, cancellation). Definitive outcomes return a
  result with a nil error. Check `Status` rather than assuming `IsValid == false`
  means the domain is bad.
- Shared-domain batches perform one DNS lookup per unique domain.

## API (Go)

```go
func VerifyContext(ctx context.Context, email string, opts Options) (Result, error)
func VerifyBatchContext(ctx context.Context, emails []string, opts Options) ([]Result, error)

// Backward-compatible wrappers
func Verify(email string) (*Result, error)
func VerifyBatch(emails []string) []bool
func VerifyWithSpamFilter(email string, sf *spamfilter.SpamFilter) (*Result, error)
```

## Upgrade notes

- Rebuild the shared library; the generated header now exports `FreeCString` and
  `VerifyBatchWithOptions`.
- Free strings returned by `VerifyBatch` / `VerifyBatchWithOptions` with
  `FreeCString` (or the deprecated `FreeResult`).
- If you parse the raw `VerifyBatch` JSON yourself, update it for an array of
  objects instead of booleans. The bundled Python/Node bindings already handle
  this.
- **Breaking fix in Node.js:** `verifyEmail(email)` now returns `boolean`
  (`false` on inconclusive `-1`, matching Python's `verify_email`). Switch to
  `verifyEmailCode(email)` if you relied on the numeric `-1` return value.

## Tests and benchmarks

- Shared offline contract vectors (`contract_tests/vectors.json`) are verified
  across Go (`go/tests/contract_test.go`), Node.js (`nodejs/contract.test.js`),
  Python (`python/_tests/test_contract.py`), and PHP (`php/tests/ContractTest.php`).
- Deterministic Go unit tests use an injected mock resolver; they do not depend
  on public DNS.
- Network tests are opt-in via `go test -tags integration ./tests`.
- The C ABI smoke test is opt-in via `go test -tags cgo_smoke ./tests`.
- Throughput benchmarks across Go, Node.js (`verifyEmailsBatchDetailed`),
  Python (`verify_email_batch_detailed`), and PHP (`verifyEmailsBatchDetailed`)
  default to 10,000 emails over 100 unique domains (50 real + 50 `.invalid`),
  achieving ~23k emails/sec in Go, ~21k in Python, ~18k in Node.js, and ~9.7k in PHP.
- Go micro-benchmarks cover 100 / 1k / 5k / 10k emails across same-domain,
  unique-domain, and mixed-valid/invalid workloads using a zero-latency mock
  resolver to measure engine overhead.

---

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
