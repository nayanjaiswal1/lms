#!/usr/bin/env bash
# CPU cost of one request, per service: sends REQUESTS sequential requests to each endpoint and reads the CPU time every
# pod's cgroup used meanwhile, plus hardware instructions and cycles when `perf` can count them. Run on the k3s node:
#   sudo bash scripts/cpu-per-request.sh > docs/qa/cpu-per-request-$(date +%F).md
# Env: REQUESTS (100) per endpoint, PAUSE (60) seconds between endpoints, COOKIE (Cookie header of a signed-in browser, adds
# the signed-in page), NAMESPACES. The defaults stay inside the public rate limit (120 a minute, PUBLIC_RATE_LIMIT_MAX).
# It talks to the Services directly, so Cloudflare and Traefik are not measured. Other traffic during the run counts too:
# use a quiet moment. A run with failed requests prints them and exits 1.
set -euo pipefail
REQUESTS="${REQUESTS:-100}"
PAUSE="${PAUSE:-60}"
NAMESPACES="${NAMESPACES:-mindforge mindforge-piston fms monitoring}"
CGROUP_ROOT="${CGROUP_ROOT:-/sys/fs/cgroup}"
KUBECTL="${KUBECTL:-kubectl}"
tmp="$(mktemp -d)"; trap 'rm -rf "$tmp"' EXIT

names=(); groups=()
for ns in $NAMESPACES; do
  while read -r name uid; do
    [[ -n "$uid" ]] || continue
    # the cgroupfs driver names the directory pod<uid>, the systemd driver ...pod<uid with underscores>.slice
    dir="$(find "$CGROUP_ROOT" -type d \( -name "pod$uid" -o -name "*pod${uid//-/_}.slice" \) -print -quit)"
    [[ -n "$dir" ]] || { echo "no cgroup for $ns/$name" >&2; continue; }
    names+=("$ns/$name"); groups+=("$dir")
  done < <($KUBECTL -n "$ns" get pods --field-selector=status.phase=Running -o 'jsonpath={range .items[*]}{.metadata.name}{" "}{.metadata.uid}{"\n"}{end}')
done
[[ ${#names[@]} -gt 0 ]] || { echo "no running pods found" >&2; exit 1; }

usage() { local g; for g in "${groups[@]}"; do awk '$1=="usage_usec"{print $2}' "$g/cpu.stat"; done; }
relative="$(printf '%s,' "${groups[@]#"$CGROUP_ROOT"/}")"
perf_args=(perf stat -a -x, -e instructions,cycles --for-each-cgroup "${relative%,}" -o "$tmp/perf")
"${perf_args[@]}" -- true 2>/dev/null || { perf_args=(); echo "perf cannot count per cgroup here; CPU time only" >&2; }

ip() { $KUBECTL -n mindforge get svc "$1" -o 'jsonpath={.spec.clusterIP}'; }
frontend="http://$(ip frontend):3000"; backend="http://$(ip backend):8080"
urls=("$frontend/healthz" "$frontend/" "$backend/health" "$backend/api/public/courses" "$backend/api/paths/catalog")
[[ -z "${COOKIE:-}" ]] || { urls+=("$frontend/dashboard"); printf 'header = "Cookie: %s"\n' "$COOKIE" > "$tmp/curlrc"; }
touch "$tmp/curlrc"

fail=0
echo "Requests per endpoint: $REQUESTS, one at a time. Host: $(uname -r), $(nproc) CPUs. Pods under 0.01 ms per request are left out."
for url in "${urls[@]}"; do
  [[ "$url" == "${urls[0]}" ]] || sleep "$PAUSE"
  : > "$tmp/perf"
  usage > "$tmp/before"
  ${perf_args[@]+"${perf_args[@]}" --} curl -s -K "$tmp/curlrc" -m 30 -o /dev/null -w '%{http_code}\n' "$url?n=[1-$REQUESTS]" > "$tmp/codes" || true
  usage > "$tmp/after"
  bad="$(grep -vc '^200$' "$tmp/codes" || true)"
  path="${url#http://}"
  [[ "$url" == "$frontend"* ]] && from=frontend || from=backend
  printf '\n## %s /%s\n\n' "$from" "${path#*/}"
  [[ "$bad" == 0 ]] || { fail=1; echo "$bad of $REQUESTS requests were not 200, so these numbers are not valid."; echo; }
  echo "| Service | CPU ms / request | Instructions / request | Cycles / request | IPC |"
  echo "|---|---|---|---|---|"
  printf '%s\n' "${names[@]}" > "$tmp/names"
  printf '%s\n' "${groups[@]#"$CGROUP_ROOT"/}" > "$tmp/groups"
  paste -d'\t' "$tmp/names" "$tmp/groups" "$tmp/before" "$tmp/after" | awk -F'\t' -v n="$REQUESTS" -v perf="$tmp/perf" '
    BEGIN { while ((getline line < perf) > 0) { split(line, f, ","); if (f[1] ~ /^[0-9]+$/) count[f[4], f[3]] = f[1] } }
    {
      ms = ($4 - $3) / 1000 / n
      if (ms < 0.01) next
      i = count[$2, "instructions"]; c = count[$2, "cycles"]
      printf "| %s | %.2f | %s | %s | %s |\n", $1, ms, i ? sprintf("%.0f", i / n) : "n/a", c ? sprintf("%.0f", c / n) : "n/a", i && c ? sprintf("%.2f", i / c) : "n/a"
    }' | sort -t'|' -k3 -rn
done
exit "$fail"
