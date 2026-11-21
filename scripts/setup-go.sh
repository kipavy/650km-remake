#!/usr/bin/env bash
# Portable Go toolchain (windows-arm64) into .tools/go; no system install.
set -euo pipefail
cd "$(dirname "$0")/.."
[ -f .tools/go/bin/go.exe ] && exit 0
mkdir -p .tools
tmp=".tools/go-dl"
rm -rf "$tmp"; mkdir -p "$tmp"
curl -fsSL 'https://go.dev/dl/?mode=json' -o "$tmp/index.json"
read -r fname sha < <(node -e '
const r = JSON.parse(require("fs").readFileSync(process.argv[1], "utf8"));
const rel = r.find(x => x.stable);
const f = rel.files.find(x => x.os === "windows" && x.arch === "arm64" && x.kind === "archive");
console.log(f.filename, f.sha256);
' "$tmp/index.json")
curl -fsSL "https://go.dev/dl/$fname" -o "$tmp/$fname"
echo "$sha  $tmp/$fname" | sha256sum -c -
unzip -q "$tmp/$fname" -d "$tmp/x"
rm -rf .tools/go
mv "$tmp/x/go" .tools/go
rm -rf "$tmp"
