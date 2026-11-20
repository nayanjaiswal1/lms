#!/bin/bash
set -euo pipefail
D=/home/labuser/work/day-66
mkdir -p "$D/www" "$D/snapshots" "$D/.orig"
if [ ! -e "$D/.seeded" ]; then
  r() { od -An -N2 -tu2 /dev/urandom | tr -d ' \n'; }
  eu1=$((1000 + $(r) % 1000)); eu2=$((eu1 + 30 * (10 + $(r) % 30)))
  us1=$((5000 + $(r) % 1000)); us2=$((15 * (2 + $(r) % 20)))
  for t in 1 2; do
    ts=$((1700000000 + (t - 1) * 30))
    e=$eu1; u=$us1; [ "$t" = 2 ] && { e=$eu2; u=$us2; }
    printf '# TYPE shop_orders_total counter\nshop_orders_total{region="eu"} %s\nshop_orders_total{region="us"} %s\n' "$e" "$u" > "$D/snapshots/scrape-$t.prom"
    printf '%s\n' "$ts" > "$D/snapshots/scrape-$t.time"
  done
  cp -a "$D/snapshots" "$D/.orig/snapshots"
  touch "$D/.seeded"
fi
