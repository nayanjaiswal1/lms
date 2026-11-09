#!/usr/bin/env bash
# Verify lab recipes locally, the same way CI does, and print every failure in one pass.
# Usage: scripts/lab-verify-local.sh [recipe.yaml ...]   (default: every recipe)
# Env: LAB_VERIFY_PARALLEL (default 2), LAB_VERIFY_OUT (default /tmp/lab-verify-out).
set -uo pipefail
root="$(git rev-parse --show-toplevel)"
out="${LAB_VERIFY_OUT:-/tmp/lab-verify-out}"
log="$out/verify.log"
rm -rf "$out"; mkdir -p "$out"

recipes=("$@")
if [ ${#recipes[@]} -eq 0 ]; then
  mapfile -t recipes < <(cd "$root/backend" && ls ../content/courses/*/recipes/*.yaml)
fi

(cd "$root/backend" && go run ./cmd/coursegen blocks verify --parallel "${LAB_VERIFY_PARALLEL:-2}" \
  --out "$out/render" "${recipes[@]}") 2>&1 | sed "s/\x1b\[[0-9;]*m//g" | tee "$log" | grep -E "^== |=> "

echo; echo "=== failures ==="
awk "/^== /{r=\$2} /FAIL|stderr|should/{print r \": \" \$0}" "$log" | grep -v "=> PASS" | sort -u
grep -q "=> FAIL" "$log" && { echo "rendered variants: $out/render  full log: $log"; exit 1; }
echo "all recipes verified"
