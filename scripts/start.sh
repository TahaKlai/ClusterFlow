#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
if [ -f go.mod ]; then
  [ -x frontend/node_modules/.bin/vite ] || npm --prefix frontend ci --no-audit --no-fund
  npm --prefix frontend run build
  mkdir -p bin
  go build -o bin/ ./cmd/...
fi
exec node scripts/cluster.mjs
