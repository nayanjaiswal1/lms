cat > /home/labuser/work/day-68/queries/q1-rate.promql <<'EOF'
sum(rate(http_requests_total[5m]))
EOF
