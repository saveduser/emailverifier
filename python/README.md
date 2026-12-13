# email-domain-verifier

High-performance email verification for Python, powered by a Go-compiled native engine.

> **Scope:** verifies domain-level DNS mail routing (syntax, domain existence, MX records, and SMTP implicit-MX A/AAAA fallback). It does not prove an individual mailbox exists.

## Installation

```bash
pip install email-domain-verifier
```

## Usage

```python
from email_domain_verifier import (  # or `from verifier import ...`
    verify_email,
    verify_email_batch,
    verify_email_batch_detailed,
    verify_email_batch_summary,
)

is_valid = verify_email("user@example.com")

results = verify_email_batch_detailed(
    ["user@example.com", "user@mailinator.com", "bad-email"],
    options={
        "workers": 20,
        "timeout_ms": 3000,
        "max_retries": 3,
        "check_disposable": True,
    },
)
summary = verify_email_batch_summary(["user@example.com", "bad-email"])
```
