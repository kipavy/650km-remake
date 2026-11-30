#!/usr/bin/env bash
# Builds the image km650:<git revision> (and :latest) from the repository, for deploy/docker/compose.yml.
set -euo pipefail
cd "$(dirname "$0")/../.."
bash deploy/build.sh
rev="$(git rev-parse --short=12 HEAD)"
docker build -f deploy/docker/Dockerfile -t "km650:$rev" -t km650:latest .
echo "km650:$rev"
