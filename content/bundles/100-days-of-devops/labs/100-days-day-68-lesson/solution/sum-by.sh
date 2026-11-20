cat > /home/labuser/work/day-68/queries/q2-errors.promql <<'EOF'
sum by (instance) (rate(http_requests_total{code="500"}[5m]))
EOF
