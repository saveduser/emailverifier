#!/usr/bin/env bash
set -euo pipefail

# Build the shared library from the Go module.
cd "$(dirname "$0")/.."
CGO_ENABLED=1 go build -o ../libverifier.so -buildmode=c-shared .
