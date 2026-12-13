# EmailDomainVerifier (.NET / C#)

High-performance domain-level email verification for .NET 8+, powered by the Go shared native library via P/Invoke (`System.Runtime.InteropServices`) and `System.Text.Json` (zero third-party NuGet dependencies).

> **Scope:** verifies **domain-level DNS mail routing** (syntax, domain existence, MX records, SMTP implicit-MX A/AAAA fallback, and optional disposable-domain checks). It does **not** prove that an individual mailbox exists.

## Requirements

- .NET `8.0` SDK or runtime
- Native shared library (`libverifier` in `runtimes/<rid>/native/` for NuGet packages, or `libverifier.<ext>` / `libverifier-<os>-<arch>.<ext>` next to the assembly for local builds)

## Usage

```csharp
using EmailDomainVerifier;

// Single check (inconclusive DNS/timeout errors map to false)
bool isValid = EmailVerifier.VerifyEmail("user@example.com");

// Raw native code: 1 = valid, 0 = definitive invalid, -1 = inconclusive
int code = EmailVerifier.VerifyEmailCode("user@example.com");

// Batch verification (async wrapper runs off the caller thread via Task.Run)
var results = await EmailVerifier.VerifyEmailsBatchDetailedAsync(
    new[] { "user@gmail.com", "user@mailinator.com", "bad-email" },
    new VerificationOptions
    {
        Workers = 20,
        TimeoutMs = 3000,
        MaxRetries = 3,
        CheckDisposable = true,
    });

var summary = EmailVerifier.SummarizeVerification(results);
```

## Building the native library locally

On Linux, build the shared library directly into `dotnet/EmailDomainVerifier/`:

```bash
CGO_ENABLED=1 go build -C go -o ../dotnet/EmailDomainVerifier/libverifier.so -buildmode=c-shared .
```

## Testing

Run the offline contract tests:

```bash
dotnet test dotnet/EmailDomainVerifier.Tests
```

Run the 10,000-email / 100-domain throughput benchmark:

```bash
dotnet run --project dotnet/EmailDomainVerifier.Benchmarks --configuration Release
```
