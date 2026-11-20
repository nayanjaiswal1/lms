cat > /home/labuser/work/day-66/www/metrics <<'EOF'
# HELP app_requests_total Requests handled, by method.
# TYPE app_requests_total counter
app_requests_total{method="GET"} 120
app_requests_total{method="POST"} 30
# HELP app_queue_depth Jobs waiting in the queue.
# TYPE app_queue_depth gauge
app_queue_depth 4
# HELP app_request_duration_seconds Request latency.
# TYPE app_request_duration_seconds histogram
app_request_duration_seconds_bucket{le="0.1"} 40
app_request_duration_seconds_bucket{le="0.5"} 70
app_request_duration_seconds_bucket{le="1"} 78
app_request_duration_seconds_bucket{le="+Inf"} 80
app_request_duration_seconds_sum 21.4
app_request_duration_seconds_count 80
EOF
