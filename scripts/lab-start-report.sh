#!/usr/bin/env bash
# How long labs take to start, per lab type and image, over the last DAYS days. Run on the k3s node, before and after a
# change (docs/labs.md, "Where the start time goes"):
#   bash scripts/lab-start-report.sh [DAYS]     # default 30
# Read-only: one SELECT in a read-only session, then the backend's "sandbox started" log lines from Loki, which keeps
# about 7 days, for the time per step. Prints no user or session. Env: NAMESPACE (mindforge), DB (mindforge), KUBECTL.
set -euo pipefail
DAYS="${1:-30}"
[[ "$DAYS" =~ ^[1-9][0-9]{0,3}$ ]] || { echo "usage: $0 [days]" >&2; exit 2; }
NAMESPACE="${NAMESPACE:-mindforge}"
DB="${DB:-mindforge}"
KUBECTL="${KUBECTL:-kubectl}"
LOKI="${LOKI:-/api/v1/namespaces/logging/services/loki:3100/proxy/loki/api/v1/query_range}"

echo "Lab starts, last $DAYS days (seconds from the click to a running lab; test runs left out)"
$KUBECTL -n "$NAMESPACE" exec -i postgres-0 -- \
  sh -c 'PGOPTIONS="-c default_transaction_read_only=on" psql -X -v ON_ERROR_STOP=1 -v days="$2" -U "$POSTGRES_USER" -d "$1"' sh "$DB" "$DAYS" <<'SQL'
\pset footer off
SELECT l.lab_type, l.environment AS image,
       count(s.secs) AS starts,
       round((percentile_cont(0.5) WITHIN GROUP (ORDER BY s.secs))::numeric, 1) AS median_s,
       round((percentile_cont(0.95) WITHIN GROUP (ORDER BY s.secs))::numeric, 1) AS p95_s,
       round(max(s.secs)::numeric, 1) AS max_s,
       count(*) FILTER (WHERE s.end_reason IN ('provision_failed', 'provision_timeout', 'no_capacity')) AS failed
FROM (SELECT lab_id, end_reason, extract(epoch FROM running_at - started_at)::float8 AS secs
      FROM lab_sessions
      WHERE started_at > now() - make_interval(days => :days) AND NOT is_test) s
JOIN lab_definitions l ON l.id = s.lab_id
WHERE l.lab_type <> 'code'
GROUP BY 1, 2
ORDER BY starts DESC, 1, 2;
SQL

query="$(python3 -c 'import sys, time, urllib.parse as u
print(u.urlencode({"query": "{namespace=\"%s\"} |= \"labs: sandbox started\"" % sys.argv[1], "limit": 5000,
                   "start": int(time.time()) - min(int(sys.argv[2]), 7) * 86400 + 60}))' "$NAMESPACE" "$DAYS")"
if ! logs="$($KUBECTL get --raw "$LOKI?$query" 2>&1)"; then
  echo "Time per step: not available, Loki did not answer: ${logs:0:200}"
  exit 0
fi
python3 -c '
import collections, json, re, statistics, sys
rows = collections.defaultdict(lambda: collections.defaultdict(list))
starts = collections.Counter()
for stream in json.load(sys.stdin)["data"]["result"]:
    for _, line in stream["values"]:
        key = re.search(r"lab_type=(\S+) image=(\S+)", line)
        if not key:
            continue
        starts[key.groups()] += 1
        for step, ms in re.findall(r" (\w+)_ms=(\d+)", line):
            rows[key.groups()][step].append(int(ms) / 1000)
print("Median seconds per step, last 7 days at most (pod = schedule, image pull, container start):")
if not rows:
    print("  no start recorded")
for key, steps in sorted(rows.items()):
    medians = {s: statistics.median(v) for s, v in steps.items()}
    slowest = max(medians, key=medians.get)
    print("  %s %s, %d starts: %s; slowest: %s" % (*key, starts[key], ", ".join("%s %.1f" % m for m in medians.items()), slowest))
' <<<"$logs"
