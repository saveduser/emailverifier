# @anclp/email-verifier

[![NPM Version](https://img.shields.io/npm/v/@anclp/email-verifier)](https://www.npmjs.com/package/@anclp/email-verifier)
[![Build Status](https://github.com/saveduser/emailverifier/actions/workflows/release.yml/badge.svg)](https://github.com/saveduser/emailverifier/actions/workflows/release.yml)
[![NPM Downloads](https://img.shields.io/npm/dm/@anclp/email-verifier)](https://www.npmjs.com/package/@anclp/email-verifier)
[![Publish to npm](https://github.com/saveduser/emailverifier/actions/workflows/publish-nodejs.yml/badge.svg)](https://github.com/saveduser/emailverifier/actions/workflows/publish-nodejs.yml)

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

For high-volume processing, use the `verifyEmailsBatch` method. This uses Go's native goroutines to verify thousands of emails in parallel, bypassing the overhead of the Node.js event loop.

### Usage

```javascript
const { verifyEmailsBatch } = require('@anclp/emailverifier');

const emails = [
  "valid@gmail.com",
  "typo@gmailll.com",
  "fake@nonexistent-domain.org"
];

const results = verifyEmailsBatch(emails);

// results is an array of booleans: [true, false, false]
results.forEach((isValid, index) => {
  console.log(`${emails[index]}: ${isValid ? '✅ Valid' : '❌ Invalid'}`);
});


Performance Metrics
On a standard consumer laptop (e.g., Asus TUF), this engine achieves:
Single Check: ~4.6ms
Batch Throughput: 2,800+ emails/second (verified via network MX lookups).
[!TIP]
Use Batch Verification when processing lists larger than 50 emails to maximize throughput.








