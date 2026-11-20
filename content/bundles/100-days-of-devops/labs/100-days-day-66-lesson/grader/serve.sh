#!/bin/bash
F=/home/labuser/work/day-66/www/metrics
[ -s "$F" ] || exit 1
body=$(curl -s -m 5 --retry 3 --retry-connrefused --retry-delay 1 http://127.0.0.1:8066/metrics) || exit 1
[ -n "$body" ] || exit 1
[ "$body" = "$(cat "$F")" ] || exit 1
printf '%s\n' "$body" | promtool check metrics >/dev/null 2>&1
