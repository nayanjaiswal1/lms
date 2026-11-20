cat > /home/labuser/work/day-75/sli.promql <<'EOF2'
sum(rate(http_requests_total{code!~"5.."}[1h])) / sum(rate(http_requests_total[1h]))
EOF2
