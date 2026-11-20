#!/bin/bash
D=/home/labuser/work/day-66
O=$D/.orig/snapshots
[ -s "$D/rates.txt" ] || exit 1
val() { sed -n "s/^shop_orders_total{region=\"$2\"} \([0-9.]*\)$/\1/p" "$O/scrape-$1.prom"; }
dt=$(( $(cat "$O/scrape-2.time") - $(cat "$O/scrape-1.time") ))
for r in eu us; do
  a=$(val 1 $r); b=$(val 2 $r)
  want=$(awk -v a="$a" -v b="$b" -v dt="$dt" 'BEGIN{ inc=(b>=a)?b-a:b; printf "%.4f", inc/dt }')
  got=$(sed -n "s/^$r[[:space:]]\+\([0-9.]\+\)[[:space:]]*$/\1/p" "$D/rates.txt" | head -n1)
  [ -n "$got" ] || exit 1
  awk -v g="$got" -v w="$want" 'BEGIN{ d=g-w; if (d<0) d=-d; exit !(d<0.01) }' || exit 1
done
