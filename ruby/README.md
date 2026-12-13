# email_domain_verifier (Ruby)

High-performance domain-level email verification for Ruby 3.0+, powered by the Go native shared library via Ruby's built-in `Fiddle` FFI (zero runtime gem dependencies).

> **Scope:** verifies **domain-level DNS mail routing** (syntax, domain existence, MX records, SMTP implicit-MX A/AAAA fallback, and optional disposable-domain checks). It does **not** prove that an individual mailbox exists.

## Requirements

- Ruby `>= 3.0` (`fiddle` and `json` from stdlib; no external runtime gems required)
- Native shared library (`libverifier-<os>-<arch>.<ext>` or `libverifier.<ext>`) in `ruby/` or `ruby/bin/`

## Usage

```ruby
require "email_domain_verifier"

# Boolean single check (inconclusive DNS/timeout errors map to false)
is_valid = EmailDomainVerifier.verify_email("user@example.com")

# Raw native status code: 1 = valid, 0 = definitive invalid, -1 = inconclusive
code = EmailDomainVerifier.verify_email_code("user@example.com")

# Structured batch verification with optional tuning and disposable checks
results = EmailDomainVerifier.verify_emails_batch_detailed(
  ["user@gmail.com", "user@mailinator.com", "bad-email"],
  {
    workers: 20,
    timeout_ms: 3000,
    max_retries: 3,
    check_disposable: true,
  }
)

summary = EmailDomainVerifier.verify_emails_batch_summary(["user@gmail.com", "bad-email"])
```

## Building the native library locally

On Linux, build the shared library directly into `ruby/`:

```bash
CGO_ENABLED=1 go build -C go -o ../ruby/libverifier.so -buildmode=c-shared .
```

## Testing

Run the offline contract tests:

```bash
cd ruby
ruby -Ilib test/contract_test.rb
```

Run the 10,000-email / 100-domain throughput test (requires the `rubyzip` gem to read the Umbrella `.zip` dataset):

```bash
cd ruby
gem install rubyzip
ruby -Ilib test/throughput_test.rb
```
