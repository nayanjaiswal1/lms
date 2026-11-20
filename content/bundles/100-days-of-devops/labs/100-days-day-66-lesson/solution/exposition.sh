mkdir -p /home/labuser/work/day-66/www
cat > /home/labuser/work/day-66/www/metrics <<'EOF'
# HELP app_requests_total Requests handled, by method.
# TYPE app_requests_total counter
app_requests_total{method="GET"} 120
app_requests_total{method="POST"} 30
# HELP app_queue_depth Jobs waiting in the queue.
# TYPE app_queue_depth gauge
app_queue_depth 4
EOF
