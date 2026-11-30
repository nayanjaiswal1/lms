#!/usr/bin/env bash
# Dry run of scripts/prune-host.sh against a temp cache dir and a fake docker: lab images, verify caches and the Go
# toolchain must never be listed. The dry run and --apply share the two selection functions. Deletes nothing real.
set -euo pipefail
here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
t="$(mktemp -d)"
trap 'rm -rf "$t"' EXIT

mkdir -p "$t/bin"
cat > "$t/bin/docker" <<'EOF'
#!/usr/bin/env bash
[[ "$1" == images ]] || exit 0
old="2020-01-01 00:00:00 +0000 UTC"
printf '%s\n' "mindforge/lab-docker-sysbox:27|$old" "localhost:5000/mindforge/lab-debug:1|$old" \
  "mindforge-backend:old|$old" "<none>:<none>|$old" "mindforge-backend:new|$(date -u '+%F %T +0000 UTC')"
EOF
printf '#!/bin/sh\nexit 1\n' > "$t/bin/pgrep"   # no docker build running
chmod +x "$t/bin/docker" "$t/bin/pgrep"

kept=(mindforge-go/go1.0/go/pkg/tool/linux_amd64/compile mindforge-bundle-verify/pass.json
  mindforge-lab-verify/entry/grader mindforge-lab-verify-cache/entry)
for f in "${kept[@]}" go-build/stale; do
  mkdir -p "$(dirname "$t/cache/$f")"
  touch -d '2020-01-01' "$t/cache/$f"
done
touch "$t/cache/go-build/fresh"

got="$(PATH="$t/bin:$PATH" PRUNE_CACHE_DIRS="$t/cache" PRUNE_LOCK="$t/lock" bash "$here/prune-host.sh" | grep '^would' | sort)"
want="would delete file $t/cache/go-build/stale
would remove image mindforge-backend:old"
[[ "$got" == "$want" ]] || { printf 'FAIL\n--- want\n%s\n--- got\n%s\n' "$want" "$got" >&2; exit 1; }
echo "ok: prune-host keeps lab images, verify caches and the Go toolchain"
