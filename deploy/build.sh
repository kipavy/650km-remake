#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
GO="${GO:-.tools/go/bin/go}"
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 "$GO" build -trimpath -ldflags "-s -w" -o bin/650km-linux-amd64 ./cmd/server
echo "built bin/650km-linux-amd64"
