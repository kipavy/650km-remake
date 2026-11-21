#!/usr/bin/env bash
# Usage: import-archive.sh <archiveDir>. Never copies the archive's tools/.
set -euo pipefail
A="${1:?usage: import-archive.sh <archiveDir>}"
cd "$(dirname "$0")/.."

mkdir -p assets sources/scrapers
cp -r "$A/site/media" "$A/site/ruffle" "$A/site/javascript" "$A/site/favicon.ico" assets/
# crawler encodes the ?v=3 query in the filename
rf=$(ls assets/ruffle | grep -E '^ruffle__v.*3\.js$' | head -n1 || true)
if [ -n "$rf" ]; then mv "assets/ruffle/$rf" assets/ruffle/ruffle.js; fi
[ -f assets/ruffle/ruffle.js ] || { echo "ruffle.js missing" >&2; exit 1; }

for d in site wiki decompiled wayback raw; do
  mkdir -p "sources/$d"; cp -r "$A/$d/." "sources/$d/"
done
cp "$A"/scripts/*.mjs sources/scrapers/
cp "$A/README.md" sources/ARCHIVE.md

mkdir -p assets/wiki-img
cp -r "$A/wiki/images/." assets/wiki-img/

if [ -d "$A/forum" ] && [ "$(tr -d '\r' < "$A/forum.log" | grep -v '^$' | tail -n1)" = "done" ]; then
  mkdir -p sources/forum; cp -r "$A/forum/." sources/forum/
  echo "forum imported"
else
  echo "forum NOT imported (absent or download not finished)"
fi
