#!/usr/bin/env bash
# Guards the immutable lab block versions (docs/debug-labs.md "Block sync"). Without it a content edit (a Dependabot
# CVE bump, a lab fix) only fails at deploy, in the seed step. Fails when, against <base-ref>'s fixture:
#   1. a published (block, version) changed its content hash in the fixture;
#   2. a published (block, version)'s sources no longer hash to the published value (edited without a version bump);
#   3. a new (block, version)'s fixture entry differs from what `coursegen blocks sync` generates (fixture not regenerated).
# Sources are built from `git archive HEAD` (LF endings, as CI sees them): a Windows CRLF checkout hashes differently.
#   bash scripts/lint-lab-blocks.sh <base-ref>
set -euo pipefail
fixture=backend/db/fixtures/lab-blocks.generated.sql
base="${1:?usage: lint-lab-blocks.sh <base-ref>}"
# Seeded in prod from a CRLF build: their committed hash differs from an LF build, so check 2 skips them.
legacy="4c9449c7-7111-515e-a9e3-2d751454e9ac1.0.0 8042ed5b-4ce7-59dd-8666-9a4974f86bf91.0.0 a45b96ba-eacf-560a-bfe3-30772f745a511.0.0 c7f907d5-f351-5da8-8f0c-902d64ca53c41.0.0"

dir="$(mktemp -d)"; trap 'rm -rf "$dir"' EXIT
git archive HEAD content/lab-blocks | tar -x -C "$dir"
(cd backend && go run ./cmd/coursegen blocks sync --no-upload --in "$dir/content/lab-blocks" --out "$dir/gen.sql" >/dev/null)

# "block_id = '<uuid>' AND version = '<v>' AND content_hash <> '<sha>'" is emitted once per block version -> "<uuid><v>|<sha>"
kv() { grep -oE "block_id = '[0-9a-f-]+' AND version = '[^']+' AND content_hash <> '[0-9a-f]+'" | sed -E "s/ AND content_hash <> '([0-9a-f]+)'/ \1/" | awk '{print $3 $7 "|" $8}' | tr -d "'" | sort; }
git show "$base:$fixture" | kv > "$dir/base"
kv < "$fixture" > "$dir/head"
kv < "$dir/gen.sql" > "$dir/gen"

awk -F'|' -v f="$fixture" -v legacy="$legacy" '
  FILENAME == ARGV[1] { b[$1] = $2; next }
  FILENAME == ARGV[2] { h[$1] = $2; next }
  { g[$1] = $2 }
  END {
    for (k in h) if ((k in b) && b[k] != h[k]) { printf "::error file=%s::published block version content changed (%s); bump the version in its block.yaml\n", f, k; bad = 1 }
    for (k in g) if ((k in b) && b[k] != g[k] && index(legacy, k) == 0) { printf "::error file=%s::block version %s no longer matches its sources; bump the version in its block.yaml\n", f, k; bad = 1 }
    for (k in g) if (!(k in b) && h[k] != g[k]) { printf "::error file=%s::fixture is stale for new block version %s; run: cd backend && go run ./cmd/coursegen blocks sync --no-upload\n", f, k; bad = 1 }
    exit bad
  }' "$dir/base" "$dir/head" "$dir/gen"
