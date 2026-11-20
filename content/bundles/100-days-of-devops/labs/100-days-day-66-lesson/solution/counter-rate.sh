cd /home/labuser/work/day-66
dt=$(( $(cat snapshots/scrape-2.time) - $(cat snapshots/scrape-1.time) ))
for r in eu us; do
  a=$(sed -n "s/^shop_orders_total{region=\"$r\"} \([0-9.]*\)$/\1/p" snapshots/scrape-1.prom)
  b=$(sed -n "s/^shop_orders_total{region=\"$r\"} \([0-9.]*\)$/\1/p" snapshots/scrape-2.prom)
  awk -v r=$r -v a=$a -v b=$b -v dt=$dt 'BEGIN{ inc=(b>=a)?b-a:b; print r, inc/dt }'
done > rates.txt