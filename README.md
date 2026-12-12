# Go Email Verifier

[![Release](https://github.com/saveduser/emailverifier/actions/workflows/release.yml/badge.svg)](https://github.com/saveduser/emailverifier/actions/workflows/release.yml)

High-performance email verification engine written in Go, with language-specific packages built on top of a shared native library.

The Go core handles the heavy lifting (syntax validation and MX/DNS checks) and is compiled into cross-platform shared libraries (`.so`, `.dll`, `.dylib`) that language wrappers load via FFI.

## Packages

| Language | Package | Source | Registry |
| --- | --- | --- | --- |
| Node.js | `@anclp/email-verifier` | [`nodejs/`](./nodejs) | [npm](https://www.npmjs.com/package/@anclp/email-verifier) |
| Python | *(planned)* | [`python/`](./python) | — |

Each package has its own README with install/usage details:

- Node.js: [`nodejs/README.md`](./nodejs/README.md)

## Repository structure

- `go/` — Go module (`github.com/saveduser/emailverifier/go`), the core verification library + C-shared bridge
  - `main.go` — C bridge exported for FFI consumers
  - `recordchecker/`, `spamfilter/`, `httpclient/` — verification logic
- `nodejs/` — Node.js package (`@anclp/email-verifier`)
- `python/` — Python package (WIP)
- `.github/workflows/` — release/build/publish workflows

## How releases work

Publishing is driven from this repo:

1. A GitHub Release is published on the main repo.
2. [`release.yml`](./.github/workflows/release.yml) builds the shared libraries for Linux, Windows, and macOS.
3. Per-language publish workflows consume those build artifacts and publish the package:
   - Node.js: [`publish-nodejs.yml`](./.github/workflows/publish-nodejs.yml) runs `npm stage publish` from `nodejs/` (staged publish requires a maintainer 2FA approval on npm before it goes live).

## Local development

Requirements: Go 1.21+ (with CGO enabled for shared-library builds).

```bash
# Linux
go build -C go -o ../libverifier.so -buildmode=c-shared .

# Windows
go build -C go -o ../libverifier.dll -buildmode=c-shared .

# macOS
go build -C go -o ../libverifier.dylib -buildmode=c-shared .
```

For Node.js package development, see [`nodejs/README.md`](./nodejs/README.md).
