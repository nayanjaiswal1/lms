cat > /home/labuser/work/day-75/slo-rules.yml <<'YAML'
groups:
  - name: slo-burn
    rules:
      - alert: ErrorBudgetBurn
        expr: |
          (sum(rate(http_requests_total{code=~"5.."}[1h])) / sum(rate(http_requests_total[1h])) > 14.4 * 0.001)
          and
          (sum(rate(http_requests_total{code=~"5.."}[5m])) / sum(rate(http_requests_total[5m])) > 14.4 * 0.001)
        for: 2m
        labels:
          severity: page
        annotations:
          summary: "Burning the 30 day error budget 14.4x too fast"
      - alert: ErrorBudgetSlowBurn
        expr: |
          (sum(rate(http_requests_total{code=~"5.."}[6h])) / sum(rate(http_requests_total[6h])) > 6 * 0.001)
          and
          (sum(rate(http_requests_total{code=~"5.."}[30m])) / sum(rate(http_requests_total[30m])) > 6 * 0.001)
        for: 5m
        labels:
          severity: ticket
        annotations:
          summary: "Burning the 30 day error budget 6x too fast"
YAML