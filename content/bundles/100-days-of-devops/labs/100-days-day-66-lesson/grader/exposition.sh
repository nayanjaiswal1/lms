#!/bin/bash
F=/home/labuser/work/day-66/www/metrics
[ -s "$F" ] || exit 1
promtool check metrics < "$F" >/dev/null 2>&1 || exit 1
for m in app_requests_total app_queue_depth; do
  grep -qE "^# HELP $m .+" "$F" || exit 1
done
grep -qE '^# TYPE app_requests_total counter$' "$F" || exit 1
grep -qE '^# TYPE app_queue_depth gauge$' "$F" || exit 1
grep -qE '^app_requests_total\{method="GET"\} [0-9.]+' "$F" || exit 1
grep -qE '^app_requests_total\{method="POST"\} [0-9.]+' "$F" || exit 1
grep -qE '^app_queue_depth(\{[^}]*\})? -?[0-9.]+' "$F"
