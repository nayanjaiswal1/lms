#!/usr/bin/env bash
# Guards the immutable lab block versions (docs/debug-labs.md "Block sync"):
#   1. the committed fixture must equal what `coursegen blocks sync` generates from content/lab-blocks;
#   2. a (block, version) present in <base-ref>'s fixture must keep its content hash: edit a block => bump its version.
# Without these, a content edit (a Dependabot CVE bump, a lab fix) only fails at deploy, in the seed step.
#   bash scripts/lint-lab-blocks.sh [base-ref]     (no base-ref: check 1 only)
set -euo pipefail
fixture=backend/db/fixtures/lab-blocks.generated.sql
base="${1:-}"
fail=0

tmp="$(mktemp)"; trap 'rm -f "$tmp"' EXIT
(cd backend && go run ./cmd/coursegen blocks sync --no-upload --in ../content/lab-blocks --out "$tmp" >/dev/null)
if ! diff -q "$tmp" "$fixture" >/dev/null; then
  diff "$tmp" "$fixture" | cut -c1-200 | head -20 || true
  echo "::error file=$fixture::stale: run 'cd backend && go run ./cmd/coursegen blocks sync --no-upload'; bump the block version if its content changed"
  fail=1
fi

if [[ -n "$base" ]]; then
  # "block_id = '<uuid>' AND version = '<v>' AND content_hash <> '<sha>'" is emitted once per block version
  pairs() { grep -oE "block_id = '[0-9a-f-]+' AND version = '[^']+' AND content_hash <> '[0-9a-f]+'" | sed -E "s/ AND content_hash <> '([0-9a-f]+)'/ \1/" | sort; }
  kv() { awk '{print $3 $7 "|" $8}' | sort; }
  while IFS= read -r changed; do
    echo "::error file=$fixture::published block version content changed (${changed}); bump the version in its block.yaml"
    fail=1
  done < <(join -t'|' -o 1.1,1.2,2.2 <(git show "$base:$fixture" | pairs | kv) <(pairs < "$fixture" | kv) | awk -F'|' '$2 != $3 {print $1}')
fi
exit "$fail"
