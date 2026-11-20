#!/bin/bash
set -euo pipefail
D=/home/labuser/work/day-68
mkdir -p "$D/queries" "$D/.orig"
if [ ! -e "$D/.seeded" ]; then
  rm -rf "$D/.orig/data" "$D/data"
  # One hour of synthetic samples, one scrape every 15 s, written as an OpenMetrics file
  # and turned into a real TSDB block. a: steady traffic that drops at minute 30;
  # b: steady traffic whose errors and latency jump at minute 30.
  awk -v base=1748779200 'BEGIN{
   print "# TYPE http_requests counter"
   split("a:8080 b:8080", ins, " ")
   for (i=0;i<=240;i++) { ts=base+i*15
    for (k=1;k<=2;k++) { inst=ins[k]
     if (k==1) { c200=(i<=120)?148*i:148*120+78*(i-120); c500=2*i }
     else      { c200=(i<=120)?298*i:298*120+270*(i-120); c500=(i<=120)?2*i:2*120+30*(i-120) }
     printf "http_requests_total{job=\"api\",instance=\"%s\",code=\"200\"} %d %d\n", inst, c200, ts
     printf "http_requests_total{job=\"api\",instance=\"%s\",code=\"500\"} %d %d\n", inst, c500, ts } }
   print "# TYPE http_request_duration_seconds histogram"
   n=split("0.05 0.1 0.25 0.5 1 +Inf", le, " ")
   split("60 105 135 147 150 150", sa, " ")
   split("120 210 270 294 300 300", sb, " ")
   split("30 90 180 240 285 300", sc, " ")
   for (i=0;i<=240;i++) { ts=base+i*15
    for (k=1;k<=2;k++) { inst=ins[k]
     for (j=1;j<=n;j++) {
      if (k==1) v=sa[j]*i; else if (i<=120) v=sb[j]*i; else v=sb[j]*120+sc[j]*(i-120)
      printf "http_request_duration_seconds_bucket{job=\"api\",instance=\"%s\",le=\"%s\"} %d %d\n", inst, le[j], v, ts }
     tot=(k==1)?150*i:300*i
     printf "http_request_duration_seconds_count{job=\"api\",instance=\"%s\"} %d %d\n", inst, tot, ts
     printf "http_request_duration_seconds_sum{job=\"api\",instance=\"%s\"} %.2f %d\n", inst, tot*0.12, ts } }
   print "# EOF" }' > "$D/.orig/series.om"
  promtool tsdb create-blocks-from openmetrics "$D/.orig/series.om" "$D/.orig/data" >/dev/null
  cp -a "$D/.orig/data" "$D/data"
  touch "$D/.seeded"
fi
printf 'global:\n' > "$D/prometheus.yml"
cat > "$D/start-prom.sh" <<'EOF'
#!/bin/bash
# Prometheus on the saved hour of data (June 1 2025, 12:00-13:00 UTC). Long retention keeps the old samples.
cd /home/labuser/work/day-68
exec prometheus --config.file=prometheus.yml --storage.tsdb.path=data \
  --storage.tsdb.retention.time=10y --web.listen-address=127.0.0.1:9090
EOF
chmod +x "$D/start-prom.sh"
