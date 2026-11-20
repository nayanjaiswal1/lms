cat > /home/labuser/work/day-69/rules/recording.yml <<'EOF'
groups:
  - name: rates
    rules:
      - record: job:http_requests:rate5m
        expr: sum by (job) (rate(http_requests_total[5m]))
EOF
