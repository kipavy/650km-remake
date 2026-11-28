#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
if [ -z "${GO:-}" ]; then
	if [ -x .tools/go/bin/go ]; then
		GO=.tools/go/bin/go
	elif command -v go >/dev/null 2>&1; then
		GO=go
	else
		GO=/usr/local/go/bin/go
	fi
fi
# the VCS revision is embedded (debug.ReadBuildInfo): /healthz shows it as "version"
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 "$GO" build -trimpath -ldflags "-s -w" -o bin/650km-linux-amd64 ./cmd/server
echo "built bin/650km-linux-amd64"
