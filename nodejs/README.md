# @anclp/email-verifier

[![NPM Version](https://img.shields.io/npm/v/@anclp/email-verifier)](https://www.npmjs.com/package/@anclp/email-verifier)
[![Build Status](https://github.com/saveduser/email-verifier/actions/workflows/release.yml/badge.svg)](https://github.com/saveduser/email-verifier/actions/workflows/release.yml)
[![NPM Downloads](https://img.shields.io/npm/dm/@anclp/email-verifier)](https://www.npmjs.com/package/@anclp/email-verifier)
[![Publish to npm](https://github.com/saveduser/email-verifier/actions/workflows/release.yml/badge.svg)](https://github.com/saveduser/email-verifier/actions/workflows/release.yml)

Ultra-fast email verification for Node.js, powered by a Go-compiled native engine. (source: https://github.com/saveduser/emailverifier)

## Installation

```bash
npm install @anclp/email-verifier

Why this package?

Most Node.js email validators only check syntax with RegEx. This package uses a native Go binary to perform actual DNS lookups, making it significantly more reliable and faster for bulk verification.
Usage
javascript
const { verifyEmail } = require('@anclp/email-verifier');

// Perform a full check (Syntax + MX Records)
const isValid = verifyEmail("test@example.com");

if (isValid) {
    console.log("Email is valid and has active mail servers!");
} else {
    console.log("Invalid email or non-existent domain.");
}


## Batch Verification ⚡

For high-volume processing, use the `verifyEmailsBatch` method. This uses Go's native goroutines to verify thousands of emails in parallel, bypassing the overhead of the Node.js event loop. Domains are deduplicated, so addresses sharing a domain require only one DNS lookup.

### Usage

```javascript
const { verifyEmailsBatch, verifyEmailsBatchDetailed } = require('@anclp/email-verifier');

const emails = [
  "valid@gmail.com",
  "typo@gmailll.com",
  "fake@nonexistent-domain.org"
];

// Boolean results, in input order: [true, false, false]
const results = verifyEmailsBatch(emails);

// Structured results include status and per-check details
const detailed = verifyEmailsBatchDetailed(emails);
// [{ email, isSyntaxValid, domainExists, hasMXRecords, isValid, status, ... }, ...]
```

> Scope: verification checks domain-level DNS mail routing (MX, with an A/AAAA
> fallback). It does not prove that an individual mailbox exists.


Performance Metrics
On a standard consumer laptop (e.g., Asus TUF), this engine achieves:
Single Check: ~4.6ms
Batch Throughput: 2,800+ emails/second (verified via network MX lookups).
[!TIP]
Use Batch Verification when processing lists larger than 50 emails to maximize throughput.








