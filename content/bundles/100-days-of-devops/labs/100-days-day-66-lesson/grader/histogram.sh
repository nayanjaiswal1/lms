#!/bin/bash
F=/home/labuser/work/day-66/www/metrics
[ -s "$F" ] || exit 1
body=$(curl -s -m 5 --retry 3 --retry-connrefused --retry-delay 1 http://127.0.0.1:8066/metrics) || exit 1
printf '%s\n' "$body" | promtool check metrics >/dev/null 2>&1 || exit 1
printf '%s\n' "$body" | grep -qE '^# TYPE app_request_duration_seconds histogram$' || exit 1
printf '%s\n' "$body" | grep -qE '^# TYPE app_requests_total counter$' || exit 1
printf '%s\n' "$body" | grep -qE '^# TYPE app_queue_depth gauge$' || exit 1
printf '%s\n' "$body" | awk '
  /^app_request_duration_seconds_bucket\{le="/ { match($0,/le="[^"]+"/); le=substr($0,RSTART+4,RLENGTH-5); v=$NF+0
      n++; if (n>1 && v<prev) bad=1; prev=v; if (le=="+Inf") inf=v; seen[le]=1 }
  /^app_request_duration_seconds_count / { cnt=$NF+0; hascnt=1 }
  /^app_request_duration_seconds_sum / { hassum=1 }
  END { exit !(seen["0.1"] && seen["0.5"] && seen["1"] && seen["+Inf"] && hascnt && hassum && !bad && inf==cnt) }'
