#!/bin/bash
set -euo pipefail
D=/home/labuser/work/day-75
mkdir -p "$D/.orig"
if [ ! -e "$D/.seeded" ]; then
  rm -rf "$D/.orig/data" "$D/data"
  # Two hours of an API (June 1 2025, 12:00-14:00 UTC), one scrape every 15 s, 1000 requests per scrape.
  # 0.1 percent of requests fail, except between minute 80 and minute 100 where 10 percent fail.
  awk -v base=1748779200 'BEGIN{
    print "# TYPE http_requests counter"
    for (i = 0; i <= 480; i++) { ts = base + i * 15
      e = (i >= 320 && i < 400) ? 100 : 1
      if (i > 0) { c500 += e; c200 += 1000 - e }
      printf "http_requests_total{job=\"api\",code=\"200\"} %d %d\n", c200, ts
      printf "http_requests_total{job=\"api\",code=\"500\"} %d %d\n", c500, ts }
    print "# EOF" }' > "$D/.orig/series.om"
  promtool tsdb create-blocks-from openmetrics "$D/.orig/series.om" "$D/.orig/data" >/dev/null
  cp -a "$D/.orig/data" "$D/data"
  touch "$D/.seeded"
fi
printf 'global:\n' > "$D/prometheus.yml"
cat > "$D/start-prom.sh" <<'SH'
#!/bin/bash
# Prometheus on the saved two hours of data. Long retention keeps the old samples.
cd /home/labuser/work/day-75
exec prometheus --config.file=prometheus.yml --storage.tsdb.path=data \
  --storage.tsdb.retention.time=10y --web.listen-address=127.0.0.1:9090
SH
chmod +x "$D/start-prom.sh"
