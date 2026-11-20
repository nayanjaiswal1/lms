cat > /home/labuser/work/day-68/queries/q3-ratio.promql <<'EOF'
sum by (instance) (rate(http_requests_total{code="500"}[5m])) / sum by (instance) (rate(http_requests_total[5m])) > 0.01
EOF
