# Go Email Verifier

[![Release](https://github.com/saveduser/emailverifier/actions/workflows/release.yml/badge.svg)](https://github.com/saveduser/emailverifier/actions/workflows/release.yml)
[![npm](https://img.shields.io/npm/v/@anclp/email-verifier)](https://www.npmjs.com/package/@anclp/email-verifier)
[![PyPI](https://img.shields.io/pypi/v/email-domain-verifier)](https://pypi.org/project/email-domain-verifier/)
[![License: ISC](https://img.shields.io/badge/License-ISC-blue.svg)](./LICENSE)

High-performance email verification engine written in Go, with native FFI packages for Node.js, Python, and PHP built on top of one shared library.

The Go core handles the heavy lifting (syntax validation, IDNA normalization, domain deduplication, disposable-domain checks, and DNS mail-routing checks) and is compiled into cross-platform shared libraries (`.so`, `.dll`, `.dylib`) loaded via FFI.

> **Scope:** this library verifies **domain-level DNS mail routing** — syntax,
> domain existence, MX records, and the SMTP implicit-MX A/AAAA fallback (plus optional
> disposable-domain detection). It does **not** prove that an individual mailbox exists.

## Packages

| Language | Package | Source | Registry |
| --- | --- | --- | --- |
| Go | `github.com/saveduser/emailverifier/go` | [`go/`](./go) | [pkg.go.dev](https://pkg.go.dev/github.com/saveduser/emailverifier/go/recordchecker) |
| Node.js | `@anclp/email-verifier` | [`nodejs/`](./nodejs) | [npm](https://www.npmjs.com/package/@anclp/email-verifier) |
| Python | `email-domain-verifier` | [`python/`](./python) | [PyPI](https://pypi.org/project/email-domain-verifier/) |
| PHP | `anclp/email-verifier` | [`php/`](./php) / [`emailverifier-php`](https://github.com/saveduser/emailverifier-php) | Packagist *(via split repo)* |
| Ruby | `email_domain_verifier` | [`ruby/`](./ruby) | — |
| C# / .NET | `EmailDomainVerifier` | [`dotnet/`](./dotnet) | — |

## Quick Start

**Node.js**
```bash
npm install @anclp/email-verifier
```
```js
const { verifyEmailsBatchDetailedAsync } = require("@anclp/email-verifier");
const results = await verifyEmailsBatchDetailedAsync(["user@gmail.com", "bad"], { checkDisposable: true });
```

**Python**
```bash
pip install email-domain-verifier
```
```python
from email_domain_verifier import verify_email_batch_detailed
results = verify_email_batch_detailed(["user@gmail.com", "bad"], {"check_disposable": True})
```

**PHP (8.1+ with `ext-ffi`)**
```bash
composer require anclp/email-verifier
```
```php
$verifier = new \Anclp\EmailVerifier\EmailVerifier();
$results = $verifier->verifyEmailsBatchDetailed(['user@gmail.com', 'bad'], ['checkDisposable' => true]);
```

**Ruby (3.0+ stdlib `Fiddle`)**
```ruby
require "email_domain_verifier"
results = EmailDomainVerifier.verify_emails_batch_detailed(["user@gmail.com", "bad"], { check_disposable: true })
```

**C# / .NET (8.0+ P/Invoke)**
```csharp
using EmailDomainVerifier;
var results = await EmailVerifier.VerifyEmailsBatchDetailedAsync(
    new[] { "user@gmail.com", "bad" },
    new VerificationOptions { CheckDisposable = true });
```

Each package has its own README with full install/usage details:

- Node.js: [`nodejs/README.md`](./nodejs/README.md)
- Python: [`python/README.md`](./python/README.md)
- PHP: [`php/README.md`](./php/README.md)
- Ruby: [`ruby/README.md`](./ruby/README.md)
- C# / .NET: [`dotnet/README.md`](./dotnet/README.md)

## Benchmark (10,000 emails / 100 unique domains)

Measured back-to-back on the same host network against the Cisco Umbrella top-1m dataset (50 real + 50 `.invalid` domains, 10,000 addresses, `2,100` valid / `7,900` `domain_not_found`, using `--network host` for Ruby/.NET containers):

| Language | Verification Time | Throughput |
| --- | --- | --- |
| PHP (`verifyEmailsBatchDetailed`) | ~633 ms | ~15,795 emails/sec |
| C# / .NET (`VerifyEmailsBatchDetailed`) | ~697 ms | ~14,338 emails/sec |
| Go (`VerifyBatchContext`) | ~709 ms | ~14,095 emails/sec |
| Python (`verify_email_batch_detailed`) | ~771 ms | ~12,967 emails/sec |
| Node.js (`verifyEmailsBatchDetailed`) | ~926 ms | ~10,801 emails/sec |
| Ruby (`verify_emails_batch_detailed`) | ~1,040 ms | ~9,612 emails/sec |

> Note: Timings include live DNS resolution for 100 unique domains, so normal DNS latency variance shifts individual runs by a few hundred milliseconds.

## Go API

Requirements: Go 1.24+ (with CGO enabled for shared-library builds).

### Single verification

```go
package main

import (
    "context"
    "fmt"
    "time"

    "github.com/saveduser/emailverifier/go/recordchecker"
)

func main() {
    ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
    defer cancel()

    res, err := recordchecker.VerifyContext(ctx, "user@example.com", recordchecker.DefaultOptions())
    if err != nil {
        // Inconclusive: DNS failure, timeout or cancellation.
        fmt.Println("inconclusive:", res.Status, err)
        return
    }

    fmt.Println(res.Status, res.IsValid)
}
```

### Batch verification

```go
ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
defer cancel()

results, err := recordchecker.VerifyBatchContext(ctx, emails, recordchecker.DefaultOptions())
if err != nil {
    // Whole-operation failure (e.g. cancellation); results may be partial.
}
for _, res := range results {
    fmt.Println(res.Email, res.Status, res.IsValid)
}
```

Domains are validated and deduplicated before DNS resolution, so a batch where
many addresses share a domain performs one lookup per unique domain. Results
preserve input order and every input receives a `Result`.

### Options

```go
type Options struct {
    Workers       int
    Timeout       time.Duration
    MaxRetries    int
    RetryDelay    time.Duration
    BatchTimeout  time.Duration
    Resolver      Resolver // nil => system resolver
}
```

| Option | Default | Meaning |
| --- | --- | --- |
| `Workers` | `20` | Maximum concurrent domain lookups in batch verification |
| `Timeout` | `3s` | Deadline for a single DNS lookup attempt |
| `MaxRetries` | `3` | Retries after the first attempt (`0` disables retries) |
| `RetryDelay` | `100ms` | Base exponential backoff delay (jittered, capped at 5s) |
| `BatchTimeout` | `60s` | Whole-batch cap used by the cgo exporter |
| `Resolver` | system | Injectable `Resolver` for tests or custom DNS |

Use `recordchecker.DefaultOptions()` as the starting point. Zero or invalid
values are normalized safely. `Options{}` is usable: `Workers`, `Timeout`,
`RetryDelay`, `BatchTimeout` and `Resolver` fall back to defaults, while
`MaxRetries` stays `0` (no retries).

### Statuses

| Status | `IsValid` | Meaning |
| --- | --- | --- |
| `valid` | true | MX records exist, or A/AAAA records provide the implicit-MX fallback |
| `invalid_syntax` | false | Address could not be parsed |
| `domain_not_found` | false | Domain definitively does not exist (NXDOMAIN) |
| `no_mx` | false | Domain exists but has neither MX nor usable A/AAAA records |
| `dns_failure` | false | Temporary/permanent resolver error; result is inconclusive |
| `timeout` | false | DNS lookup did not finish in time; result is inconclusive |
| `cancelled` | false | Context was cancelled before resolution (partial batch results) |

A timeout or resolver failure is **not** treated as a definitively invalid
domain. Check `Status`/`Error` rather than assuming `IsValid == false` means the
domain is bad.

### Cancellation and timeouts

Every DNS lookup is derived from the caller's context and respects cancellation.
Retry delays also select on `ctx.Done()`, so cancellation is prompt and never
sleeps after it is requested. `VerifyBatchContext` stops dispatching work, lets
in-flight lookups cancel, fills every result slot (marked `cancelled` if
unresolved), and returns the context error with partial results.

### DNS limitations

- MX records indicate a domain advertises mail exchangers; they do not prove a
  mailbox exists.
- `domain_not_found`, `dns_failure` and `timeout` are distinct. Only NXDOMAIN is
  definitive.
- No MX with a valid A/AAAA record is considered mail-capable per SMTP's implicit
  MX fallback.
- Resolver caching and network conditions materially affect timings.

### Backward compatibility

The original API remains available as wrappers:

```go
func Verify(email string) (*Result, error)
func VerifyBatch(emails []string) []bool
func VerifyWithSpamFilter(email string, sf *spamfilter.SpamFilter) (*Result, error)
```

`Result` keeps the legacy `IsDisposable` field. Prefer the context-aware
functions for new code.

## Building the shared library

```bash
# Linux
go build -C go -o libverifier.so -buildmode=c-shared .

# Windows
go build -C go -o libverifier.dll -buildmode=c-shared .

# macOS
go build -C go -o libverifier.dylib -buildmode=c-shared .
```

The generated header exports:

```c
extern int   Verify(char* cEmail);            /* 1 valid, 0 definitive failure, -1 inconclusive */
extern char* VerifyBatch(char* cJsonEmails);  /* JSON array in, structured JSON array out */
extern void  FreeCString(char* ptr);          /* free strings returned by VerifyBatch */
extern void  FreeResult(void* ptr);           /* deprecated alias for FreeCString */
```

### C memory ownership

`VerifyBatch` returns a C string allocated with `malloc`. Callers **must**
release it with `FreeCString`; never free it with a different allocator, and
never retain it after freeing. `FreeCString(NULL)` is a safe no-op.

Malformed JSON, `NULL` input, and serialization failures return the valid empty
JSON array `[]` rather than crashing.

## Repository structure

- `go/` — Go module (`github.com/saveduser/emailverifier/go`), the core library + C bridge
  - `recordchecker/` — context-aware verification, options, syntax, resolver
  - `spamfilter/`, `httpclient/` — verification helpers
- `nodejs/` — Node.js package (`@anclp/email-verifier`)
- `python/` — Python package (`email-domain-verifier`)
- `php/` — PHP package (`anclp/email-verifier`, PHP 8.1+ FFI)
- `ruby/` — Ruby gem (`email_domain_verifier`, Ruby 3.0+ Fiddle)
- `dotnet/` — .NET 8 package (`EmailDomainVerifier`, P/Invoke)
- `contract_tests/` — shared offline contract test vectors across languages
- `.github/workflows/` — release/build/publish workflows

## Testing

Deterministic unit tests use an injected mock resolver; they do not depend on
public DNS.

```bash
cd go
go test ./...
go test -race ./...
go vet ./...
go test -bench=. -benchmem ./recordchecker
```

Network-dependent tests are opt-in via the `integration` build tag:

```bash
cd go
go test -tags integration ./tests
```

The c-shared C smoke test is opt-in and needs a C compiler:

```bash
cd go
go test -tags cgo_smoke ./tests
```

## How releases work

Publishing is driven from this repo:

1. A GitHub Release is published on the main repo.
2. [`release.yml`](./.github/workflows/release.yml) builds the shared libraries for Linux, Windows, and macOS.
3. Per-language publish workflows consume those build artifacts and publish the package:
   - Node.js: [`publish-nodejs.yml`](./.github/workflows/publish-nodejs.yml) runs `npm stage publish` from `nodejs/` (staged publish requires a maintainer 2FA approval on npm before it goes live).
   - PHP: [`publish-php.yml`](./.github/workflows/publish-php.yml) runs PHP contract tests and mirrors `php/` plus the 5 built native libraries and release tag to `saveduser/emailverifier-php` (using the `PHP_SPLIT_TOKEN` repository secret) for Packagist.
   - Python: [`publish-pypi.yml`](./.github/workflows/publish-pypi.yml) runs Python contract tests, builds and smoke-tests the wheel/sdist, and publishes `email-domain-verifier` to PyPI via OIDC Trusted Publishing. You can also run `release.yml` manually (`workflow_dispatch`) to publish individual language targets without re-running the others.
