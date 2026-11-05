#!/usr/bin/env bash
# Fails if `deadcode` reports unreachable funcs not listed in backend/.deadcode-ignore.
set -euo pipefail
cd "$(dirname "$0")/../backend"
export GOMAXPROCS="${MF_CPUS:-2}"
patterns=$(grep -v -E '^\s*(#|$)' .deadcode-ignore | tr -d '\r')
# sed normalises Windows backslash paths so the ignore regexes work on both OSes.
out=$(go run golang.org/x/tools/cmd/deadcode@v0.52.0 -test ./... | sed 's|\\|/|g')
remaining=$(printf '%s\n' "$out" | grep -v -E -f <(printf '%s\n' "$patterns") || true)
if [ -n "$remaining" ]; then
  printf '%s\n' "$remaining"
  echo "deadcode: unreachable funcs above; delete them or add a commented regex to backend/.deadcode-ignore" >&2
  exit 1
fi
