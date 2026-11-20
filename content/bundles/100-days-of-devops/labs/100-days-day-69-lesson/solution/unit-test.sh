cat > /home/labuser/work/day-69/tests/alerts_test.yml <<'EOF'
rule_files:
  - ../rules/alerts.yml
evaluation_interval: 1m
tests:
  - interval: 1m
    input_series:
      - series: 'http_requests_total{job="api",instance="a",code="200"}'
        values: '0+900x20'
      - series: 'http_requests_total{job="api",instance="a",code="500"}'
        values: '0+100x20'
      - series: 'http_requests_total{job="api",instance="b",code="200"}'
        values: '0+990x20'
      - series: 'http_requests_total{job="api",instance="b",code="500"}'
        values: '0+10x20'
    alert_rule_test:
      - eval_time: 4m
        alertname: HighErrorRate
        exp_alerts: []
      - eval_time: 10m
        alertname: HighErrorRate
        exp_alerts:
          - exp_labels:
              instance: a
              severity: critical
            exp_annotations:
              summary: High error rate
              description: 'Error ratio above 5% on a'
EOF