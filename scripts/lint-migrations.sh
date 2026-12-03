#!/usr/bin/env bash
# Flags destructive statements in migrations ADDED since <base-ref> (default origin/master).
# Old and new pods overlap during a rolling update and rollback runs the old binary against the new
# schema, so migrations must be expand/contract (docs/migrations.md). A file that intentionally breaks
# the rule carries `-- migrate-lint: allow-destructive <reason>`.
#   bash scripts/lint-migrations.sh [base-ref]
set -euo pipefail
base="${1:-origin/master}"
pattern='DROP[[:space:]]+(COLUMN|TABLE)|RENAME[[:space:]]+(COLUMN|TO)|SET[[:space:]]+NOT[[:space:]]+NULL|ALTER[[:space:]]+COLUMN[[:space:]]+[^;]*[[:space:]]TYPE'
fail=0
while IFS= read -r f; do
  [[ -n "$f" && "$f" != *.down.sql ]] || continue
  grep -q 'migrate-lint: allow-destructive' "$f" && continue
  if hits=$(grep -inE "^[^-]*($pattern)" "$f"); then
    echo "::error file=$f::destructive migration; split into expand/contract or add '-- migrate-lint: allow-destructive <reason>'"
    echo "$hits" | sed "s|^|  $f:|"
    fail=1
  fi
  # A new required column with no default breaks inserts from the old pods.
  if hits=$(grep -inE "^[^-]*ADD[[:space:]]+COLUMN[^;]*NOT[[:space:]]+NULL" "$f" | grep -viE "DEFAULT|GENERATED"); then
    echo "::error file=$f::ADD COLUMN ... NOT NULL without DEFAULT; add a default or '-- migrate-lint: allow-destructive <reason>'"
    echo "$hits" | sed "s|^|  $f:|"
    fail=1
  fi
done < <(git diff --name-only --diff-filter=A "$base" HEAD -- 'backend/db/migrations/*.sql')
exit "$fail"
