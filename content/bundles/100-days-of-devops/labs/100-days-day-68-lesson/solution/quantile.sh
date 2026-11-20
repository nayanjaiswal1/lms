cat > /home/labuser/work/day-68/queries/q4-p95.promql <<'EOF'
histogram_quantile(0.95, sum by (le) (rate(http_request_duration_seconds_bucket[5m])))
EOF