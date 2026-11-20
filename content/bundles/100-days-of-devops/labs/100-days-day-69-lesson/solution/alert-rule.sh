cat > /home/labuser/work/day-69/rules/alerts.yml <<'EOF'
groups:
  - name: app
    rules:
      - alert: HighErrorRate
        expr: >-
          sum by (instance) (rate(http_requests_total{code=~"5.."}[5m]))
          / sum by (instance) (rate(http_requests_total[5m])) > 0.05
        for: 5m
        labels:
          severity: critical
        annotations:
          summary: High error rate
          description: 'Error ratio above 5% on {{ $labels.instance }}'
EOF
