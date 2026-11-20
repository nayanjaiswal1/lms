#!/usr/bin/env bash
# Regenerates content/baseline-ids.json, the content pipeline parity oracle.
# Runs `coursegen generate` for every course under content/courses/ into a
# scratch directory (never db/fixtures), then extracts each seeded row's id
# and content hash. Usage: scripts/content-baseline-ids.sh [OUT_JSON] [WORK_DIR]
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
OUT="${1:-$ROOT/content/baseline-ids.json}"
WORK="${2:-$(mktemp -d)}"
mkdir -p "$WORK"

(cd "$ROOT/backend" && go build -o "$WORK/coursegen" ./cmd/coursegen && go build -o "$WORK/mf" ./cmd/mf)
for dir in "$ROOT"/content/courses/*/; do
	course="$(basename "$dir")"
	"$WORK/coursegen" generate --in "$ROOT/content/courses/$course" --out "$WORK/$course.sql"
done

"$WORK/mf" baseline --in "$WORK" --out "$OUT"
